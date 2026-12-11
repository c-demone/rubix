package azure

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

const (
	hubID   = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-connectivity/providers/Microsoft.Network/virtualNetworks/vnet-hub-cc"
	labID   = "/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-lab/providers/Microsoft.Network/virtualNetworks/vnet-lab"
	vnmID   = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avnm/providers/Microsoft.Network/virtualNetworks/vnet-shared"
	spokeSu = "99999999-8888-7777-6666-555555555555"
)

// spokeDiagram: two spokes. spoke-hpc joins the organisation's hub (spoke
// side only) and a network managed by Virtual Network Manager; spoke-lab is
// peered both ways with a lab hub in another subscription, through its gateway.
func spokeDiagram() *ir.Diagram {
	return &ir.Diagram{
		Version: ir.Version,
		Metadata: ir.Metadata{ID: "d1", Name: "hpc-spoke", Provider: ir.ProviderAzure, Region: "canadacentral",
			Target: &ir.Target{Scope: spokeSu}},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-hpc", "", ir.Properties{}),
			res("spoke", ir.TypeVPC, "vnet-hpc", "rg", ir.Properties{CIDRBlock: "10.20.0.0/16"}),
			res("snet", ir.TypeSubnet, "snet-compute", "spoke", ir.Properties{CIDRBlock: "10.20.1.0/24"}),
			res("nsg", ir.TypeSecurityGroup, "nsg-compute", "rg", ir.Properties{SecurityGroupDescription: "compute subnet rules",
				IngressRules: []ir.SecurityRule{{Name: "ssh-from-hub", Protocol: "tcp", ToPort: 22, CIDR: "10.0.0.0/16"}}}),
			res("lab", ir.TypeVPC, "vnet-lab-spoke", "rg", ir.Properties{CIDRBlock: "10.21.0.0/16"}),
			res("hub", ir.TypeExistingVNet, "hub", "", ir.Properties{ExistingID: hubID, CIDRBlock: "10.0.0.0/16"}),
			res("labhub", ir.TypeExistingVNet, "lab-hub", "", ir.Properties{ExistingID: labID, CIDRBlock: "10.9.0.0/16",
				HubPeering: ir.PeeringBoth, UseRemoteGateways: true}),
			res("shared", ir.TypeExistingVNet, "shared", "", ir.Properties{ExistingID: vnmID, CIDRBlock: "10.5.0.0/16",
				HubPeering: ir.PeeringManagedElsewhere}),
		},
		Edges: []ir.Edge{
			edge("e1", "spoke", "rg", ir.RelBelongsTo), edge("e2", "snet", "spoke", ir.RelBelongsTo),
			edge("e3", "lab", "rg", ir.RelBelongsTo),
			edge("e4", "nsg", "rg", ir.RelBelongsTo), edge("e5", "snet", "nsg", ir.RelProtectedBy),
			edge("p1", "spoke", "hub", ir.RelPeeredWith),
			edge("p2", "labhub", "lab", ir.RelPeeredWith), // direction doesn't matter
			edge("p3", "spoke", "shared", ir.RelPeeredWith),
		},
	}
}

func TestGoldenSpoke(t *testing.T) {
	r := compile(t, spokeDiagram())
	for file, path := range map[string]string{"main.tf": "testdata/spoke.main.tf", "providers.tf": "testdata/spoke.providers.tf"} {
		got := r.Files[file]
		if *update {
			if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing golden file (run: go test ./compiler/azure -update): %v", err)
		}
		if got != string(want) {
			t.Errorf("generated %s differs from %s; review the diff and run with -update if intended\n%s", file, path, got)
		}
	}
}

