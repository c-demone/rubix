package azure

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

// webBehindHub: a web app behind the organisation's hub. snet-app goes out
// through the hub's firewall; snet-direct doesn't.
func webBehindHub() *ir.Diagram {
	d := &ir.Diagram{
		Version: ir.Version,
		Metadata: ir.Metadata{ID: "d", Name: "web", Provider: ir.ProviderAzure, Region: "canadacentral",
			Target: &ir.Target{Scope: spokeSu}},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-web", "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "vnet-web", "", ir.Properties{CIDRBlock: "10.30.0.0/16"}),
			res("app", ir.TypeSubnet, "snet-app", "vnet", ir.Properties{CIDRBlock: "10.30.1.0/24"}),
			res("direct", ir.TypeSubnet, "snet-direct", "vnet", ir.Properties{CIDRBlock: "10.30.2.0/24"}),
			res("rt", ir.TypeRouteTable, "rt-to-hub", "", ir.Properties{Routes: []ir.RouteEntry{
				{Name: "default", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "hub"}}}),
			res("hub", ir.TypeExistingVNet, "hub", "", ir.Properties{ExistingID: hubID, CIDRBlock: "10.0.0.0/16",
				HubFirewallIP: "10.0.1.4", FirewallAllow: []string{"github.com", "10.0.2.5:1433"}}),
			res("lb", ir.TypeLoadBalancer, "lb-web", "app", ir.Properties{LBType: "application", Port: 80, Internal: true}),
			res("vm", ir.TypeVirtualMachine, "vm-web", "app", ir.Properties{Size: "Standard_B1s", OS: "ubuntu-22.04", SSHKey: "ssh-rsa AAAA", EntraLogin: true}),
			res("win", ir.TypeVirtualMachine, "vm-win", "app", ir.Properties{Size: "Standard_B2s", OS: "windows-2022"}),
			res("out", ir.TypeVirtualMachine, "vm-out", "direct", ir.Properties{Size: "Standard_B1s", OS: "debian-12", SSHKey: "ssh-rsa AAAA"}),
			res("st", ir.TypeObjectStorage, "stwebassets", "", ir.Properties{}),
			res("kv", ir.TypeKeyVault, "kv-web", "", ir.Properties{}),
			res("pe", ir.TypePrivateEndpoint, "pe-kv", "app", ir.Properties{PESubresource: "vault"}),
		},
		Edges: []ir.Edge{
			edge("p", "vnet", "hub", ir.RelPeeredWith), edge("r", "app", "rt", ir.RelRoutedBy),
			edge("a", "vm", "st", ir.RelReadsFrom), edge("b", "vm", "kv", ir.RelReadsFrom), edge("c", "pe", "kv", ir.RelPrivateLinkTo),
		},
	}
	for i, r := range d.Resources {
		if r.ContainerID == "" && ir.HasGroup(r.Type) {
			d.Resources[i].ResourceGroup = "rg"
		}
	}
	return d
}

func TestFirewallRequest(t *testing.T) {
	hs := Handoffs(webBehindHub())
	if len(hs) != 1 || hs[0].Title != "Peering and firewall request: vnet-hub-cc → vnet-web" {
		t.Fatalf("%+v", hs)
	}
	md := hs[0].Markdown
	for _, want := range []string{
		"az network vnet peering create", // the peering part is still there
		"through the firewall in **vnet-hub-cc** (`10.0.1.4`)",
		"| `10.30.1.0/24` | `azure.archive.ubuntu.com` | HTTP 80 | Ubuntu updates |",
		"| `10.30.1.0/24` | `pas.windows.net` | HTTPS 443 | Sign in with Microsoft Entra ID |",
		"| `10.30.1.0/24` | FQDN tag `WindowsUpdate` | HTTP 80, HTTPS 443 | Windows updates |",
		"| `10.30.1.0/24` | `azkms.core.windows.net` | TCP 1688 | Windows activation |",
		"| `10.30.1.0/24` | `stwebassets.blob.core.windows.net` | HTTPS 443 | stwebassets |",
		"| `10.30.1.0/24` | `github.com` | HTTPS 443 | Asked for by the application |",
		"| `10.30.1.0/24` | `10.0.2.5` | TCP 1433 | Asked for by the application |",
		"| whoever uses it | `10.30.1.0/24` | TCP 80 | lb-web |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in\n%s", want, md)
		}
	}
	// Not through this firewall: a private endpoint's traffic, and a subnet that isn't routed to it.
	for _, not := range []string{"vault.azure.net", "10.30.2.0/24", "debian"} {
		if strings.Contains(md, not) {
			t.Errorf("%q shouldn't be in\n%s", not, md)
		}
	}

	// Peering is someone else's job, but the firewall rules still have to be asked for.
	d := webBehindHub()
	d.Resources[5].Properties.HubPeering = ir.PeeringManagedElsewhere
	if hs := Handoffs(d); len(hs) != 1 || !strings.HasPrefix(hs[0].Title, "Firewall request") || strings.Contains(hs[0].Markdown, "peering create") {
		t.Errorf("%+v", hs)
	}
	// Nothing goes through it: only the peering is asked for.
	d = webBehindHub()
	d.Edges = append(d.Edges[:1:1], d.Edges[2:]...)
	if hs := Handoffs(d); len(hs) != 1 || strings.Contains(hs[0].Markdown, "Firewall rules") {
		t.Errorf("%+v", hs)
	}
}

