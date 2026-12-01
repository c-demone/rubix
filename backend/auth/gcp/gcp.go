// Package gcp holds the Google Cloud auth methods, strongest first.
//
//	adc-user     sign in as yourself (application default credentials); nothing stored
//	wif          workload identity federation config; short-lived tokens; nothing stored
//	impersonate  act as a service account through your own sign-in; no key exists
//	sa-key       service account JSON key in the keychain (discouraged)
//
// Scope is the project id. Tenant is unused. Each connection has a private
// CLOUDSDK_CONFIG directory.
package gcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Methods returns every GCP method.
func Methods() []auth.Method { return []auth.Method{adcUser{}, wif{}, impersonate{}, saKey{}} }

func mi(name, label, desc string, s auth.Strength, rec, inter bool, p ...auth.Param) auth.MethodInfo {
	return auth.MethodInfo{Provider: ir.ProviderGCP, Name: name, Label: label, Description: desc,
		Strength: s, Recommended: rec, Interactive: inter, Params: p}
}

func sdk(e auth.Env) []string { return []string{"CLOUDSDK_CONFIG=" + filepath.Join(e.Dir, "gcloud")} }

func project(e auth.Env) []string {
	return []string{"GOOGLE_PROJECT=" + e.Conn.Scope, "GOOGLE_CLOUD_PROJECT=" + e.Conn.Scope}
}

func need(e auth.Env) error {
	if e.Conn.Scope == "" {
		return errors.New("gcp connections need a project id")
	}
	return nil
}

func account(ctx context.Context, e auth.Env, env []string) (string, error) {
	out, err := e.Run.Run(ctx, env, "gcloud", "config", "get-value", "account")
	if err != nil {
		return "", fmt.Errorf("could not verify GCP identity: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// ---- adc-user ---------------------------------------------------------------

type adcUser struct{}

func (adcUser) Info() auth.MethodInfo {
	return mi("adc-user", "Sign in with Google",
		"Browser sign-in as yourself. Honors your organisation's access policies. Nothing secret is stored by Rubix.",
		auth.StrengthNoSecret, true, true)
}
func (adcUser) Login(ctx context.Context, e auth.Env) error {
	if err := need(e); err != nil {
		return err
	}
	if _, err := e.Run.Run(ctx, sdk(e), "gcloud", "auth", "application-default", "login"); err != nil {
		return err
	}
	_, err := e.Run.Run(ctx, sdk(e), "gcloud", "config", "set", "project", e.Conn.Scope)
	return err
}
func (adcUser) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	if err := need(e); err != nil {
		return nil, err
	}
	env := sdk(e)
	who, err := account(ctx, e, env)
	if err != nil || who == "" {
		return nil, errors.New("not signed in to Google Cloud for this connection; sign in first")
	}
	adc := filepath.Join(e.Dir, "gcloud", "application_default_credentials.json")
	s := &auth.Session{Identity: auth.Identity{Principal: who, Scope: e.Conn.Scope}}
	s.Env = append(append(env, "GOOGLE_APPLICATION_CREDENTIALS="+adc), project(e)...)
	return s, nil
}

// ---- wif --------------------------------------------------------------------

type wif struct{}

func (wif) Info() auth.MethodInfo {
	return mi("wif", "Workload identity federation",
		"Trusts tokens from your identity provider through an external-account config file. Short-lived tokens only.",
		auth.StrengthNoSecret, false, false,
		auth.Param{Key: "config_file", Label: "Path to the external account config (JSON)", Required: true})
}
func (wif) Login(context.Context, auth.Env) error { return nil }
func (wif) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := need(e); err != nil {
		return nil, err
	}
	s := &auth.Session{Identity: auth.Identity{Principal: "workload-identity", Scope: e.Conn.Scope}}
	s.Env = append([]string{"GOOGLE_APPLICATION_CREDENTIALS=" + e.Conn.Params["config_file"]}, project(e)...)
	return s, nil
}

// ---- impersonate ------------------------------------------------------------

type impersonate struct{}

func (impersonate) Info() auth.MethodInfo {
	return mi("impersonate", "Impersonate a service account",
		"Uses your own sign-in to act as a service account. No service account key ever exists.",
		auth.StrengthNoSecret, false, true,
		auth.Param{Key: "service_account", Label: "Service account email", Required: true})
}
func (impersonate) Login(ctx context.Context, e auth.Env) error { return adcUser{}.Login(ctx, e) }
func (impersonate) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	s, err := adcUser{}.Open(ctx, e)
	if err != nil {
		return nil, err
	}
	s.Env = append(s.Env, "GOOGLE_IMPERSONATE_SERVICE_ACCOUNT="+e.Conn.Params["service_account"])
	s.Identity.Principal = e.Conn.Params["service_account"] + " (via " + s.Identity.Principal + ")"
	return s, nil
}

// ---- sa-key -----------------------------------------------------------------

type saKey struct{}

func (saKey) Info() auth.MethodInfo {
	return mi("sa-key", "Service account key",
		"A long-lived JSON key. A leaked key works until you delete it, so prefer sign-in, impersonation or federation.",
		auth.StrengthSecret, false, false,
		auth.Param{Key: "key_json", Label: "Service account key (JSON)", Secret: true, Required: true})
}
func (saKey) Login(context.Context, auth.Env) error { return nil }
func (saKey) Open(_ context.Context, e auth.Env) (*auth.Session, error) {
	if err := need(e); err != nil {
		return nil, err
	}
	key, err := e.Secrets.Get(e.Conn.ID, "key_json")
	if err != nil {
		return nil, fmt.Errorf("service account key missing from keychain: %w", err)
	}
	var k struct {
		ClientEmail string `json:"client_email"`
		ProjectID   string `json:"project_id"`
	}
	if err := json.Unmarshal([]byte(key), &k); err != nil {
		return nil, errors.New("stored service account key is not valid JSON")
	}
	s := &auth.Session{Identity: auth.Identity{Principal: k.ClientEmail, Scope: k.ProjectID}}
	path, err := auth.WriteSecretFile(s, e.Dir, "sa-key.json", []byte(key))
	if err != nil {
		return nil, err
	}
	s.Env = append([]string{"GOOGLE_APPLICATION_CREDENTIALS=" + path}, project(e)...)
	return s, nil
}
