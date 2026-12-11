package ir

import "testing"

// withEndpoint adds a storage account, a blob endpoint to it in subnet-1, and
// the blob zone linked to vnet-1.
func withEndpoint(d Diagram, p Properties) Diagram {
	d.Resources = append(d.Resources,
		Resource{ID: "st", Type: TypeObjectStorage, Name: "stdata", Provider: ProviderAzure, ContainerID: "rg-1"},
		Resource{ID: "pe", Type: TypePrivateEndpoint, Name: "pe-stdata-blob", Provider: ProviderAzure, ContainerID: "subnet-1", Properties: p},
		Resource{ID: "zone", Type: TypePrivateDNSZone, Name: PrivateDNSZones["blob"], Provider: ProviderAzure, ContainerID: "rg-1"})
	d.Edges = append(d.Edges,
		Edge{ID: "e-st", Source: "st", Target: "rg-1", Relationship: RelBelongsTo},
		Edge{ID: "e-pe", Source: "pe", Target: "subnet-1", Relationship: RelDeployedIn},
		Edge{ID: "e-zone", Source: "zone", Target: "rg-1", Relationship: RelBelongsTo},
		Edge{ID: "e-link", Source: "pe", Target: "st", Relationship: RelPrivateLinkTo},
		Edge{ID: "e-dns", Source: "pe", Target: "zone", Relationship: RelRegistersIn},
		Edge{ID: "e-vnet", Source: "zone", Target: "vnet-1", Relationship: RelLinkedTo})
	return d
}

func TestPrivateEndpoint(t *testing.T) {
	assertValid(t, withEndpoint(validDiagram(), Properties{PESubresource: "blob"}))

	assertInvalid(t, withEndpoint(validDiagram(), Properties{PESubresource: "vault"}), "stdata offers blob, file, dfs, queue, table, web, not vault")
	assertInvalid(t, withEndpoint(validDiagram(), Properties{}), "choose what pe-stdata-blob reaches")
	assertInvalid(t, withEndpoint(validDiagram(), Properties{PESubresource: "file"}), "whose names resolve in privatelink.file.core.windows.net")
	assertInvalid(t, withEndpoint(validDiagram(), Properties{PESubresource: "blob", PETargetID: "/subscriptions/x/resourceGroups/y/providers/Microsoft.Storage/storageAccounts/z"}),
		"clear the outside target")

	// No target at all, then an outside one.
	d := withEndpoint(validDiagram(), Properties{PESubresource: "blob"})
	var kept []Edge
	for _, e := range d.Edges {
		if e.Relationship != RelPrivateLinkTo {
			kept = append(kept, e)
		}
	}
	d.Edges = kept
	assertInvalid(t, d, "has no target")
	for i := range d.Resources {
		if d.Resources[i].ID == "pe" {
			d.Resources[i].Properties.PETargetID = "stshared"
		}
	}
	assertInvalid(t, d, "isn't an Azure resource ID")
	for i := range d.Resources {
		if d.Resources[i].ID == "pe" {
			d.Resources[i].Properties.PETargetID = "/subscriptions/0000/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/stshared"
		}
	}
	assertValid(t, d)
}
