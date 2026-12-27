package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// dnsMarkdown is the private DNS part of a request: the shared zones the
// spoke's private endpoints use, and what their owner has to do for each. ""
// when the spoke uses none of the hub's.
func (c *compiler) dnsMarkdown(spoke, hub ir.Resource) string {
	var zones []string // IDs, each once
	uses := map[string][]string{}
	for _, r := range c.diagram.Resources {
		s := c.subnetOf(r)
		if r.Type != ir.TypePrivateEndpoint || s == nil || !c.subnetInVNet(*s, spoke.ID) {
			continue
		}
		for _, e := range c.edgesFrom(r.ID) {
			z := c.resourceByID(e.Target)
			if e.Relationship != ir.RelRegistersIn || z == nil {
				continue
			}
			id := ir.HubZoneID(*z, hub)
			if id == "" {
				continue
			}
			if uses[id] == nil {
				zones = append(zones, id)
			}
			uses[id] = append(uses[id], r.Name)
		}
	}
	if len(zones) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## Private DNS\n\nThe spoke's private endpoints use your shared zones:\n\n| Zone | Endpoints |\n|---|---|\n")
	for _, z := range zones {
		fmt.Fprintf(&b, "| `%s` | %s |\n", z, strings.Join(uses[z], ", "))
	}
	b.WriteString("\n")
	if hub.Properties.HubDNSByPolicy {
		b.WriteString("- Please confirm your Azure Policy registers new private endpoints in these zones for the spoke's subscription.\n")
	} else {
		b.WriteString("- Please give the identity that deploys the spoke **Private DNS Zone Contributor** on these zones, or a custom role that includes `Microsoft.Network/privateDnsZones/join/action`, so it can register the endpoints.\n")
	}
	if len(spoke.Properties.DNSServers) == 0 {
		fmt.Fprintf(&b, "- Please link these zones to **%s**, or tell us which DNS servers it should use.\n", spoke.Name)
	} else {
		fmt.Fprintf(&b, "- **%s** uses the DNS servers %s. Please confirm they resolve these zones.\n", spoke.Name, strings.Join(spoke.Properties.DNSServers, ", "))
	}
	return b.String()
}