func TestExistingVNets(t *testing.T) {
	r := compile(t, spokeDiagram())
	hcl, prov := r.Files["main.tf"], r.Files["providers.tf"]

	// The existing network is read, never created.
	if strings.Contains(hcl, `resource "azurerm_virtual_network" "hub"`) || !strings.Contains(hcl, `data "azurerm_virtual_network" "hub"`) {
		t.Error("existing VNet should be a data block")
	}
	// Spoke only: one half. Both: two halves, the hub's through its subscription.
	var names []string
	for _, m := range regexp.MustCompile(`resource "azurerm_virtual_network_peering" "(\w+)"`).FindAllStringSubmatch(hcl, -1) {
		names = append(names, m[1])
	}
	if got := strings.Join(names, " "); got != "vnet_hpc_to_hub lab_hub_to_vnet_lab_spoke vnet_lab_spoke_to_lab_hub" {
		t.Errorf("peerings: %s", got)
	}
	if !strings.Contains(hcl, `  provider                     = azurerm.sub_aaaaaaaa
  name                         = "peer-vnet-lab-to-vnet-lab-spoke"
  resource_group_name          = "rg-lab"
  virtual_network_name         = "vnet-lab"`) || !strings.Contains(hcl, "allow_gateway_transit        = true") ||
		!strings.Contains(hcl, "use_remote_gateways          = true\n\n  depends_on = [azurerm_virtual_network_peering.lab_hub_to_vnet_lab_spoke]\n}") {
		t.Errorf("both halves with gateway transit:\n%s", hcl)
	}
	// Managed elsewhere: nothing read or created, no provider for it.
	if strings.Contains(hcl, `data "azurerm_virtual_network" "shared"`) || strings.Contains(hcl, "vnet-shared\"") {
		t.Errorf("managed elsewhere should emit nothing:\n%s", hcl)
	}
	// One provider per subscription read from, which doesn't register providers there.
	if strings.Count(prov, "alias ") != 2 || !strings.Contains(prov, `alias                           = "sub_11111111"`) ||
		!strings.Contains(prov, `resource_provider_registrations = "none"`) {
		t.Errorf("providers:\n%s", prov)
	}
	for addr, id := range map[string]string{
		"data.azurerm_virtual_network.hub":                          "hub",
		"azurerm_virtual_network_peering.vnet_hpc_to_hub":           "spoke",
		"azurerm_virtual_network_peering.lab_hub_to_vnet_lab_spoke": "labhub",
	} {
		if r.Index[addr] != id {
			t.Errorf("index %s = %q, want %s", addr, r.Index[addr], id)
		}
	}
	if _, ok := r.Index["data.azurerm_virtual_network.shared"]; ok {
		t.Error("managed elsewhere has no address")
	}
}

func TestHandoffs(t *testing.T) {
	hs := Handoffs(spokeDiagram())
	if len(hs) != 1 || hs[0].Hub != "hub" || hs[0].Spoke != "spoke" || hs[0].Title != "Peering request: vnet-hub-cc → vnet-hpc" {
		t.Fatalf("%+v", hs)
	}
	md := hs[0].Markdown
	for _, want := range []string{
		"| Spoke network | `/subscriptions/" + spokeSu + "/resourceGroups/rg-hpc/providers/Microsoft.Network/virtualNetworks/vnet-hpc` |",
		"| Spoke address space | 10.20.0.0/16 |",
		"| Allow gateway transit | No |",
		`resource_group_name          = "rg-connectivity"`,
		"az network vnet peering create --subscription 11111111-2222-3333-4444-555555555555",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in\n%s", want, md)
		}
	}
	// Without a target subscription the spoke ID has a placeholder.
	d := spokeDiagram()
	d.Metadata.Target = nil
	if md := Handoffs(d)[0].Markdown; !strings.Contains(md, "/subscriptions/<spoke subscription ID>/resourceGroups/rg-hpc/") {
		t.Errorf("placeholder:\n%s", md)
	}
	// A scope written as a resource path still gives a clean ID.
	d.Metadata.Target = &ir.Target{Scope: "/subscriptions/" + spokeSu}
	if md := Handoffs(d)[0].Markdown; !strings.Contains(md, "`/subscriptions/"+spokeSu+"/resourceGroups/rg-hpc/") {
		t.Errorf("path scope:\n%s", md)
	}
}
