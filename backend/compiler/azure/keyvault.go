package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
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
  rbac_authorization_enabled    = true
  public_network_access_enabled = %t
`, tfName(r.Name), r.Name, c.resolveRegion(r), c.resolveResourceGroup(r), sku, days, !p.KeyVaultPurgeProtectionOff, p.KeyVaultNetwork != "private")

	if p.KeyVaultNetwork == "" && len(p.KeyVaultKeys) > 0 {
		// A vault holding state keys is reached by Rubix on every deploying
		// computer, which a template can't know; RBAC, purge protection and
		// the audit log protect it. Review and the docs say to narrow it.
		b.WriteString("  #checkov:skip=CKV_AZURE_109:state keys are wrapped and unwrapped from each deploying computer; narrow to selected networks or private endpoints once known\n")
		b.WriteString("  #checkov:skip=CKV_AZURE_189:as above: the deploying computers need to reach this vault\n")
	}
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
		// listed addresses. Private only: nothing; it is reached through private endpoints.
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
	b.WriteString(deployerAccess(tfName(r.Name), c.holdsPasswords(r.ID), len(r.Properties.KeyVaultKeys) > 0))
	b.WriteString(genVaultKeys(r))
	return b.String()
}

// createsVaultKeys reports whether any vault creates keys (and so whether
// main.tf needs the time provider for the role's delay).
func (c *compiler) createsVaultKeys() bool {
	for _, r := range c.diagram.Resources {
		if r.Type == ir.TypeKeyVault && len(r.Properties.KeyVaultKeys) > 0 {
			return true
		}
	}
	return false
}

// vaultKeyAddr is a listed key's Terraform name.
func vaultKeyAddr(vault, key string) string { return vault + "_" + tfName(key) }

// genVaultKeys writes the RSA keys a vault lists, for wrapping data keys
// only. They don't expire: an expired key can't unwrap the state it
// protects; rotate by adding a version instead.
func genVaultKeys(r ir.Resource) string {
	var b strings.Builder
	vn := tfName(r.Name)
	for _, k := range r.Properties.KeyVaultKeys {
		fmt.Fprintf(&b, `
resource "azurerm_key_vault_key" %q {
  #checkov:skip=CKV_AZURE_40:an expired key could no longer unwrap the state it protects; rotate by adding a version
  #checkov:skip=CKV_AZURE_112:HSM-backed keys need the premium vault tier, set per vault
  name         = %q
  key_vault_id = azurerm_key_vault.%s.id
  key_type     = "RSA"
  key_size     = 3072
  key_opts     = ["wrapKey", "unwrapKey"]

  depends_on = [time_sleep.%s_deployer_role]
}
`, vaultKeyAddr(vn, k), k, vn, vn)
	}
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
	sub = sub || c.budgetScope() == budgetSubscription
	var b strings.Builder
	if vault {
		b.WriteString("data \"azurerm_client_config\" \"current\" {}\n\n")
	}
	if sub {
		b.WriteString("data \"azurerm_subscription\" \"current\" {}\n\n")
	}
	if c.usesLustreBlob() {
		fmt.Fprintf(&b, "# Azure's HPC Cache Resource Provider, which copies files for Lustre Blob integration.\ndata \"azuread_service_principal\" \"hpc_cache\" {\n  client_id = %q\n}\n\n", hpcCacheAppID)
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

// Admin passwords. A Windows VM or scale set with a password vault gets a
// password Terraform generates (random_password) and keeps in that vault as a
// secret, so it is never written in the diagram or in main.tf. It is in the
// Terraform state, as every generated secret is; the state is stored
// encrypted with the connection's other secrets.

// passwordVault is the key vault keeping r's generated admin password, or nil
// when r doesn't have one (Linux, or no vault chosen).
func (c *compiler) passwordVault(r ir.Resource) *ir.Resource {
	if !IsWindows(r) || r.Properties.CredentialVault == "" {
		return nil
	}
	if v := c.resourceByID(r.Properties.CredentialVault); v != nil && v.Type == ir.TypeKeyVault {
		return v
	}
	return nil
}

// generatesPasswords reports whether any VM or scale set keeps a generated
// password, and so whether main.tf needs the random and time providers.
func (c *compiler) generatesPasswords() bool {
	for _, r := range c.diagram.Resources {
		if (r.Type == ir.TypeVirtualMachine || r.Type == ir.TypeScaleSet) && c.passwordVault(r) != nil {
			return true
		}
	}
	return false
}

// holdsPasswords reports whether a key vault keeps any generated password.
func (c *compiler) holdsPasswords(vaultID string) bool {
	for _, r := range c.diagram.Resources {
		if v := c.passwordVault(r); v != nil && v.ID == vaultID && (r.Type == ir.TypeVirtualMachine || r.Type == ir.TypeScaleSet) {
			return true
		}
	}
	return false
}

// secretName is the vault secret holding r's admin password. Secret names
// allow letters, digits and dashes.
func secretName(r ir.Resource) string {
	var b strings.Builder
	for _, ch := range r.Name {
		if ch == '-' || ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' {
			b.WriteRune(ch)
		} else {
			b.WriteRune('-')
		}
	}
	return b.String() + "-admin-password"
}

// adminPassword is the admin_password value for a Windows VM or scale set,
// and the blocks that make it. Without a vault it falls back to a password
// typed into the diagram file (Review flags it).
func (c *compiler) adminPassword(r ir.Resource) (expr, blocks string) {
	v := c.passwordVault(r)
	if v == nil {
		return fmt.Sprintf("%q", r.Properties.AdminPassword), ""
	}
	n, vn := tfName(r.Name), tfName(v.Name)
	return fmt.Sprintf("random_password.%s_admin.result", n), fmt.Sprintf(`
