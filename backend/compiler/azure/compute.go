package azure

import (
	"fmt"
	"strings"

	base "github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	// The NIC's NSG association uses the NSG the VM is protected by.
	register(ir.TypeVirtualMachine, 60, graph.All(graph.Out(ir.RelProtectedBy), usesIdentity, needsCredentialVault), (*compiler).genVirtualMachine)
}

// vmSizeMap maps abstract t-shirt sizes to Azure VM SKUs.
// Power users can override via resource.ProviderOverride["size"].
var vmSizeMap = map[ir.VMSize]string{
	ir.VMSizeTiny:   "Standard_B1ls",
	ir.VMSizeSmall:  "Standard_B1s",
	ir.VMSizeMedium: "Standard_B2s",
	ir.VMSizeLarge:  "Standard_B4ms",
	ir.VMSizeXLarge: "Standard_B8ms",
}

// osImageMap maps abstract OS names to Azure image references.
// publisher / offer / sku / version
type azureImage struct {
	Publisher string
	Offer     string
	SKU       string
	Version   string
}

var osImageMap = map[string]azureImage{
	"ubuntu-22.04": {
		Publisher: "Canonical",
		Offer:     "0001-com-ubuntu-server-jammy",
		SKU:       "22_04-lts-gen2",
		Version:   "latest",
	},
	"ubuntu-20.04": {
		Publisher: "Canonical",
		Offer:     "0001-com-ubuntu-server-focal",
		SKU:       "20_04-lts-gen2",
		Version:   "latest",
	},
	"debian-12": {
		Publisher: "Debian",
		Offer:     "debian-12",
		SKU:       "12-gen2",
		Version:   "latest",
	},
	"windows-2022": {
		Publisher: "MicrosoftWindowsServer",
		Offer:     "WindowsServer",
		SKU:       "2022-datacenter-azure-edition",
		Version:   "latest",
	},
	"windows-2019": {
		Publisher: "MicrosoftWindowsServer",
		Offer:     "WindowsServer",
		SKU:       "2019-datacenter-gensecond",
		Version:   "latest",
	},
	"rhel-9": {
		Publisher: "RedHat",
		Offer:     "RHEL",
		SKU:       "9-lvm-gen2",
		Version:   "latest",
	},
}

// VMSize is the Azure size a VM is deployed with: provider_override.size if
// set, else the size its t-shirt size maps to, else Standard_B1s. Cost
// estimates use it too, so they price what is deployed.
func VMSize(r ir.Resource) string {
	if override, ok := r.ProviderOverride["size"].(string); ok && override != "" {
		return override
	}
	if s := vmSizeMap[r.Properties.Size]; s != "" {
		return s
	}
	return "Standard_B1s" // safe default
}

// IsWindows says whether a VM runs Windows (a windows-* image).
func IsWindows(r ir.Resource) bool { return ir.IsWindowsOS(r.Properties.OS) }

// OSDisk is the OS disk's storage SKU and size in GB (Premium_LRS, 30 GB by default).
func OSDisk(r ir.Resource) (sku string, sizeGB int) {
	sku, sizeGB = string(r.Properties.RootVolumeSKU), r.Properties.RootVolumeGB
	if sku == "" {
		sku = "Premium_LRS"
	}
	if sizeGB == 0 {
		sizeGB = 30
	}
	return sku, sizeGB
}

