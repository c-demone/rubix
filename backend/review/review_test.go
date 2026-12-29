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

func TestNetworkChecksBecomeFindings(t *testing.T) {
	d := diagram()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "snet", Type: ir.TypeSubnet, Name: "snet", Provider: ir.ProviderAzure, ContainerID: "vnet", Properties: ir.Properties{CIDRBlock: "10.0.1.0/24"}},
		ir.Resource{ID: "nsg1", Type: ir.TypeSecurityGroup, Name: "nsg-a", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{SecurityGroupDescription: "a"}},
		ir.Resource{ID: "nsg2", Type: ir.TypeSecurityGroup, Name: "nsg-b", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{SecurityGroupDescription: "b"}},
		ir.Resource{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-1", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: ir.SSHKeyFromConnection}},
	)
	d.Edges = []ir.Edge{
		{ID: "e1", Source: "vm", Target: "nsg1", Relationship: ir.RelProtectedBy},
		{ID: "e2", Source: "vm", Target: "nsg2", Relationship: ir.RelProtectedBy},
	}
	rep := Run(d)
	if len(rep.Findings) != 1 {
		t.Fatalf("findings: %+v", rep.Findings)
	}
	f := rep.Findings[0]
	if f.Rule != "net.one-nsg" || f.Pillar != Security || f.Hint == "" || f.Fix == nil ||
		f.Fix.Label != "Keep only nsg-a on vm-1" || len(f.Fix.Ops) != 1 || f.Fix.Ops[0].Edge != "e2" {
		t.Fatalf("finding: %+v fix %+v", f, f.Fix)
	}
}

func TestNATProblemsHaveFixes(t *testing.T) {
	d := diagram()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "snet", Type: ir.TypeSubnet, Name: "snet", Provider: ir.ProviderAzure, ContainerID: "vnet", Properties: ir.Properties{CIDRBlock: "10.0.1.0/24"}},
		ir.Resource{ID: "nat1", Type: ir.TypeNATGateway, Name: "nat-a", Provider: ir.ProviderAzure, ContainerID: "rg"},
		ir.Resource{ID: "nat2", Type: ir.TypeNATGateway, Name: "nat-b", Provider: ir.ProviderAzure, ContainerID: "rg"},
		ir.Resource{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-1", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: ir.SSHKeyFromConnection,
				PublicIP: true, PublicIPSKU: ir.PublicIPSKUBasic}},
	)
	d.Edges = []ir.Edge{
		{ID: "e1", Source: "snet", Target: "nat1", Relationship: ir.RelEgressVia},
		{ID: "e2", Source: "snet", Target: "nat2", Relationship: ir.RelEgressVia},
	}
	got := map[string]Finding{}
	for _, f := range Run(d).Findings {
		got[f.Rule] = f
	}
	one := got["net.one-nat"]
	if one.Fix == nil || one.Fix.Label != "Keep only nat-a on snet" || len(one.Fix.Ops) != 1 || one.Fix.Ops[0].Edge != "e2" {
		t.Errorf("one-nat: %+v fix %+v", one, one.Fix)
	}
	basic := got["net.nat-basic"]
	if basic.Resource != "vm" || basic.Fix == nil || basic.Fix.Ops[0].Path != "properties.azure.public_ip_sku" || basic.Fix.Ops[0].Value != "standard" {
		t.Errorf("nat-basic: %+v fix %+v", basic, basic.Fix)
	}
}

func TestPeeringOverlapFinding(t *testing.T) {
	d := diagram()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "vnet2", Type: ir.TypeVPC, Name: "vnet-2", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{CIDRBlock: "10.0.128.0/17"}})
	d.Edges = []ir.Edge{{ID: "p", Source: "vnet", Target: "vnet2", Relationship: ir.RelPeeredWith}}
	rep := Run(d)
	if len(rep.Findings) != 1 {
		t.Fatalf("findings: %+v", rep.Findings)
	}
	if f := rep.Findings[0]; f.Rule != "net.peering-overlap" || f.Edge != "p" || f.Severity != Error || f.Hint == "" {
		t.Errorf("finding: %+v", f)
	}
}

func TestSpotOnBurstableSizeHasAFix(t *testing.T) {
	d := diagram()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "snet", Type: ir.TypeSubnet, Name: "snet", Provider: ir.ProviderAzure, ContainerID: "vnet", Properties: ir.Properties{CIDRBlock: "10.0.1.0/24"}},
		ir.Resource{ID: "pool", Type: ir.TypeScaleSet, Name: "vmss-1", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: ir.SSHKeyFromConnection, Instances: 2, Spot: true}},
	)
	var f *Finding
	for _, x := range Run(d).Findings {
		if x.Rule == "compute.spot-burstable" {
			f = &x
		}
	}
	if f == nil || f.Severity != Error || f.Resource != "pool" || f.Fix == nil || f.Fix.Label != "Use Standard_D2s_v5" ||
		f.Fix.Ops[0].Path != "properties.azure.size" || f.Fix.Ops[0].Value != "Standard_D2s_v5" {
		t.Fatalf("%+v", f)
	}
}

func TestRoleWithoutIdentityHasAFix(t *testing.T) {
	d := diagram()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "snet", Type: ir.TypeSubnet, Name: "snet", Provider: ir.ProviderAzure, ContainerID: "vnet", Properties: ir.Properties{CIDRBlock: "10.0.1.0/24"}},
		ir.Resource{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-1", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: ir.SSHKeyFromConnection}},
	)
	d.Edges = []ir.Edge{{ID: "g", Source: "vm", Target: "rg", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Reader"}}}
	var f *Finding
	for _, x := range Run(d).Findings {
		if x.Rule == "identity.no-identity" {
			f = &x
		}
	}
	if f == nil || f.Resource != "vm" || f.Fix == nil || f.Fix.Ops[0].Value != "system_assigned" {
		t.Fatalf("%+v", f)
	}
}
