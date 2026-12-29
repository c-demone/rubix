package rules

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/review"
)

// Fixer builds the one-click fix for a finding, or returns nil when there is
// no safe fix. reached is the path a reachable() call found, if the rule
// made one. Fixers are Go because a fix has to understand the diagram; a
// rule in a YAML pack gets one by registering a fixer for its id.
type Fixer func(d *ir.Diagram, ix *graph.Index, r ir.Resource, reached *netmodel.Result) *review.Fix

var fixers = map[string]Fixer{
	"net.ssh-from-internet":      narrowToVNet("SSH"),
	"net.rdp-from-internet":      narrowToVNet("RDP"),
	"net.public-ip-on-compute":   removePublicIP,
	"storage.public-blob-access": blockPublicBlobs,
	"fw.threat-intel-off": func(_ *ir.Diagram, _ *graph.Index, fw ir.Resource, _ *netmodel.Result) *review.Fix {
		return &review.Fix{Label: "Use the default threat intelligence mode for " + fw.Name,
			Ops: []review.Op{{Op: "set", Resource: fw.ID, Path: "properties.azure.threat_intel_mode"}}}
	},
	"identity.reads-without-identity": func(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
		return &review.Fix{Label: "Turn on " + vm.Name + "'s system-assigned identity",
			Ops: []review.Op{{Op: "set", Resource: vm.ID, Path: "properties.azure.identity_type", Value: string(ir.VMIdentitySystemAssigned)}}}
	},
	"kv.subnet-no-endpoint": func(d *ir.Diagram, ix *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
		subnet, ok := ix.Resource(vm.ContainerID)
		if !ok {
			return nil
		}
		eps := append(append([]string{}, subnet.Properties.ServiceEndpoints...), ir.KeyVaultEndpoint)
		return &review.Fix{Label: "Add the Microsoft.KeyVault endpoint to " + subnet.Name,
			Ops: []review.Op{{Op: "set", Resource: subnet.ID, Path: "properties.azure.service_endpoints", Value: eps}}}
	},
	"secrets.password-in-diagram": passwordToVault,
	"vm.entra-login-no-identity": func(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
		return &review.Fix{Label: "Turn on " + vm.Name + "'s own identity",
			Ops: []review.Op{{Op: "set", Resource: vm.ID, Path: "properties.azure.identity_type", Value: string(ir.VMIdentitySystemAssigned)}}}
	},
	"vm.login-role-without-entra": func(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
		ops := []review.Op{{Op: "set", Resource: vm.ID, Path: "properties.azure.entra_login", Value: true}}
		if !ir.HasSystemIdentity(vm) {
			ops = append(ops, review.Op{Op: "set", Resource: vm.ID, Path: "properties.azure.identity_type", Value: string(ir.VMIdentitySystemAssigned)})
		}
		return &review.Fix{Label: "Turn on Entra sign-in for " + vm.Name, Ops: ops}
	},
	"vm.entra-login-firewall": allowEntraSignIn,
	"bas.nsg-rules":           addBastionRules,
	"net.appliance-no-forwarding": func(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
		return &review.Fix{Label: "Turn on IP forwarding for " + vm.Name,
			Ops: []review.Op{{Op: "set", Resource: vm.ID, Path: "properties.ip_forwarding", Value: true}}}
	},
}

// narrowToVNet changes the NSG rule that lets the traffic in so it only
// allows the VM's own VNet. If no rule decided it (a Basic public IP with no
// NSG), it removes the public IP instead.
func narrowToVNet(what string) Fixer {
	return func(d *ir.Diagram, ix *graph.Index, vm ir.Resource, reached *netmodel.Result) *review.Fix {
		if reached == nil {
			return nil
		}
		if reached.DNAT != "" {
			return removeDNAT(ix, reached.Firewall, reached.DNAT)
		}
		dec := reached.Decided
		if dec == nil {
			if vm.Type != ir.TypeVirtualMachine {
				return nil // scale sets have no public IPs to remove
			}
			return removePublicIP(d, ix, vm, reached)
		}
		if dec.Default {
			return nil
		}
		nsg, ok := ix.Resource(dec.NSG)
		if !ok {
			return nil
		}
		space, vnet := vnetSpace(ix, vm)
		if space == "" {
			return nil
		}
		i := 0
		for _, cr := range netmodel.CustomRules(nsg) {
			if cr.Direction != netmodel.Inbound {
				continue
			}
			if cr.Name == dec.Name && cr.Priority == dec.Priority {
				return &review.Fix{
					Label: fmt.Sprintf("Allow %s only from %s (%s) in %s rule %s", what, vnet, space, nsg.Name, dec.Name),
					Ops:   []review.Op{{Op: "set", Resource: nsg.ID, Path: fmt.Sprintf("properties.ingress[%d].cidr", i), Value: space}},
				}
			}
			i++
		}
		return nil
	}
}

// vnetSpace finds the VM's VNet and its first address range, following the
// same links the compiler does: deployed_in or container to the subnet, then
// belongs_to or container to the VNet.
func vnetSpace(ix *graph.Index, vm ir.Resource) (cidr, name string) {
	parent := func(r ir.Resource, rel ir.Relationship, t ir.ResourceType) (ir.Resource, bool) {
		for _, e := range ix.Out(r.ID, rel) {
			if p, ok := ix.Resource(e.Target); ok && p.Type == t {
				return p, true
			}
		}
		p, ok := ix.Resource(r.ContainerID)
		return p, ok && p.Type == t
	}
	snet, ok := parent(vm, ir.RelDeployedIn, ir.TypeSubnet)
	if !ok {
		return "", ""
	}
	vnet, ok := parent(snet, ir.RelBelongsTo, ir.TypeVPC)
	if !ok || vnet.Properties.CIDRBlock == "" {
		return "", ""
	}
	return vnet.Properties.CIDRBlock, vnet.Name
}