// genVirtualMachine generates azurerm_linux_virtual_machine or
// azurerm_windows_virtual_machine HCL from a compute.virtual_machine resource.
func (c *compiler) genVirtualMachine(r ir.Resource) (string, error) {
	p := r.Properties
	name := tfName(r.Name)

	vmSize := VMSize(r)

	// Resolve OS image
	image, ok := osImageMap[p.OS]
	if !ok {
		// Unknown OS — use Ubuntu 22.04 as safe default and warn
		image = osImageMap["ubuntu-22.04"]
	}

	// Determine resource group from belongs_to or container_id
	rgName := c.resolveResourceGroup(r)

	// Determine subnet from deployed_in edge
	subnetRef := c.resolveSubnetRef(r)

	// Determine if Windows (affects resource type + auth block)
	isWindows := IsWindows(r)

	resourceType := "azurerm_linux_virtual_machine"
	if isWindows {
		resourceType = "azurerm_windows_virtual_machine"
	}

	var b strings.Builder

	fmt.Fprintf(&b, `resource %q %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  size                = %q
`, resourceType, name, r.Name, rgName, c.resolveRegion(r), vmSize)

	// Admin credentials
	fmt.Fprintf(&b, "  admin_username = %q\n", strOrDefault(p.AdminUsername, "azureuser"))

	var passwordBlocks string
	if isWindows {
		var expr string
		expr, passwordBlocks = c.adminPassword(r)
		fmt.Fprintf(&b, "  admin_password = %s\n", expr)
	}

	// Network interface
	fmt.Fprintf(&b, `
  network_interface_ids = [
    azurerm_network_interface.%s_nic.id,
  ]
`, name)

	// OS disk
	rootSKU, rootSizeGB := OSDisk(r)
	fmt.Fprintf(&b, `
  os_disk {
    caching              = "ReadWrite"
    storage_account_type = %q
    disk_size_gb         = %d
  }
`, rootSKU, rootSizeGB)

	// Source image
	fmt.Fprintf(&b, `
  source_image_reference {
    publisher = %q
    offer     = %q
    sku       = %q
    version   = %q
  }
`, image.Publisher, image.Offer, image.SKU, image.Version)

	// SSH key (Linux only). ssh_key holds the public key text. Anything else
	// (empty, a template placeholder) defers to a Terraform variable that the
	// deploy pipeline supplies as TF_VAR_admin_ssh_public_key.
	if !isWindows && p.SSHKey != "" {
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
`, strOrDefault(p.AdminUsername, "azureuser"), keyExpr)
	}

	// Optional properties
	if p.AvailabilityZone != "" {
		fmt.Fprintf(&b, "  zone = %q\n", p.AvailabilityZone)
	}
	if p.AcceleratedNetworking {
		// Set on NIC, not VM — noted in NIC generation below
	}
	if p.BootDiagnostics {
		fmt.Fprintf(&b, `
  boot_diagnostics {}
`)
	}
	if p.EncryptionAtHost {
		fmt.Fprintf(&b, "  encryption_at_host_enabled = true\n")
	}
	if p.UserData != "" {
		fmt.Fprintf(&b, "  user_data = base64encode(%q)\n", p.UserData)
	}
	if p.CustomData != "" {
		fmt.Fprintf(&b, "  custom_data = base64encode(%q)\n", p.CustomData)
	}
	if p.UltraSSDEnabled {
		fmt.Fprintf(&b, `
  additional_capabilities {
    ultra_ssd_enabled = true
  }
`)
	}

	// Managed identities: its own (system-assigned) and the ones it uses.
	b.WriteString(c.identityBlock(r, "  "))

	// Tags from resource group propagation
	fmt.Fprintf(&b, "\n  tags = local.common_tags\n")

	b.WriteString("}\n")

	b.WriteString(passwordBlocks)

	// Network interface — every VM gets one
	b.WriteString(c.genNetworkInterface(r, name, subnetRef, p))

	// Public IP if requested
	if p.PublicIP {
		b.WriteString(c.genPublicIP(r, name, p))
	}

	// VM extensions
	for _, ext := range p.VMExtensions {
		b.WriteString(genVMExtension(name, rgName, ext))
	}
	if p.EntraLogin {
		b.WriteString(genEntraLogin(name, resourceType, isWindows))
	}

	return b.String(), nil
}

// genNetworkInterface generates the azurerm_network_interface for a VM.
func (c *compiler) genNetworkInterface(
	r ir.Resource, vmName, subnetRef string, p ir.Properties,
) string {
	var b strings.Builder
	nicName := vmName + "_nic"
	rgName := c.resolveResourceGroup(r)

	fmt.Fprintf(&b, `
resource "azurerm_network_interface" %q {
  name                = "%s-nic"
  resource_group_name = %s
  location            = %q
`, nicName, r.Name, rgName, c.resolveRegion(r))

	if p.AcceleratedNetworking {
		fmt.Fprintf(&b, "  enable_accelerated_networking = true\n")
	}
	if p.IPForwarding {
		// Asked for on purpose: this VM is a firewall or router that routes point at.
		fmt.Fprintf(&b, "  #checkov:skip=CKV_AZURE_118:IP forwarding is on because this VM forwards traffic (a virtual appliance)\n")
		fmt.Fprintf(&b, "  enable_ip_forwarding          = true\n")
	}

	// IP configuration
	publicIPRef := "null"
	if p.PublicIP {
		publicIPRef = fmt.Sprintf("azurerm_public_ip.%s_pip.id", vmName)
	}

	alloc := `"Dynamic"`
	if p.PrivateIP != "" {
		alloc = fmt.Sprintf("\"Static\"\n    private_ip_address            = %q", p.PrivateIP)
	}
	fmt.Fprintf(&b, `
  ip_configuration {
    name                          = "internal"
    subnet_id                     = %s
    private_ip_address_allocation = %s
    public_ip_address_id          = %s
  }

  tags = local.common_tags
}
`, subnetRef, alloc, publicIPRef)

	// protected_by edges attach the NSG to this NIC.
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship != ir.RelProtectedBy {
			continue
		}
		if nsg := c.resourceByID(e.Target); nsg != nil && nsg.Type == ir.TypeSecurityGroup {
			fmt.Fprintf(&b, `
resource "azurerm_network_interface_security_group_association" "%s_%s" {
  network_interface_id      = azurerm_network_interface.%s.id
  network_security_group_id = azurerm_network_security_group.%s.id
}
`, vmName, tfName(nsg.Name), nicName, tfName(nsg.Name))
		}
	}

	return b.String()
}

// genPublicIP generates an azurerm_public_ip resource for a VM.
func (c *compiler) genPublicIP(r ir.Resource, vmName string, p ir.Properties) string {
	sku := "Standard"
	if p.PublicIPSKU == ir.PublicIPSKUBasic {
		sku = "Basic"
	}
	rgName := c.resolveResourceGroup(r)

	return fmt.Sprintf(`
resource "azurerm_public_ip" %q {
  name                = "%s-pip"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = %q

  tags = local.common_tags
}
`, vmName+"_pip", r.Name, rgName, c.resolveRegion(r), sku)
}

// genVMExtension generates an azurerm_virtual_machine_extension block.
func genVMExtension(vmName, rgRef string, ext ir.VMExtension) string {
	extName := tfName(ext.Name)
	return fmt.Sprintf(`
resource "azurerm_virtual_machine_extension" %q {
  name                 = %q
  virtual_machine_id   = azurerm_linux_virtual_machine.%s.id
  publisher            = %q
  type                 = %q
  type_handler_version = %q
}
`, vmName+"_"+extName, ext.Name, vmName, ext.Publisher, ext.Type, ext.TypeHandlerVersion)
}

// genEntraLogin writes the extension that lets people sign in to a VM with
// Microsoft Entra ID: over SSH (az ssh vm) on Linux, Remote Desktop on
// Windows. The roles that say who may sign in are ordinary role assignments.
func genEntraLogin(vmName, vmType string, windows bool) string {
	ext, version := "AADSSHLoginForLinux", "1.0"
	if windows {
		ext, version = "AADLoginForWindows", "2.0"
	}
	return fmt.Sprintf(`
resource "azurerm_virtual_machine_extension" "%s_entra_login" {
  name                       = %q
  virtual_machine_id         = %s.%s.id
  publisher                  = "Microsoft.Azure.ActiveDirectory"
  type                       = %q
  type_handler_version       = %q
  auto_upgrade_minor_version = true

  tags = local.common_tags
}
`, vmName, ext, vmType, vmName, ext, version)
}

// ── Helpers ──────────────────────────────────────────────────────────────────

// resolveResourceGroup finds the resource group name for a resource by
// following belongs_to edges up to a management.resource_group.
func (c *compiler) resolveResourceGroup(r ir.Resource) string {
	// Walk edges: resource → belongs_to → resource_group
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship == ir.RelBelongsTo {
			target := c.resourceByID(e.Target)
			if target != nil && target.Type == ir.TypeResourceGroup {
				return fmt.Sprintf("azurerm_resource_group.%s.name", tfName(target.Name))
			}
			// Could be belongs_to a VNet — walk up further
			if target != nil {
				return c.resolveResourceGroup(*target)
			}
		}
	}
	// Fall back to container_id chain
	if r.ContainerID != "" {
		container := c.resourceByID(r.ContainerID)
		if container != nil {
			if container.Type == ir.TypeResourceGroup {
				return fmt.Sprintf("azurerm_resource_group.%s.name", tfName(container.Name))
			}
			return c.resolveResourceGroup(*container)
		}
	}
	// Last resort — use diagram metadata name
	return fmt.Sprintf("%q", tfName(c.diagram.Metadata.Name)+"-rg")
}

// resolveSubnetRef returns the Terraform subnet_id reference for a VM.
func (c *compiler) resolveSubnetRef(r ir.Resource) string {
	edge := c.findEdge(r.ID, ir.RelDeployedIn)
	if edge != nil {
		subnet := c.resourceByID(edge.Target)
		if subnet != nil {
			return fmt.Sprintf("azurerm_subnet.%s.id", tfName(subnet.Name))
		}
	}
	// Fall back to container_id if it's a subnet
	if r.ContainerID != "" {
		container := c.resourceByID(r.ContainerID)
		if container != nil && container.Type == ir.TypeSubnet {
			return fmt.Sprintf("azurerm_subnet.%s.id", tfName(container.Name))
		}
	}
	return `"" # ERROR: no subnet found — add a deployed_in edge`
}

// resolveRegion returns the region for a resource, falling back to diagram metadata.
func (c *compiler) resolveRegion(r ir.Resource) string {
	if r.Region != "" {
		return r.Region
	}
	return c.diagram.Metadata.Region
}

func strOrDefault(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// sshKeyVar is the Terraform variable used when a VM's ssh_key is not key text.
const sshKeyVar = base.InputSSHPublicKey

// isPublicKeyText reports whether s looks like an OpenSSH public key line
// rather than a path or placeholder.
func isPublicKeyText(s string) bool {
	for _, p := range []string{"ssh-rsa ", "ssh-ed25519 ", "ecdsa-sha2-"} {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// generateVariables returns variables.tf, or "" when the config needs none.
func (c *compiler) generateVariables() string {
	if !c.needsSSHKeyVar {
		return ""
	}
	return fmt.Sprintf(`variable %q {
  description = "SSH public key for Linux VMs whose diagram has no key set. Rubix supplies it as TF_VAR_%s."
  type        = string
}
`, sshKeyVar, sshKeyVar)
}
