package state

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth/keystore"
)

// TestRealEngine runs a real OpenTofu or Terraform against the backend:
// init, apply (with locking), a second apply that reads the state back, and
// destroy. It uses only the built-in terraform_data resource, so nothing is
// downloaded. Set RUBIX_ENGINE to the binary (CI does, for both engines).
func TestRealEngine(t *testing.T) {
	bin := os.Getenv("RUBIX_ENGINE")
	if bin == "" {
		t.Skip("RUBIX_ENGINE not set")
	}
	l := &Local{Dir: t.TempDir(), Keys: &Keychain{Secrets: &keystore.Memory{}}}
	dir := t.TempDir()
	cfg := `terraform {
  backend "http" {}
}
resource "terraform_data" "secret" {
  input = "not-in-plain-text-anywhere"
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		s, err := Serve(l, "real", "ci")
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), s.Env()...), "TF_IN_AUTOMATION=1", "TF_INPUT=0", "CHECKPOINT_DISABLE=1")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s %v: %v\n%s", bin, args, err, out.String())
		}
		return out.String()
	}
	run("init", "-input=false", "-no-color", "-reconfigure")
	run("apply", "-auto-approve", "-input=false", "-no-color")

	raw, _ := l.Raw("real")
	if raw == nil || bytes.Contains(raw, []byte("not-in-plain-text")) {
		t.Fatalf("stored state missing or in plain text: %s", raw)
	}
	plain, err := l.Get("real")
	if err != nil || !bytes.Contains(plain, []byte("not-in-plain-text-anywhere")) {
		t.Fatalf("decrypted state: %v\n%s", err, plain)
	}
	for _, f := range []string{"terraform.tfstate", ".terraform/terraform.tfstate"} {
		if b, err := os.ReadFile(filepath.Join(dir, f)); err == nil && bytes.Contains(b, []byte("not-in-plain-text")) {
			t.Fatalf("%s holds the state in plain text", f)
		}
	}
	// A new session (new port and token) reads the same state: no changes.
	run("init", "-input=false", "-no-color", "-reconfigure")
	if out := run("plan", "-detailed-exitcode", "-input=false", "-no-color"); !strings.Contains(out, "No changes") {
		t.Fatalf("second plan wasn't empty:\n%s", out)
	}
	run("destroy", "-auto-approve", "-input=false", "-no-color")
	if _, held := l.Held("real"); held {
		t.Fatal("lock left after the runs")
	}
}
