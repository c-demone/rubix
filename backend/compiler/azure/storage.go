package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	// A disk's attachment uses the VM that mounts it.
	register(ir.TypeBlockStorage, 70, graph.In(ir.RelMounts, "attaches to"), plain((*compiler).genManagedDisk))
	register(ir.TypeObjectStorage, 80, usesIdentity, plain((*compiler).genStorageAccount))
	register(ir.TypeFileShare, 90, nil, plain((*compiler).genFileShare))
}

// diskSKUMap maps abstract DiskType to Azure managed disk SKUs.
var diskSKUMap = map[ir.DiskType]string{
	ir.DiskTypeSSD:     "Premium_LRS",
	ir.DiskTypeHDD:     "Standard_LRS",
	ir.DiskTypePremium: "Premium_LRS",
	ir.DiskTypeUltra:   "UltraSSD_LRS",
	ir.DiskTypeArchive: "Standard_LRS",
}

// storageClassMap maps abstract StorageClass to Azure access tiers.
var storageClassMap = map[ir.StorageClass]string{
	ir.StorageClassStandard:   "Hot",
	ir.StorageClassInfrequent: "Cool",
	ir.StorageClassCold:       "Cold",
	// A storage account has no Archive access tier (only blobs do), and
	// azurerm rejects it: diagrams from before 0.7 that chose it get Cold.
	ir.StorageClassArchive: "Cold",
}

// DiskSKU is the storage SKU a managed disk is deployed with: disk_sku if
// set, else the SKU its disk_type maps to, else Premium_LRS.
func DiskSKU(r ir.Resource) string {
	if s := string(r.Properties.DiskSKU); s != "" {
		return s
	}
	if s := diskSKUMap[r.Properties.DiskType]; s != "" {
		return s
	}
	return "Premium_LRS" // safe default
}

