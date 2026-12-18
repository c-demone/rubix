package engine

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for out, want := range map[string]string{
		"OpenTofu v1.11.2\non linux_amd64\n":       "OpenTofu 1.11.2",
		"Terraform v1.11.0\non darwin_arm64\n":     "Terraform 1.11.0",
		"Terraform v1.9.8\n+ provider registry...": "Terraform 1.9.8",
	} {
		p, v, ok := Parse(out)
		if !ok || p+" "+v != want {
			t.Errorf("Parse(%q) = %q %q %v, want %q", out, p, v, ok, want)
		}
	}
	if _, _, ok := Parse("command not found"); ok {
		t.Error("parsed nonsense")
	}
}

func TestLess(t *testing.T) {
	cases := []struct {
		a, b string
		less bool
	}{
		{"1.10.9", "1.11.0", true}, {"1.11.0", "1.11.0", false}, {"1.12.0", "1.11.0", false},
		{"1.9.8", "1.11.0", true}, {"2.0.0", "1.11.0", false},
	}
	for _, c := range cases {
		if got := Less(c.a, c.b); got != c.less {
			t.Errorf("Less(%s, %s) = %v", c.a, c.b, got)
		}
	}
}

func TestOpenDefaultsToOpenTofu(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "engine.json"))
	if err != nil {
		t.Fatal(err)
	}
	if c := s.Get(); c.Engine != OpenTofu || c.Path != "" || s.Bin() != "tofu" {
		t.Fatalf("default = %+v, bin %s", c, s.Bin())
	}
}

func TestSetPersists(t *testing.T) {
	f := filepath.Join(t.TempDir(), "engine.json")
	s, _ := Open(f)
	if err := s.Set(Config{Engine: "pulumi"}); err == nil {
		t.Fatal("accepted an unknown engine")
	}
	if err := s.Set(Config{Engine: Terraform, Path: "bin/terraform"}); err == nil {
		t.Fatal("accepted a relative path")
	}
	abs := filepath.Join(t.TempDir(), "terraform")
	if err := s.Set(Config{Engine: Terraform, Path: abs}); err != nil {
		t.Fatal(err)
	}
	again, err := Open(f)
	if err != nil {
		t.Fatal(err)
	}
	if c := again.Get(); c.Engine != Terraform || c.Path != abs || again.Bin() != abs {
		t.Fatalf("reopened = %+v", c)
	}
}

// fakeBin makes an executable file for LookPath; its output comes from Run.
func fakeBin(t *testing.T) string {
	t.Helper()
	name := "tofu"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCheck(t *testing.T) {
	bin := fakeBin(t)
	cases := []struct {
		engine Kind
		out    string
		ok     bool
		msg    string
	}{
		{OpenTofu, "OpenTofu v1.11.2\n", true, ""},
		{OpenTofu, "OpenTofu v1.10.5\n", false, "too old"},
		{OpenTofu, "Terraform v1.12.0\n", false, "not OpenTofu"},
		{Terraform, "Terraform v1.11.0\n", true, ""},
		{Terraform, "Terraform v1.9.8\n", false, "needs 1.11 or later"},
	}
	for _, c := range cases {
		s, _ := Open(filepath.Join(t.TempDir(), "engine.json"))
		if err := s.Set(Config{Engine: c.engine, Path: bin}); err != nil {
			t.Fatal(err)
		}
		out := c.out
		s.Run = func(context.Context, string) (string, error) { return out, nil }
		st := s.Check(context.Background())
		if st.OK != c.ok || !strings.Contains(st.Message, c.msg) {
			t.Errorf("%s %q: ok=%v msg=%q", c.engine, c.out, st.OK, st.Message)
		}
		if c.ok && (st.Err() != nil || st.Version == "") {
			t.Errorf("%s: %+v", c.engine, st)
		}
	}
}

func TestCheckMissing(t *testing.T) {
	s, _ := Open(filepath.Join(t.TempDir(), "engine.json"))
	_ = s.Set(Config{Engine: OpenTofu, Path: filepath.Join(t.TempDir(), "nope", "tofu")})
	st := s.Check(context.Background())
	if st.OK || !strings.Contains(st.Message, "wasn't found") || !strings.Contains(st.Message, "brew install opentofu") {
		t.Fatalf("%+v", st)
	}
}

func TestFindLooksInUsualFolders(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PATH only on Windows")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tofu"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	old := Extra
	Extra = []string{dir}
	defer func() { Extra = old }()
	s, _ := Open(filepath.Join(t.TempDir(), "engine.json"))
	if got := s.Bin(); got != filepath.Join(dir, "tofu") {
		t.Fatalf("Bin() = %q", got)
	}
}
