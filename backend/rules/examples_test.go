package rules

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/compiler"
	_ "github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/terminal"
)

// The live-test diagrams in examples/real-test (made by
// scripts/real-test/make_examples.py) validate, compile and have no Review
// errors, so the live session only tests Azure, not the files.
func TestRealTestExamples(t *testing.T) {
	files, _ := filepath.Glob("../../examples/real-test/*.rbx")
	if len(files) < 9 {
		t.Fatalf("found %d examples", len(files))
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var d ir.Diagram
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		name := filepath.Base(f)
		if err := ir.Validate(&d); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		c, _ := compiler.New(ir.ProviderAzure)
		if _, err := c.Compile(&d); err != nil {
			t.Errorf("%s: compile: %v", name, err)
		}
		rep := review.Run(&d, builtinEngine(t).Source(), Exposure)
		for _, fd := range rep.Findings {
			if fd.Severity == review.Error || fd.Rule == "net.default-outbound" || strings.Contains(fd.Message, "couldn't be checked") {
				t.Errorf("%s: %s %s: %s", name, fd.Rule, fd.Resource, fd.Message)
			}
		}
		if strings.HasPrefix(name, "09-") {
			d.Metadata.Target = &ir.Target{Scope: "sub"}
			if _, err := terminal.Resolve(&d, "vm"); err != nil {
				t.Errorf("09: the terminal can't reach the VM: %v", err)
			}
		}
	}
}
