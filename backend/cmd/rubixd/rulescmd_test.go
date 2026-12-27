package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRulesCheck(t *testing.T) {
	pack := "../../../examples/packs/contoso-standards.yaml"
	var out, errb bytes.Buffer
	if code := rulesCmd([]string{"check", pack}, &out, &errb); code != 0 || !strings.Contains(out.String(), "Contoso standards 1.0: 7 rules load") {
		t.Fatalf("code %d, out %q, err %q", code, out.String(), errb.String())
	}
	// Against a real diagram: findings from the pack are printed.
	out.Reset()
	code := rulesCmd([]string{"check", pack, "../../../examples/real-test/02-one-vm-entra.rbx"}, &out, &errb)
	if !strings.Contains(out.String(), "02-one-vm-entra.rbx: ") || code > 1 {
		t.Fatalf("diagram: code %d, out %q, err %q", code, out.String(), errb.String())
	}
	bad := filepath.Join(t.TempDir(), "bad.yaml")
	_ = os.WriteFile(bad, []byte("name: x\nrules:\n  - id: x.y\n    title: t\n    severity: error\n    pillar: security\n    when: nope(\n    message: m\n"), 0o600)
	out.Reset()
	errb.Reset()
	if code := rulesCmd([]string{"check", bad}, &out, &errb); code != 1 || !strings.Contains(errb.String(), "rule x.y") {
		t.Fatalf("bad pack: code %d, err %q", code, errb.String())
	}
}

// docs/first-rule.md shows what each step of its worked example prints. The
// text comes from examples/first-rule/*.txt, and this keeps it true. After an
// intended change: UPDATE_EXAMPLES=1 go test ./cmd/rubixd -run TestFirstRuleSteps
func TestFirstRuleSteps(t *testing.T) {
	t.Chdir("../../../examples/first-rule")
	packs, _ := filepath.Glob("[0-9]-*.yaml")
	if len(packs) != 5 {
		t.Fatalf("found %d steps: %v", len(packs), packs)
	}
	for _, pack := range packs {
		var out bytes.Buffer
		if code := rulesCmd([]string{"check", pack, "test-cases.rbx"}, &out, &out); code != 1 {
			t.Errorf("%s: exit code %d, want 1 (the test cases have errors)", pack, code)
		}
		got := "$ rubixd rules check " + pack + " test-cases.rbx\n" + out.String()
		file := strings.TrimSuffix(pack, ".yaml") + ".txt"
		if os.Getenv("UPDATE_EXAMPLES") != "" {
			if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s prints\n%s\nbut %s, shown in the docs, says\n%s", pack, got, file, want)
		}
	}
}
