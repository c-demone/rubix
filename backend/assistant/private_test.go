package assistant

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func TestPrivate(t *testing.T) {
	const sub, obj = "11111111-2222-3333-4444-555555555555", "99999999-8888-7777-6666-555555555555"
	script := "#!/bin/sh\nexport TOKEN=\"hunter2-very-secret\"\n"
	d := ir.Diagram{
		Metadata: ir.Metadata{Name: "web", Target: &ir.Target{Tenant: obj, Scope: sub}, Budget: &ir.Budget{Emails: []string{"dana.ops@contoso.com"}}},
		Resources: []ir.Resource{
			{ID: "hub", Type: ir.TypeExistingVNet, Name: "hub", Properties: ir.Properties{CIDRBlock: "10.0.0.0/16",
				ExistingID: "/subscriptions/" + sub + "/resourceGroups/rg-net/providers/Microsoft.Network/virtualNetworks/vnet-hub"}},
			{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-web", Properties: ir.Properties{Size: "Standard_B2s", CustomData: script, SSHKey: "ssh-ed25519 AAAAC3Nza dana", AdminPassword: "P@ssw0rd-9"}},
			{ID: "vm2", Type: ir.TypeVirtualMachine, Name: "vm-2", Properties: ir.Properties{SSHKey: ir.SSHKeyFromConnection}},
		},
	}
	p := NewPrivate()
	p.Learn(&d)
	raw, _ := json.Marshal(map[string]any{"diagram": d})
	out := p.Hide(string(raw))
	for _, not := range []string{sub, obj, "contoso", "hunter2", "AAAAC3Nza", "P@ssw0rd"} {
		if strings.Contains(out, not) {
			t.Errorf("%q reached the provider:\n%s", not, out)
		}
	}
	for _, want := range []string{"vm-web", "Standard_B2s", "10.0.0.0/16", "vnet-hub", ir.SSHKeyFromConnection} {
		if !strings.Contains(out, want) {
			t.Errorf("the design needs %q:\n%s", want, out)
		}
	}
	// What comes back is the diagram as it was, and a hidden result can still be validated.
	var hidden struct{ Diagram ir.Diagram }
	if err := json.Unmarshal([]byte(out), &hidden); err != nil {
		t.Fatal(err)
	}
	if _, ok := ir.ParseVNetID(hidden.Diagram.Resources[0].Properties.ExistingID); !ok {
		t.Error("the stand-in isn't a valid Azure ID")
	}
	var back, was any
	_ = json.Unmarshal(p.Restore(json.RawMessage(out)), &back)
	_ = json.Unmarshal(raw, &was)
	a, _ := json.Marshal(back)
	b, _ := json.Marshal(was)
	if string(a) != string(b) {
		t.Errorf("restored:\n%s\nwant:\n%s", a, b)
	}

	// Generated Terraform quotes secrets inside a longer string.
	hcl, _ := json.Marshal(map[string]string{"main.tf": `custom_data = base64encode("#!/bin/sh\nexport TOKEN=\"hunter2-very-secret\"\n")` + "\nsubscription_id = \"" + sub + `"`})
	if got := p.Hide(string(hcl)); strings.Contains(got, "hunter2") || strings.Contains(got, sub) {
		t.Errorf("in Terraform: %s", got)
	}
	// The same ID gets the same stand-in, so the model can still tell two apart.
	if p.Hide(sub) != p.Hide(sub) || p.Hide(sub) == p.Hide(obj) || p.Hide(p.Hide(sub)) != p.Hide(sub) {
		t.Error("stand-ins aren't stable")
	}
}
