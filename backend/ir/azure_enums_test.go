package ir

import (
	"sort"
	"testing"
)

// TestAzureEnums: every Azure value of every bound pick list is offered or
// skipped with a reason, and nothing offered is unknown to Azure. After
// `make azure-enums` brings new values, decide here (azure_enums.go).
func TestAzureEnums(t *testing.T) {
	keys := make([]string, 0, len(azureChoices))
	for k := range azureChoices {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		c := azureChoices[k]
		e, ok := azureEnums[k]
		if !ok {
			t.Errorf("%s: not generated; add it to cmd/azure-enums' sources and run make azure-enums", k)
			continue
		}
		known := map[string]bool{}
		for _, v := range e.Values {
			known[v] = true
		}
		handled := map[string]bool{}
		for _, o := range c.Offer {
			if !known[o.Azure] {
				t.Errorf("%s: offers %q, which Azure (%s) no longer accepts", k, o.Azure, e.API)
			}
			if handled[o.Azure] {
				t.Errorf("%s: offers %q twice", k, o.Azure)
			}
			handled[o.Azure] = true
		}
		for v, why := range c.Skip {
			if !known[v] {
				t.Errorf("%s: skips %q, which Azure (%s) doesn't have: remove it", k, v, e.API)
			}
			if handled[v] {
				t.Errorf("%s: %q is both offered and skipped", k, v)
			}
			if why == "" {
				t.Errorf("%s: skip %q needs a reason", k, v)
			}
			handled[v] = true
		}
		for _, v := range e.Values {
			if !handled[v] {
				t.Errorf("%s: Azure (%s) now has %q: offer it (with a label) or skip it (with a reason) in azure_enums.go", k, e.API, v)
			}
		}
	}
	for k := range azureEnums {
		if _, ok := azureChoices[k]; !ok {
			t.Errorf("%s: generated but not bound to a pick list", k)
		}
	}
}

func TestAzureValue(t *testing.T) {
	cases := [][3]string{
		{"storage.sku", "RAGZRS", "Standard_RAGZRS"},
		{"storage.access_tier", "infrequent", "Cool"},
		{"storage.kind", "StorageV2", "StorageV2"},
		{"bastion.sku", BastionDeveloper, "Developer"},
		{"storage.sku", "nope", ""},
	}
	for _, c := range cases {
		if got := AzureValue(c[0], c[1]); got != c[2] {
			t.Errorf("AzureValue(%s, %s) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
