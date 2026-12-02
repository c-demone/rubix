//go:build windows

package keystore

import (
	"errors"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth"
)

// Round trip through the real Credential Manager, including a value larger
// than one credential (a base64 PFX is usually 3–6 KB).
func TestWindowsCredentialManager(t *testing.T) {
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	ns := "rubix-test-" + t.Name()
	t.Cleanup(func() { _ = s.Delete(ns, "big"); _ = s.Delete(ns, "small") })

	if _, err := s.Get(ns, "small"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("missing entry: %v", err)
	}
	big := strings.Repeat("0123456789abcdef", 400) // 6,400 bytes: 4 chunks
	for k, v := range map[string]string{"small": "s3cret value", "big": big} {
		if err := s.Set(ns, k, v); err != nil {
			t.Fatal(err)
		}
		got, err := s.Get(ns, k)
		if err != nil || got != v {
			t.Fatalf("%s: got %d bytes, err %v", k, len(got), err)
		}
	}
	// Overwrite the big value with a short one: no stale chunks are left.
	if err := s.Set(ns, "big", "short"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ns, "big"); got != "short" {
		t.Fatalf("after overwrite: %q", got)
	}
	if _, _, err := read(chunkName(account(ns, "big"), 1)); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("stale chunk left behind: %v", err)
	}
	_ = s.Delete(ns, "big")
	if _, err := s.Get(ns, "big"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}
