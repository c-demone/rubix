package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	// A zone's links name the virtual networks it serves.
	register(ir.TypePrivateDNSZone, 35, graph.Out(ir.RelLinkedTo), plain((*compiler).genPrivateDNSZone))
	// An endpoint needs its target and the zone it registers in.
	register(ir.TypePrivateEndpoint, 90, graph.All(graph.Out(ir.RelPrivateLinkTo), graph.Out(ir.RelRegistersIn)),
		plain((*compiler).genPrivateEndpoint))
}

// genPrivateDNSZone writes a private DNS zone and a link to each virtual
// network that resolves names through it. Links don't register VMs' names:
// privatelink zones only hold endpoints, which register through their group.
func (c *compiler) genPrivateDNSZone(r ir.Resource) string {
	if r.Properties.ZoneHub != "" {
		return fmt.Sprintf("# %s: the organisation's own zone. Rubix uses it and never changes it.\n", r.Name)
	}
	n := tfName(r.Name)
	rg := c.resolveResourceGroup(r)
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_private_dns_zone" %q {
  name                = %q
  resource_group_name = %s

  tags = local.common_tags
}
`, n, r.Name, rg)
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship != ir.RelLinkedTo {
			continue
		}
		v := c.resourceByID(e.Target)
		if v == nil || v.Type != ir.TypeVPC {
			continue
		}
		vn := tfName(v.Name)
		fmt.Fprintf(&b, `
resource "azurerm_private_dns_zone_virtual_network_link" "%s_%s" {
  name                  = "%s-link"
  resource_group_name   = %s
  private_dns_zone_name = azurerm_private_dns_zone.%s.name
  virtual_network_id    = azurerm_virtual_network.%s.id
  registration_enabled  = false

  tags = local.common_tags
}
`, n, vn, v.Name, rg, n, vn)
	}
	return b.String()
}

// genPrivateEndpoint writes a private endpoint to its target (in the diagram
// or by resource ID) and, when it registers in zones, their DNS zone group.
func (c *compiler) genPrivateEndpoint(r ir.Resource) string {
	n := tfName(r.Name)
	p := r.Properties
	target := fmt.Sprintf("%q", p.PETargetID)
	var zones []string
	byPolicy := false // the organisation's Azure Policy adds the zone group
	for _, e := range c.edgesFrom(r.ID) {
		t := c.resourceByID(e.Target)
		if t == nil {
			continue
		}
		switch e.Relationship {
		case ir.RelPrivateLinkTo:
			switch t.Type {
			case ir.TypeObjectStorage:
				target = "azurerm_storage_account." + tfName(t.Name) + ".id"
			case ir.TypeKeyVault:
				target = "azurerm_key_vault." + tfName(t.Name) + ".id"
			}
		case ir.RelRegistersIn:
			if hub := c.resourceByID(t.Properties.ZoneHub); hub != nil {
				if hub.Properties.HubDNSByPolicy {
					byPolicy = true
				} else if id := ir.HubZoneID(*t, *hub); id != "" {
					zones = append(zones, fmt.Sprintf("%q", id))
				}
				continue
			}
			zones = append(zones, "azurerm_private_dns_zone."+tfName(t.Name)+".id")
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_private_endpoint" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  subnet_id           = %s

  private_service_connection {
    name                           = "%s-connection"
    private_connection_resource_id = %s
    subresource_names              = [%q]
    is_manual_connection           = false
  }
`, n, r.Name, c.resolveResourceGroup(r), c.resolveRegion(r), c.resolveSubnetRef(r), r.Name, target, p.PESubresource)
	if len(zones) > 0 {
		fmt.Fprintf(&b, `
  private_dns_zone_group {
    name                 = "default"
    private_dns_zone_ids = [%s]
  }
`, strings.Join(zones, ", "))
	}
	b.WriteString("\n  tags = local.common_tags\n")
	if byPolicy {
		b.WriteString(`
  # The organisation's Azure Policy registers the endpoint in its shared zone.
  lifecycle {
    ignore_changes = [private_dns_zone_group]
  }
`)
	}
	b.WriteString("}\n")
	return b.String()
}
