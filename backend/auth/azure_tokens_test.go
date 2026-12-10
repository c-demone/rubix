package auth_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/c-demone/rubix/backend/auth"
	azauth "github.com/c-demone/rubix/backend/auth/azure"
	"github.com/c-demone/rubix/backend/ir"
)

// fakeEntra answers the client-credentials flow, checking the credential
// with check (nil: anything goes). It records the last form posted.
func fakeEntra(t *testing.T, check func(form map[string]string) bool) *map[string]string {
	t.Helper()
	last := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		for k := range r.PostForm {
			last[k] = r.PostForm.Get(k)
		}
		last["path"] = r.URL.Path
		if check != nil && !check(last) {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"AADSTS700027: Client assertion failed signature validation.\r\nTrace ID: x"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"tok-entra","token_type":"Bearer"}`))
	}))
	t.Cleanup(srv.Close)
	old := azauth.TokenURL
	azauth.TokenURL = srv.URL + "/%s/token"
	t.Cleanup(func() { azauth.TokenURL = old })
	return &last
}

// OIDC trades the identity provider's token, read fresh from the file each time.
func TestOIDCToken(t *testing.T) {
	last := fakeEntra(t, func(f map[string]string) bool { return f["client_assertion"] == "idp-token-2" })
	file := filepath.Join(t.TempDir(), "token")
	m, _ := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "ci", Provider: ir.ProviderAzure, Method: "oidc", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "app-1", "token_file": file}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err == nil || !strings.Contains(err.Error(), "OIDC token file") {
		t.Errorf("no file: %v", err)
	}
	_ = os.WriteFile(file, []byte("idp-token-1\n"), 0o600)
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err == nil || !strings.Contains(err.Error(), "AADSTS700027") {
		t.Errorf("stale token: %v", err)
	}
	_ = os.WriteFile(file, []byte("idp-token-2\n"), 0o600) // refreshed by the provider
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceGraph); err != nil || tok != "tok-entra" {
		t.Fatalf("%q %v", tok, err)
	}
	f := *last
	if f["client_assertion_type"] != "urn:ietf:params:oauth:client-assertion-type:jwt-bearer" || f["client_id"] != "app-1" ||
		f["scope"] != "https://graph.microsoft.com/.default" || f["path"] != "/"+tenantA+"/token" {
		t.Errorf("form: %v", f)
	}
}

// testPFX makes a self-signed RSA certificate packed as a password-protected PFX.
func testPFX(t *testing.T, password string) (pfx string, key *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "rubix-test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	data, err := pkcs12.Modern.Encode(key, cert, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(data), key
}

// A certificate signs a short-lived assertion that Entra ID can check with
// the certificate's public key; the key itself is never sent.
func TestCertificateToken(t *testing.T) {
	pfx, key := testPFX(t, "pw")
	var claims map[string]any
	last := fakeEntra(t, func(f map[string]string) bool {
		parts := strings.Split(f["client_assertion"], ".")
		if len(parts) != 3 {
			return false
		}
		var header map[string]string
		h, _ := base64.RawURLEncoding.DecodeString(parts[0])
		c, _ := base64.RawURLEncoding.DecodeString(parts[1])
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		_ = json.Unmarshal(h, &header)
		_ = json.Unmarshal(c, &claims)
		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		return header["alg"] == "RS256" && header["x5t"] != "" && rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig) == nil
	})
	m, ks := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "sp", Provider: ir.ProviderAzure, Method: "sp-cert", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "app-2", "pfx": pfx, "pfx_password": "pw"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err != nil || tok != "tok-entra" {
		t.Fatalf("%q %v", tok, err)
	}
	if claims["iss"] != "app-2" || claims["sub"] != "app-2" || !strings.HasSuffix(claims["aud"].(string), "/"+tenantA+"/token") {
		t.Errorf("claims: %v", claims)
	}
	if exp, nbf := claims["exp"].(float64), claims["nbf"].(float64); exp-nbf > 600 || exp <= nbf {
		t.Errorf("lifetime: %v..%v", nbf, exp)
	}
	if _, ok := (*last)["client_secret"]; ok {
		t.Error("a secret was sent")
	}
	_ = ks.Set(c.ID, "pfx_password", "wrong")
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err == nil || !strings.Contains(err.Error(), "wrong password") {
		t.Errorf("wrong password: %v", err)
	}
}

// A managed identity asks the machine's metadata service, or the endpoint
// App Service and Container Apps set, for the identity's token.
func TestManagedIdentityToken(t *testing.T) {
	var got *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		if r.Header.Get("Metadata") != "true" && r.Header.Get("X-IDENTITY-HEADER") != "hdr" {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid_request","error_description":"Required metadata header not specified"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"tok-mi"}`))
	}))
	defer srv.Close()
	old := azauth.IMDSURL
	azauth.IMDSURL = srv.URL + "/metadata/identity/oauth2/token"
	defer func() { azauth.IMDSURL = old }()
	t.Setenv("IDENTITY_ENDPOINT", "")
	t.Setenv("IDENTITY_HEADER", "")

	m, _ := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "mi", Provider: ir.ProviderAzure, Method: "managed-identity", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "uami-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceGraph); err != nil || tok != "tok-mi" {
		t.Fatalf("%q %v", tok, err)
	}
	q := got.URL.Query()
	if got.URL.Path != "/metadata/identity/oauth2/token" || q.Get("resource") != "https://graph.microsoft.com/" ||
		q.Get("client_id") != "uami-1" || q.Get("api-version") != "2018-02-01" {
		t.Errorf("imds request: %s", got.URL)
	}

	t.Setenv("IDENTITY_ENDPOINT", srv.URL+"/msi/token")
	t.Setenv("IDENTITY_HEADER", "hdr")
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err != nil || tok != "tok-mi" {
		t.Fatalf("app service: %q %v", tok, err)
	}
	if got.URL.Path != "/msi/token" || got.URL.Query().Get("api-version") != "2019-08-01" {
		t.Errorf("app service request: %s", got.URL)
	}

	// Off Azure nothing answers: a clear message, not a raw dial error.
	t.Setenv("IDENTITY_ENDPOINT", "")
	azauth.IMDSURL = "http://127.0.0.1:1/metadata/identity/oauth2/token"
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err == nil || !strings.Contains(err.Error(), "no managed identity here") {
		t.Errorf("off azure: %v", err)
	}
}
