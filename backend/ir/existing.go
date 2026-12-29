package ir

import (
	"errors"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// Peering modes for an existing VNet (properties.azure.hub_peering).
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

var vnetID = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/resourceGroups/([-\w._()]+)/providers/Microsoft\.Network/(virtualNetworks|virtualHubs)/([-\w._]+)$`)

// VNetID is the parts of an existing network's Azure resource ID: a virtual
// network, or a Virtual WAN hub, which spokes join by one connection the hub
// holds instead of a peering with two sides.
type VNetID struct {
	Subscription, ResourceGroup, Name string
	VirtualHub                        bool
}

// ParseVNetID splits a virtual network's or Virtual WAN hub's Azure resource ID.
func ParseVNetID(id string) (VNetID, bool) {
	m := vnetID.FindStringSubmatch(strings.TrimSpace(id))
	if m == nil {
		return VNetID{}, false
	}
	return VNetID{Subscription: strings.ToLower(m[1]), ResourceGroup: m[2], Name: m[4], VirtualHub: strings.EqualFold(m[3], "virtualHubs")}, true
}

// IsVirtualHub says whether an existing network is a Virtual WAN hub.
func IsVirtualHub(p Properties) bool {
	id, ok := ParseVNetID(p.ExistingID)
	return ok && id.VirtualHub
}

// inSpaces says whether an address is in a network's address spaces.
func inSpaces(a netip.Addr, p Properties) bool {
	for _, c := range append([]string{p.CIDRBlock}, p.AdditionalCIDRs...) {
		if n, err := netip.ParsePrefix(c); err == nil && n.Contains(a) {
			return true
		}
	}
	return false
}

// ParseAllow reads one firewall_allow entry: a domain (HTTPS, port 443), or a
// domain, address or range with a port.
func ParseAllow(s string) (host string, port int, err error) {
	host, port = strings.TrimSpace(s), 443
	if i := strings.LastIndex(host, ":"); i >= 0 {
		n, e := strconv.Atoi(host[i+1:])
		if e != nil || n < 1 || n > 65535 {
			return "", 0, errors.New("needs a port from 1 to 65535 after the colon")
		}
		host, port = host[:i], n
	}
	if _, e := netip.ParseAddr(host); e == nil {
		return host, port, nil
	}
	if _, e := netip.ParsePrefix(host); e == nil {
		return host, port, nil
	}
	if !validFQDN(host) {
		return "", 0, errors.New("isn't a domain like github.com or an address like 10.0.2.5:1433 (leave out https://)")
	}
	return host, port, nil
}

var groupID = regexp.MustCompile(`(?i)^/subscriptions/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})/resourceGroups/([-\w._()]+)/?$`)

// ParseGroupID checks a resource group's Azure ID and returns it without a
// trailing slash.
func ParseGroupID(id string) (string, bool) {
	id = strings.TrimSpace(id)
	if !groupID.MatchString(id) {
		return "", false
	}
	return strings.TrimSuffix(id, "/"), true
}

// HubZoneID is the Azure ID of a private DNS zone the hub's owner has, "" when
// the zone isn't theirs.
func HubZoneID(zone, hub Resource) string {
	rg, ok := ParseGroupID(hub.Properties.HubDNSZones)
	if zone.Properties.ZoneHub == "" || zone.Properties.ZoneHub != hub.ID || !ok {
		return ""
	}
	return rg + "/providers/Microsoft.Network/privateDnsZones/" + zone.Name
}
