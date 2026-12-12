package api_test

import (
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/ir"
)

func TestRedact(t *testing.T) {
	cases := map[string]string{
		"sub 11111111-2222-3333-4444-555566667777 here": "sub xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx7777 here",
		"chris@example.com signed in":                   "***@example.com signed in",
		"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA chris@pc": "ssh-ed25519 (key removed)",
		"Authorization: Bearer eyJ0eXAi.abc.def":        "Authorization: Bearer (removed)",
		"AccountKey=abc123==;EndpointSuffix":            "AccountKey=(removed);EndpointSuffix",
		"plain text stays":                              "plain text stays",
	}
	for in, want := range cases {
		if got := api.Redact(in); got != want {
			t.Errorf("Redact(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRedactDiagram(t *testing.T) {
	d := &ir.Diagram{
		Metadata: ir.Metadata{Name: "lab", Target: &ir.Target{Tenant: "11111111-2222-3333-4444-555566667777"}},
		Resources: []ir.Resource{{ID: "vm1", Type: ir.TypeVirtualMachine, Properties: ir.Properties{
			AdminUsername: "azureuser", AdminPassword: "Sup3rSecret!", SSHKey: "ssh-ed25519 AAAA me@pc", CustomData: "token=abc",
		}}},
	}
	out := string(api.RedactDiagram(d))
	for _, leak := range []string{"Sup3rSecret", "AAAA", "token=abc", "555566667777"} {
		if strings.Contains(out, leak) {
			t.Errorf("leaked %q: %s", leak, out)
		}
	}
	for _, keep := range []string{"azureuser", `"lab"`, "xxxxxxxx7777", "(removed)"} {
		if !strings.Contains(out, keep) {
			t.Errorf("missing %q: %s", keep, out)
		}
	}
}

func TestDiagnosticsEndpoint(t *testing.T) {
	ts, _ := server(t)
	r, b := do(t, "POST", ts.URL+"/diagnostics", map[string]any{"diagram": map[string]any{"metadata": map[string]any{"name": "lab", "provider": "azure"}}}, token)
	if r.StatusCode != 200 {
		t.Fatalf("%d %s", r.StatusCode, b)
	}
	for _, want := range []string{`"rubix":"t"`, "4.x\"", `"connections":[]`, `"terraform":`, `"name":"lab"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("missing %s in %s", want, b)
		}
	}
	if r, b := do(t, "POST", ts.URL+"/diagnostics", nil, token); r.StatusCode != 200 || strings.Contains(string(b), `"diagram"`) {
		t.Fatalf("no body: %d %s", r.StatusCode, b)
	}
}
