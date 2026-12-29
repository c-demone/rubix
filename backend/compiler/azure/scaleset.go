package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	// A scale set's network profile names its NSG and the backend pools of the
	// load balancers that route to it, so those come first.
	register(ir.TypeScaleSet, 62, graph.All(graph.Out(ir.RelProtectedBy), graph.In(ir.RelRoutesTo, "is a backend of"), usesIdentity, needsCredentialVault),
		(*compiler).genScaleSet)
}

// genScaleSet writes an azurerm_linux_virtual_machine_scale_set (or the
// Windows one): identical instances with one network interface each in the
// scale set's subnet. Instances are updated by hand (upgrade_mode Manual) and
// not overprovisioned, which suits HPC pools and schedulers that manage the
// count. Spot pools set priority, eviction policy and a price limit.
func (c *compiler) genScaleSet(r ir.Resource) (string, error) {
	p := r.Properties
	name := tfName(r.Name)
	windows := IsWindows(r)
	kind := "azurerm_linux_virtual_machine_scale_set"
	if windows {
		kind = "azurerm_windows_virtual_machine_scale_set"
	}
	user := strOrDefault(p.AdminUsername, "azureuser")

	var b strings.Builder
	var passwordBlocks string
	fmt.Fprintf(&b, `resource %q %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  sku                 = %q
  instances           = %d
  admin_username      = %q
  overprovision       = false
  upgrade_mode        = "Manual"
`, kind, name, r.Name, c.resolveResourceGroup(r), c.resolveRegion(r), VMSize(r), p.Instances, user)
	if windows {
		// Windows computer names are at most 15 characters, and Azure adds 6.
		prefix := strings.ReplaceAll(r.Name, "-", "")
		if len(prefix) > 9 {
			prefix = prefix[:9]
		}
		expr, blocks := c.adminPassword(r)
		passwordBlocks = blocks
		fmt.Fprintf(&b, "  admin_password       = %s\n  computer_name_prefix = %q\n", expr, prefix)
	}
	if p.Spot {
		eviction := strOrDefault(p.SpotEviction, "Delete")
		price := "-1" // up to the regular price: price never evicts
		if p.SpotMaxPrice > 0 {
			price = fmt.Sprintf("%g", p.SpotMaxPrice)
		}
		fmt.Fprintf(&b, "  priority            = \"Spot\"\n  eviction_policy     = %q\n  max_bid_price       = %s\n", eviction, price)
	}
	if p.EncryptionAtHost {
		b.WriteString("  encryption_at_host_enabled = true\n")
	} else {
		// Off unless asked: it fails to deploy until the subscription registers
		// the Microsoft.Compute/EncryptionAtHost feature.
		b.WriteString("  #checkov:skip=CKV_AZURE_97:encryption at host needs a subscription feature; it's a per-diagram setting\n")
	}
	if !windows && p.AdminPassword == "" {
		b.WriteString("  disable_password_authentication = true\n")
	}
	if p.CustomData != "" {
		fmt.Fprintf(&b, "  custom_data = base64encode(%q)\n", p.CustomData)
	}

	if !windows && p.SSHKey != "" {
		keyExpr := fmt.Sprintf("%q", p.SSHKey)
		if !isPublicKeyText(p.SSHKey) {
			keyExpr = "var." + sshKeyVar
			c.needsSSHKeyVar = true
		}
		fmt.Fprintf(&b, `
  admin_ssh_key {
    username   = %q
    public_key = %s
  }
`, user, keyExpr)
	}

	diskSKU, diskGB := OSDisk(r)
	imageBody, imageExtra := c.imageHCL(r)
	b.WriteString(imageBody)
	fmt.Fprintf(&b, `
  os_disk {
    caching              = "ReadWrite"
    storage_account_type = %q
    disk_size_gb         = %d
  }

  network_interface {
`, diskSKU, diskGB)
	nic := [][2]string{{"name", `"nic"`}, {"primary", "true"}}
	for _, e := range c.edgesFrom(r.ID) {
		if nsg := c.resourceByID(e.Target); e.Relationship == ir.RelProtectedBy && nsg != nil && nsg.Type == ir.TypeSecurityGroup {
			nic = append(nic, [2]string{"network_security_group_id", fmt.Sprintf("azurerm_network_security_group.%s.id", tfName(nsg.Name))})
			break // one NSG per network interface; more is a Review error
		}
	}
	if p.AcceleratedNetworking {
		nic = append(nic, [2]string{"enable_accelerated_networking", "true"})
	}
	b.WriteString(attrs("    ", nic))
	var pools []string
	for _, e := range c.edgesTo(r.ID) {
		if lb := c.resourceByID(e.Source); e.Relationship == ir.RelRoutesTo && lb != nil && lb.Type == ir.TypeLoadBalancer {
			pools = append(pools, fmt.Sprintf("azurerm_lb_backend_address_pool.%s_pool.id", tfName(lb.Name)))
		}
	}
	fmt.Fprintf(&b, `
    ip_configuration {
      name      = "internal"
      primary   = true
      subnet_id = %s
`, c.resolveSubnetRef(r))
	if len(pools) > 0 {
		fmt.Fprintf(&b, "\n      load_balancer_backend_address_pool_ids = [%s]\n", strings.Join(pools, ", "))
	}
	b.WriteString("    }\n  }\n")

	b.WriteString(c.identityBlock(r, "  "))
	if p.EntraLogin {
		// The same extension as a VM's, on every instance. Azure needs the
		// scale set's system-assigned identity for it (Review checks).
		ext, version := "AADSSHLoginForLinux", "1.0"
		if windows {
			ext, version = "AADLoginForWindows", "2.0"
		}
		fmt.Fprintf(&b, `
  extension {
    name                       = %q
    publisher                  = "Microsoft.Azure.ActiveDirectory"
    type                       = %q
    type_handler_version       = %q
    auto_upgrade_minor_version = true
  }
`, ext, ext, version)
	}
	b.WriteString("\n  tags = local.common_tags\n}\n")
	b.WriteString(passwordBlocks)
	b.WriteString(imageExtra)
	return b.String(), nil
}

