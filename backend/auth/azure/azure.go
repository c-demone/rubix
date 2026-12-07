// Package azure holds the Azure auth methods, strongest first:
//
//	interactive       sign in as yourself; MFA/Conditional Access/PIM apply; nothing stored
//	oidc              federated workload identity; short-lived tokens; nothing stored
//	managed-identity  for Rubix running on an Azure VM or in CI
//	sp-cert           service principal with a certificate in the keychain
//	sp-secret         service principal with a client secret in the keychain (discouraged)
//
// Interactive sign-in drives the Azure CLI with a private AZURE_CONFIG_DIR per
// connection, which keeps tenants apart and lets the azurerm provider use the
// session through ARM_USE_CLI.
package azure

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Methods returns every Azure method, ready to register on a Manager.
func Methods() []auth.Method {
	return []auth.Method{interactive{}, oidc{}, managedIdentity{}, spCert{}, spSecret{}}
}

func info(name, label, desc string, s auth.Strength, rec, inter bool, p ...auth.Param) auth.MethodInfo {
	return auth.MethodInfo{Provider: ir.ProviderAzure, Name: name, Label: label, Description: desc,
		Strength: s, Recommended: rec, Interactive: inter, Params: p}
}

func target(e auth.Env) error {
	if e.Conn.Tenant == "" || e.Conn.Scope == "" {
		return errors.New("azure connections need a tenant id and a subscription id")
	}
	return nil
}

func armEnv(e auth.Env) []string {
	return []string{"ARM_TENANT_ID=" + e.Conn.Tenant, "ARM_SUBSCRIPTION_ID=" + e.Conn.Scope}
}

func declared(e auth.Env, who string) auth.Identity {
	return auth.Identity{Principal: who, Tenant: e.Conn.Tenant, Scope: e.Conn.Scope}
}

// ---- interactive ------------------------------------------------------------

type interactive struct{}

func (interactive) Info() auth.MethodInfo {
	return info("interactive", "Sign in with Azure",
		"Sign in as yourself in the browser. Honors MFA, Conditional Access and PIM. Nothing secret is stored by Rubix.",
		auth.StrengthNoSecret, true, true,
		auth.Param{Key: "device_code", Label: "Use device code (for remote or headless machines)", Help: "set to true to enable"})
}

// errNoCLI explains a missing Azure CLI instead of surfacing exec's message.
var errNoCLI = errors.New("the Azure CLI (az) is not installed or not on PATH; install it from https://aka.ms/installazurecli and try again")

// az runs the Azure CLI with this connection's private config directory.
func az(ctx context.Context, e auth.Env, args ...string) ([]byte, error) {
	out, err := e.Run.Run(ctx, cfg(e), "az", args...)
	if errors.Is(err, exec.ErrNotFound) {
		return out, errNoCLI
	}
	return out, err
}

func cfg(e auth.Env) []string { return []string{"AZURE_CONFIG_DIR=" + filepath.Join(e.Dir, "azure")} }

func (interactive) Login(ctx context.Context, e auth.Env) error {
	if err := target(e); err != nil {
		return err
	}
	args := []string{"login", "--tenant", e.Conn.Tenant, "--allow-no-subscriptions", "-o", "none"}
	if e.Conn.Params["device_code"] == "true" {
		args = append(args, "--use-device-code")
	}
	if _, err := az(ctx, e, args...); err != nil {
		return fmt.Errorf("azure sign-in failed: %w", err)
	}
	_, err := az(ctx, e, "account", "set", "--subscription", e.Conn.Scope)
	return err
}

// Check proves the cached sign-in still works: account show names the user,
// and get-access-token makes the CLI refresh its token, which fails once the
// refresh token has expired. Only the expiry time is read; the token itself is
// never printed.
func (i interactive) Check(ctx context.Context, e auth.Env) (auth.Identity, error) {
	s, err := i.Open(ctx, e)
	if err != nil {
		return auth.Identity{}, err
	}
	defer s.Close()
	if _, err := az(ctx, e, "account", "get-access-token",
		"--subscription", e.Conn.Scope, "--query", "expiresOn", "-o", "tsv"); err != nil {
		return auth.Identity{}, fmt.Errorf("%w: the Azure session has expired: %v", auth.ErrSignInRequired, err)
	}
	return s.Identity, nil
}