// genManagedDisk generates an azurerm_managed_disk block.
// If the disk is referenced by a VM via a mounts edge, also generates
// the azurerm_virtual_machine_data_disk_attachment.
func (c *compiler) genManagedDisk(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties
	rgName := c.resolveResourceGroup(r)

	sku := DiskSKU(r)

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_managed_disk" %q {
  name                 = %q
  resource_group_name  = %s
  location             = %q
  storage_account_type = %q
  create_option        = "Empty"
  disk_size_gb         = %d

  # Attached disks never need import/export over the internet.
  public_network_access_enabled = false
  network_access_policy         = "DenyAll"
`, name, r.Name, rgName, c.resolveRegion(r), sku, p.SizeGB)

	if p.Encrypted {
		fmt.Fprintf(&b, "  on_demand_bursting_enabled = false\n")
		if p.EncryptionKeyID != "" {
			fmt.Fprintf(&b, `
  encryption_settings {
    enabled = true
    disk_encryption_key {
      secret_url      = %q
      source_vault_id = %s
    }
  }
`, p.EncryptionKeyID, c.vaultForSecret(p.EncryptionKeyID))
		}
	}

	if p.SnapshotID != "" {
		fmt.Fprintf(&b, "  create_option = \"Copy\"\n")
		fmt.Fprintf(&b, "  source_resource_id = %q\n", p.SnapshotID)
	}

	// UltraSSD-specific IOPS/throughput
	if p.DiskType == ir.DiskTypeUltra || sku == "UltraSSD_LRS" {
		if p.IOPS > 0 {
			fmt.Fprintf(&b, "  disk_iops_read_write = %d\n", p.IOPS)
		}
		if p.ThroughputMBps > 0 {
			fmt.Fprintf(&b, "  disk_mbps_read_write = %d\n", p.ThroughputMBps)
		}
	}

	fmt.Fprintf(&b, "\n  tags = local.common_tags\n}\n")

	// Disk attachments — find all VMs that mount this disk via mounts edges
	for _, edge := range c.edgesTo(r.ID) {
		if edge.Relationship == ir.RelMounts {
			vm := c.resourceByID(edge.Source)
			if vm == nil {
				continue
			}
			vmName := tfName(vm.Name)
			lun := 0
			caching := "ReadWrite"

			// Find LUN from VM's DataDisks property
			for _, dd := range vm.Properties.DataDisks {
				if dd.DiskID == r.ID {
					lun = dd.LUN
					if dd.Caching != "" {
						caching = cachingModeToAzure(dd.Caching)
					}
				}
			}

			fmt.Fprintf(&b, `
resource "azurerm_virtual_machine_data_disk_attachment" "%s_%s" {
  managed_disk_id    = azurerm_managed_disk.%s.id
  virtual_machine_id = azurerm_linux_virtual_machine.%s.id
  lun                = %d
  caching            = %q
}
`, vmName, name, name, vmName, lun, caching)
		}
	}

	return b.String()
}

// genStorageAccount generates an azurerm_storage_account block.
// Used for both object storage (blob) and as the backing account for file shares.
func (c *compiler) genStorageAccount(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties

	// Account kind
	accountKind := string(p.AccountKind)
	if accountKind == "" {
		accountKind = "StorageV2"
	}

	// Replication
	replication := string(p.AccountReplication)
	if replication == "" {
		replication = "LRS"
	}

	// Tier — Premium for BlockBlobStorage/FileStorage, Standard otherwise
	tier := "Standard"
	if accountKind == "BlockBlobStorage" || accountKind == "FileStorage" {
		tier = "Premium"
	}

	// Access tier (blob)
	accessTier := storageClassMap[p.StorageClass]
	if accessTier == "" {
		accessTier = "Hot"
	}

	minTLS := p.MinTLSVersion
	if minTLS == "" {
		minTLS = "TLS1_2"
	}

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_storage_account" %q {
  name                     = %q
  resource_group_name      = %s
  location                 = %q
  account_tier             = %q
  account_replication_type = %q
  account_kind             = %q
  access_tier              = %q
  min_tls_version          = %q
`, name,
		// Storage account names: lowercase, no hyphens, max 24 chars
		storageAccountName(r.Name),
		c.resolveResourceGroup(r), c.resolveRegion(r), tier, replication, accountKind, accessTier, minTLS)

	if p.AllowBlobPublicAccess {
		fmt.Fprintf(&b, "  allow_nested_items_to_be_public = true\n")
	} else {
		fmt.Fprintf(&b, "  allow_nested_items_to_be_public = false\n")
	}

	if p.StorageNetwork == "private" {
		b.WriteString("  public_network_access_enabled = false\n")
	}

	// Access keys off unless asked for: data access goes through Entra ID.
	// A static website is published with the key, so it keeps it.
	keys := p.SharedKeyAccess || p.StaticWebsite
	switch {
	case p.StaticWebsite:
		b.WriteString("  #checkov:skip=CKV2_AZURE_40:a static website is published with the account key\n")
	case keys:
		b.WriteString("  #checkov:skip=CKV2_AZURE_40:access keys turned on for this account in the diagram\n")
	}
	fmt.Fprintf(&b, "  shared_access_key_enabled = %t\n", keys)

	if p.LargeFileShareEnabled {
		fmt.Fprintf(&b, "  large_file_share_enabled = true\n")
	}

	if p.Versioning || p.BlobSoftDeleteDays > 0 {
		b.WriteString("\n  blob_properties {\n")
		if p.Versioning {
			b.WriteString("    versioning_enabled = true\n")
		}
		if d := p.BlobSoftDeleteDays; d > 0 {
			fmt.Fprintf(&b, `
    delete_retention_policy {
      days = %d
    }

    container_delete_retention_policy {
      days = %d
    }
`, d, d)
		}
		b.WriteString("  }\n")
	}

	if p.StaticWebsite {
		fmt.Fprintf(&b, `
  static_website {
    index_document     = "index.html"
    error_404_document = "404.html"
  }
`)
	}

	b.WriteString(c.identityBlock(r, "  "))

	fmt.Fprintf(&b, "\n  tags = local.common_tags\n}\n")
	b.WriteString(genContainers(r))
	return b.String()
}

