package azure

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// DataTypes are the Terraform types whose deletion loses data. In
// production they get lifecycle { prevent_destroy = true }.
var DataTypes = []string{
	"azurerm_managed_disk",
	"azurerm_storage_account",
	"azurerm_storage_share",
	"azurerm_storage_container",
	"azurerm_managed_lustre_file_system",
	"azurerm_key_vault",
	"azurerm_key_vault_secret",
	"azurerm_key_vault_key",
}

// lockName is the delete lock Rubix puts on a production diagram's
// resource groups.
const lockName = "rubix-no-delete"

// LockType is the Terraform type of the delete locks.
const LockType = "azurerm_management_lock"

// lockAddr is the Terraform name of a resource group's delete lock.
func lockAddr(rg ir.Resource) string { return tfName(rg.Name) + "_no_delete" }

// genLocks writes an Azure delete lock (CanNotDelete) on every resource
// group a production diagram creates. Azure then refuses to delete the group
// or anything in it, from the portal, the CLI or Terraform, until the lock
// is removed: taking the diagram out of production and deploying does that.
func (c *compiler) genLocks() string {
	if !c.diagram.Metadata.IsProduction() || c.protection.NoLocks {
		return ""
	}
	var b strings.Builder
	for _, r := range c.diagram.Resources {
		if r.Type != ir.TypeResourceGroup {
			continue
		}
		fmt.Fprintf(&b, `# Production: nothing in this resource group can be deleted while this lock exists.
resource "azurerm_management_lock" %q {
  name       = %q
  scope      = azurerm_resource_group.%s.id
  lock_level = "CanNotDelete"
  notes      = %q
}

`, lockAddr(r), lockName, tfName(r.Name), "Rubix: "+c.diagram.Metadata.Name+" is production. Switch it out of production in Rubix and deploy to remove this lock.")
	}
	return b.String()
}

var dataBlock = regexp.MustCompile(`(?m)^resource "(` + strings.Join(DataTypes, "|") + `)" "([^"]+)" \{\n`)

// preventDestroy adds lifecycle { prevent_destroy = true } to every
// data-holding resource in a production diagram, so Terraform itself refuses
// a plan that would delete one. No emitter writes its own lifecycle block
// (a test checks), so this is the only one.
func (c *compiler) preventDestroy(main string) string {
	if !c.diagram.Metadata.IsProduction() || c.protection.NoPreventDestroy {
		return main
	}
	return dataBlock.ReplaceAllStringFunc(main, func(open string) string {
		m := dataBlock.FindStringSubmatch(open)
		if c.protection.Release[m[1]+"."+m[2]] {
			return open + "  # Released for this change window: may be deleted.\n"
		}
		return open + "  # Production: holds data, so Terraform refuses to destroy it.\n  lifecycle {\n    prevent_destroy = true\n  }\n\n"
	})
}
