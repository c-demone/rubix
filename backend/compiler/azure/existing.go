package azure

import (
	"fmt"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Existing virtual networks belong to someone else (usually the organisation's
// hub). Rubix reads them with a data block, through a provider for their
// subscription, and writes peerings to them as their hub_peering asks:
//
//	spoke_only         the spoke's half; the owner creates theirs from Handoffs
//	both               both halves; the hub's through its subscription's provider
//	managed_elsewhere  nothing: no data block, no peering, no provider
//
// Rubix never creates, changes or destroys the existing VNet itself.

func init() {
	register(ir.TypeExistingVNet, 15, nil, plain((*compiler).genExistingVNet))
}

// existingVNet reads the network so Plan fails early, with a clear error, when
// it doesn't exist or the signed-in identity can't read it.
func (c *compiler) genExistingVNet(r ir.Resource) string {
	id, ok := ir.ParseVNetID(r.Properties.ExistingID)
	if !ok || ir.HubPeering(r.Properties) == ir.PeeringManagedElsewhere {
		return fmt.Sprintf("# %s: existing network %s, peered by someone else; nothing to read or create.\n", r.Name, r.Properties.ExistingID)
	}
	return fmt.Sprintf(`# Existing network: Rubix reads it and never changes it.
data "azurerm_virtual_network" %q {
  provider            = azurerm.%s
  name                = %q
  resource_group_name = %q
}
`, tfName(r.Name), providerAlias(id.Subscription), id.Name, id.ResourceGroup)
}

// providerAlias names the provider for another subscription, sub_<first 8>.
func providerAlias(subscription string) string {
	return "sub_" + strings.ReplaceAll(subscription, "-", "")[:8]
}

// existingSubscriptions are the subscriptions Rubix reads existing VNets from,
// sorted, each once.
func (c *compiler) existingSubscriptions() []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range c.diagram.Resources {
		if r.Type != ir.TypeExistingVNet || ir.HubPeering(r.Properties) == ir.PeeringManagedElsewhere {
			continue
		}
		if id, ok := ir.ParseVNetID(r.Properties.ExistingID); ok && !seen[id.Subscription] {
			seen[id.Subscription] = true
			out = append(out, id.Subscription)
		}
	}
	sort.Strings(out)
	return out
}

// subscriptionProviders writes one aliased provider per subscription that
// holds an existing VNet. It signs in the same way as the default provider (the
// same ARM_* credentials) and skips resource provider registration: the
// identity usually has only read and peer rights there.
func (c *compiler) subscriptionProviders() string {
	var b strings.Builder
	for _, s := range c.existingSubscriptions() {
		fmt.Fprintf(&b, `
# Existing networks in subscription %s.
provider "azurerm" {
  alias                           = %q
  subscription_id                 = %q
  resource_provider_registrations = "none"
  features {}
}
`, s, providerAlias(s), s)
	}
	return b.String()
}

// hubPeerings lists (spoke, existing) pairs in edge order: a VNet in the
// diagram peered with an existing one.
func (c *compiler) hubPeerings() [][2]ir.Resource {
	var out [][2]ir.Resource
	for _, e := range c.diagram.Edges {
		if e.Relationship != ir.RelPeeredWith {
			continue
		}
		a, b := c.resourceByID(e.Source), c.resourceByID(e.Target)
		if a == nil || b == nil {
			continue
		}
		if a.Type == ir.TypeExistingVNet {
			a, b = b, a
		}
		if a.Type == ir.TypeVPC && b.Type == ir.TypeExistingVNet {
			out = append(out, [2]ir.Resource{*a, *b})
		}
	}
	return out
}

// genHubPeering writes the halves of a spoke ↔ existing peering that Rubix owns.
func (c *compiler) genHubPeering(spoke, hub ir.Resource) string {
	mode := ir.HubPeering(hub.Properties)
	id, ok := ir.ParseVNetID(hub.Properties.ExistingID)
	if mode == ir.PeeringManagedElsewhere || !ok {
		return ""
	}
	s, h := tfName(spoke.Name), tfName(hub.Name)
	gw := hub.Properties.UseRemoteGateways
	var b strings.Builder
	// Both halves: the hub's first. A spoke using the hub's gateway needs the
	// hub side, with gateway transit, to exist before its own side.
	after := ""
	if mode == ir.PeeringBoth {
		fmt.Fprintf(&b, `resource "azurerm_virtual_network_peering" "%s_to_%s" {
  provider                     = azurerm.%s
  name                         = %q
  resource_group_name          = %q
  virtual_network_name         = %q
  remote_virtual_network_id    = azurerm_virtual_network.%s.id
  allow_virtual_network_access = true
  allow_forwarded_traffic      = true
  allow_gateway_transit        = %t
  use_remote_gateways          = false
}

`, h, s, providerAlias(id.Subscription), "peer-"+id.Name+"-to-"+spoke.Name, id.ResourceGroup, id.Name, s, gw)
		if gw {
			after = fmt.Sprintf("\n  depends_on = [azurerm_virtual_network_peering.%s_to_%s]\n", h, s)
		}
	}
	fmt.Fprintf(&b, `resource "azurerm_virtual_network_peering" "%s_to_%s" {
  name                         = %q
  resource_group_name          = %s
  virtual_network_name         = azurerm_virtual_network.%s.name
  remote_virtual_network_id    = data.azurerm_virtual_network.%s.id
  allow_virtual_network_access = true
  allow_forwarded_traffic      = true
  allow_gateway_transit        = false
  use_remote_gateways          = %t
%s}
`, s, h, "peer-"+spoke.Name+"-to-"+id.Name, c.resolveResourceGroup(spoke), s, h, gw, after)
	return b.String()
}

// resourceGroupName is the Azure name of the resource group r is in, or "".
func (c *compiler) resourceGroupName(r ir.Resource) string {
	if rg := c.resourceGroupOf(r); rg != nil {
		return rg.Name
	}
	return ""
}

// Handoff is what the owner of an existing VNet has to do for a spoke: create
// their half of a spoke-only peering, and allow its traffic in their firewall.
type Handoff struct {
	Hub      string `json:"hub"`   // existing VNet's diagram id
	Spoke    string `json:"spoke"` // spoke VNet's diagram id
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
}

// Handoffs lists one request per spoke, for the platform team's ticket: for a
// spoke-only peering the values they need and the Terraform and CLI for their
// side, and the firewall rules when the spoke sends its traffic through them.
func Handoffs(d *ir.Diagram) []Handoff {
	c := &compiler{diagram: *d, edges: buildEdgeIndex(d.Edges)}
	// The app fills Target.Scope from the selected connection when the
	// diagram hasn't been deployed yet, so this placeholder is a last resort.
	sub := "<spoke subscription ID>"
	if t := d.Metadata.Target; t != nil && t.Scope != "" {
		sub = strings.TrimPrefix(strings.Trim(t.Scope, "/"), "subscriptions/")
	}
	var out []Handoff
	for _, p := range c.hubPeerings() {
		spoke, hub := p[0], p[1]
		id, ok := ir.ParseVNetID(hub.Properties.ExistingID)
		if !ok {
			continue
		}
		allowOut, allowIn := c.firewallRequest(spoke, hub)
		firewall := firewallMarkdown(hub, id.Name, allowOut, allowIn)
		dns := c.dnsMarkdown(spoke, hub)
		peering := ir.HubPeering(hub.Properties) == ir.PeeringSpokeOnly
		if !peering && firewall == "" && dns == "" {
			continue
		}
		rg := c.resourceGroupName(spoke)
		if rg == "" {
			rg = "<spoke resource group>"
		}
		spokeID := fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s", sub, rg, spoke.Name)
		spaces := strings.Join(append([]string{spoke.Properties.CIDRBlock}, spoke.Properties.AdditionalCIDRs...), ", ")
		gw := hub.Properties.UseRemoteGateways
		yesNo := map[bool]string{true: "Yes", false: "No"}
		name := "peer-" + id.Name + "-to-" + spoke.Name
		parts := []string{}
		if peering {
			parts = append(parts, "peering")
		}
		if firewall != "" {
			parts = append(parts, "firewall")
		}
		if dns != "" {
			parts = append(parts, "DNS")
		}
		what := parts[0]
		if n := len(parts); n > 1 {
			what = strings.Join(parts[:n-1], ", ") + " and " + parts[n-1]
		}
		what = strings.ToUpper(what[:1]) + what[1:]
		title := fmt.Sprintf("%s request: %s → %s", what, id.Name, spoke.Name)
		var b strings.Builder
		if !peering {
			fmt.Fprintf(&b, "# %s\n\n| | |\n|---|---|\n| Spoke network | `%s` |\n| Spoke address space | %s |\n%s%s", title, spokeID, spaces, firewall, dns)
			out = append(out, Handoff{Hub: hub.ID, Spoke: spoke.ID, Title: title, Markdown: b.String()})
			continue
		}
		fmt.Fprintf(&b, "# %s\n\n", title)
		fmt.Fprintf(&b, "Please create the hub side of a peering between **%s** and a new spoke network, **%s**. "+
			"The spoke side is created with the spoke; Azure connects the two once both sides exist.\n\n", id.Name, spoke.Name)
		b.WriteString("| | |\n|---|---|\n")
		fmt.Fprintf(&b, "| Hub network | `%s` |\n", hub.Properties.ExistingID)
		fmt.Fprintf(&b, "| Spoke network | `%s` |\n", spokeID)
		fmt.Fprintf(&b, "| Spoke address space | %s |\n", spaces)
		fmt.Fprintf(&b, "| Allow forwarded traffic | Yes (traffic routed through the hub firewall) |\n")
		fmt.Fprintf(&b, "| Allow gateway transit | %s |\n", yesNo[gw])
		if gw {
			b.WriteString("\nThe spoke uses the hub's VPN/ExpressRoute gateway, so the hub side needs gateway transit allowed.\n")
		}
		fmt.Fprintf(&b, "\nTerraform for the hub side:\n\n```hcl\nresource \"azurerm_virtual_network_peering\" %q {\n", tfName(name))
		fmt.Fprintf(&b, "  name                         = %q\n", name)
		fmt.Fprintf(&b, "  resource_group_name          = %q\n", id.ResourceGroup)
		fmt.Fprintf(&b, "  virtual_network_name         = %q\n", id.Name)
		fmt.Fprintf(&b, "  remote_virtual_network_id    = %q\n", spokeID)
		b.WriteString("  allow_virtual_network_access = true\n  allow_forwarded_traffic      = true\n")
		fmt.Fprintf(&b, "  allow_gateway_transit        = %t\n}\n```\n", gw)
		fmt.Fprintf(&b, "\nOr with the Azure CLI:\n\n```sh\naz network vnet peering create --subscription %s \\\n"+
			"  --resource-group %s --vnet-name %s --name %s \\\n  --remote-vnet %s \\\n  --allow-vnet-access --allow-forwarded-traffic",
			id.Subscription, id.ResourceGroup, id.Name, name, spokeID)
		if gw {
			b.WriteString(" --allow-gateway-transit")
		}
		b.WriteString("\n```\n")
		b.WriteString(firewall + dns)
		out = append(out, Handoff{Hub: hub.ID, Spoke: spoke.ID, Title: title, Markdown: b.String()})
	}
	return out
}
