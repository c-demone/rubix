package ir

import (
	"regexp"
	"strings"
)

// Peering modes for an existing VNet (properties.hub_peering).
const (
	// PeeringSpokeOnly: Rubix creates the spoke's half of the peering; the
	// owner of the existing VNet creates theirs from Rubix's hand-off.
	PeeringSpokeOnly = "spoke_only"
	// PeeringBoth: Rubix creates both halves (the deploying identity needs
	// peer rights on the existing VNet).
	PeeringBoth = "both"
	// PeeringManagedElsewhere: something else (Azure Virtual Network Manager,
	// a subscription-vending pipeline) creates the peering; Rubix only models it.
	PeeringManagedElsewhere = "managed_elsewhere"
)

// HubPeering is an existing VNet's peering mode, spoke only by default.
func HubPeering(p Properties) string {
	if p.HubPeering == "" {
		return PeeringSpokeOnly
	}
	return p.HubPeering
}

// PeeringConnected reports whether peerings with this existing VNet carry
// traffic: Azure connects a peering only when both halves exist.
func PeeringConnected(p Properties) bool {
	m := HubPeering(p)
	return m != PeeringSpokeOnly || p.HubSideReady
}

var vnetID = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/resourceGroups/([-\w._()]+)/providers/Microsoft\.Network/virtualNetworks/([-\w._]+)$`)

// VNetID is the parts of a virtual network's Azure resource ID.
type VNetID struct{ Subscription, ResourceGroup, Name string }

// ParseVNetID splits a virtual network's Azure resource ID.
func ParseVNetID(id string) (VNetID, bool) {
	m := vnetID.FindStringSubmatch(strings.TrimSpace(id))
	if m == nil {
		return VNetID{}, false
	}
	return VNetID{Subscription: strings.ToLower(m[1]), ResourceGroup: m[2], Name: m[3]}, true
}
