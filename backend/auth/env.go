package auth

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
)

// CleanEnv drops every ambient cloud credential from the app's own environment
// and returns only what Terraform needs: the method's variables plus a minimal
// base. This stops a stray ARM_CLIENT_SECRET, AWS_PROFILE or
// GOOGLE_APPLICATION_CREDENTIALS in the user's shell from leaking into a run
// meant for a different tenant.
func CleanEnv(method []string) []string {
	keep := map[string]bool{"PATH": true, "HOME": true, "USERPROFILE": true, "TMPDIR": true, "TEMP": true, "TMP": true,
		"SYSTEMROOT": true, "LANG": true, "LC_ALL": true, "TERM": true,
		"HTTP_PROXY": true, "HTTPS_PROXY": true, "NO_PROXY": true, "http_proxy": true, "https_proxy": true, "no_proxy": true,
		"SSL_CERT_FILE": true, "SSL_CERT_DIR": true}
	var out []string
	for _, kv := range os.Environ() {
		if k, _, ok := strings.Cut(kv, "="); ok && keep[k] {
			out = append(out, kv)
		}
	}
	return append(out, method...)
}

// Runner executes external CLIs (az, aws, gcloud). It is an interface so tests
// never need a real cloud.
type Runner interface {
	Run(ctx context.Context, env []string, name string, args ...string) ([]byte, error)
}

// ExecRunner runs real commands with a cleaned environment.
type ExecRunner struct{}

// Run implements Runner. stderr is returned in the error so callers can show it.
func (ExecRunner) Run(ctx context.Context, env []string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = CleanEnv(env)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return out.Bytes(), &CmdError{Name: name, Err: err, Stderr: strings.TrimSpace(errb.String())}
	}
	return out.Bytes(), nil
}

// CmdError carries a failed command's stderr.
type CmdError struct {
	Name   string
	Err    error
	Stderr string
}

func (e *CmdError) Error() string {
	if e.Stderr != "" {
		return e.Name + ": " + e.Stderr
	}
	return e.Name + ": " + e.Err.Error()
}
func (e *CmdError) Unwrap() error { return e.Err }

func equalFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// WriteSecretFile writes secret bytes to a 0600 file in dir and registers its
// removal on the session.
func WriteSecretFile(s *Session, dir, name string, data []byte) (string, error) {
	p := dir + string(os.PathSeparator) + name
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return "", err
	}
	s.OnClose(func() { _ = os.Remove(p) })
	return p, nil
}
