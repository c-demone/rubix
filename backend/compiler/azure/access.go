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
	case ir.TypeEntraPrincipal:
		return fmt.Sprintf("%q", strings.ToLower(r.Properties.EntraObjectID))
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
	case ir.TypeKeyVault:
		return "azurerm_key_vault." + n + ".id"
	case ir.TypeVirtualMachine, ir.TypeScaleSet:
		return strings.TrimSuffix(c.principalRef(r), ".identity[0].principal_id") + ".id"
	}
	return ""
}

// grantName is the Terraform name of a role assignment: principal, scope and
// the role's initials, e.g. id_compute_stdatalake_sbdr.
func grantName(principal, scope ir.Resource, role string) string {
	var initials strings.Builder
	for _, w := range strings.Fields(strings.ToLower(role)) {
		if c := w[0]; c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			initials.WriteByte(c)
		}
	}
	return principalName(principal) + "_" + tfName(scope.Name) + "_" + initials.String()
}

// principalName is a principal's part of a grant's Terraform name. An Entra
// principal's name is a free-form label ("HPC admins", an email address), so
// anything but letters and digits becomes _.
func principalName(p ir.Resource) string {
	if p.Type != ir.TypeEntraPrincipal {
		return tfName(p.Name)
	}
	var b strings.Builder
	for _, ch := range strings.ToLower(p.Name) {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9':
			b.WriteRune(ch)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "_"):
			b.WriteByte('_')
		}
	}
	s := strings.TrimSuffix(b.String(), "_")
	if s == "" || s[0] >= '0' && s[0] <= '9' {
		s = "entra_" + s
	}
	return s
}

// principalType is the principal_type line for an Entra principal, so Azure
// doesn't have to look it up (and doesn't fail on a just-created group).
func principalType(p ir.Resource) string {
	if p.Type != ir.TypeEntraPrincipal {
		return ""
	}
	return fmt.Sprintf("  principal_type       = %q\n", p.Properties.EntraKind.PrincipalType())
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
		if g.RoleDef != "" && c.resourceByID(g.RoleDef) == nil {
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

// derivedFrom names the connection a derived grant comes from ("reads from",
// "writes to").
func (c *compiler) derivedFrom(edge string) string {
	for _, e := range c.diagram.Edges {
		if e.ID == edge {
			if rule, ok := ir.RelationshipRuleFor(e.Relationship); ok {
				return rule.Label
			}
		}
	}
	return "reads from"
}

// genGrants writes every role assignment.
func (c *compiler) genGrants() string {
	var b strings.Builder
	for _, g := range c.grants() {
		why := g.principal.Name + " → " + g.scope.Name
		if g.principal.Type == ir.TypeEntraPrincipal {
			why = "Entra " + strings.ToLower(g.principal.Properties.EntraKind.PrincipalType()) + " " + why
		}
		if g.From != "" {
			why += " (" + c.derivedFrom(g.From) + ")"
		}
		if g.RoleDef != "" {
			fmt.Fprintf(&b, `# %s (custom role %s)
resource "azurerm_role_assignment" %q {
  scope              = %s
  role_definition_id = azurerm_role_definition.%s.role_definition_resource_id
  principal_id       = %s
%s}

`, why, g.Role, g.name, c.scopeRef(g.scope), roleDefName(*c.resourceByID(g.RoleDef)), c.principalRef(g.principal), alignType(principalType(g.principal)))
			continue
		}
		fmt.Fprintf(&b, `# %s
resource "azurerm_role_assignment" %q {
  scope                = %s
  role_definition_name = %q
  principal_id         = %s
%s}

`, why, g.name, c.scopeRef(g.scope), g.Role, c.principalRef(g.principal), principalType(g.principal))
	}
	return b.String()
}

func init() {
	register(ir.TypeRoleDefinition, 36, nil, plain((*compiler).genRoleDefinition))
	// An Entra principal already exists in the directory: nothing to write
	// but the role assignments that name its object ID.
	register(ir.TypeEntraPrincipal, 37, nil, plain(func(*compiler, ir.Resource) string { return "" }))
}

// roleDefName is a custom role's Terraform name: its display name can hold
// any characters ("HPC job submitter (read-only)").
func roleDefName(r ir.Resource) string {
	var b strings.Builder
	for _, ch := range strings.ToLower(r.Name) {
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			b.WriteRune(ch)
		} else if s := b.String(); s != "" && !strings.HasSuffix(s, "_") {
			b.WriteByte('_')
		}
	}
	return "role_" + strings.Trim(b.String(), "_")
}

// roleDefScope is where a custom role is defined and can be granted.
func (c *compiler) roleDefScope(r ir.Resource) string {
	if r.Properties.RoleAssignableAt == ir.RoleAssignableSubscription {
		return "data.azurerm_subscription.current.id"
	}
	return c.resolveResourceGroupID(r)
}

func hclList(xs []string) string {
	q := make([]string, len(xs))
	for i, x := range xs {
		q[i] = fmt.Sprintf("%q", x)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// genRoleDefinition writes a custom role.
func (c *compiler) genRoleDefinition(r ir.Resource) string {
	var b strings.Builder
	p := r.Properties
	scope := c.roleDefScope(r)
	fmt.Fprintf(&b, `resource "azurerm_role_definition" %q {
  name        = %q
  scope       = %s
  description = %q

  permissions {
    actions          = %s
    not_actions      = %s
    data_actions     = %s
    not_data_actions = %s
  }

  assignable_scopes = [%s]
}
`, roleDefName(r), r.Name, scope, p.SecurityGroupDescription,
		hclList(p.RoleActions), hclList(p.RoleNotActions), hclList(p.RoleDataActions), hclList(p.RoleNotDataActions), scope)
	return b.String()
}

// resolveResourceGroupID is the ID (not the name) of r's resource group.
func (c *compiler) resolveResourceGroupID(r ir.Resource) string {
	return strings.TrimSuffix(c.resolveResourceGroup(r), ".name") + ".id"
}

// alignType lines principal_type up with a custom-role assignment's shorter keys.
func alignType(line string) string {
	return strings.Replace(line, "principal_type       =", "principal_type     =", 1)
}
