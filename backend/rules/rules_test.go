package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/templates"
)

func builtinEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := Builtin()
	if err != nil {
		t.Fatalf("built-in pack: %v", err)
	}
	return e
}

func TestBuiltinPack(t *testing.T) {
	e := builtinEngine(t)
	ids := map[string]bool{}
	for _, r := range e.Rules() {
		ids[r.ID] = true
	}
	for _, want := range []string{"net.ssh-from-internet", "net.rdp-from-internet", "net.public-ip-on-compute",
		"storage.public-blob-access", "vm.no-nsg", "net.subnet-no-nsg", "naming.caf-prefix", "net.default-outbound", "net.asymmetric-routing", "net.hub-side-pending", "net.appliance-no-forwarding", "storage.lustre-ports", "storage.lustre-subnet-size", "storage.lustre-large",
		"fw.allow-all", "fw.threat-intel-off", "fw.basic-throughput", "identity.privileged-role", "identity.reads-without-identity", "identity.broad-custom-role", "kv.purge-protection-off", "kv.all-networks", "kv.subnet-no-endpoint", "net.unattached", "secrets.password-in-diagram", "kv.password-vault-closed", "identity.grant-to-user",
		"vm.entra-login-no-identity", "vm.login-role-without-entra", "vm.entra-login-firewall", "pe.zone-not-linked", "pe.no-zone", "net.private-without-endpoint", "bas.nsg-rules"} {
		if !ids[want] {
			t.Errorf("missing built-in rule %s", want)
		}
	}
	for id := range fixers {
		if !ids[id] {
			t.Errorf("fixer registered for %s, which isn't a rule", id)
		}
	}
}

func TestParseRejects(t *testing.T) {
	ok := "name: p\nrules:\n  - id: a.b\n    title: T\n    severity: error\n    pillar: security\n    when: \"true\"\n    message: m\n"
	if _, err := Parse([]byte(ok)); err != nil {
		t.Fatalf("valid pack: %v", err)
	}
	cases := map[string]string{
		"unknown key":  strings.Replace(ok, "severity:", "serverity:", 1),
		"no name":      strings.Replace(ok, "name: p\n", "", 1),
		"bad id":       strings.Replace(ok, "id: a.b", "id: SSH", 1),
		"bad severity": strings.Replace(ok, "severity: error", "severity: high", 1),
		"bad pillar":   strings.Replace(ok, "pillar: security", "pillar: speed", 1),
		"empty when":   strings.Replace(ok, `when: "true"`, `when: ""`, 1),
		"no message":   strings.Replace(ok, "    message: m\n", "", 1),
		"unknown type": strings.Replace(ok, "    when:", "    applies_to: [compute.lambda]\n    when:", 1),
		"duplicate id": ok + "  - id: a.b\n    title: T\n    severity: info\n    pillar: cost\n    when: \"true\"\n    message: m\n",
		"no rules":     "name: p\nrules: []\n",
		"not yaml":     "name: [",
	}
	for name, src := range cases {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCompileErrorsNameTheRule(t *testing.T) {
	pack := func(when string) *Pack {
		return &Pack{Name: "mine", Rules: []Rule{{ID: "x.y", Title: "T", Severity: review.Info, Pillar: review.Cost, When: when, Message: "m"}}}
	}
	if _, err := New(pack("resource.name ==")); err == nil || !strings.Contains(err.Error(), "rule pack mine, rule x.y: when:") {
		t.Errorf("syntax error: %v", err)
	}
	if _, err := New(pack("1 + 1")); err == nil || !strings.Contains(err.Error(), "must be true or false") {
		t.Errorf("non-bool: %v", err)
	}
	if _, err := New(pack("reachable(1)")); err == nil {
		t.Error("wrong arguments to a function compiled")
	}
	if _, err := New(pack("true"), pack("true")); err == nil || !strings.Contains(err.Error(), "also used in pack") {
		t.Errorf("duplicate across packs: %v", err)
	}
}

// web: a VNet, a subnet, an NSG allowing SSH from anywhere, a VM with a
// public IP, and a storage account with anonymous blob access.
func web() *ir.Diagram {
	res := func(id string, t ir.ResourceType, name, container string, p ir.Properties) ir.Resource {
		return ir.Resource{ID: id, Type: t, Name: name, Provider: ir.ProviderAzure, ContainerID: container, Properties: p}
	}
	return &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d", Name: "web", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-web", "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "vnet-web", "rg", ir.Properties{CIDRBlock: "10.30.0.0/16"}),
			res("snet", ir.TypeSubnet, "snet-app", "vnet", ir.Properties{CIDRBlock: "10.30.1.0/24"}),
			res("nsg", ir.TypeSecurityGroup, "nsg-app", "rg", ir.Properties{SecurityGroupDescription: "app",
				IngressRules: []ir.SecurityRule{
					{Name: "https", Protocol: "tcp", ToPort: 443, CIDR: "0.0.0.0/0"},
					{Name: "ssh", Protocol: "tcp", ToPort: 22, CIDR: "0.0.0.0/0"},
				}}),
			res("vm", ir.TypeVirtualMachine, "vm-web", "snet", ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04",
				SSHKey: ir.SSHKeyFromConnection, PublicIP: true}),
			res("st", ir.TypeObjectStorage, "stweb", "rg", ir.Properties{AllowBlobPublicAccess: true}),
		},
		Edges: []ir.Edge{{ID: "e1", Source: "vm", Target: "nsg", Relationship: ir.RelProtectedBy}},
	}
}

func byRule(fs []review.Finding) map[string]review.Finding {
	m := map[string]review.Finding{}
	for _, f := range fs {
		m[f.Rule+"@"+f.Resource] = f
	}
	return m
}

