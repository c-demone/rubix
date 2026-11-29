// Package keystore stores secrets in the operating system's keychain.
//
// macOS uses the `security` tool in interactive mode and Linux uses libsecret
// through `secret-tool`. Both receive the secret on stdin, so it never appears
// in a process listing. Windows is not implemented yet; use Memory in tests.
package keystore

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"github.com/c-demone/rubix/backend/auth"
)

const service = "app.rubix"

// New returns the best keychain for this OS.
func New() (auth.Secrets, error) {
	switch runtime.GOOS {
	case "darwin":
		return &macOS{}, nil
	case "linux":
		if _, err := exec.LookPath("secret-tool"); err != nil {
			return nil, errors.New("no keychain found: install libsecret-tools (secret-tool) or use a desktop session")
		}
		return &linux{}, nil
	}
	return nil, fmt.Errorf("no keychain implementation for %s yet", runtime.GOOS)
}

// Memory is an in-process store for tests. Nothing persists.
type Memory struct {
	mu sync.Mutex
	m  map[string]string
}

func (s *Memory) Get(ns, k string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[ns+"/"+k]
	if !ok {
		return "", auth.ErrNotFound
	}
	return v, nil
}
func (s *Memory) Set(ns, k, v string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]string{}
	}
	s.m[ns+"/"+k] = v
	return nil
}
func (s *Memory) Delete(ns, k string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, ns+"/"+k)
	return nil
}

func account(ns, k string) string { return ns + "/" + k }

// ---- macOS ------------------------------------------------------------------

type macOS struct{}

func (macOS) Get(ns, k string) (string, error) {
	out, err := exec.Command("security", "find-generic-password", "-s", service, "-a", account(ns, k), "-w").Output()
	if err != nil {
		return "", auth.ErrNotFound
	}
	b, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (macOS) Set(ns, k, v string) error {
	// `security -i` reads commands from stdin, keeping the secret out of argv.
	cmd := exec.Command("security", "-i")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("add-generic-password -U -s %q -a %q -w %q\n",
		service, account(ns, k), hex.EncodeToString([]byte(v))))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("keychain write failed: %v %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func (macOS) Delete(ns, k string) error {
	_ = exec.Command("security", "delete-generic-password", "-s", service, "-a", account(ns, k)).Run()
	return nil
}

// ---- Linux (libsecret) --------------------------------------------------------

type linux struct{}

func (linux) Get(ns, k string) (string, error) {
	out, err := exec.Command("secret-tool", "lookup", "service", service, "account", account(ns, k)).Output()
	if err != nil || len(out) == 0 {
		return "", auth.ErrNotFound
	}
	return string(out), nil
}

func (linux) Set(ns, k, v string) error {
	cmd := exec.Command("secret-tool", "store", "--label=Rubix "+account(ns, k), "service", service, "account", account(ns, k))
	cmd.Stdin = strings.NewReader(v)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("keychain write failed: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (linux) Delete(ns, k string) error {
	_ = exec.Command("secret-tool", "clear", "service", service, "account", account(ns, k)).Run()
	return nil
}
