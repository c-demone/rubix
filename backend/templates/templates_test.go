package templates_test

import (
	"strings"
	"testing"

	_ "github.com/c-demone/rubix/backend/compiler/azure"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

func TestEveryTemplateValidatesAndCompiles(t *testing.T) {
	all, err := templates.All()
	if err != nil || len(all) < 3 {
		t.Fatalf("templates: %v (%d)", err, len(all))
	}
	if all[0].ID != "hpc-cluster" {
		t.Fatalf("HPC template should be first, got %s", all[0].ID)
	}
	for _, tp := range all {
		d := tp.Diagram
		if err := ir.Validate(&d); err != nil {
			t.Errorf("%s does not validate: %v", tp.ID, err)
			continue
		}
		c, _ := compiler.New(d.Metadata.Provider)
		res, err := c.Compile(&d)
		if err != nil {
			t.Errorf("%s does not compile: %v", tp.ID, err)
			continue
		}
		// every resource in the diagram must produce something in the index
		produced := map[string]bool{}
		for _, id := range res.Index {
			produced[id] = true
		}
		for _, r := range d.Resources {
			if !produced[r.ID] {
				t.Errorf("%s: %s (%s) has no Terraform address", tp.ID, r.ID, r.Name)
			}
		}
		if strings.Contains(res.Files["main.tf"], "client_secret") {
			t.Errorf("%s leaks credentials", tp.ID)
		}
	}
}

func TestHPCTemplateShape(t *testing.T) {
	tp, ok := templates.Get("hpc-cluster")
	if !ok {
		t.Fatal("missing")
	}
	counts := map[ir.ResourceType]int{}
	for _, r := range tp.Diagram.Resources {
		counts[r.Type]++
	}
	if counts[ir.TypeVirtualMachine] != 6 || counts[ir.TypeSubnet] != 2 || counts[ir.TypeFileShare] != 1 {
		t.Fatalf("unexpected shape: %v", counts)
	}
	if len(tp.Needs) == 0 {
		t.Fatal("HPC template must tell the user what to fill in")
	}
}
