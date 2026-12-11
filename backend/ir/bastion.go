package ir

import (
	"fmt"
	"net/netip"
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
			v.resError(prefix, r.ID, "properties.bastion_sku", "SKU must be developer, basic, standard or premium")
		}
		if p.BastionTunneling && !BastionTunnels(bastionSKU(p)) {
			v.resError(prefix, r.ID, "properties.bastion_tunneling", "the native client needs the Standard or Premium SKU")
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
