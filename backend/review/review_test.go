package review

import (
	"testing"

	_ "github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
)

func diagram() *ir.Diagram {
	return &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			{ID: "rg", Type: ir.TypeResourceGroup, Name: "rg", Provider: ir.ProviderAzure},
			{ID: "vnet", Type: ir.TypeVPC, Name: "vnet", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{CIDRBlock: "10.0.0.0/16"}},
		},
	}
}

func TestCleanDiagram(t *testing.T) {
	var called bool
	rep := Run(diagram(), func(*ir.Diagram) []Finding {
		called = true
		return []Finding{
			{Rule: "x.info", Severity: Info, Message: "fyi", Resource: "vnet"},
			{Rule: "x.warn", Severity: Warning, Message: "careful", Resource: "vnet"},
			{Rule: "x.rg", Severity: Warning, Message: "first box", Resource: "rg"},
		}
	})
	if !called || len(rep.Issues) != 0 {
		t.Fatalf("sources run on a valid diagram: %v %v", called, rep.Issues)
	}
	// Most severe first, then diagram order.
	got := ""
	for _, f := range rep.Findings {
		got += f.Rule + " "
	}
	if got != "x.rg x.warn x.info " || rep.Counts["warning"] != 2 || rep.Counts["info"] != 1 || rep.Counts["error"] != 0 {
		t.Fatalf("got %q %v", got, rep.Counts)
	}
}

func TestProblemsAreErrorsAndRulesWait(t *testing.T) {
	d := diagram()
	d.Resources[1].Properties.CIDRBlock = "10.0.0.5/16" // host bits set
	d.Edges = []ir.Edge{{ID: "e1", Source: "vnet", Target: "vnet", Relationship: ir.RelBelongsTo}}
	rep := Run(d, func(*ir.Diagram) []Finding {
		t.Fatal("rule sources must not run on an invalid diagram")
		return nil
	})
	if len(rep.Findings) != 1 || rep.Findings[0].Rule != "schema" || rep.Findings[0].Severity != Error ||
		rep.Findings[0].Field != "properties.cidr_block" || rep.Findings[0].Hint == "" {
		t.Fatalf("schema finding: %+v", rep.Findings)
	}
	// With the address fixed, the loop is found by the compiler's check.
	d.Resources[1].Properties.CIDRBlock = "10.0.0.0/16"
	rep = Run(d)
	if len(rep.Findings) != 1 || rep.Findings[0].Rule != "graph.loop" || rep.Findings[0].Pillar != Reliability {
		t.Fatalf("loop finding: %+v", rep.Findings)
	}
}

func TestEmptyIsAList(t *testing.T) {
	if rep := Run(diagram()); rep.Findings == nil || rep.Issues == nil {
		t.Fatal("findings and issues encode as [] not null")
	}
}
