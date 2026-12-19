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
