package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/api"
)

const edKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGq7lL1tqm1cJrTqJ0pS0bK4sM2v8F8xYw3s9a2k1BcD chris@mac"

func keyServer(t *testing.T, home string) *httptest.Server {
	t.Helper()
	h, err := api.New(api.Config{Token: token, Home: home})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts
}

func TestDefaultSSHKeyPrefersEd25519AndSkipsPrivateKeys(t *testing.T) {
	home := t.TempDir()
	ssh := filepath.Join(home, ".ssh")
	_ = os.MkdirAll(ssh, 0o700)
	_ = os.WriteFile(filepath.Join(ssh, "id_ed25519"), []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nsecret\n"), 0o600)
	_ = os.WriteFile(filepath.Join(ssh, "id_ed25519.pub"), []byte(edKey+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(ssh, "id_rsa.pub"), []byte("ssh-rsa "+strings.Repeat("A", 300)+" old@mac\n"), 0o644)

	resp, body := do(t, "GET", keyServer(t, home).URL+"/ssh/default-key", nil, token)
	if resp.StatusCode != 200 {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	var got map[string]string
	_ = json.Unmarshal(body, &got)
	if got["key"] != edKey || !strings.HasSuffix(got["path"], "id_ed25519.pub") {
		t.Fatalf("%v", got)
	}
	if strings.Contains(string(body), "PRIVATE") {
		t.Fatal("private key content returned")
	}
}

func TestDefaultSSHKeyNotFound(t *testing.T) {
	resp, _ := do(t, "GET", keyServer(t, t.TempDir()).URL+"/ssh/default-key", nil, token)
	if resp.StatusCode != 404 {
		t.Fatalf("status %d, want 404", resp.StatusCode)
	}
}
