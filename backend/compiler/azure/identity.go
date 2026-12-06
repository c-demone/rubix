package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	// Identities come early: everything that uses one names its ID.
	register(ir.TypeManagedIdentity, 35, nil, plain((*compiler).genManagedIdentity))
}

// genManagedIdentity writes a user-assigned managed identity.
func (c *compiler) genManagedIdentity(r ir.Resource) string {
	return fmt.Sprintf(`resource "azurerm_user_assigned_identity" %q {
  name                = %q
  resource_group_name = %s
  location            = %q

  tags = local.common_tags
}
`, tfName(r.Name), r.Name, c.resolveResourceGroup(r), c.resolveRegion(r))
}

// usesIdentity: a resource needs the user-assigned identities it uses.
var usesIdentity = graph.Out(ir.RelUsesIdentity)

// identityIDs are the Terraform references to the user-assigned identities
// r uses, in diagram order.
func (c *compiler) identityIDs(r ir.Resource) []string {
	var ids []string
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship != ir.RelUsesIdentity {
			continue
		}
		if t := c.resourceByID(e.Target); t != nil && t.Type == ir.TypeManagedIdentity {
			ids = append(ids, "azurerm_user_assigned_identity."+tfName(t.Name)+".id")
		}
	}
	return ids
}

// identityBlock is the identity block of a VM, scale set or storage account:
// its system-assigned identity, the user-assigned ones it uses, or both.
// Empty when it has neither. indent is the block's indentation.
func (c *compiler) identityBlock(r ir.Resource, indent string) string {
	system := r.Properties.IdentityType == ir.VMIdentitySystemAssigned
	ids := c.identityIDs(r)
	var kind string
	switch {
	case system && len(ids) > 0:
		kind = "SystemAssigned, UserAssigned"
	case system:
		kind = "SystemAssigned"
	case len(ids) > 0:
		kind = "UserAssigned"
	default:
		return ""
	}
	var b strings.Builder
	if len(ids) == 0 {
		fmt.Fprintf(&b, "\n%sidentity {\n%s  type = %q\n", indent, indent, kind)
	} else { // aligned as terraform fmt does
		fmt.Fprintf(&b, "\n%sidentity {\n%s  type         = %q\n%s  identity_ids = [%s]\n", indent, indent, kind, indent, strings.Join(ids, ", "))
	}
	fmt.Fprintf(&b, "%s}\n", indent)
	return b.String()
}
