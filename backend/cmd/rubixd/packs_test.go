package main

import (
	"slices"
	"testing"
)

func TestTheVariableOnlyAddsAFolder(t *testing.T) {
	company := machinePacks()
	if company == "" {
		t.Fatal("no machine-wide folder")
	}
	t.Setenv("ProgramData", t.TempDir()) // changing it moves nothing
	for set, want := range map[string][]string{"": {company}, "/tmp/mine": {company, "/tmp/mine"}, company: {company}} {
		t.Setenv("RUBIX_PACKS_DIR", set)
		if got := institutionPacks(); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", set, got, want)
		}
	}
}
