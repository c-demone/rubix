package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Role assignments: one azurerm_role_assignment per grant (ir.Grants), the
// has_role edges and the grants "reads from" connections imply. They come
// after every resource in main.tf; Terraform orders them by the references.

// principalRef is the principal_id of a managed identity, or of a resource's
// system-assigned identity.
func (c *compiler) principalRef(r ir.Resource) string {
	n := tfName(r.Name)
	switch r.Type {
	case ir.TypeManagedIdentity:
		return "azurerm_user_assigned_identity." + n + ".principal_id"
	case ir.TypeVirtualMachine:
		if IsWindows(r) {
			return "azurerm_windows_virtual_machine." + n + ".identity[0].principal_id"
		}
		return "azurerm_linux_virtual_machine." + n + ".identity[0].principal_id"
	case ir.TypeScaleSet:
		if IsWindows(r) {
			return "azurerm_windows_virtual_machine_scale_set." + n + ".identity[0].principal_id"
		}
		return "azurerm_linux_virtual_machine_scale_set." + n + ".identity[0].principal_id"
	case ir.TypeObjectStorage:
		return "azurerm_storage_account." + n + ".identity[0].principal_id"
	}
	return ""
}

// scopeRef is the Azure ID a role is granted on.
func (c *compiler) scopeRef(r ir.Resource) string {
	n := tfName(r.Name)
	switch r.Type {
	case ir.TypeResourceGroup:
		return "azurerm_resource_group." + n + ".id"
	case ir.TypeVPC:
		return "azurerm_virtual_network." + n + ".id"
	case ir.TypeObjectStorage:
		return "azurerm_storage_account." + n + ".id"
	case ir.TypeFileShare:
		return "azurerm_storage_share." + n + ".resource_manager_id"
	case ir.TypeLustre:
		return "azurerm_managed_lustre_file_system." + n + ".id"
	case ir.TypeManagedIdentity:
		return "azurerm_user_assigned_identity." + n + ".id"
	case ir.TypeVirtualMachine, ir.TypeScaleSet:
		return strings.TrimSuffix(c.principalRef(r), ".identity[0].principal_id") + ".id"
	}
	return ""
}

// grantName is the Terraform name of a role assignment: principal, scope and
// the role's initials, e.g. id_compute_stdatalake_sbdr.
func grantName(principal, scope ir.Resource, role string) string {
	var initials strings.Builder
	for _, w := range strings.Fields(role) {
		initials.WriteString(strings.ToLower(w[:1]))
	}
	return tfName(principal.Name) + "_" + tfName(scope.Name) + "_" + initials.String()
}

// grants returns the diagram's grants that can be written, with their names.
func (c *compiler) grants() []struct {
	ir.Grant
	name             string
	principal, scope ir.Resource
} {
	var out []struct {
		ir.Grant
		name             string
		principal, scope ir.Resource
	}
	taken := map[string]int{}
	for _, g := range ir.Grants(&c.diagram) {
		p, s := c.resourceByID(g.Principal), c.resourceByID(g.Scope)
		if p == nil || s == nil || c.principalRef(*p) == "" || c.scopeRef(*s) == "" || g.Role == "" {
			continue
		}
		name := grantName(*p, *s, g.Role)
		if taken[name]++; taken[name] > 1 {
			name = fmt.Sprintf("%s_%d", name, taken[name])
		}
		out = append(out, struct {
			ir.Grant
			name             string
			principal, scope ir.Resource
		}{g, name, *p, *s})
	}
	return out
}

// genGrants writes every role assignment.
func (c *compiler) genGrants() string {
	var b strings.Builder
	for _, g := range c.grants() {
		why := g.principal.Name + " → " + g.scope.Name
		if g.From != "" {
			why += " (reads from)"
		}
		fmt.Fprintf(&b, `# %s
resource "azurerm_role_assignment" %q {
  scope                = %s
  role_definition_name = %q
  principal_id         = %s
}

`, why, g.name, c.scopeRef(g.scope), g.Role, c.principalRef(g.principal))
	}
	return b.String()
}
