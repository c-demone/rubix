package ir

import (
	"fmt"
	"net/netip"
	"strings"
)

// Bastion SKUs, cheapest first.
const (
	BastionDeveloper = "developer" // free, shared; no subnet, no public IP, its own VNet only
	BastionBasic     = "basic"
	BastionStandard  = "standard" // native client, scaling, peered VNets
	BastionPremium   = "premium"  // Standard plus session recording, private-only
)

// BastionTunnels reports whether a SKU offers the native client
// (az network bastion ssh / tunnel): Standard and Premium only.
func BastionTunnels(sku string) bool { return sku == BastionStandard || sku == BastionPremium }

// validateBastions checks what Azure requires around Azure Bastion: one per
// virtual network, in its own subnet named AzureBastionSubnet (at least a
// /26) that holds nothing else. The Developer SKU uses no subnet, so it may
// sit in the virtual network directly.
func (v *validator) validateBastions() {
	byID := map[string]Resource{}
	for _, r := range v.diagram.Resources {
		byID[r.ID] = r
	}
	vnetOf := func(r Resource) string {
		c, ok := byID[r.ContainerID]
		switch {
		case !ok:
			return ""
		case c.Type == TypeVPC:
			return c.ID
		case c.Type == TypeSubnet:
			for _, e := range v.diagram.Edges {
				if e.Source == c.ID && e.Relationship == RelBelongsTo {
					return e.Target
				}
			}
			return c.ContainerID
		}
		return ""
	}
	perVNet := map[string]string{} // vnet id → bastion id
	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		if r.Type != TypeBastion {
			// Nothing else may sit in Bastion's subnet.
			if s, ok := byID[r.ContainerID]; ok && s.Type == TypeSubnet && s.Name == BastionSubnetName {
				v.resError(prefix, r.ID, "container_id", "%s is only for Azure Bastion; move %s to another subnet", BastionSubnetName, r.Name)
			}
			continue
		}
		p := r.Properties
		switch p.BastionSKU {
		case "", BastionDeveloper, BastionBasic, BastionStandard, BastionPremium:
		default:
			v.resError(prefix, r.ID, "properties.azure.bastion_sku", "SKU must be developer, basic, standard or premium")
		}
		if p.BastionTunneling && !BastionTunnels(bastionSKU(p)) {
			v.resError(prefix, r.ID, "properties.azure.bastion_tunneling", "the native client needs the Standard or Premium SKU")
		}
		c, ok := byID[r.ContainerID]
		if ok {
			switch {
			case c.Type == TypeVPC && bastionSKU(p) != BastionDeveloper:
				v.resError(prefix, r.ID, "container_id", "only the Developer SKU sits in the virtual network directly; others go in a subnet named %s", BastionSubnetName)
			case c.Type == TypeSubnet && c.Name != BastionSubnetName:
				v.resError(prefix, r.ID, "container_id", "Azure Bastion must sit in a subnet named %s (this one is %s)", BastionSubnetName, c.Name)
			case c.Type == TypeSubnet && bastionSKU(p) != BastionDeveloper:
				if pf, err := netip.ParsePrefix(c.Properties.CIDRBlock); err == nil && pf.Bits() > 26 {
					v.resError(prefix, r.ID, "container_id", "%s must be at least a /26 (64 addresses)", BastionSubnetName)
				}
			}
		}
		if vn := vnetOf(r); vn != "" {
			if other, taken := perVNet[vn]; taken {
				v.resError(prefix, r.ID, "container_id", "%s already has %s; one Bastion per virtual network", byID[vn].Name, byID[other].Name)
			}
			perVNet[vn] = r.ID
		}
	}
}

// bastionSKU is the SKU with the default (Basic) filled in.
func bastionSKU(p Properties) string {
	if p.BastionSKU == "" {
		return BastionBasic
	}
	return p.BastionSKU
}

// BastionSKUOf is a Bastion's SKU, Basic when unset.
func BastionSKUOf(r Resource) string { return bastionSKU(r.Properties) }

// ServiceTags are the Azure service tags an NSG rule may use for its remote
// address, besides an address range or "*".
var ServiceTags = []string{"Internet", "VirtualNetwork", "AzureLoadBalancer", "GatewayManager", "AzureCloud"}

