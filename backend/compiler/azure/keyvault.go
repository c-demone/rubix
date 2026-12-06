package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	register(ir.TypeKeyVault, 85, nil, plain((*compiler).genKeyVault))
}

// genKeyVault writes a key vault. Access is by Azure roles only (RBAC), with
// purge protection on unless turned off.
func (c *compiler) genKeyVault(r ir.Resource) string {
	p := r.Properties
	sku := p.KeyVaultSKU
	if sku == "" {
		sku = "standard"
	}
	days := p.KeyVaultSoftDeleteDays
	if days == 0 {
		days = 90
	}
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_key_vault" %q {
  name                          = %q
  location                      = %q
  resource_group_name           = %s
  tenant_id                     = data.azurerm_client_config.current.tenant_id
  sku_name                      = %q
  soft_delete_retention_days    = %d
  purge_protection_enabled      = %t
  enable_rbac_authorization     = true
  public_network_access_enabled = %t
`, tfName(r.Name), r.Name, c.resolveRegion(r), c.resolveResourceGroup(r), sku, days, !p.KeyVaultPurgeProtectionOff, p.KeyVaultNetwork != "private")

	if p.KeyVaultNetwork == "" {
		b.WriteString(`
  network_acls {
    default_action = "Allow"
    bypass         = "AzureServices"
  }
`)
	} else {
		// Selected networks: the subnets of what uses the vault (those with
		// the Microsoft.KeyVault endpoint; Review flags the rest) and the
		// listed addresses. Private only: nothing, until private endpoints.
		var subnets []string
		if p.KeyVaultNetwork == "selected" {
			for _, s := range ir.VaultClientSubnets(&c.diagram, r.ID) {
				if ir.HasEndpoint(s, ir.KeyVaultEndpoint) {
					subnets = append(subnets, "azurerm_subnet."+tfName(s.Name)+".id")
				}
			}
		}
		ips := []string{}
		if p.KeyVaultNetwork == "selected" {
			ips = p.KeyVaultAllowedIPs
		}
		fmt.Fprintf(&b, `
  network_acls {
    default_action             = "Deny"
    bypass                     = "AzureServices"
    ip_rules                   = %s
    virtual_network_subnet_ids = [%s]
  }
`, hclList(ips), strings.Join(subnets, ", "))
	}
	b.WriteString("\n  tags = local.common_tags\n}\n")
	return b.String()
}

// dataSources are the data blocks main.tf needs: the signed-in tenant for
// key vaults, the subscription for subscription-wide custom roles.
func (c *compiler) dataSources() string {
	var vault, sub bool
	for _, r := range c.diagram.Resources {
		vault = vault || r.Type == ir.TypeKeyVault
		sub = sub || (r.Type == ir.TypeRoleDefinition && r.Properties.RoleAssignableAt == ir.RoleAssignableSubscription)
	}
	var b strings.Builder
	if vault {
		b.WriteString("data \"azurerm_client_config\" \"current\" {}\n\n")
	}
	if sub {
		b.WriteString("data \"azurerm_subscription\" \"current\" {}\n\n")
	}
	return b.String()
}

// vaultForSecret is the source_vault_id for a secret URL
// (https://<vault>.vault.azure.net/secrets/...): the vault's ID when it's in
// the diagram, otherwise a placeholder to fill in.
func (c *compiler) vaultForSecret(url string) string {
	host := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	if i := strings.Index(host, "."); i > 0 {
		for _, r := range c.diagram.Resources {
			if r.Type == ir.TypeKeyVault && strings.EqualFold(r.Name, host[:i]) {
				return "azurerm_key_vault." + tfName(r.Name) + ".id"
			}
		}
	}
	return `"" # the vault isn't in this diagram: supply its resource ID`
}