// removeDNAT drops the firewall DNAT rule that opens a port to the internet.
func removeDNAT(ix *graph.Index, fwID, rule string) *review.Fix {
	fw, ok := ix.Resource(fwID)
	if !ok {
		return nil
	}
	var keep []ir.FirewallRule
	for _, r := range fw.Properties.FirewallRules {
		if !(r.Kind == ir.FirewallRuleDNAT && r.Name == rule) {
			keep = append(keep, r)
		}
	}
	return &review.Fix{Label: fmt.Sprintf("Remove DNAT rule %s from %s", rule, fw.Name),
		Ops: []review.Op{{Op: "set", Resource: fw.ID, Path: "properties.firewall_rules", Value: keep}}}
}

func removePublicIP(_ *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
	return &review.Fix{
		Label: "Remove the public IP from " + vm.Name,
		Ops: []review.Op{
			{Op: "set", Resource: vm.ID, Path: "properties.public_ip"},
			{Op: "set", Resource: vm.ID, Path: "properties.azure.public_ip_sku"},
		},
	}
}

func blockPublicBlobs(_ *ir.Diagram, _ *graph.Index, st ir.Resource, _ *netmodel.Result) *review.Fix {
	return &review.Fix{
		Label: "Block anonymous access to " + st.Name,
		Ops: []review.Op{
			{Op: "set", Resource: st.ID, Path: "properties.azure.allow_blob_public_access"},
			{Op: "set", Resource: st.ID, Path: "properties.public_access"},
		},
	}
}

// passwordToVault moves a Windows VM's typed-in admin password to a generated
// one kept in the diagram's key vault. Only when there is exactly one vault:
// with several, the user picks.
func passwordToVault(d *ir.Diagram, _ *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
	var vault *ir.Resource
	for i, r := range d.Resources {
		if r.Type == ir.TypeKeyVault {
			if vault != nil {
				return nil
			}
			vault = &d.Resources[i]
		}
	}
	if vault == nil {
		return nil
	}
	return &review.Fix{Label: "Generate " + vm.Name + "'s password and keep it in " + vault.Name,
		Ops: []review.Op{
			{Op: "set", Resource: vm.ID, Path: "properties.credential_vault", Value: vault.ID},
			{Op: "set", Resource: vm.ID, Path: "properties.admin_password"},
		}}
}

// entraRuleName is the firewall application rule the Entra sign-in fix adds.
const entraRuleName = "entra-sign-in"

// allowEntraSignIn adds (or extends) an application rule on the VM's firewall
// that lets the VM's subnet reach the names Entra sign-in needs.
func allowEntraSignIn(d *ir.Diagram, ix *graph.Index, vm ir.Resource, _ *netmodel.Result) *review.Fix {
	fwID, missing := netmodel.Build(d).FirewallBlocks(vm.ID, ir.EntraSignInNames(vm))
	fw, ok := ix.Resource(fwID)
	if !ok || len(missing) == 0 {
		return nil
	}
	subnet, ok := ix.Resource(vm.ContainerID)
	if !ok || subnet.Properties.CIDRBlock == "" {
		return nil
	}
	rules := append([]ir.FirewallRule{}, fw.Properties.FirewallRules...)
	i := -1
	for j, r := range rules {
		if strings.HasPrefix(r.Name, entraRuleName) && r.Kind == ir.FirewallRuleApplication && r.Source == subnet.Properties.CIDRBlock {
			i = j
		}
	}
	if i < 0 {
		name := entraRuleName
		for n := 2; ruleNamed(rules, name); n++ {
			name = fmt.Sprintf("%s-%d", entraRuleName, n)
		}
		rules = append(rules, ir.FirewallRule{Name: name, Kind: ir.FirewallRuleApplication, Protocol: "https",
			Source: subnet.Properties.CIDRBlock})
		i = len(rules) - 1
	}
	r := rules[i]
	r.FQDNs = append(append([]string{}, r.FQDNs...), missing...)
	rules[i] = r
	return &review.Fix{Label: fmt.Sprintf("Allow Entra sign-in from %s through %s", subnet.Name, fw.Name),
		Ops: []review.Op{{Op: "set", Resource: fw.ID, Path: "properties.firewall_rules", Value: rules}}}
}

func ruleNamed(rules []ir.FirewallRule, name string) bool {
	for _, r := range rules {
		if r.Name == name {
			return true
		}
	}
	return false
}

// addBastionRules adds the rules Azure Bastion needs, that its subnet's NSG
// lacks, after the NSG's own rules.
func addBastionRules(_ *ir.Diagram, ix *graph.Index, subnet ir.Resource, _ *netmodel.Result) *review.Fix {
	for _, e := range ix.Out(subnet.ID, ir.RelProtectedBy) {
		nsg, ok := ix.Resource(e.Target)
		if !ok {
			continue
		}
		in, out := ir.BastionNSGMissing(nsg)
		if len(in)+len(out) == 0 {
			return nil
		}
		var ops []review.Op
		if len(in) > 0 {
			ops = append(ops, review.Op{Op: "set", Resource: nsg.ID, Path: "properties.ingress", Value: append(append([]ir.SecurityRule{}, nsg.Properties.IngressRules...), in...)})
		}
		if len(out) > 0 {
			ops = append(ops, review.Op{Op: "set", Resource: nsg.ID, Path: "properties.egress", Value: append(append([]ir.SecurityRule{}, nsg.Properties.EgressRules...), out...)})
		}
		return &review.Fix{Label: fmt.Sprintf("Add the %d rules Azure Bastion needs to %s", len(in)+len(out), nsg.Name), Ops: ops}
	}
	return nil
}