func (interactive) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	if err := target(e); err != nil {
		return nil, err
	}
	out, err := az(ctx, e, "account", "show", "-o", "json")
	if errors.Is(err, errNoCLI) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("%w: not signed in to Azure for this connection; sign in first: %v", auth.ErrSignInRequired, err)
	}
	var acct struct {
		ID       string `json:"id"`
		TenantID string `json:"tenantId"`
		User     struct {
			Name string `json:"name"`
		} `json:"user"`
	}
	if err := json.Unmarshal(out, &acct); err != nil {
		return nil, fmt.Errorf("unexpected az output: %w", err)
	}
	s := &auth.Session{Identity: auth.Identity{Principal: acct.User.Name, Tenant: acct.TenantID, Scope: acct.ID}}
	s.Env = append(append(cfg(e), armEnv(e)...), "ARM_USE_CLI=true")
	return s, nil
}

// Token gets a Resource Manager or Microsoft Graph token from the
// connection's CLI sign-in, for read-only lookups. It's printed to rubixd's
// pipe only, never to a log. Graph tokens are asked for by tenant: they don't
// belong to a subscription.
func (interactive) Token(ctx context.Context, e auth.Env, res auth.Resource) (string, error) {
	if err := target(e); err != nil {
		return "", err
	}
	args := []string{"account", "get-access-token", "--resource", string(res)}
	if res == auth.ResourceGraph {
		args = append(args, "--tenant", e.Conn.Tenant)
	} else {
		args = append(args, "--subscription", e.Conn.Scope)
	}
	out, err := az(ctx, e, append(args, "--query", "accessToken", "-o", "tsv")...)
	if err != nil {
		return "", fmt.Errorf("%w: the Azure session has expired: %v", auth.ErrSignInRequired, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// ---- oidc -------------------------------------------------------------------

type oidc struct{}

func (oidc) Info() auth.MethodInfo {
	return info("oidc", "Federated identity (OIDC)",
		"A service principal trusted by your identity provider. Short-lived tokens only; no secret to steal.",
		auth.StrengthNoSecret, false, false,
		auth.Param{Key: "client_id", Label: "Application (client) id", Required: true},
		auth.Param{Key: "token_file", Label: "Path to the OIDC token file", Required: true,
			Help: "refreshed by your identity provider or CI runner"})
}
func (oidc) Login(context.Context, auth.Env) error { return nil }
func (oidc) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := target(e); err != nil {
		return nil, err
	}
	s := &auth.Session{Identity: declared(e, e.Conn.Params["client_id"])}
	s.Env = append(armEnv(e), "ARM_USE_OIDC=true", "ARM_CLIENT_ID="+e.Conn.Params["client_id"],
		"ARM_OIDC_TOKEN_FILE_PATH="+e.Conn.Params["token_file"])
	return s, nil
}

// ---- managed identity -------------------------------------------------------

type managedIdentity struct{}

func (managedIdentity) Info() auth.MethodInfo {
	return info("managed-identity", "Managed identity",
		"For Rubix running on an Azure VM or runner with an identity attached. Nothing to store.",
		auth.StrengthNoSecret, false, false,
		auth.Param{Key: "client_id", Label: "User-assigned identity client id (blank for system-assigned)"})
}
func (managedIdentity) Login(context.Context, auth.Env) error { return nil }
func (managedIdentity) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := target(e); err != nil {
		return nil, err
	}
	s := &auth.Session{Identity: declared(e, "managed-identity")}
	s.Env = append(armEnv(e), "ARM_USE_MSI=true")
	if id := e.Conn.Params["client_id"]; id != "" {
		s.Env = append(s.Env, "ARM_CLIENT_ID="+id)
	}
	return s, nil
}

// ---- service principal + certificate ---------------------------------------

type spCert struct{}

func (spCert) Info() auth.MethodInfo {
	return info("sp-cert", "Service principal (certificate)",
		"For enterprise service principals. The certificate (PFX) is kept in the OS keychain and written to a private temporary file only while a deploy runs.",
		auth.StrengthKey, false, false,
		auth.Param{Key: "client_id", Label: "Application (client) id", Required: true},
		auth.Param{Key: "pfx", Label: "Certificate (PFX, base64)", Secret: true, Required: true},
		auth.Param{Key: "pfx_password", Label: "Certificate password", Secret: true})
}
func (spCert) Login(context.Context, auth.Env) error { return nil }
func (spCert) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := target(e); err != nil {
		return nil, err
	}
	b64, err := e.Secrets.Get(e.Conn.ID, "pfx")
	if err != nil {
		return nil, fmt.Errorf("certificate missing from keychain: %w", err)
	}
	pfx, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, errors.New("stored certificate is not valid base64")
	}
	pw, _ := e.Secrets.Get(e.Conn.ID, "pfx_password")
	s := &auth.Session{Identity: declared(e, e.Conn.Params["client_id"])}
	path, err := auth.WriteSecretFile(s, e.Dir, "client.pfx", pfx)
	if err != nil {
		return nil, err
	}
	s.Env = append(armEnv(e), "ARM_USE_CLI=false", "ARM_CLIENT_ID="+e.Conn.Params["client_id"],
		"ARM_CLIENT_CERTIFICATE_PATH="+path, "ARM_CLIENT_CERTIFICATE_PASSWORD="+pw)
	return s, nil
}

