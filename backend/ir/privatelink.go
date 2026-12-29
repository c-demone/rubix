package ir

import (
	"fmt"
	"regexp"
	"strings"
)

// PrivateDNSZones maps a private endpoint's subresource to the private DNS
// zone Azure resolves it through (Azure public cloud).
var PrivateDNSZones = map[string]string{
	"blob":  "privatelink.blob.core.windows.net",
	"file":  "privatelink.file.core.windows.net",
	"dfs":   "privatelink.dfs.core.windows.net",
	"queue": "privatelink.queue.core.windows.net",
	"table": "privatelink.table.core.windows.net",
	"web":   "privatelink.web.core.windows.net",
	"vault": "privatelink.vaultcore.azure.net",
}

// subresourcesOf lists the subresources each target type offers.
var subresourcesOf = map[ResourceType][]string{
	TypeObjectStorage: {"blob", "file", "dfs", "queue", "table", "web"},
	TypeKeyVault:      {"vault"},
}

var azureResourceID = regexp.MustCompile(`^/subscriptions/[^/]+/resourceGroups/[^/]+/providers/[^/]+/[^/]+/[^/]+$`)

// validatePrivateEndpoints: every endpoint has one target (in the diagram or
// by resource ID) and a subresource that target offers, and any zone it
// registers in is the zone for that subresource.
func (v *validator) validatePrivateEndpoints() {
	byID := map[string]Resource{}
	for _, r := range v.diagram.Resources {
		byID[r.ID] = r
	}
	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		switch r.Type {
		case TypePrivateDNSZone:
			if !strings.Contains(r.Name, ".") || strings.ContainsAny(r.Name, " /") {
				v.resError(prefix, r.ID, "name", "%q isn't a DNS zone name (such as privatelink.blob.core.windows.net)", r.Name)
			}
			continue
		case TypePrivateEndpoint:
		default:
			continue
		}
		p := r.Properties
		var targets []Resource
		var zones []Resource
		for _, e := range v.diagram.Edges {
			if e.Source != r.ID {
				continue
			}
			switch e.Relationship {
			case RelPrivateLinkTo:
				targets = append(targets, byID[e.Target])
			case RelRegistersIn:
				zones = append(zones, byID[e.Target])
			}
		}
		switch {
		case len(targets) > 1:
			v.resError(prefix, r.ID, "edges", "%s connects to %d services; an endpoint reaches one", r.Name, len(targets))
		case len(targets) == 1 && p.PETargetID != "":
			v.resError(prefix, r.ID, "properties.azure.pe_target_id", "%s already connects to %s in the diagram; clear the outside target", r.Name, targets[0].Name)
		case len(targets) == 0 && p.PETargetID == "":
			v.resError(prefix, r.ID, "properties.azure.pe_target_id", "%s has no target: connect it to a storage account or key vault, or give an outside resource ID", r.Name)
		case len(targets) == 0 && !azureResourceID.MatchString(p.PETargetID):
			v.resError(prefix, r.ID, "properties.azure.pe_target_id", "%q isn't an Azure resource ID (/subscriptions/…/resourceGroups/…/providers/…)", p.PETargetID)
		}
		if p.PESubresource == "" {
			v.resError(prefix, r.ID, "properties.azure.pe_subresource", "choose what %s reaches (blob, file, vault, …)", r.Name)
		} else if _, known := PrivateDNSZones[p.PESubresource]; !known {
			v.resError(prefix, r.ID, "properties.azure.pe_subresource", "%q isn't a subresource Rubix knows", p.PESubresource)
		} else if len(targets) == 1 {
			offered := subresourcesOf[targets[0].Type]
			ok := false
			for _, s := range offered {
				ok = ok || s == p.PESubresource
			}
			if !ok {
				v.resError(prefix, r.ID, "properties.azure.pe_subresource", "%s offers %s, not %s", targets[0].Name, strings.Join(offered, ", "), p.PESubresource)
			}
		}
		for _, z := range zones {
			if want := PrivateDNSZones[p.PESubresource]; want != "" && z.Name != want {
				v.resError(prefix, r.ID, "edges", "%s reaches %s, whose names resolve in %s, not %s", r.Name, p.PESubresource, want, z.Name)
			}
		}
	}
}