// genContainers writes the private blob containers an account lists.
// They're created through Azure Resource Manager (storage_account_id), so
// they work with shared key access off.
func genContainers(r ir.Resource) string {
	var b strings.Builder
	n := tfName(r.Name)
	for _, c := range r.Properties.BlobContainers {
		fmt.Fprintf(&b, `
resource "azurerm_storage_container" %q {
  name                  = %q
  storage_account_id    = azurerm_storage_account.%s.id
  container_access_type = "private"
}
`, containerAddr(n, c), c, n)
	}
	return b.String()
}

// containerAddr is a listed container's Terraform name.
func containerAddr(account, container string) string { return account + "_" + tfName(container) }

// genFileShare generates an azurerm_storage_share (and its backing
// azurerm_storage_account if one isn't already referenced).
func (c *compiler) genFileShare(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties

	// File share quota
	quota := p.FileShareSizeGB
	if quota == 0 {
		quota = 100
	}

	// Access tier
	accessTier := "TransactionOptimized"
	if p.FileShareAccessTier != "" {
		accessTier = fileShareAccessTierToAzure(p.FileShareAccessTier)
	}

	// Determine the backing storage account
	// For PoC: generate a dedicated storage account per file share.
	// In V1 this will be smarter — reuse an existing storage.object account
	// if one is referenced via reads_from / writes_to or explicit container.
	storageAccountRef := fmt.Sprintf("azurerm_storage_account.%s_sa", name)

	// Generate the backing storage account
	accountKind := "StorageV2"
	tier := "Standard"
	if p.FileShareSKU == ir.FileShareSKUPremium {
		accountKind = "FileStorage"
		tier = "Premium"
	}

	var b strings.Builder

	fmt.Fprintf(&b, `resource "azurerm_storage_account" "%s_sa" {
  name                     = %q
  resource_group_name      = %s
  location                 = %q
  account_tier             = %q
  account_replication_type = "LRS"
  account_kind             = %q
  min_tls_version          = "TLS1_2"

  allow_nested_items_to_be_public = false
%s
  tags = local.common_tags
}
`, name,
		storageAccountName(r.Name+"sa"),
		c.resolveResourceGroup(r),
		c.resolveRegion(r),
		tier, accountKind, shareKeys(p.FileShareProtocol))

	fmt.Fprintf(&b, `
resource "azurerm_storage_share" %q {
  name                 = %q
  storage_account_id   = %s.id
  quota                = %d
  access_tier          = %q
  enabled_protocol     = %q
}
`, name, r.Name, storageAccountRef, quota, accessTier, string(p.FileShareProtocol))

	// Backup
	if p.BackupEnabled {
		fmt.Fprintf(&b, `
# NOTE: File share backup requires an existing Recovery Services Vault.
# Uncomment and supply vault details to enable backup.
# resource "azurerm_backup_protected_file_share" %q {
#   resource_group_name       = %s
#   recovery_vault_name       = "" # TODO: supply vault name
#   source_storage_account_id = %s.id
#   source_file_share_name    = azurerm_storage_share.%s.name
#   backup_policy_id          = %q
# }
`, name, c.resolveResourceGroup(r), storageAccountRef, name, strOrDefault(p.BackupPolicyID, ""))
	}

	return b.String()
}

// ── Storage helpers ───────────────────────────────────────────────────────────

// storageAccountName converts a resource name to a valid Azure storage account name.
// Rules: lowercase alphanumeric only, 3-24 characters.
func storageAccountName(name string) string {
	var b strings.Builder
	for _, ch := range strings.ToLower(name) {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') {
			b.WriteRune(ch)
		}
	}
	s := b.String()
	if len(s) > 24 {
		s = s[:24]
	}
	if len(s) < 3 {
		s = s + "stor"
	}
	return s
}