resource "random_password" %q {
  length           = 24
  min_lower        = 1
  min_upper        = 1
  min_numeric      = 1
  min_special      = 1
  override_special = "!#%%*()-_=+[]{}:?"
}

resource "azurerm_key_vault_secret" %q {
  name         = %q
  value        = random_password.%s_admin.result
  key_vault_id = azurerm_key_vault.%s.id
  content_type = "password"

  depends_on = [time_sleep.%s_deployer_role]
}
`, n+"_admin", n+"_admin_password", secretName(r), n, vn, vn)
}

// deployerAccess lets the deploying account write the passwords a vault
// keeps (Key Vault Secrets Officer) and create the keys it lists (Key Vault
// Crypto Officer). The vault is RBAC-only, so even its creator can't without
// a role; Azure takes a little while to apply a new assignment.
func deployerAccess(vault string, secrets, keys bool) string {
	if !secrets && !keys {
		return ""
	}
	var b strings.Builder
	var deps []string
	if secrets {
		fmt.Fprintf(&b, `
# Lets the deploying account write the admin passwords Rubix generates.
resource "azurerm_role_assignment" %q {
  scope                = azurerm_key_vault.%s.id
  role_definition_name = "Key Vault Secrets Officer"
  principal_id         = data.azurerm_client_config.current.object_id
}
`, vault+"_deployer_secrets", vault)
		deps = append(deps, "azurerm_role_assignment."+vault+"_deployer_secrets")
	}
	if keys {
		fmt.Fprintf(&b, `
# Lets the deploying account create the vault's keys.
resource "azurerm_role_assignment" %q {
  scope                = azurerm_key_vault.%s.id
  role_definition_name = "Key Vault Crypto Officer"
  principal_id         = data.azurerm_client_config.current.object_id
}
`, vault+"_deployer_keys", vault)
		deps = append(deps, "azurerm_role_assignment."+vault+"_deployer_keys")
	}
	fmt.Fprintf(&b, `
# A new role assignment takes a minute to apply.
resource "time_sleep" %q {
  create_duration = "60s"
  depends_on      = [%s]
}
`, vault+"_deployer_role", strings.Join(deps, ", "))
	return b.String()
}

// needsCredentialVault: a Windows VM or scale set comes after the vault that
// keeps its password.
func needsCredentialVault(r ir.Resource, _ *graph.Index) []graph.Dep {
	if ir.IsWindowsOS(r.Properties.OS) && r.Properties.CredentialVault != "" {
		return []graph.Dep{{On: r.Properties.CredentialVault, Why: "keeps its admin password in"}}
	}
	return nil
}