// lbNeeds: a load balancer's VM backends are joined to its pool by
// association resources it writes, so those VMs come first. Scale sets name
// the pool themselves and come after the load balancer instead.
func lbNeeds(r ir.Resource, ix *graph.Index) []graph.Dep {
	var out []graph.Dep
	for _, e := range ix.Out(r.ID, ir.RelRoutesTo) {
		if t, ok := ix.Resource(e.Target); ok && t.Type == ir.TypeVirtualMachine {
			out = append(out, graph.Dep{On: e.Target, Why: "routes to"})
		}
	}
	return out
}

// attrs writes "key = value" lines aligned the way terraform fmt would.
func attrs(indent string, kv [][2]string) string {
	w := 0
	for _, x := range kv {
		w = max(w, len(x[0]))
	}
	var b strings.Builder
	for _, x := range kv {
		fmt.Fprintf(&b, "%s%-*s = %s\n", indent, w, x[0], x[1])
	}
	return b.String()
}

// SpotFallbackSize is what a Spot pool on a size that can't run as Spot is
// offered instead: the smallest general-purpose size that can.
const SpotFallbackSize = "Standard_D2s_v5"

// spotSizes: Azure doesn't sell burstable (B-series) sizes as Spot, so a
// Spot pool on one fails at deploy time.
func spotSizes(d *ir.Diagram) []ir.Issue {
	var out []ir.Issue
	for _, r := range d.Resources {
		if r.Type != ir.TypeScaleSet || !r.Properties.Spot {
			continue
		}
		size := VMSize(r)
		if !strings.HasPrefix(strings.ToLower(size), "standard_b") {
			continue
		}
		out = append(out, ir.Issue{Rule: "compute.spot-burstable", Resource: r.ID, Field: "properties.azure.size",
			Message: fmt.Sprintf("%s: %s is a burstable (B-series) size, which Azure doesn't offer as Spot", r.Name, size)})
	}
	return out
}