func cachingModeToAzure(m ir.DiskCachingMode) string {
	switch m {
	case ir.DiskCachingReadOnly:
		return "ReadOnly"
	case ir.DiskCachingReadWrite:
		return "ReadWrite"
	default:
		return "None"
	}
}

func fileShareAccessTierToAzure(t ir.FileShareAccessTier) string {
	switch t {
	case ir.FileShareAccessTierHot:
		return "Hot"
	case ir.FileShareAccessTierCool:
		return "Cool"
	case ir.FileShareAccessTierPremium:
		return "Premium"
	default:
		return "TransactionOptimized"
	}
}

func init() {
	register(ir.TypeLustre, 85, nil, plain((*compiler).genLustre))
}

// genLustre writes an Azure Managed Lustre file system in its subnet. The SKU
// is the throughput tier; zone 1 and a Saturday 22:00 UTC maintenance window
// unless the diagram says otherwise.
func (c *compiler) genLustre(r ir.Resource) string {
	p := r.Properties
	zone := strOrDefault(p.AvailabilityZone, "1")
	var pre, hsm, deps string
	if st := c.lustreBlobAccount(r); st != nil {
		containers, h, wait := genLustreContainers(r, *st)
		if c.blobAccess == nil {
			c.blobAccess = map[string]bool{}
		}
		if !c.blobAccess[st.ID] {
			c.blobAccess[st.ID] = true
			pre += genLustreBlobAccess(*st)
		}
		pre += containers + "\n"
		hsm = h
		deps = fmt.Sprintf("\n  depends_on = [%s]\n", wait)
	}
	return pre + fmt.Sprintf(`resource "azurerm_managed_lustre_file_system" %q {
  name                   = %q
  resource_group_name    = %s
  location               = %q
  sku_name               = "AMLFS-Durable-Premium-%s"
  subnet_id              = %s
  storage_capacity_in_tb = %d
  zones                  = [%q]

  maintenance_window {
    day_of_week        = %q
    time_of_day_in_utc = %q
  }
%s
  tags = local.common_tags
%s}
`, tfName(r.Name), r.Name, c.resolveResourceGroup(r), c.resolveRegion(r), strOrDefault(p.LustreThroughput, "125"),
		c.resolveSubnetRef(r), p.LustreCapacityTiB, zone, strOrDefault(p.MaintenanceDay, "Saturday"), strOrDefault(p.MaintenanceTimeUTC, "22:00"), hsm, deps)
}

// shareKeys is the access-key setting of a file share's own account. SMB
// mounts from Linux use the account key, so SMB shares keep it (Review says
// what dropping it would take); NFS doesn't use keys at all.
func shareKeys(proto ir.FileShareProtocol) string {
	if proto == ir.FileShareProtocolNFS {
		return "  shared_access_key_enabled       = false\n"
	}
	return "  #checkov:skip=CKV2_AZURE_40:SMB mounts from Linux use the account key\n  shared_access_key_enabled       = true\n"
}

// storageAuth turns on Entra ID for Terraform's own storage data calls when
// any account in the diagram has its access keys off.
func (c *compiler) storageAuth() string {
	for _, r := range c.diagram.Resources {
		if r.Type == ir.TypeObjectStorage && !r.Properties.SharedKeyAccess && !r.Properties.StaticWebsite ||
			r.Type == ir.TypeFileShare && r.Properties.FileShareProtocol == ir.FileShareProtocolNFS {
			return "\n  # Storage accounts with access keys off: Terraform uses Microsoft Entra ID for them.\n  storage_use_azuread = true"
		}
	}
	return ""
}

// StorageAccountName is the Azure account name a resource's name becomes.
func StorageAccountName(name string) string { return storageAccountName(name) }
