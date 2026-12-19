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

// A diagram with two resource groups declares the common tags once.
func TestTwoResourceGroupsOneTagsBlock(t *testing.T) {
	d := &ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			{ID: "a", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-a", Region: "canadacentral"},
			{ID: "b", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-b", Region: "canadacentral"},
		}}
	hcl := compile(t, d).Files["main.tf"]
	if n := strings.Count(hcl, "common_tags = merge("); n != 1 {
		t.Fatalf("common_tags declared %d times", n)
	}
	if n := strings.Count(hcl, `variable "extra_tags"`); n != 1 {
		t.Fatalf("extra_tags declared %d times", n)
	}
}

func TestTags(t *testing.T) {
	d := fullDiagram()
	d.Metadata.Tags = map[string]string{"CostCenter": "1234"}
	var vm string
	for i := range d.Resources {
		r := &d.Resources[i]
		if r.Type == ir.TypeResourceGroup && r.Properties.Tags == nil {
			r.Properties.Tags = map[string]string{"Team": "hpc"}
		}
		if r.Type == ir.TypeVirtualMachine && vm == "" {
			vm = r.Name
			r.Properties.Tags = map[string]string{"Role": "login"}
		}
	}
	hcl := compile(t, d).Files["main.tf"]
	for _, want := range []string{
		`"CostCenter" = "1234"`, // in local.common_tags
		"tags = merge(local.common_tags, {\n    \"Team\" = \"hpc\"\n  })", // a group's own
		`"Role" = "login"`, `"Team" = "hpc"`, // the VM: its group's and its own
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(hcl, "common_tags = merge(") != 1 {
		t.Error("common tags declared more than once")
	}
}
