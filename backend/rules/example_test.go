package rules

import (
	"os"
	"testing"
)

// The example pack in examples/packs loads next to the built-in pack, and
// each of its rules fires where it should, so the docs' example stays real.
func TestExamplePack(t *testing.T) {
	b, err := os.ReadFile("../../examples/packs/contoso-standards.yaml")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	bp, _ := Parse(builtinYAML)
	e, err := New(bp, p)
	if err != nil {
		t.Fatal(err)
	}
	d := web() // public IP, SSH open, public blobs, default outbound
	for i := range d.Resources {
		if d.Resources[i].ID == "rg" {
			d.Resources[i].Region = "eastus"
		}
		if d.Resources[i].ID == "snet" {
			d.Resources[i].Name = "app" // no snet- prefix
		}
	}
	got := byRule(e.Check(d))
	for _, want := range []string{
		"contoso.no-public-ip@vm", "contoso.ssh-from-internet@vm", "contoso.egress-through-firewall@vm",
		"contoso.no-public-blobs@st", "contoso.zone-redundant-storage@st", "contoso.approved-regions@rg", "contoso.name-prefix@snet",
	} {
		f, ok := got[want]
		if !ok {
			t.Errorf("%s didn't fire", want)
			continue
		}
		if f.Source != "Contoso standards" {
			t.Errorf("%s source %q", want, f.Source)
		}
	}
	if f := got["contoso.approved-regions@rg"]; f.Message != "rg-web is in eastus, outside the approved regions" {
		t.Errorf("message %q", f.Message)
	}
	for k := range got {
		if k == "contoso.name-prefix@vm" || k == "contoso.name-prefix@nsg" {
			t.Errorf("%s fired on a correctly named resource", k)
		}
	}
}