// ---- service principal + secret ---------------------------------------------

// TokenURL is Microsoft Entra ID's token endpoint; tests point it elsewhere.
var TokenURL = "https://login.microsoftonline.com/%s/oauth2/v2.0/token"

// tokenClient is used for client-credential token requests.
var tokenClient = &http.Client{Timeout: 20 * time.Second}

type spSecret struct{}

func (spSecret) Info() auth.MethodInfo {
	return info("sp-secret", "Service principal (client secret)",
		"Works everywhere but a leaked secret is valid until it expires. Prefer sign-in, OIDC or a certificate.",
		auth.StrengthSecret, false, false,
		auth.Param{Key: "client_id", Label: "Application (client) id", Required: true},
		auth.Param{Key: "client_secret", Label: "Client secret", Secret: true, Required: true})
}
func (spSecret) Login(context.Context, auth.Env) error { return nil }

// Token gets a Resource Manager or Microsoft Graph token with the
// client-credentials flow. Graph only answers if the app has been granted
// directory read permissions (application permissions, with admin consent).
func (spSecret) Token(ctx context.Context, e auth.Env, res auth.Resource) (string, error) {
	if err := target(e); err != nil {
		return "", err
	}
	sec, err := e.Secrets.Get(e.Conn.ID, "client_secret")
	if err != nil {
		return "", fmt.Errorf("client secret missing from keychain: %w", err)
	}
	form := url.Values{"grant_type": {"client_credentials"}, "client_id": {e.Conn.Params["client_id"]},
		"client_secret": {sec}, "scope": {string(res) + ".default"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf(TokenURL, url.PathEscape(e.Conn.Tenant)), strings.NewReader(form.Encode()))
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
func (spSecret) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := target(e); err != nil {
		return nil, err
	}
	sec, err := e.Secrets.Get(e.Conn.ID, "client_secret")
	if err != nil {
		return nil, fmt.Errorf("client secret missing from keychain: %w", err)
	}
	s := &auth.Session{Identity: declared(e, e.Conn.Params["client_id"])}
	s.Env = append(armEnv(e), "ARM_USE_CLI=false", "ARM_CLIENT_ID="+e.Conn.Params["client_id"], "ARM_CLIENT_SECRET="+sec)
	return s, nil
}