func TestBuiltinRulesOnADiagram(t *testing.T) {
	got := byRule(builtinEngine(t).Check(web()))

	ssh, ok := got["net.ssh-from-internet@vm"]
	if !ok {
		t.Fatalf("SSH from the internet not found: %v", got)
	}
	if ssh.Severity != review.Error || ssh.Pillar != review.Security || ssh.Source != "Rubix" ||
		ssh.Message != "vm-web accepts SSH (port 22) from the internet" {
		t.Errorf("ssh finding: %+v", ssh)
	}
	if !ssh.Acceptable {
		t.Error("SSH from the internet is the deployer's call")
	}
	var hops []string
	for _, h := range ssh.Path {
		hops = append(hops, h.Name)
	}
	if strings.Join(hops, " → ") != "the internet → vm-web public IP → vm-web" {
		t.Errorf("path: %v", hops)
	}
	if ssh.Fix == nil || ssh.Fix.Label != "Allow SSH only from vnet-web (10.30.0.0/16) in nsg-app rule ssh" ||
		len(ssh.Fix.Ops) != 1 || ssh.Fix.Ops[0].Path != "properties.ingress[1].cidr" || ssh.Fix.Ops[0].Value != "10.30.0.0/16" {
		t.Errorf("ssh fix: %+v", ssh.Fix)
	}
	if _, ok := got["net.rdp-from-internet@vm"]; ok {
		t.Error("RDP isn't open")
	}
	if f, ok := got["net.public-ip-on-compute@vm"]; !ok || f.Severity != review.Warning || f.Fix == nil || len(f.Fix.Ops) != 2 {
		t.Errorf("public IP: %+v", f)
	}
	if f, ok := got["storage.public-blob-access@st"]; !ok || f.Fix == nil {
		t.Errorf("public blobs: %+v", f)
	}
	if _, ok := got["vm.no-nsg@vm"]; ok {
		t.Error("vm has an NSG")
	}
	// st doesn't start with "st"? It does: no naming finding. snet-app, rg-web… all fine.
	for k := range got {
		if strings.HasPrefix(k, "naming.") {
			t.Errorf("unexpected naming finding %s", k)
		}
	}
}

// A VM with no public IP and no NAT gateway relies on default outbound access,
// which new virtual networks don't have.
func TestDefaultOutbound(t *testing.T) {
	d := web()
	d.Resources[4].Properties.PublicIP = false
	if _, ok := byRule(builtinEngine(t).Check(d))["net.default-outbound@vm"]; !ok {
		t.Error("no NAT gateway and no public IP: want net.default-outbound")
	}
	d.Resources = append(d.Resources, ir.Resource{ID: "nat", Type: ir.TypeNATGateway, Name: "nat-web",
		Provider: ir.ProviderAzure, ContainerID: "rg"})
	d.Edges = append(d.Edges, ir.Edge{ID: "e2", Source: "snet", Target: "nat", Relationship: ir.RelEgressVia})
	if f, ok := byRule(builtinEngine(t).Check(d))["net.default-outbound@vm"]; ok {
		t.Errorf("subnet has a NAT gateway: %+v", f)
	}
}

func TestSubnetNSGCounts(t *testing.T) {
	d := web()
	got := byRule(builtinEngine(t).Check(d))
	if _, ok := got["net.subnet-no-nsg@snet"]; !ok {
		t.Fatal("snet-app has no NSG")
	}
	// Move the VM's NSG to its subnet: both rules are satisfied.
	d.Edges = []ir.Edge{{ID: "e1", Source: "snet", Target: "nsg", Relationship: ir.RelProtectedBy}}
	got = byRule(builtinEngine(t).Check(d))
	if _, ok := got["net.subnet-no-nsg@snet"]; ok {
		t.Error("snet-app is protected now")
	}
	if _, ok := got["vm.no-nsg@vm"]; ok {
		t.Error("vm-web is protected by its subnet's NSG")
	}
	// SSH is still open through the subnet NSG, and the fix edits that NSG's rule.
	if f, ok := got["net.ssh-from-internet@vm"]; !ok || f.Fix == nil || f.Fix.Ops[0].Resource != "nsg" {
		t.Errorf("ssh through the subnet NSG: %+v", f)
	}
}

func TestFixWithoutNSGRemovesThePublicIP(t *testing.T) {
	d := web()
	d.Edges = nil
	d.Resources[4].Properties.PublicIPSKU = ir.PublicIPSKUBasic // Basic: open with no NSG
	got := byRule(builtinEngine(t).Check(d))
	ssh, ok := got["net.ssh-from-internet@vm"]
	if !ok || ssh.Fix == nil || ssh.Fix.Label != "Remove the public IP from vm-web" {
		t.Fatalf("ssh: %+v", ssh)
	}
	if _, ok := got["vm.no-nsg@vm"]; !ok {
		t.Error("vm.no-nsg should fire")
	}
}

func TestReviewIntegration(t *testing.T) {
	rep := review.Run(web(), builtinEngine(t).Source(), Exposure)
	// Warnings: the public IP, anonymous blobs and the subnet without an NSG.
	if rep.Counts["error"] != 1 || rep.Counts["warning"] != 3 {
		t.Fatalf("counts %v: %+v", rep.Counts, rep.Findings)
	}
	var exposures []string
	for _, f := range rep.Findings {
		if f.Rule == "net.internet-exposure" {
			exposures = append(exposures, f.Message)
		}
	}
	want := []string{
		"Reachable from the internet: vm-web tcp/443 via vm-web public IP (nsg-app rule https (100))",
		"Reachable from the internet: vm-web tcp/22 via vm-web public IP (nsg-app rule ssh (110))",
	}
	if strings.Join(exposures, "\n") != strings.Join(want, "\n") {
		t.Errorf("exposures:\n%s", strings.Join(exposures, "\n"))
	}
	if rep.Findings[0].Rule != "net.ssh-from-internet" {
		t.Errorf("errors come first: %+v", rep.Findings[0])
	}
}

func TestFunctions(t *testing.T) {
	cases := map[string]bool{
		`has_edge(resource, "protected_by")`:                                true,
		`has_edge(resource, "mounts")`:                                      false,
		`linked(resource, "protected_by")[0].name == "nsg-app"`:             true,
		`size(linked(resource, "protected_by")) == 1`:                       true,
		`exposed(resource)`:                                                 true,
		`reachable("internet", "vm", 443)`:                                  true,
		`reachable("internet", resource, 53, "udp")`:                        false,
		`caf_prefix(resource.type) == "vm-"`:                                true,
		`egress(resource) == "public_ip"`:                                   true,
		`asymmetric(resource)`:                                              false,
		`resource.properties.public_ip && resource.name.startsWith("vm-")`:  true,
		`diagram.resources.exists(r, r.type == "storage.object")`:           true,
		`size(diagram.resources) == 6 && diagram.region == "canadacentral"`: true,
	}
	for when, want := range cases {
		e, err := New(&Pack{Name: "t", Rules: []Rule{{ID: "t.t", Title: "t", Severity: review.Info, Pillar: review.Security,
			AppliesTo: []ir.ResourceType{ir.TypeVirtualMachine}, When: when, Message: "m"}}})
		if err != nil {
			t.Errorf("%s: %v", when, err)
			continue
		}
		fs := e.Check(web())
		if fired := len(fs) == 1 && fs[0].Severity == review.Info; fired != want {
			t.Errorf("%s: fired=%v want %v (%+v)", when, fired, want, fs)
		}
	}
}

