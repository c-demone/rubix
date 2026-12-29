package ir

import (
	"encoding/json"
	"reflect"
	"strings"
)

// azureSection is the key in properties that holds Azure's own settings.
const azureSection = "azure"

// AzureKeys are the settings that live under "azure" in properties.
var AzureKeys = jsonKeys(reflect.TypeFor[AzureProperties]())

func jsonKeys(t reflect.Type) map[string]bool {
	keys := map[string]bool{}
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		keys[name] = true
	}
	return keys
}

// PropertyPath is where a setting is in a resource: "ingress[0]" is at
// "properties.ingress[0]", and "kv_network" at "properties.azure.kv_network".
func PropertyPath(field string) string {
	key := field
	if i := strings.IndexAny(field, "[."); i >= 0 {
		key = field[:i]
	}
	if AzureKeys[key] {
		field = azureSection + "." + field
	}
	return "properties." + field
}

// UnmarshalJSON also reads diagrams from before format 2, where Azure's
// settings sat beside the shared ones. A setting under "azure" wins.
func (p *Properties) UnmarshalJSON(b []byte) error {
	type plain Properties
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	old := map[string]json.RawMessage{}
	for k, v := range all {
		if AzureKeys[k] {
			old[k] = v
		}
	}
	if len(old) == 0 {
		return json.Unmarshal(b, (*plain)(p))
	}
	azure := map[string]json.RawMessage{}
	if raw, ok := all[azureSection]; ok {
		if err := json.Unmarshal(raw, &azure); err != nil {
			return err
		}
	}
	for k, v := range old {
		if _, ok := azure[k]; !ok {
			azure[k] = v
		}
		delete(all, k)
	}
	raw, err := json.Marshal(azure)
	if err != nil {
		return err
	}
	all[azureSection] = raw
	if b, err = json.Marshal(all); err != nil {
		return err
	}
	return json.Unmarshal(b, (*plain)(p))
}
