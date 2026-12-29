package rules

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

const contoso = `name: Contoso standards
version: "1.0"
rules:
  - id: contoso.vm-name
    title: VM names start with vm-
    severity: warning
    pillar: operations
    applies_to: [compute.virtual_machine]
    when: '!resource.name.startsWith("vm-")'
    message: "{name} doesn't start with vm-"
`

func zipped(t *testing.T, name, body string) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, _ := w.Create(name)
	_, _ = f.Write([]byte(body))
	_ = w.Close()
	return b.Bytes()
}

func ruleIDs(e *Engine) map[string]bool {
	m := map[string]bool{}
	for _, r := range e.Rules() {
		m[r.ID] = true
	}
	return m
}

func TestInstallToggleRemove(t *testing.T) {
	p := &Packs{Dir: t.TempDir()}
	info, err := p.Install("contoso.yaml", []byte(contoso))
	if err != nil || info.Slug != "contoso-standards" || info.Rules != 1 {
		t.Fatalf("%+v %v", info, err)
	}
	e, _ := p.Engine()
	if !ruleIDs(e)["contoso.vm-name"] || !ruleIDs(e)["net.ssh-from-internet"] {
		t.Fatalf("engine rules: %v", ruleIDs(e))
	}
	d := &ir.Diagram{Resources: []ir.Resource{{ID: "a", Type: ir.TypeVirtualMachine, Name: "login"}}}
	found := false
	for _, f := range e.Check(d) {
		found = found || (f.Rule == "contoso.vm-name" && f.Source == "Contoso standards")
	}
	if !found {
		t.Fatal("pack rule didn't fire")
	}
	if err := p.SetEnabled("contoso-standards", false); err != nil {
		t.Fatal(err)
	}
	if e, _ := p.Engine(); ruleIDs(e)["contoso.vm-name"] {
		t.Fatal("disabled pack still runs")
	}
	list, _ := p.List()
	if len(list) != 2 || list[0].Source != SourceBuiltin || !list[0].Locked || list[1].Enabled {
		t.Fatalf("list %+v", list)
	}
	if err := p.Remove("contoso-standards"); err != nil {
		t.Fatal(err)
	}
	if err := p.Remove("rubix"); err == nil {
		t.Fatal("removed the built-in pack")
	}
}

func TestInstallRefusesBadPacks(t *testing.T) {
	p := &Packs{Dir: t.TempDir()}
	cases := map[string][]byte{
		"x.txt":  []byte(contoso),
		"a.yaml": []byte(strings.Replace(contoso, "severity: warning", "serverity: warning", 1)),
		"b.yaml": []byte(strings.Replace(contoso, `'!resource.name.startsWith("vm-")'`, "nope(", 1)),
		// an id the built-in pack already uses
		"c.yaml": []byte(strings.Replace(contoso, "contoso.vm-name", "net.ssh-from-internet", 1)),
		"d.zip":  zipped(t, "readme.md", "no pack"),
	}
	for name, data := range cases {
		if _, err := p.Install(name, data); err == nil {
			t.Errorf("%s installed", name)
		}
	}
	if files, _ := filepath.Glob(filepath.Join(p.Dir, "*.yaml")); len(files) != 0 {
		t.Fatalf("refused packs saved: %v", files)
	}
	if info, err := p.Install("pack.zip", zipped(t, "contoso/pack.yaml", contoso)); err != nil || info.Name != "Contoso standards" {
		t.Fatalf("zip: %+v %v", info, err)
	}
}

// A second folder can add rules, and can't replace the company's.
func TestTheFirstInstitutionFolderWins(t *testing.T) {
	company, other := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(company, "contoso.yaml"), []byte(contoso), 0o644)
	_ = os.WriteFile(filepath.Join(other, "contoso.yaml"), []byte(strings.ReplaceAll(contoso, "severity: error", "severity: info")), 0o644)
	p := &Packs{Dir: t.TempDir(), Institution: []string{company, other}}
	list, err := p.List()
	if err != nil || len(list) != 3 || list[1].Error != "" || list[2].Error == "" {
		t.Fatalf("%+v %v", list, err)
	}
}

func TestInstitutionPacksAreLockedAndBrokenPacksSkipped(t *testing.T) {
	inst, user := t.TempDir(), t.TempDir()
	_ = os.WriteFile(filepath.Join(inst, "contoso.yaml"), []byte(contoso), 0o644)
	_ = os.WriteFile(filepath.Join(user, "broken.yaml"), []byte("name: x\nrules: []\n"), 0o600)
	p := &Packs{Dir: user, Institution: []string{inst}}
	list, err := p.List()
	if err != nil || len(list) != 3 {
		t.Fatalf("%+v %v", list, err)
	}
	if l := list[1]; l.Source != SourceInstitution || !l.Locked || !l.Enabled {
		t.Fatalf("institution %+v", l)
	}
	if l := list[2]; l.Error == "" {
		t.Fatalf("broken pack has no error: %+v", l)
	}
	e, err := p.Engine()
	if err != nil || !ruleIDs(e)["contoso.vm-name"] {
		t.Fatalf("engine: %v", err)
	}
	if err := p.SetEnabled("contoso", false); err == nil {
		t.Fatal("turned off an institution pack")
	}
	if _, err := p.Install("c.yaml", []byte(contoso)); err == nil {
		t.Fatal("replaced an institution pack")
	}
}
