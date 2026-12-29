package ir

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A diagram from before format 2 reads the same as one that has Azure's
// settings in their section, and is written the new way.
func TestReadsFormat1(t *testing.T) {
	for _, in := range []string{
		`{"os":"ubuntu-22.04","size":"Standard_B1s"}`,
		`{"os":"ubuntu-22.04","azure":{"size":"Standard_B1s"}}`,
		`{"os":"ubuntu-22.04","size":"Standard_D2s_v5","azure":{"size":"Standard_B1s"}}`, // the section wins
	} {
		var p Properties
		if err := json.Unmarshal([]byte(in), &p); err != nil {
			t.Fatal(err)
		}
		if p.Size != "Standard_B1s" || p.OS != "ubuntu-22.04" {
			t.Errorf("%s read as %q, %q", in, p.Size, p.OS)
		}
		out, _ := json.Marshal(p)
		if string(out) != `{"azure":{"size":"Standard_B1s"},"os":"ubuntu-22.04"}` {
			t.Errorf("wrote %s", out)
		}
	}
	if out, _ := json.Marshal(Properties{OS: "debian-12"}); string(out) != `{"os":"debian-12"}` {
		t.Errorf("an empty section was written: %s", out)
	}
	if err := json.Unmarshal([]byte(`{"size":5}`), &Properties{}); err == nil {
		t.Error("a wrong type was accepted")
	}
}

func TestPropertyPath(t *testing.T) {
	for in, want := range map[string]string{
		"ingress[0].cidr": "properties.ingress[0].cidr", "kv_network": "properties.azure.kv_network",
		"firewall_allow[2]": "properties.azure.firewall_allow[2]",
	} {
		if got := PropertyPath(in); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

// The window upgrades files itself, so it has its own list of what moved.
func TestWindowKnowsTheSameKeys(t *testing.T) {
	raw, err := os.ReadFile("../../frontend/src/lib/clouds.ts")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)AZURE_KEYS = `(.*?)`").FindSubmatch(raw)
	if m == nil {
		t.Fatal("no AZURE_KEYS")
	}
	got := strings.Fields(string(m[1]))
	var want []string
	for k := range AzureKeys {
		want = append(want, k)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("clouds.ts has\n%v\nwant\n%v", got, want)
	}
}
