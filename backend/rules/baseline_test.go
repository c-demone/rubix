package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func packFile(t *testing.T, path string) *Engine {
	t.Helper()
	b, err := os.ReadFile("../../examples/" + path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(p)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// Every rule of the starter pack fires on a design that breaks it, and none does
// on one that meets it.
func TestSecurityBaseline(t *testing.T) {
	e := packFile(t, "packs/security-baseline.yaml")
	d := web() // public IP, SSH open, public storage, no hub
	set := func(id string, f func(*ir.Resource)) {
		for i := range d.Resources {
			if d.Resources[i].ID == id {
				f(&d.Resources[i])
			}
		}
	}
	d.Resources = append(d.Resources, ir.Resource{ID: "kv", Type: ir.TypeKeyVault, Name: "kv-web", Provider: ir.ProviderAzure, ContainerID: "rg"})
	set("rg", func(r *ir.Resource) { r.Region = "eastus" })
	set("vm", func(r *ir.Resource) { r.Properties.Size = "Standard_NC4as_T4_v3" })

	bad := byRule(e.Check(d))
	want := map[string]string{
		"baseline.joined-to-hub": "vnet", "baseline.egress-through-firewall": "vm", "baseline.no-public-ip": "vm",
		"baseline.internet-https-only": "nsg", "baseline.storage-private": "st", "baseline.vault-private": "kv",
		"baseline.approved-regions": "rg", "baseline.owner-tag": "rg", "baseline.gpu-sizes": "vm",
	}
	for id, on := range want {
		if _, ok := bad[id+"@"+on]; !ok {
			t.Errorf("%s didn't fire on %s: %v", id, on, bad)
		}
	}

	// Put right: joined to a hub with a firewall, everything private.
	set("rg", func(r *ir.Resource) {
		r.Region = "canadacentral"
		r.Properties.Tags = map[string]string{"Owner": "web@example.com"}
	})
	set("vm", func(r *ir.Resource) { r.Properties.Size = "Standard_B2s"; r.Properties.PublicIP = false })
	set("nsg", func(r *ir.Resource) { r.Properties.IngressRules = r.Properties.IngressRules[:1] })
	set("st", func(r *ir.Resource) { r.Properties.StorageNetwork = "private" })
	set("kv", func(r *ir.Resource) { r.Properties.KeyVaultNetwork = "private" })
	behindHub(d)
	if left := e.Check(d); len(left) != 0 {
		t.Errorf("a design that meets the baseline has findings: %+v", left)
	}
}

// behindHub joins web() to a hub someone else owns and routes it through its firewall.
func behindHub(d *ir.Diagram) {
	d.Resources = append(d.Resources,
		ir.Resource{ID: "hub", Type: ir.TypeExistingVNet, Name: "vnet-hub", Provider: ir.ProviderAzure, Properties: ir.Properties{
			ExistingID: "/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-hub/providers/Microsoft.Network/virtualNetworks/vnet-hub",
			CIDRBlock:  "10.0.0.0/16", HubPeering: ir.PeeringSpokeOnly, HubSideReady: true, HubFirewallIP: "10.0.1.4"}},
		ir.Resource{ID: "rt", Type: ir.TypeRouteTable, Name: "rt-hub", Provider: ir.ProviderAzure, ContainerID: "rg", Properties: ir.Properties{
			Routes: []ir.RouteEntry{{Name: "internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "hub"}}}})
	d.Edges = append(d.Edges,
		ir.Edge{ID: "p", Source: "vnet", Target: "hub", Relationship: ir.RelPeeredWith},
		ir.Edge{ID: "r", Source: "snet", Target: "rt", Relationship: ir.RelRoutedBy})
}

// The live demo's rules start broken on its diagram, and joining the hub clears them.
func TestDemoRules(t *testing.T) {
	e := packFile(t, "demo/company-rules.yaml")
	d := web()
	d.Resources = append(d.Resources, ir.Resource{ID: "lb", Type: ir.TypeLoadBalancer, Name: "lb-web", Provider: ir.ProviderAzure, ContainerID: "snet"})
	got := byRule(e.Check(d))
	for _, id := range []string{"company.joined-to-hub@vnet", "company.egress-through-firewall@vm", "company.no-public-entry@lb"} {
		if _, ok := got[id]; !ok {
			t.Errorf("%s didn't fire", id)
		}
	}
	behindHub(d)
	d.Resources[len(d.Resources)-3].Properties.Internal = true
	if left := e.Check(d); len(left) != 0 {
		var ids []string
		for _, f := range left {
			ids = append(ids, f.Rule+"@"+f.Resource)
		}
		t.Errorf("still failing: %s", strings.Join(ids, ", "))
	}
}