// A route names the hub, so it follows its firewall's address.
func TestRouteToHubFirewall(t *testing.T) {
	d := webBehindHub()
	d.Resources = append(d.Resources[:8:8], d.Resources[9:]...) // the Windows VM needs a vault for its password
	if hcl := compile(t, d).Files["main.tf"]; !strings.Contains(hcl, `next_hop_in_ip_address = "10.0.1.4"`) {
		t.Errorf("no hub address in\n%s", hcl)
	}
	d.Resources[5].Properties.HubFirewallIP = "10.0.9.4"
	if hcl := compile(t, d).Files["main.tf"]; !strings.Contains(hcl, `next_hop_in_ip_address = "10.0.9.4"`) {
		t.Error("the route didn't follow the new address")
	}
}

// The hub's shared DNS zones: the endpoint uses them by ID, Rubix makes none,
// and the request asks for what they need.
func TestHubDNS(t *testing.T) {
	const zones = "/subscriptions/99999999-2222-3333-4444-555555555555/resourceGroups/rg-dns"
	const zoneID = zones + "/providers/Microsoft.Network/privateDnsZones/privatelink.vaultcore.azure.net"
	build := func(policy bool, servers ...string) *ir.Diagram {
		d := webBehindHub()
		d.Resources = append(d.Resources[:8:8], d.Resources[9:]...)
		d.Resources[1].Properties.DNSServers = servers
		d.Resources[5].Properties.HubDNSZones = zones + "/"
		d.Resources[5].Properties.HubDNSByPolicy = policy
		d.Resources = append(d.Resources, ir.Resource{ID: "zone", Type: ir.TypePrivateDNSZone, Name: "privatelink.vaultcore.azure.net",
			Provider: ir.ProviderAzure, ResourceGroup: "rg", Properties: ir.Properties{ZoneHub: "hub"}})
		d.Edges = append(d.Edges, edge("z", "pe", "zone", ir.RelRegistersIn))
		return d
	}

	hcl := compile(t, build(false)).Files["main.tf"]
	if !strings.Contains(hcl, `private_dns_zone_ids = ["`+zoneID+`"]`) || strings.Contains(hcl, `resource "azurerm_private_dns_zone"`) {
		t.Errorf("should use the hub's zone and make none:\n%s", hcl)
	}
	md := Handoffs(build(false))[0].Markdown
	for _, want := range []string{"| `" + zoneID + "` | pe-kv |", "Microsoft.Network/privateDnsZones/join/action", "link these zones to **vnet-web**"} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in\n%s", want, md)
		}
	}
	if title := Handoffs(build(false))[0].Title; !strings.HasPrefix(title, "Peering, firewall and DNS request:") {
		t.Error(title)
	}

	// Their Azure Policy registers endpoints: Rubix leaves the registration alone, or the next Plan would undo it.
	hcl = compile(t, build(true)).Files["main.tf"]
	if strings.Contains(hcl, "private_dns_zone_ids") || !strings.Contains(hcl, "ignore_changes = [private_dns_zone_group]") {
		t.Errorf("policy mode:\n%s", hcl)
	}
	if md := Handoffs(build(true, "10.0.2.4"))[0].Markdown; !strings.Contains(md, "confirm your Azure Policy") || !strings.Contains(md, "uses the DNS servers 10.0.2.4") {
		t.Errorf("policy mode:\n%s", md)
	}
}

// A Virtual WAN hub: one connection, held by the hub, and a default route it
// hands out itself.
func TestVirtualHub(t *testing.T) {
	vhub := strings.Replace(hubID, "virtualNetworks", "virtualHubs", 1)
	build := func(mode string) *ir.Diagram {
		d := webBehindHub()
		d.Resources = append(d.Resources[:8:8], d.Resources[9:]...)
		d.Resources[5].Properties = ir.Properties{ExistingID: vhub, CIDRBlock: "10.0.0.0/23", HubPeering: mode, HubSecured: true}
		d.Resources[4].Properties.Routes = []ir.RouteEntry{{Name: "onprem", AddressPrefix: "192.168.0.0/16", NextHopType: ir.NextHopNone}}
		return d
	}

	// The owner connects it: Rubix writes nothing about the hub and needs no rights there.
	f := compile(t, build("")).Files
	for _, not := range []string{"azurerm_virtual_hub", "azurerm_virtual_network_peering", "alias"} {
		if strings.Contains(f["main.tf"]+f["providers.tf"], not) {
			t.Errorf("owner connects: %q shouldn't be written", not)
		}
	}
	hs := Handoffs(build(""))
	if len(hs) != 1 || !strings.HasPrefix(hs[0].Title, "Connection and firewall request:") {
		t.Fatalf("%+v", hs)
	}
	for _, want := range []string{
		`virtual_hub_id            = "` + vhub + `"`, "internet_security_enabled = true",
		"az network vhub connection create --subscription", "--internet-security true",
		"| `10.30.1.0/24` | `azure.archive.ubuntu.com` |", "| `10.30.2.0/24` | `deb.debian.org` |", // every subnet learns the route
	} {
		if !strings.Contains(hs[0].Markdown, want) {
			t.Errorf("missing %q in\n%s", want, hs[0].Markdown)
		}
	}
	if strings.Contains(hs[0].Markdown, `\\`) {
		t.Error("doubled backslash in the CLI command")
	}

	// Rubix connects it, through a provider for the hub's subscription.
	r := compile(t, build(ir.PeeringBoth))
	for _, want := range []string{`resource "azurerm_virtual_hub_connection" "hub_to_vnet_web"`, `data "azurerm_virtual_hub" "hub"`, "internet_security_enabled = true"} {
		if !strings.Contains(r.Files["main.tf"], want) {
			t.Errorf("missing %q", want)
		}
	}
	if !strings.Contains(r.Files["providers.tf"]+r.Files["main.tf"], `alias `) {
		t.Error("no provider for the hub's subscription")
	}
}
