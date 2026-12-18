package azure

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

// State storage: containers, soft delete and vault keys, as the State
// storage templates use them.
func TestContainersSoftDeleteAndVaultKeys(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		r := &d.Resources[i]
		switch r.Type {
		case ir.TypeObjectStorage:
			r.Properties.Versioning = true
			r.Properties.BlobSoftDeleteDays = 30
			r.Properties.BlobContainers = []string{"team-hpc"}
		case ir.TypeKeyVault:
			r.Properties.KeyVaultKeys = []string{"team-hpc"}
		}
	}
	res := compile(t, d)
	hcl := res.Files["main.tf"]
	for _, want := range []string{
		"versioning_enabled = true",
		"delete_retention_policy {\n      days = 30",
		"container_delete_retention_policy {\n      days = 30",
		`resource "azurerm_storage_container" "stdatalake_team_hpc" {`,
		"storage_account_id    = azurerm_storage_account.stdatalake.id",
		`resource "azurerm_key_vault_key" "kv_hpc_dev_team_hpc" {`,
		`key_opts     = ["wrapKey", "unwrapKey"]`,
		`role_definition_name = "Key Vault Crypto Officer"`,
		"depends_on = [time_sleep.kv_hpc_dev_deployer_role]",
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, addr := range []string{"azurerm_storage_container.stdatalake_team_hpc", "azurerm_key_vault_key.kv_hpc_dev_team_hpc",
		"azurerm_role_assignment.kv_hpc_dev_deployer_keys", "time_sleep.kv_hpc_dev_deployer_role"} {
		if _, ok := res.Index[addr]; !ok {
			t.Errorf("index lacks %s", addr)
		}
	}
	if !strings.Contains(res.Files["providers.tf"]+hcl, `hashicorp/time`) {
		t.Error("time provider not required")
	}
}