// IsServiceTag reports whether s names one of ServiceTags (any case).
func IsServiceTag(s string) bool {
	for _, t := range ServiceTags {
		if strings.EqualFold(s, t) {
			return true
		}
	}
	return false
}

// BastionNSGRules are the rules Azure Bastion needs when its subnet has an
// NSG (learn.microsoft.com, "Working with NSG access and Azure Bastion"):
// clients and Azure's control plane in on 443, its data plane between
// instances on 8080 and 5701, and out to the VMs (SSH, RDP), Azure and the
// internet for session information.
var BastionNSGRules = struct{ In, Out []SecurityRule }{
	In: []SecurityRule{
		{Name: "bastion-https-in", Protocol: "tcp", FromPort: 443, ToPort: 443, CIDR: "Internet", Direction: "inbound", Action: "allow"},
		{Name: "bastion-gateway-manager", Protocol: "tcp", FromPort: 443, ToPort: 443, CIDR: "GatewayManager", Direction: "inbound", Action: "allow"},
		{Name: "bastion-load-balancer", Protocol: "tcp", FromPort: 443, ToPort: 443, CIDR: "AzureLoadBalancer", Direction: "inbound", Action: "allow"},
		{Name: "bastion-data-8080-in", Protocol: "tcp", FromPort: 8080, ToPort: 8080, CIDR: "VirtualNetwork", Direction: "inbound", Action: "allow"},
		{Name: "bastion-data-5701-in", Protocol: "tcp", FromPort: 5701, ToPort: 5701, CIDR: "VirtualNetwork", Direction: "inbound", Action: "allow"},
	},
	Out: []SecurityRule{
		{Name: "bastion-ssh-out", Protocol: "tcp", FromPort: 22, ToPort: 22, CIDR: "VirtualNetwork", Direction: "outbound", Action: "allow"},
		{Name: "bastion-rdp-out", Protocol: "tcp", FromPort: 3389, ToPort: 3389, CIDR: "VirtualNetwork", Direction: "outbound", Action: "allow"},
		{Name: "bastion-azure-cloud", Protocol: "tcp", FromPort: 443, ToPort: 443, CIDR: "AzureCloud", Direction: "outbound", Action: "allow"},
		{Name: "bastion-data-8080-out", Protocol: "tcp", FromPort: 8080, ToPort: 8080, CIDR: "VirtualNetwork", Direction: "outbound", Action: "allow"},
		{Name: "bastion-data-5701-out", Protocol: "tcp", FromPort: 5701, ToPort: 5701, CIDR: "VirtualNetwork", Direction: "outbound", Action: "allow"},
		{Name: "bastion-session-info", Protocol: "tcp", FromPort: 80, ToPort: 80, CIDR: "Internet", Direction: "outbound", Action: "allow"},
	},
}

// BastionNSGMissing lists the rules Bastion needs that nsg doesn't allow:
// an allow rule in the same direction for TCP (or any protocol), covering
// the port, from (or to) the same tag or anywhere.
func BastionNSGMissing(nsg Resource) (in, out []SecurityRule) {
	has := func(list []SecurityRule, want SecurityRule) bool {
		for _, r := range list {
			if strings.EqualFold(r.Action, "deny") || (r.Protocol != "tcp" && r.Protocol != "*") {
				continue
			}
			from, to := r.FromPort, r.ToPort
			if from == 0 && to == 0 {
				from, to = 0, 65535
			} else if from == 0 {
				from = to
			}
			addr := strings.EqualFold(r.CIDR, want.CIDR) || r.CIDR == "*" || (want.CIDR == "Internet" && r.CIDR == "0.0.0.0/0")
			if addr && from <= want.ToPort && to >= want.ToPort {
				return true
			}
		}
		return false
	}
	for _, w := range BastionNSGRules.In {
		if !has(nsg.Properties.IngressRules, w) {
			in = append(in, w)
		}
	}
	for _, w := range BastionNSGRules.Out {
		if !has(nsg.Properties.EgressRules, w) {
			out = append(out, w)
		}
	}
	return in, out
}
