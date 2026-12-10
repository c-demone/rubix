package azure

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // Entra ID names certificates by their SHA-1 thumbprint (x5t)
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/c-demone/rubix/backend/auth"
)

// Lookup tokens for the sign-in methods that don't use the Azure CLI. Each is
// a short-lived Resource Manager or Microsoft Graph token, held in memory by
// its caller and never logged. Terraform keeps signing in its own way (the
// ARM_* variables each method's Open sets); these are only for the read-only
// lookups: live options, preflight and the directory search.

// clientCredentials asks Entra ID for a token with the client-credentials
// flow. proof is the client's credential: a secret, or a signed assertion.
func clientCredentials(ctx context.Context, e auth.Env, res auth.Resource, proof url.Values) (string, error) {
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {e.Conn.Params["client_id"]},
		"scope": {string(res) + ".default"}}
	for k, v := range proof {
		form[k] = v
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL(e), strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := tokenClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("signing in to Microsoft Entra ID: %w", err)
	}
	defer resp.Body.Close()
	var body struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	if resp.StatusCode != http.StatusOK || body.AccessToken == "" {
		msg := body.Error
		if body.Description != "" {
			msg = strings.SplitN(body.Description, "\r\n", 2)[0]
		}
		return "", fmt.Errorf("Microsoft Entra ID refused the service principal (%s): %s", resp.Status, msg)
	}
	return body.AccessToken, nil
}

func tokenURL(e auth.Env) string { return fmt.Sprintf(TokenURL, url.PathEscape(e.Conn.Tenant)) }

const assertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

// ---- OIDC ---------------------------------------------------------------------

// Token trades the identity provider's token (read fresh from the token file
// each time, since the provider refreshes it) for an Entra ID token.
func (oidc) Token(ctx context.Context, e auth.Env, res auth.Resource) (string, error) {
	if err := target(e); err != nil {
		return "", err
	}
	path := e.Conn.Params["token_file"]
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading the OIDC token file %s: %w", path, err)
	}
	assertion := strings.TrimSpace(string(raw))
	if assertion == "" {
		return "", fmt.Errorf("the OIDC token file %s is empty", path)
	}
	return clientCredentials(ctx, e, res, url.Values{"client_assertion_type": {assertionType}, "client_assertion": {assertion}})
}

// ---- service principal + certificate -----------------------------------------

// Token signs a short-lived assertion with the certificate's private key
// (RS256, naming the certificate by its thumbprint) and trades it for an
// Entra ID token. The key never leaves rubixd's memory.
func (spCert) Token(ctx context.Context, e auth.Env, res auth.Resource) (string, error) {
	if err := target(e); err != nil {
		return "", err
	}
	key, cert, err := loadPFX(e)
	if err != nil {
		return "", err
	}
	assertion, err := signAssertion(key, cert, e.Conn.Params["client_id"], tokenURL(e), time.Now())
	if err != nil {
		return "", err
	}
	return clientCredentials(ctx, e, res, url.Values{"client_assertion_type": {assertionType}, "client_assertion": {assertion}})
}

func loadPFX(e auth.Env) (*rsa.PrivateKey, *x509.Certificate, error) {
	b64, err := e.Secrets.Get(e.Conn.ID, "pfx")
	if err != nil {
		return nil, nil, fmt.Errorf("certificate missing from keychain: %w", err)
	}
	pfx, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, nil, errors.New("stored certificate is not valid base64")
	}
	pw, _ := e.Secrets.Get(e.Conn.ID, "pfx_password")
	k, cert, _, err := pkcs12.DecodeChain(pfx, pw)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the certificate (wrong password?): %w", err)
	}
	key, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, errors.New("the certificate's key isn't RSA; Microsoft Entra ID needs an RSA certificate")
	}
	return key, cert, nil
}

// signAssertion builds the JWT Entra ID accepts as a certificate credential.
func signAssertion(key *rsa.PrivateKey, cert *x509.Certificate, clientID, audience string, now time.Time) (string, error) {
	thumb := sha1.Sum(cert.Raw) //nolint:gosec // the thumbprint format Entra ID expects
	header := map[string]string{"alg": "RS256", "typ": "JWT", "x5t": b64url(thumb[:])}
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}
	claims := map[string]any{"aud": audience, "iss": clientID, "sub": clientID, "jti": hex.EncodeToString(jti),
		"nbf": now.Unix(), "iat": now.Unix(), "exp": now.Add(10 * time.Minute).Unix()}
	h, _ := json.Marshal(header)
	c, _ := json.Marshal(claims)
	signing := b64url(h) + "." + b64url(c)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", fmt.Errorf("signing with the certificate: %w", err)
	}
	return signing + "." + b64url(sig), nil
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// ---- managed identity ----------------------------------------------------------

// IMDSURL is the Azure instance metadata service's token endpoint; tests
// point it elsewhere.
var IMDSURL = "http://169.254.169.254/metadata/identity/oauth2/token"

// imdsClient fails fast: off Azure, nothing answers at the metadata address.
var imdsClient = &http.Client{Timeout: 5 * time.Second}

// Token asks the machine Rubix runs on for its managed identity's token: the
// endpoint App Service, Container Apps and Azure Arc set (IDENTITY_ENDPOINT
// and IDENTITY_HEADER), otherwise the VM's instance metadata service.
func (managedIdentity) Token(ctx context.Context, e auth.Env, res auth.Resource) (string, error) {
	if err := target(e); err != nil {
		return "", err
	}
	q := url.Values{"resource": {string(res)}}
	if id := e.Conn.Params["client_id"]; id != "" {
		q.Set("client_id", id)
	}
	endpoint, header, value := IMDSURL, "Metadata", "true"
	if ep, h := os.Getenv("IDENTITY_ENDPOINT"), os.Getenv("IDENTITY_HEADER"); ep != "" && h != "" {
		endpoint, header, value = ep, "X-IDENTITY-HEADER", h
		q.Set("api-version", "2019-08-01")
	} else {
		q.Set("api-version", "2018-02-01")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set(header, value)
	resp, err := imdsClient.Do(req)
	if err != nil {
		return "", errors.New("no managed identity here: Rubix isn't running on an Azure machine with an identity attached")
	}
	defer resp.Body.Close()
	var body struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body)
	if resp.StatusCode != http.StatusOK || body.AccessToken == "" {
		msg := body.Description
		if msg == "" {
			msg = body.Error
		}
		return "", fmt.Errorf("the managed identity endpoint refused (%s): %s", resp.Status, msg)
	}
	return body.AccessToken, nil
}
