package ir

import (
	"strings"
	"testing"
)

const testHubID = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-connectivity/providers/Microsoft.Network/virtualNetworks/vnet-hub"

func TestParseVNetID(t *testing.T) {
	id, ok := ParseVNetID("  " + strings.ToUpper(testHubID[:15]) + testHubID[15:] + " ")
	if !ok || id != (VNetID{Subscription: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-connectivity", Name: "vnet-hub"}) {
		t.Errorf("%v %+v", ok, id)
	}
	for _, bad := range []string{
		"", "vnet-hub", "/subscriptions/not-a-guid/resourceGroups/rg/providers/Microsoft.Network/virtualNetworks/v",
		strings.Replace(testHubID, "virtualNetworks", "networkSecurityGroups", 1),
		testHubID + "/subnets/default",
	} {
		if _, ok := ParseVNetID(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestPeeringModes(t *testing.T) {
	if HubPeering(Properties{}) != PeeringSpokeOnly || PeeringConnected(Properties{}) {
		t.Error("spoke only by default, not connected")
	}
	for _, p := range []Properties{{HubSideReady: true}, {HubPeering: PeeringBoth}, {HubPeering: PeeringManagedElsewhere}} {
		if !PeeringConnected(p) {
			t.Errorf("%+v should be connected", p)
		}
	}
}

func existingDiagram() *Diagram {
	r := func(id string, t ResourceType, container string, p Properties) Resource {
		return Resource{ID: id, Type: t, Name: id, Provider: ProviderAzure, ContainerID: container, Properties: p}
	}
	return &Diagram{
		Version:  Version,
		Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "canadacentral"},
		Resources: []Resource{
			r("rg", TypeResourceGroup, "", Properties{}),
			r("spoke", TypeVPC, "rg", Properties{CIDRBlock: "10.20.0.0/16"}),
			r("spoke2", TypeVPC, "rg", Properties{CIDRBlock: "10.21.0.0/16"}),
			r("hub", TypeExistingVNet, "", Properties{ExistingID: testHubID, CIDRBlock: "10.0.0.0/16", UseRemoteGateways: true}),
			r("hub2", TypeExistingVNet, "", Properties{CIDRBlock: "10.1.0.0/16", UseRemoteGateways: true,
				ExistingID: strings.Replace(testHubID, "vnet-hub", "vnet-hub2", 1)}),
		},
		Edges: []Edge{
			{ID: "e1", Source: "spoke", Target: "rg", Relationship: RelBelongsTo},
			{ID: "e2", Source: "spoke2", Target: "rg", Relationship: RelBelongsTo},
			{ID: "p1", Source: "spoke", Target: "hub", Relationship: RelPeeredWith},
			{ID: "p2", Source: "hub2", Target: "spoke2", Relationship: RelPeeredWith},
		},
	}
}

func messages(d *Diagram) string {
	var out []string
	for _, is := range Check(d) {
		out = append(out, is.Resource+is.Edge+" "+is.Field+": "+is.Message)
	}
	return strings.Join(out, "\n")
}

func TestExistingVNetValidates(t *testing.T) {
	if m := messages(existingDiagram()); m != "" {
		t.Fatalf("valid diagram: %s", m)
	}
	cases := []struct {
		name string
		edit func(d *Diagram)
		want string
	}{
		{"no id", func(d *Diagram) { d.Resources[3].Properties.ExistingID = "" }, "hub properties.azure.existing_id: an existing virtual network needs its Azure resource ID"},
		{"bad id", func(d *Diagram) { d.Resources[3].Properties.ExistingID = "vnet-hub" }, "hub properties.azure.existing_id: not a virtual network ID"},
		{"no space", func(d *Diagram) { d.Resources[3].Properties.CIDRBlock = "" }, "hub properties.cidr_block: enter the network's address space"},
		{"firewall outside the hub", func(d *Diagram) { d.Resources[3].Properties.HubFirewallIP = "192.168.1.4" }, "hub properties.azure.hub_firewall_ip: 192.168.1.4 isn't in this network's address space"},
		{"bad firewall ip", func(d *Diagram) { d.Resources[3].Properties.HubFirewallIP = "afw" }, "hub properties.azure.hub_firewall_ip: the firewall's private IP isn't an IPv4 address"},
		{"a URL to allow", func(d *Diagram) { d.Resources[3].Properties.FirewallAllow = []string{"https://github.com"} }, "hub properties.azure.firewall_allow[0]:"},
		{"virtual hub with a firewall IP", func(d *Diagram) {
			d.Resources[3].Properties.ExistingID = strings.Replace(testHubID, "virtualNetworks", "virtualHubs", 1)
			d.Resources[3].Properties.UseRemoteGateways, d.Resources[3].Properties.HubFirewallIP = false, "10.0.1.4"
		}, "hub properties.azure.hub_firewall_ip: not used with a Virtual WAN hub"},
		{"secured needs a virtual hub", func(d *Diagram) { d.Resources[3].Properties.HubSecured = true }, "hub properties.azure.hub_secured: only a Virtual WAN hub"},
		{"bad mode", func(d *Diagram) { d.Resources[3].Properties.HubPeering = "half" }, "hub properties.azure.hub_peering: peering must be"},
		{"ready but both", func(d *Diagram) {
			d.Resources[3].Properties.HubPeering, d.Resources[3].Properties.HubSideReady = PeeringBoth, true
		}, "hub properties.azure.hub_side_ready: only applies when Rubix creates the spoke side only"},
		{"same network twice", func(d *Diagram) { d.Resources[4].Properties.ExistingID = testHubID }, "hub2 properties.azure.existing_id: hub already refers to this network"},
		{"two existing", func(d *Diagram) {
			d.Edges = append(d.Edges, Edge{ID: "p3", Source: "hub", Target: "hub2", Relationship: RelPeeredWith})
		}, "p3 target: Rubix can't peer two existing networks"},
		{"two gateways", func(d *Diagram) { d.Edges[3].Target = "spoke" }, "p2 target: spoke already uses hub's gateway"},
		{"inside one", func(d *Diagram) {
			d.Resources = append(d.Resources, Resource{ID: "snet", Type: TypeSubnet, Name: "snet", Provider: ProviderAzure, ContainerID: "hub",
				Properties: Properties{CIDRBlock: "10.0.9.0/24"}})
		}, "snet container_id: container_id \"hub\" references network.existing_vnet which is not a container type"},
	}
	for _, c := range cases {
		d := existingDiagram()
		c.edit(d)
		if m := messages(d); !strings.Contains(m, c.want) {
			t.Errorf("%s: want %q in\n%s", c.name, c.want, m)
		}
	}
}
