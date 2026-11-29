// Package aws holds the AWS auth methods. Same shape as Azure: strongest first.
//
//	sso          IAM Identity Center sign-in; short-lived credentials; nothing stored
//	assume-role  short-lived role credentials from a base profile you already trust
//	access-key   long-lived IAM user key in the keychain (discouraged)
//
// Scope is the 12-digit account id. AWS has no tenant, so Tenant stays empty.
// Each connection gets a private AWS config and credentials file.
package aws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Methods returns every AWS method.
func Methods() []auth.Method { return []auth.Method{sso{}, assumeRole{}, accessKey{}} }

func mi(name, label, desc string, s auth.Strength, rec, inter bool, p ...auth.Param) auth.MethodInfo {
	return auth.MethodInfo{Provider: ir.ProviderAWS, Name: name, Label: label, Description: desc,
		Strength: s, Recommended: rec, Interactive: inter, Params: p}
}

func files(e auth.Env) []string {
	return []string{"AWS_CONFIG_FILE=" + filepath.Join(e.Dir, "config"),
		"AWS_SHARED_CREDENTIALS_FILE=" + filepath.Join(e.Dir, "credentials")}
}

func region(e auth.Env) []string {
	if r := e.Conn.Params["region"]; r != "" {
		return []string{"AWS_REGION=" + r, "AWS_DEFAULT_REGION=" + r}
	}
	return nil
}

// caller asks AWS who we are and which account we are in.
func caller(ctx context.Context, e auth.Env, env []string) (auth.Identity, error) {
	out, err := e.Run.Run(ctx, env, "aws", "sts", "get-caller-identity", "--output", "json")
	if err != nil {
		return auth.Identity{}, fmt.Errorf("could not verify AWS identity: %w", err)
	}
	var c struct{ Account, Arn string }
	if err := json.Unmarshal(out, &c); err != nil {
		return auth.Identity{}, err
	}
	return auth.Identity{Principal: c.Arn, Scope: c.Account}, nil
}

// ---- sso --------------------------------------------------------------------

type sso struct{}

func (sso) Info() auth.MethodInfo {
	return mi("sso", "Sign in with IAM Identity Center",
		"Browser sign-in through your organisation's AWS access portal. Credentials are short-lived and nothing is stored.",
		auth.StrengthNoSecret, true, true,
		auth.Param{Key: "start_url", Label: "SSO start URL", Required: true},
		auth.Param{Key: "sso_region", Label: "SSO region", Required: true},
		auth.Param{Key: "role_name", Label: "Permission set / role name", Required: true},
		auth.Param{Key: "region", Label: "Default region"})
}

func (sso) profile(e auth.Env) []string {
	return append(files(e), "AWS_PROFILE=rubix")
}

func (s sso) Login(ctx context.Context, e auth.Env) error {
	if e.Conn.Scope == "" {
		return errors.New("aws connections need an account id")
	}
	p := e.Conn.Params
	env := files(e)
	for _, kv := range [][2]string{{"sso_start_url", p["start_url"]}, {"sso_region", p["sso_region"]},
		{"sso_account_id", e.Conn.Scope}, {"sso_role_name", p["role_name"]}} {
		if _, err := e.Run.Run(ctx, env, "aws", "configure", "set", kv[0], kv[1], "--profile", "rubix"); err != nil {
			return err
		}
	}
	_, err := e.Run.Run(ctx, s.profile(e), "aws", "sso", "login", "--profile", "rubix")
	return err
}

func (s sso) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	env := s.profile(e)
	id, err := caller(ctx, e, env)
	if err != nil {
		return nil, fmt.Errorf("not signed in to AWS for this connection; sign in first: %w", err)
	}
	return &auth.Session{Identity: id, Env: append(env, region(e)...)}, nil
}

// ---- assume-role ------------------------------------------------------------

type assumeRole struct{}

func (assumeRole) Info() auth.MethodInfo {
	return mi("assume-role", "Assume a role",
		"Exchanges a base profile for short-lived credentials in the target account. Supports external ids for third-party access.",
		auth.StrengthNoSecret, false, false,
		auth.Param{Key: "role_arn", Label: "Role ARN", Required: true},
		auth.Param{Key: "external_id", Label: "External id", Secret: true},
		auth.Param{Key: "source_profile", Label: "Base profile name", Required: true},
		auth.Param{Key: "region", Label: "Default region"})
}
func (assumeRole) Login(context.Context, auth.Env) error { return nil }
func (assumeRole) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	args := []string{"sts", "assume-role", "--role-arn", e.Conn.Params["role_arn"],
		"--role-session-name", "rubix", "--duration-seconds", "3600", "--output", "json"}
	if x, err := e.Secrets.Get(e.Conn.ID, "external_id"); err == nil && x != "" {
		args = append(args, "--external-id", x)
	}
	out, err := e.Run.Run(ctx, []string{"AWS_PROFILE=" + e.Conn.Params["source_profile"]}, "aws", args...)
	if err != nil {
		return nil, fmt.Errorf("assume-role failed: %w", err)
	}
	var r struct {
		Credentials struct{ AccessKeyId, SecretAccessKey, SessionToken string }
	}
	if err := json.Unmarshal(out, &r); err != nil || r.Credentials.AccessKeyId == "" {
		return nil, errors.New("unexpected assume-role output")
	}
	env := []string{"AWS_ACCESS_KEY_ID=" + r.Credentials.AccessKeyId,
		"AWS_SECRET_ACCESS_KEY=" + r.Credentials.SecretAccessKey, "AWS_SESSION_TOKEN=" + r.Credentials.SessionToken}
	id, err := caller(ctx, e, env)
	if err != nil {
		return nil, err
	}
	return &auth.Session{Identity: id, Env: append(env, region(e)...)}, nil
}

// ---- access key -------------------------------------------------------------

type accessKey struct{}

func (accessKey) Info() auth.MethodInfo {
	return mi("access-key", "IAM access key",
		"A long-lived key. A leaked key works until you revoke it, so prefer Identity Center or assume-role.",
		auth.StrengthSecret, false, false,
		auth.Param{Key: "access_key_id", Label: "Access key id", Required: true},
		auth.Param{Key: "secret_access_key", Label: "Secret access key", Secret: true, Required: true},
		auth.Param{Key: "region", Label: "Default region"})
}
func (accessKey) Login(context.Context, auth.Env) error { return nil }
func (accessKey) Open(ctx context.Context, e auth.Env) (*auth.Session, error) {
	sec, err := e.Secrets.Get(e.Conn.ID, "secret_access_key")
	if err != nil {
		return nil, fmt.Errorf("secret key missing from keychain: %w", err)
	}
	env := []string{"AWS_ACCESS_KEY_ID=" + e.Conn.Params["access_key_id"], "AWS_SECRET_ACCESS_KEY=" + sec}
	id, err := caller(ctx, e, env)
	if err != nil {
		return nil, err
	}
	return &auth.Session{Identity: id, Env: append(env, region(e)...)}, nil
}
