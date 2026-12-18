package ir

import (
	"strings"
	"testing"
)

func TestStateLocationValidation(t *testing.T) {
	ok := &StateLocation{Store: "azure", Account: "stteamstate", Container: "team-hpc", Key: "https://kv-state.vault.azure.net/keys/team-hpc"}
	for name, c := range map[string]struct {
		loc  *StateLocation
		want string
	}{
		"ok":        {ok, ""},
		"store":     {&StateLocation{Store: "s3", Account: ok.Account, Container: ok.Container, Key: ok.Key}, "not \"s3\""},
		"account":   {&StateLocation{Store: "azure", Account: "Bad_Name", Container: ok.Container, Key: ok.Key}, "storage account name"},
		"container": {&StateLocation{Store: "azure", Account: ok.Account, Container: "a--b", Key: ok.Key}, "container name"},
		"no key":    {&StateLocation{Store: "azure", Account: ok.Account, Container: ok.Container}, "Key Vault key"},
		"not vault": {&StateLocation{Store: "azure", Account: ok.Account, Container: ok.Container, Key: "https://example.com/keys/x"}, "Key Vault key"},
	} {
		d := &Diagram{Version: Version, Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "canadacentral", State: c.loc}}
		err := Validate(d)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %s, got %v", name, c.want, err)
		}
	}
}