func TestRuntimeErrorsBecomeWarnings(t *testing.T) {
	e, err := New(&Pack{Name: "mine", Rules: []Rule{{ID: "x.y", Title: "T", Severity: review.Error, Pillar: review.Cost,
		AppliesTo: []ir.ResourceType{ir.TypeVirtualMachine}, When: `resource.properties.no_such_thing == 1`, Message: "m"}}})
	if err != nil {
		t.Fatal(err)
	}
	fs := e.Check(web())
	if len(fs) != 1 || fs[0].Severity != review.Warning || !strings.Contains(fs[0].Message, "Rule x.y couldn't be checked on vm-web") ||
		fs[0].Source != "mine" {
		t.Fatalf("got %+v", fs)
	}
}

func TestCostLimitStopsRunawayRules(t *testing.T) {
	d := web()
	for i := 0; i < 300; i++ {
		d.Resources = append(d.Resources, ir.Resource{ID: fmt.Sprintf("r%d", i), Type: ir.TypeResourceGroup,
			Name: fmt.Sprintf("rg-%d", i), Provider: ir.ProviderAzure})
	}
	e, err := New(&Pack{Name: "mine", Rules: []Rule{{ID: "x.slow", Title: "T", Severity: review.Info, Pillar: review.Cost,
		AppliesTo: []ir.ResourceType{ir.TypeVirtualMachine},
		When:      `diagram.resources.all(a, diagram.resources.all(b, diagram.resources.all(c, true)))`, Message: "m"}}})
	if err != nil {
		t.Fatal(err)
	}
	fs := e.Check(d)
	if len(fs) != 1 || fs[0].Severity != review.Warning || !strings.Contains(fs[0].Message, "couldn't be checked") {
		t.Fatalf("got %+v", fs)
	}
}

// The shipped templates are examples: none may have an error, and their VMs
// have an explicit way out to the internet.
func TestTemplatesHaveNoErrors(t *testing.T) {
	all, err := templates.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, tp := range all {
		d := tp.Diagram
		rep := review.Run(&d, builtinEngine(t).Source(), Exposure)
		for _, f := range rep.Findings {
			if f.Severity == review.Error || f.Rule == "net.default-outbound" || strings.Contains(f.Message, "couldn't be checked") {
				t.Errorf("%s: %s %s: %s", tp.ID, f.Rule, f.Resource, f.Message)
			}
		}
	}
}

