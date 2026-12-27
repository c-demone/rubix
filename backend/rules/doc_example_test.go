package rules

import (
	"testing"

	"github.com/c-demone/rubix/backend/review"
)

// This test is shown in docs/extending-rules.md (Adding a built-in rule), so the
// example there always compiles and passes.

// --8<-- [start:example]
func TestPublicBlobAccess(t *testing.T) {
	d := web()                               // a small diagram: a VM in a subnet, an NSG, storage account "st"
	got := byRule(builtinEngine(t).Check(d)) // keyed "rule@resource"
	f, ok := got["storage.public-blob-access@st"]
	if !ok {
		t.Fatalf("not found in %v", got)
	}
	if f.Severity != review.Warning || f.Message != "stweb lets anyone read its blobs without signing in" {
		t.Errorf("finding: %+v", f)
	}

	// And with the fix applied, it doesn't fire.
	for i := range d.Resources {
		if d.Resources[i].ID == "st" {
			d.Resources[i].Properties.AllowBlobPublicAccess = false
		}
	}
	if _, ok := byRule(builtinEngine(t).Check(d))["storage.public-blob-access@st"]; ok {
		t.Error("still fires after the fix")
	}
}

// --8<-- [end:example]
