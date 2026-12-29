package rules

import (
	"testing"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// Azure's settings are read under "azure". Rules from before format 2 leave
// that out, and asking about a setting nobody filled in is never an error.
func TestAzureSettingsInRules(t *testing.T) {
	d := &ir.Diagram{Metadata: ir.Metadata{Provider: ir.ProviderAzure}, Resources: []ir.Resource{
		{ID: "private", Type: ir.TypeKeyVault, Name: "private", Properties: ir.Properties{KeyVaultNetwork: "private"}},
		{ID: "open", Type: ir.TypeKeyVault, Name: "open"},
	}}
	for _, when := range []string{
		`has(resource.properties.azure.kv_network) && resource.properties.azure.kv_network == "private"`,
		`has(resource.properties.kv_network) && resource.properties.kv_network == "private"`,
	} {
		e, err := New(&Pack{Name: "t", Rules: []Rule{{ID: "t.t", Title: "t", Severity: review.Error, Pillar: review.Security,
			AppliesTo: []ir.ResourceType{ir.TypeKeyVault}, When: when, Message: "m"}}})
		if err != nil {
			t.Fatal(err)
		}
		fs := e.Check(d)
		if len(fs) != 1 || fs[0].Resource != "private" {
			t.Errorf("%s: %+v", when, fs)
		}
	}
}
