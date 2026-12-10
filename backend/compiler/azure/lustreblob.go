package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Blob integration for Azure Managed Lustre: the file system imports files
// from a Blob container when it's created, and jobs export them back. Azure
// does the copying as its "HPC Cache Resource Provider" service principal,
// which needs two roles on the storage account. Its object ID differs per
// tenant, so it's looked up by its fixed app ID (Microsoft Graph, read-only,
// through the azuread provider).

// hpcCacheAppID is the app (client) ID of Azure's HPC Cache Resource Provider,
// the same in every tenant.
const hpcCacheAppID = "4392ab71-2ce2-4b0d-8770-b352745c73f5"

// hpcCacheRoles are the roles it needs on the storage account.
var hpcCacheRoles = []struct{ suffix, role string }{
	{"hpc_cache_contributor", "Storage Account Contributor"},
	{"hpc_cache_blob", "Storage Blob Data Contributor"},
}

// lustreBlobAccount is the storage account a Lustre file system imports
// from, or nil.
func (c *compiler) lustreBlobAccount(r ir.Resource) *ir.Resource {
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship == ir.RelUsesBlob {
			return c.resourceByID(e.Target)
		}
	}
	return nil
}

// usesLustreBlob reports whether any Lustre file system has Blob integration.
func (c *compiler) usesLustreBlob() bool {
	for _, r := range c.diagram.Resources {
		if r.Type == ir.TypeLustre && c.lustreBlobAccount(r) != nil {
			return true
		}
	}
	return false
}

// lustreBlobAccounts are the storage accounts some Lustre file system uses,
// each once, in diagram order.
func (c *compiler) lustreBlobAccounts() []ir.Resource {
	var out []ir.Resource
	seen := map[string]bool{}
	for _, r := range c.diagram.Resources {
		if r.Type != ir.TypeLustre {
			continue
		}
		if st := c.lustreBlobAccount(r); st != nil && !seen[st.ID] {
			seen[st.ID] = true
			out = append(out, *st)
		}
	}
	return out
}

// genLustreBlobAccess gives the HPC Cache Resource Provider its roles on a
// storage account, then waits for Azure to apply them. Written once per
// account, however many file systems use it.
func genLustreBlobAccess(st ir.Resource) string {
	n := tfName(st.Name)
	var b strings.Builder
	fmt.Fprintf(&b, "# Lets Azure's HPC Cache Resource Provider copy files between Lustre and %s.\n", st.Name)
	var deps []string
	for _, role := range hpcCacheRoles {
		fmt.Fprintf(&b, `resource "azurerm_role_assignment" %q {
  scope                = azurerm_storage_account.%s.id
  role_definition_name = %q
  principal_id         = data.azuread_service_principal.hpc_cache.object_id
}

`, n+"_"+role.suffix, n, role.role)
		deps = append(deps, "azurerm_role_assignment."+n+"_"+role.suffix)
	}
	fmt.Fprintf(&b, `# A new role assignment takes a minute to apply.
resource "time_sleep" %q {
  create_duration = "60s"
  depends_on      = [%s]
}

`, n+"_hpc_cache_role", strings.Join(deps, ", "))
	return b.String()
}

// genLustreContainers writes the containers a file system imports from and
// logs to, and returns the hsm_setting block that uses them (indented for
// the file system's resource).
func genLustreContainers(lustre, st ir.Resource) (containers, hsm, wait string) {
	n, sn := tfName(lustre.Name), tfName(st.Name)
	data, logs, prefix := ir.LustreBlob(lustre.Properties)
	containers = fmt.Sprintf(`resource "azurerm_storage_container" %q {
  name                  = %q
  storage_account_name  = azurerm_storage_account.%s.name
  container_access_type = "private"
}

resource "azurerm_storage_container" %q {
  name                  = %q
  storage_account_name  = azurerm_storage_account.%s.name
  container_access_type = "private"
}
`, n+"_blob", data, sn, n+"_logs", logs, sn)
	hsm = fmt.Sprintf(`
  hsm_setting {
    container_id         = azurerm_storage_container.%s.resource_manager_id
    logging_container_id = azurerm_storage_container.%s.resource_manager_id
    import_prefix        = %q
  }
`, n+"_blob", n+"_logs", prefix)
	wait = "time_sleep." + sn + "_hpc_cache_role"
	return containers, hsm, wait
}