// Peering is symmetric: has_edge and linked see it from both VNets.
func TestSymmetricEdges(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "hub", Type: ir.TypeVPC, Name: "vnet-hub", Provider: ir.ProviderAzure,
		ContainerID: "rg", Properties: ir.Properties{CIDRBlock: "10.0.0.0/16"}})
	d.Edges = append(d.Edges, ir.Edge{ID: "p", Source: "hub", Target: "vnet", Relationship: ir.RelPeeredWith})
	e, err := New(&Pack{Name: "t", Rules: []Rule{{ID: "t.peer", Title: "t", Severity: review.Info, Pillar: review.Reliability,
		AppliesTo: []ir.ResourceType{ir.TypeVPC}, When: `has_edge(resource, "peered_with") && size(linked(resource, "peered_with")) == 1`, Message: "{name}"}}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range e.Check(d) {
		got = append(got, f.Message)
	}
	if strings.Join(got, ",") != "vnet-web,vnet-hub" {
		t.Errorf("fired on %v, want both VNets", got)
	}
}

// A VM reached on its public IP whose 0.0.0.0/0 route drops the replies.
func TestAsymmetricRouting(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "rt", Type: ir.TypeRouteTable, Name: "rt-app", Provider: ir.ProviderAzure,
		ContainerID: "rg", Properties: ir.Properties{Routes: []ir.RouteEntry{
			{Name: "no-internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopNone}}}})
	d.Edges = append(d.Edges, ir.Edge{ID: "rt", Source: "snet", Target: "rt", Relationship: ir.RelRoutedBy})
	got := byRule(builtinEngine(t).Check(d))
	if f, ok := got["net.asymmetric-routing@vm"]; !ok || f.Severity != review.Warning || f.Message != "vm-web takes connections from the internet directly, but its 0.0.0.0/0 route sends the replies elsewhere" {
		t.Fatalf("want net.asymmetric-routing on vm: %+v", f)
	}
	if _, ok := byRule(builtinEngine(t).Check(web()))["net.asymmetric-routing@vm"]; ok {
		t.Error("no route table: replies go straight out")
	}
}

// A spoke-only peering warns until the owner of the hub has created their side.
func TestHubSidePending(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "hub", Type: ir.TypeExistingVNet, Name: "hub", Provider: ir.ProviderAzure,
		Properties: ir.Properties{CIDRBlock: "10.0.0.0/16",
			ExistingID: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-hub/providers/Microsoft.Network/virtualNetworks/vnet-hub"}})
	got := func() (review.Finding, bool) {
		f, ok := byRule(builtinEngine(t).Check(d))["net.hub-side-pending@hub"]
		return f, ok
	}
	if _, ok := got(); ok {
		t.Error("not peered yet: nothing pending")
	}
	d.Edges = append(d.Edges, ir.Edge{ID: "p", Source: "vnet", Target: "hub", Relationship: ir.RelPeeredWith})
	if f, ok := got(); !ok || f.Message != "hub's side of the peering is pending: no traffic flows until its owner creates it" {
		t.Errorf("want net.hub-side-pending: %+v", f)
	}
	d.Resources[len(d.Resources)-1].Properties.HubSideReady = true
	if _, ok := got(); ok {
		t.Error("owner created their side")
	}
	d.Resources[len(d.Resources)-1].Properties = ir.Properties{CIDRBlock: "10.0.0.0/16", HubPeering: ir.PeeringBoth,
		ExistingID: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-hub/providers/Microsoft.Network/virtualNetworks/vnet-hub"}
	if _, ok := got(); ok {
		t.Error("Rubix creates both sides")
	}
}

// A route that points at a VM without IP forwarding loses its traffic.
func TestApplianceForwarding(t *testing.T) {
	d := web()
	d.Resources[4].Properties.PrivateIP = "10.30.1.10"
	d.Resources = append(d.Resources, ir.Resource{ID: "rt", Type: ir.TypeRouteTable, Name: "rt-app", Provider: ir.ProviderAzure,
		ContainerID: "rg", Properties: ir.Properties{Routes: []ir.RouteEntry{
			{Name: "fw", AddressPrefix: "10.40.0.0/16", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.30.1.10"}}}})
	f, ok := byRule(builtinEngine(t).Check(d))["net.appliance-no-forwarding@vm"]
	if !ok {
		t.Fatal("want net.appliance-no-forwarding on vm")
	}
	if f.Fix == nil || f.Fix.Ops[0].Path != "properties.ip_forwarding" || f.Fix.Ops[0].Value != true {
		t.Errorf("fix: %+v", f.Fix)
	}
	d.Resources[4].Properties.IPForwarding = true
	if _, ok := byRule(builtinEngine(t).Check(d))["net.appliance-no-forwarding@vm"]; ok {
		t.Error("IP forwarding is on")
	}
}

// webWithFirewall: vm-web loses its public IP and is reached through an
// Azure Firewall DNAT rule instead.
func webWithFirewall(rules ...ir.FirewallRule) *ir.Diagram {
	d := web()
	d.Resources[4].Properties.PublicIP = false
	d.Resources[4].Properties.PrivateIP = "10.30.1.10"
	d.Resources = append(d.Resources,
		ir.Resource{ID: "afwsnet", Type: ir.TypeSubnet, Name: "AzureFirewallSubnet", Provider: ir.ProviderAzure, ContainerID: "vnet",
			Properties: ir.Properties{CIDRBlock: "10.30.2.0/26"}},
		ir.Resource{ID: "afw", Type: ir.TypeFirewall, Name: "afw-web", Provider: ir.ProviderAzure, ContainerID: "afwsnet",
			Properties: ir.Properties{FirewallTier: "standard", FirewallRules: rules}})
	return d
}

// The allow-all warning catches the rule people actually write: TCP (the
// editor's default) on every port, not only protocol "any".
func TestFirewallAllowAllVariants(t *testing.T) {
	e := builtinEngine(t)
	cases := []struct {
		rule ir.FirewallRule
		want bool
	}{
		{ir.FirewallRule{Name: "a", Kind: ir.FirewallRuleNetwork, Protocol: "any", Source: "*", Destination: "*", Ports: "*"}, true},
		{ir.FirewallRule{Name: "b", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "*", Destination: "*", Ports: "*"}, true},
		{ir.FirewallRule{Name: "c", Kind: ir.FirewallRuleNetwork, Protocol: "udp", Source: "0.0.0.0/0", Destination: "*", Ports: "1-65535"}, true},
		{ir.FirewallRule{Name: "d", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "*", Destination: "*"}, true},
		{ir.FirewallRule{Name: "e", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "*", Destination: "*", Ports: "443"}, false},
		{ir.FirewallRule{Name: "f", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "10.0.0.0/16", Destination: "*", Ports: "*"}, false},
		{ir.FirewallRule{Name: "g", Kind: ir.FirewallRuleNetwork, Protocol: "icmp", Source: "*", Destination: "*", Ports: "*"}, false},
	}
	for _, c := range cases {
		_, got := byRule(e.Check(webWithFirewall(c.rule)))["fw.allow-all@afw"]
		if got != c.want {
			t.Errorf("rule %s (%s %s→%s ports %q): flagged=%v, want %v", c.rule.Name, c.rule.Protocol, c.rule.Source, c.rule.Destination, c.rule.Ports, got, c.want)
		}
	}
}

func TestFirewallRules(t *testing.T) {
	d := webWithFirewall(
		ir.FirewallRule{Name: "ssh", Kind: ir.FirewallRuleDNAT, Protocol: "tcp", Source: "*", Ports: "2222", TranslatedAddress: "10.30.1.10", TranslatedPort: 22},
		ir.FirewallRule{Name: "everything", Kind: ir.FirewallRuleNetwork, Protocol: "any", Source: "*", Destination: "*", Ports: "*"},
	)
	got := byRule(builtinEngine(t).Check(d))
	ssh, ok := got["net.ssh-from-internet@vm"]
	if !ok || ssh.Fix == nil || ssh.Fix.Label != "Remove DNAT rule ssh from afw-web" {
		t.Errorf("ssh through DNAT: %+v", ssh)
	} else if keep := ssh.Fix.Ops[0].Value.([]ir.FirewallRule); len(keep) != 1 || keep[0].Name != "everything" {
		t.Errorf("fix keeps %+v", keep)
	}
	if _, ok := got["fw.allow-all@afw"]; !ok {
		t.Error("want fw.allow-all")
	}
	for _, k := range []string{"net.subnet-no-nsg@afwsnet", "naming.caf-prefix@afwsnet", "fw.threat-intel-off@afw", "fw.basic-throughput@afw"} {
		if _, ok := got[k]; ok {
			t.Errorf("unexpected %s", k)
		}
	}

	d.Resources[7].Properties.ThreatIntelMode = "Off"
	d.Resources[7].Properties.FirewallTier = "basic"
	got = byRule(builtinEngine(t).Check(d))
	if f, ok := got["fw.threat-intel-off@afw"]; !ok || f.Fix == nil || f.Fix.Ops[0].Path != "properties.azure.threat_intel_mode" {
		t.Errorf("threat intel: %+v", f)
	}
	if _, ok := got["fw.basic-throughput@afw"]; !ok {
		t.Error("want fw.basic-throughput")
	}
}

// SSH open to the internet through a load balancer is caught on scale sets
// too, with the same Fix.
func TestScaleSetSSHFromInternet(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "vmss", Type: ir.TypeScaleSet, Name: "vmss-web", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: ir.SSHKeyFromConnection, Instances: 3}},
		ir.Resource{ID: "lb", Type: ir.TypeLoadBalancer, Name: "lb-ssh", Provider: ir.ProviderAzure, ContainerID: "snet",
			Properties: ir.Properties{LBType: ir.LBTypeNetwork, Protocol: "tcp", Port: 22}})
	d.Edges = append(d.Edges,
		ir.Edge{ID: "e2", Source: "vmss", Target: "nsg", Relationship: ir.RelProtectedBy},
		ir.Edge{ID: "e3", Source: "lb", Target: "vmss", Relationship: ir.RelRoutesTo})
	f, ok := byRule(builtinEngine(t).Check(d))["net.ssh-from-internet@vmss"]
	if !ok || f.Fix == nil || !strings.Contains(f.Fix.Label, "Allow SSH only from vnet-web") {
		t.Errorf("finding: %+v", f)
	}
}

func TestLustreRules(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "amlfs", Type: ir.TypeLustre, Name: "amlfs-scratch", Provider: ir.ProviderAzure,
		ContainerID: "snet", Properties: ir.Properties{LustreThroughput: "125", LustreCapacityTiB: 16}})
	d.Edges = append(d.Edges, ir.Edge{ID: "m", Source: "vm", Target: "amlfs", Relationship: ir.RelReadsFrom})
	got := byRule(builtinEngine(t).Check(d))
	for _, k := range []string{"storage.lustre-ports@vm", "storage.lustre-subnet-size@amlfs", "storage.lustre-large@amlfs"} {
		if _, ok := got[k]; ok {
			t.Errorf("unexpected %s", k)
		}
	}

	// A deny-all inbound rule on the VM's NSG blocks the file system's replies.
	d.Resources[3].Properties.IngressRules = append(d.Resources[3].Properties.IngressRules,
		ir.SecurityRule{Name: "deny-all", Protocol: "*", CIDR: "*", Action: "deny"})
	d.Resources[2].Properties.CIDRBlock = "10.30.1.0/26"
	d.Resources[6].Properties.LustreCapacityTiB = 528
	got = byRule(builtinEngine(t).Check(d))
	for _, k := range []string{"storage.lustre-ports@vm", "storage.lustre-subnet-size@amlfs", "storage.lustre-large@amlfs"} {
		if _, ok := got[k]; !ok {
			t.Errorf("want %s", k)
		}
	}
}

func TestIdentityRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Edges = append(d.Edges, ir.Edge{ID: "r", Source: "vm", Target: "st", Relationship: ir.RelReadsFrom})
	f, ok := byRule(e.Check(d))["identity.reads-without-identity@vm"]
	if !ok || f.Fix == nil || f.Fix.Ops[0].Path != "properties.azure.identity_type" || f.Fix.Ops[0].Value != "system_assigned" {
		t.Fatalf("reads without identity: %+v", f)
	}

	// With an identity, the read becomes a grant and the warning goes.
	d.Resources[4].Properties.IdentityType = ir.VMIdentitySystemAssigned
	got := byRule(e.Check(d))
	if _, ok := got["identity.reads-without-identity@vm"]; ok {
		t.Error("vm-web has an identity now")
	}
	if _, ok := got["identity.privileged-role@vm"]; ok {
		t.Error("Storage Blob Data Reader isn't privileged")
	}

	// A managed identity with Contributor on the resource group.
	d.Resources = append(d.Resources, ir.Resource{ID: "id", Type: ir.TypeManagedIdentity, Name: "id-web", Provider: ir.ProviderAzure, ContainerID: "rg"})
	d.Edges = append(d.Edges, ir.Edge{ID: "g", Source: "id", Target: "rg", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Contributor"}})
	if _, ok := byRule(e.Check(d))["identity.privileged-role@id"]; !ok {
		t.Error("want identity.privileged-role on id-web")
	}
}

func TestBroadCustomRole(t *testing.T) {
	e := builtinEngine(t)
	for _, c := range []struct {
		actions []string
		want    bool
	}{
		{[]string{"*"}, true},
		{[]string{"Microsoft.Authorization/roleAssignments/write"}, true},
		{[]string{"Microsoft.Authorization/*"}, true},
		{[]string{"Microsoft.Compute/virtualMachines/read", "Microsoft.Compute/virtualMachines/start/action"}, false},
		{[]string{"Microsoft.Authorization/*/read"}, false},
	} {
		d := web()
		d.Resources = append(d.Resources, ir.Resource{ID: "role", Type: ir.TypeRoleDefinition, Name: "Job runner", Provider: ir.ProviderAzure,
			ContainerID: "rg", Properties: ir.Properties{RoleActions: c.actions}})
		_, got := byRule(e.Check(d))["identity.broad-custom-role@role"]
		if got != c.want {
			t.Errorf("%v: flagged=%v", c.actions, got)
		}
	}
}

func TestKeyVaultRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "kv", Type: ir.TypeKeyVault, Name: "kv-web", Provider: ir.ProviderAzure, ContainerID: "rg"})
	d.Edges = append(d.Edges, ir.Edge{ID: "r", Source: "vm", Target: "kv", Relationship: ir.RelReadsFrom})
	got := byRule(e.Check(d))
	if _, ok := got["kv.all-networks@kv"]; !ok {
		t.Error("want kv.all-networks")
	}
	if _, ok := got["kv.subnet-no-endpoint@vm"]; ok {
		t.Error("all networks: no endpoint needed")
	}

	kv := &d.Resources[len(d.Resources)-1]
	kv.Properties.KeyVaultNetwork = "selected"
	kv.Properties.KeyVaultPurgeProtectionOff = true
	got = byRule(e.Check(d))
	if _, ok := got["kv.purge-protection-off@kv"]; !ok {
		t.Error("want kv.purge-protection-off")
	}
	f, ok := got["kv.subnet-no-endpoint@vm"]
	if !ok || f.Fix == nil || f.Fix.Ops[0].Resource != d.Resources[4].ContainerID || f.Fix.Ops[0].Path != "properties.azure.service_endpoints" {
		t.Fatalf("want kv.subnet-no-endpoint with a fix: %+v", f)
	}

	// With the endpoint, it's fine.
	for i := range d.Resources {
		if d.Resources[i].ID == d.Resources[4].ContainerID {
			d.Resources[i].Properties.ServiceEndpoints = []string{"Microsoft.Storage", "Microsoft.KeyVault"}
		}
	}
	if _, ok := byRule(e.Check(d))["kv.subnet-no-endpoint@vm"]; ok {
		t.Error("the subnet has the endpoint now")
	}
}

func TestUnattached(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	if _, ok := byRule(e.Check(d))["net.unattached@nsg"]; ok {
		t.Fatal("the web tier's NSG is attached")
	}
	d.Resources = append(d.Resources,
		ir.Resource{ID: "nsg2", Type: ir.TypeSecurityGroup, Name: "nsg-spare", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{SecurityGroupDescription: "spare"}},
		ir.Resource{ID: "rt", Type: ir.TypeRouteTable, Name: "rt-spare", Provider: ir.ProviderAzure, ContainerID: "rg"})
	got := byRule(e.Check(d))
	for _, k := range []string{"net.unattached@nsg2", "net.unattached@rt"} {
		if _, ok := got[k]; !ok {
			t.Errorf("want %s", k)
		}
	}
}

func TestPasswordRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "kv", Type: ir.TypeKeyVault, Name: "kv-web", Provider: ir.ProviderAzure, ContainerID: "rg"})
	vm := &d.Resources[4]
	vm.Properties.OS = "windows-2022"
	vm.Properties.AdminPassword = "Hunter2!Hunter2!"
	got := byRule(e.Check(d))
	f, ok := got["secrets.password-in-diagram@vm"]
	if !ok || f.Fix == nil || len(f.Fix.Ops) != 2 || f.Fix.Ops[0].Value != "kv" || f.Fix.Ops[1].Path != "properties.admin_password" {
		t.Fatalf("want secrets.password-in-diagram with a fix to kv-web: %+v", f)
	}

	// Two vaults: the user picks, so no one-click fix.
	d.Resources = append(d.Resources, ir.Resource{ID: "kv2", Type: ir.TypeKeyVault, Name: "kv-web-2", Provider: ir.ProviderAzure, ContainerID: "rg"})
	vm = &d.Resources[4]
	if f := byRule(e.Check(d))["secrets.password-in-diagram@vm"]; f.Fix != nil {
		t.Error("two vaults: no fix")
	}

	vm.Properties.AdminPassword = ""
	vm.Properties.CredentialVault = "kv"
	kv := &d.Resources[len(d.Resources)-2]
	for _, c := range []struct {
		network string
		ips     []string
		want    bool
	}{{"", nil, false}, {"selected", []string{"203.0.113.7/32"}, false}, {"selected", nil, true}, {"private", nil, true}} {
		kv.Properties.KeyVaultNetwork, kv.Properties.KeyVaultAllowedIPs = c.network, c.ips
		got := byRule(e.Check(d))
		if _, flagged := got["kv.password-vault-closed@vm"]; flagged != c.want {
			t.Errorf("network %q ips %v: flagged=%v", c.network, c.ips, flagged)
		}
		if _, ok := got["secrets.password-in-diagram@vm"]; ok {
			t.Error("no password in the diagram now")
		}
	}
}

func TestGrantToUser(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "jane", Type: ir.TypeEntraPrincipal, Name: "jane@contoso.com", Provider: ir.ProviderAzure,
		Properties: ir.Properties{EntraKind: ir.EntraUser, EntraObjectID: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"}})
	if _, ok := byRule(e.Check(d))["identity.grant-to-user@jane"]; ok {
		t.Error("no roles yet: nothing to say")
	}
	d.Edges = append(d.Edges, ir.Edge{ID: "g", Source: "jane", Target: "rg", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Reader"}})
	if _, ok := byRule(e.Check(d))["identity.grant-to-user@jane"]; !ok {
		t.Error("want identity.grant-to-user for a user with a role")
	}
	d.Resources[len(d.Resources)-1].Properties.EntraKind = ir.EntraGroup
	if _, ok := byRule(e.Check(d))["identity.grant-to-user@jane"]; ok {
		t.Error("a group is the right way to grant")
	}
	// A person is not a workload: no privileged-role or no-identity findings.
	d.Edges[len(d.Edges)-1].Properties = ir.EdgeProps{"role": "Owner"}
	for k := range byRule(e.Check(d)) {
		if strings.HasPrefix(k, "identity.") && strings.HasSuffix(k, "@jane") {
			t.Errorf("unexpected %s", k)
		}
	}
}

// Entra sign-in: the VM's own identity, sign-in roles on a VM without it,
// and a firewall in the way, each with a fix.
func TestEntraSignInRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	vm := &d.Resources[4]
	admins := ir.Resource{ID: "admins", Type: ir.TypeEntraPrincipal, Name: "HPC admins", Provider: ir.ProviderAzure,
		Properties: ir.Properties{EntraKind: ir.EntraGroup, EntraObjectID: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"}}
	d.Resources = append(d.Resources, admins)
	vm = &d.Resources[4]
	d.Edges = append(d.Edges, ir.Edge{ID: "g", Source: "admins", Target: "vm", Relationship: ir.RelHasRole,
		Properties: ir.EdgeProps{"role": ir.RoleVMAdminLogin}})

	// A sign-in role on a VM without Entra sign-in: the fix turns it on, with the identity.
	f, ok := byRule(e.Check(d))["vm.login-role-without-entra@vm"]
	if !ok || f.Fix == nil || len(f.Fix.Ops) != 2 || f.Fix.Ops[0].Path != "properties.azure.entra_login" || f.Fix.Ops[1].Value != "system_assigned" {
		t.Fatalf("login role without entra: %+v", f)
	}

	// Sign-in on, identity off.
	vm.Properties.EntraLogin = true
	got := byRule(e.Check(d))
	if _, ok := got["vm.login-role-without-entra@vm"]; ok {
		t.Error("entra sign-in is on now")
	}
	if f, ok := got["vm.entra-login-no-identity@vm"]; !ok || f.Fix == nil || f.Fix.Ops[0].Value != "system_assigned" {
		t.Errorf("no identity: %+v", f)
	}
	vm.Properties.IdentityType = ir.VMIdentitySystemAssigned
	got = byRule(e.Check(d))
	for _, k := range []string{"vm.entra-login-no-identity@vm", "vm.entra-login-firewall@vm"} {
		if _, ok := got[k]; ok {
			t.Errorf("unexpected %s (no firewall in this diagram)", k)
		}
	}
}

// A VM whose subnet sends everything through an Azure Firewall needs the
// Entra names allowed there; the fix adds an application rule for its subnet.
func TestEntraSignInThroughFirewall(t *testing.T) {
	e := builtinEngine(t)
	d := webWithFirewall(ir.FirewallRule{Name: "updates", Kind: ir.FirewallRuleApplication, Protocol: "https",
		Source: "10.30.0.0/16", FQDNs: []string{"*.ubuntu.com", "packages.microsoft.com"}})
	d.Resources[4].Properties.EntraLogin = true
	d.Resources[4].Properties.IdentityType = ir.VMIdentitySystemAssigned
	d.Resources = append(d.Resources, ir.Resource{ID: "rt", Type: ir.TypeRouteTable, Name: "rt-app", Provider: ir.ProviderAzure, ContainerID: "rg",
		Properties: ir.Properties{Routes: []ir.RouteEntry{{Name: "all", AddressPrefix: "0.0.0.0/0",
			NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "afw"}}}})
	d.Edges = append(d.Edges, ir.Edge{ID: "rte", Source: "snet", Target: "rt", Relationship: ir.RelRoutedBy})

	f, ok := byRule(e.Check(d))["vm.entra-login-firewall@vm"]
	if !ok || f.Fix == nil || f.Fix.Label != "Allow Entra sign-in from snet-app through afw-web" {
		t.Fatalf("firewall: %+v", f)
	}
	rules := f.Fix.Ops[0].Value.([]ir.FirewallRule)
	if len(rules) != 2 || rules[1].Name != "entra-sign-in" || rules[1].Source != "10.30.1.0/24" || rules[1].Protocol != "https" ||
		strings.Join(rules[1].FQDNs, ",") != "login.microsoftonline.com,pas.windows.net" {
		t.Fatalf("rules: %+v", rules)
	}

	// With the fix applied the warning goes.
	fw := &d.Resources[7]
	fw.Properties.FirewallRules = rules
	if _, ok := byRule(e.Check(d))["vm.entra-login-firewall@vm"]; ok {
		t.Error("the names are allowed now")
	}

	// A Windows VM needs more names; the fix extends the same rule.
	vm := &d.Resources[4]
	vm.Properties.OS, vm.Properties.SSHKey, vm.Properties.CredentialVault = "windows-2022", "", "kv"
	f, ok = byRule(e.Check(d))["vm.entra-login-firewall@vm"]
	if !ok || f.Fix == nil {
		t.Fatalf("windows: %+v", f)
	}
	rules = f.Fix.Ops[0].Value.([]ir.FirewallRule)
	if len(rules) != 2 || strings.Join(rules[1].FQDNs, ",") !=
		"login.microsoftonline.com,pas.windows.net,enterpriseregistration.windows.net,device.login.microsoftonline.com" {
		t.Errorf("windows rules: %+v", rules)
	}

	// A wildcard rule, or HTTPS open to everywhere, allows them too.
	for _, r := range []ir.FirewallRule{
		{Name: "web", Kind: ir.FirewallRuleApplication, Protocol: "https", Source: "*", FQDNs: []string{"*"}},
		{Name: "ms", Kind: ir.FirewallRuleApplication, Protocol: "https", Source: "10.30.1.0/24",
			FQDNs: []string{"*.microsoftonline.com", "*.windows.net"}},
		{Name: "out", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "10.30.1.0/24", Destination: "*", Ports: "443"},
	} {
		fw.Properties.FirewallRules = []ir.FirewallRule{r}
		if _, ok := byRule(e.Check(d))["vm.entra-login-firewall@vm"]; ok {
			t.Errorf("%s allows sign-in", r.Name)
		}
	}
	// HTTP-only or another subnet's source doesn't.
	for _, r := range []ir.FirewallRule{
		{Name: "http", Kind: ir.FirewallRuleApplication, Protocol: "http", Source: "*", FQDNs: []string{"*"}},
		{Name: "other", Kind: ir.FirewallRuleApplication, Protocol: "https", Source: "10.99.0.0/16", FQDNs: []string{"*"}},
		{Name: "dns", Kind: ir.FirewallRuleNetwork, Protocol: "udp", Source: "*", Destination: "*", Ports: "53"},
	} {
		fw.Properties.FirewallRules = []ir.FirewallRule{r}
		if _, ok := byRule(e.Check(d))["vm.entra-login-firewall@vm"]; !ok {
			t.Errorf("%s shouldn't allow sign-in", r.Name)
		}
	}
}

// Writing to storage without an identity is flagged like reading, with the
// same fix; with an identity, the writer gets Contributor.
func TestWritesWithoutIdentity(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Edges = append(d.Edges, ir.Edge{ID: "w", Source: "vm", Target: "st", Relationship: ir.RelWritesTo})
	f, ok := byRule(e.Check(d))["identity.reads-without-identity@vm"]
	if !ok || f.Fix == nil || f.Fix.Ops[0].Value != "system_assigned" {
		t.Fatalf("writes without identity: %+v", f)
	}
	d.Resources[4].Properties.IdentityType = ir.VMIdentitySystemAssigned
	if _, ok := byRule(e.Check(d))["identity.reads-without-identity@vm"]; ok {
		t.Error("vm-web has an identity now")
	}
}

func TestPrivateEndpointRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	for i := range d.Resources {
		if d.Resources[i].ID == "st" {
			d.Resources[i].Properties = ir.Properties{StorageNetwork: "private"}
		}
	}
	got := byRule(e.Check(d))
	if _, ok := got["net.private-without-endpoint@st"]; !ok {
		t.Error("private account with no endpoint: want net.private-without-endpoint")
	}

	res := func(id string, t ir.ResourceType, name, container string, p ir.Properties) ir.Resource {
		return ir.Resource{ID: id, Type: t, Name: name, Provider: ir.ProviderAzure, ContainerID: container, Properties: p}
	}
	d.Resources = append(d.Resources,
		res("pe", ir.TypePrivateEndpoint, "pe-stweb-blob", "snet", ir.Properties{PESubresource: "blob"}),
		res("zone", ir.TypePrivateDNSZone, ir.PrivateDNSZones["blob"], "rg", ir.Properties{}))
	d.Edges = append(d.Edges, ir.Edge{ID: "pl", Source: "pe", Target: "st", Relationship: ir.RelPrivateLinkTo})
	got = byRule(e.Check(d))
	if _, ok := got["net.private-without-endpoint@st"]; ok {
		t.Error("has an endpoint now")
	}
	if _, ok := got["pe.no-zone@pe"]; !ok {
		t.Error("want pe.no-zone")
	}

	d.Edges = append(d.Edges, ir.Edge{ID: "dns", Source: "pe", Target: "zone", Relationship: ir.RelRegistersIn})
	got = byRule(e.Check(d))
	if _, ok := got["pe.zone-not-linked@pe"]; !ok {
		t.Error("zone not linked to vnet-web: want pe.zone-not-linked")
	}
	d.Edges = append(d.Edges, ir.Edge{ID: "lk", Source: "zone", Target: "vnet", Relationship: ir.RelLinkedTo})
	got = byRule(e.Check(d))
	for _, id := range []string{"pe.zone-not-linked@pe", "pe.no-zone@pe"} {
		if _, ok := got[id]; ok {
			t.Errorf("linked zone: %s", id)
		}
	}
}

func TestBastionNSGRules(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "bassnet", Type: ir.TypeSubnet, Name: ir.BastionSubnetName, Provider: ir.ProviderAzure, ContainerID: "vnet", Properties: ir.Properties{CIDRBlock: "10.30.9.0/26"}},
		ir.Resource{ID: "bas", Type: ir.TypeBastion, Name: "bas-web", Provider: ir.ProviderAzure, ContainerID: "bassnet"},
		ir.Resource{ID: "nsgbas", Type: ir.TypeSecurityGroup, Name: "nsg-bastion", Provider: ir.ProviderAzure, ContainerID: "rg",
			Properties: ir.Properties{SecurityGroupDescription: "bastion", IngressRules: []ir.SecurityRule{{Name: "https", Protocol: "tcp", FromPort: 443, ToPort: 443, CIDR: "Internet"}}}})
	if _, ok := byRule(e.Check(d))["bas.nsg-rules@bassnet"]; ok {
		t.Error("no NSG on the subnet: nothing to check")
	}
	d.Edges = append(d.Edges, ir.Edge{ID: "p", Source: "bassnet", Target: "nsgbas", Relationship: ir.RelProtectedBy})
	f, ok := byRule(e.Check(d))["bas.nsg-rules@bassnet"]
	if !ok || f.Fix == nil || len(f.Fix.Ops) != 2 {
		t.Fatalf("want bas.nsg-rules with a two-op fix, got %+v", f)
	}
	// Apply the fix: nothing left to flag.
	for i := range d.Resources {
		if d.Resources[i].ID == "nsgbas" {
			d.Resources[i].Properties.IngressRules = f.Fix.Ops[0].Value.([]ir.SecurityRule)
			d.Resources[i].Properties.EgressRules = f.Fix.Ops[1].Value.([]ir.SecurityRule)
		}
	}
	if _, ok := byRule(e.Check(d))["bas.nsg-rules@bassnet"]; ok {
		t.Error("after the fix: still flagged")
	}
	if issues := ir.Check(d); len(issues) != 0 {
		t.Errorf("fixed NSG should validate (service tags): %v", issues)
	}
}

func TestStorageKeyRules(t *testing.T) {
	d := web()
	d.Resources = append(d.Resources,
		ir.Resource{ID: "keys", Type: ir.TypeObjectStorage, Name: "stkeys", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{SharedKeyAccess: true}},
		ir.Resource{ID: "site", Type: ir.TypeObjectStorage, Name: "stsite", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{SharedKeyAccess: true, StaticWebsite: true}},
		ir.Resource{ID: "smb", Type: ir.TypeFileShare, Name: "share", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{FileShareProtocol: ir.FileShareProtocolSMB}},
		ir.Resource{ID: "nfs", Type: ir.TypeFileShare, Name: "nfs", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{FileShareProtocol: ir.FileShareProtocolNFS, FileShareSKU: ir.FileShareSKUPremium}})
	got := byRule(builtinEngine(t).Check(d))
	for key, want := range map[string]bool{
		"storage.shared-key-on@keys": true, "storage.shared-key-on@site": false, "storage.shared-key-on@st": false,
		"storage.smb-keeps-key@smb": true, "storage.smb-keeps-key@nfs": false,
	} {
		if _, ok := got[key]; ok != want {
			t.Errorf("%s: %v", key, ok)
		}
	}
}

// Scale sets get the same Entra sign-in checks as VMs (v1.0).
func TestEntraSignInRulesOnScaleSets(t *testing.T) {
	e := builtinEngine(t)
	d := web()
	vm := d.Resources[4]
	d.Resources[4] = ir.Resource{ID: "vm", Type: ir.TypeScaleSet, Name: "vmss-web", Provider: ir.ProviderAzure, ContainerID: vm.ContainerID,
		Properties: ir.Properties{Size: vm.Properties.Size, OS: vm.Properties.OS, SSHKey: vm.Properties.SSHKey, Instances: 2, EntraLogin: true}}
	if _, ok := byRule(e.Check(d))["vm.entra-login-no-identity@vm"]; !ok {
		t.Fatal("scale set with sign-in on and its identity off isn't flagged")
	}
	d.Resources[4].Properties.EntraLogin = false
	d.Resources = append(d.Resources, ir.Resource{ID: "admins", Type: ir.TypeEntraPrincipal, Name: "HPC admins", Provider: ir.ProviderAzure,
		Properties: ir.Properties{EntraKind: ir.EntraGroup, EntraObjectID: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"}})
	d.Edges = append(d.Edges, ir.Edge{ID: "g", Source: "admins", Target: "vm", Relationship: ir.RelHasRole,
		Properties: ir.EdgeProps{"role": ir.RoleVMUserLogin}})
	if _, ok := byRule(e.Check(d))["vm.login-role-without-entra@vm"]; !ok {
		t.Fatal("sign-in role on a scale set without Entra sign-in isn't flagged")
	}
}
