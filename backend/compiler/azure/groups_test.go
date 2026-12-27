package azure_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

func compile(t *testing.T, d *ir.Diagram) map[string]string {
	t.Helper()
	c, err := compiler.New(ir.ProviderAzure)
	if err != nil {
		t.Fatal(err)
	}
	res, err := c.Compile(d)
	if err != nil {
		t.Fatalf("%s: %v", d.Metadata.Name, err)
	}
	b, _ := json.Marshal(res)
	return map[string]string{"all": string(b)}
}

// nest puts every box back inside its resource group, as files written before
// v0.9 have it.
func nest(d *ir.Diagram) *ir.Diagram {
	out := *d
	out.Resources = append([]ir.Resource{}, d.Resources...)
	out.Edges = append([]ir.Edge{}, d.Edges...)
	for i, r := range out.Resources {
		if r.ResourceGroup != "" && r.ContainerID == "" {
			out.Edges = append(out.Edges, ir.Edge{ID: "nest-" + r.ID, Source: r.ID, Target: r.ResourceGroup, Relationship: ir.RelBelongsTo})
			out.Resources[i].ContainerID, out.Resources[i].ResourceGroup = r.ResourceGroup, ""
		}
	}
	return &out
}

// The resource group used to be a box around everything. Diagrams saved then
// must deploy exactly the same as ones saved now, or opening an old file and
// planning it would move things in Azure.
func TestGroupsAsBoxesOrSettingsCompileTheSame(t *testing.T) {
	all, err := templates.All()
	if err != nil {
		t.Fatal(err)
	}
	ds := map[string]*ir.Diagram{}
	for i := range all {
		ds["template "+all[i].ID] = &all[i].Diagram
	}
	files, _ := filepath.Glob("../../../examples/*/*.rbx")
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var d ir.Diagram
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		ds[f] = &d
	}
	if len(ds) < 15 {
		t.Fatalf("only %d diagrams", len(ds))
	}
	for name, d := range ds {
		for _, env := range []ir.Environment{"", ir.EnvProduction} {
			d.Metadata.Environment = env
			flat := *d
			ir.FlattenGroups(&flat)
			for _, r := range flat.Resources {
				if ir.HasGroup(r.Type) && ir.ResourceGroupOf(&flat, r.ID) == "" {
					t.Errorf("%s: %s has no group after flattening", name, r.ID)
				}
			}
			a, b := compile(t, nest(&flat))["all"], compile(t, &flat)["all"]
			if a != b {
				t.Errorf("%s (%q) compiles differently as a box and as a setting", name, env)
			}
		}
	}
}

// A VM in a shared network, but in its application's resource group.
func TestGroupOfItsOwn(t *testing.T) {
	tpl, _ := templates.Get("web-tier")
	d := tpl.Diagram
	ir.FlattenGroups(&d)
	d.Resources = append(d.Resources, ir.Resource{ID: "app", Type: ir.TypeResourceGroup, Name: "rg-app", Provider: ir.ProviderAzure,
		Properties: ir.Properties{Tags: map[string]string{"team": "web"}}})
	for i := range d.Resources {
		if d.Resources[i].ID == "vm-web1" {
			d.Resources[i].ResourceGroup = "app"
		}
	}
	if is := compiler.Issues(&d); len(is) > 0 {
		t.Fatalf("%+v", is)
	}
	c, _ := compiler.New(ir.ProviderAzure)
	res, err := c.Compile(&d)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(res)
	hcl := strings.ReplaceAll(string(b), `\n`, "\n")
	block := func(head string) string {
		_, rest, ok := strings.Cut(hcl, head)
		if !ok {
			t.Fatalf("no %s", head)
		}
		out, _, _ := strings.Cut(rest, "\n}\n")
		return out
	}
	// The VM and what Azure makes with it are in its group, with its tags.
	for _, head := range []string{`\"azurerm_linux_virtual_machine\" \"vm_web_1\"`, `\"azurerm_network_interface\" \"vm_web_1_nic\"`} {
		if got := block(head); !strings.Contains(got, "azurerm_resource_group.rg_app.name") || !strings.Contains(got, `team`) {
			t.Errorf("%s:\n%s", head, got)
		}
	}
	// Its neighbour and its network stay where they were.
	for _, head := range []string{`\"azurerm_linux_virtual_machine\" \"vm_web_2\"`, `\"azurerm_virtual_network\" \"vnet_web\"`, `\"azurerm_subnet\" \"snet_app\"`} {
		if got := block(head); !strings.Contains(got, "azurerm_resource_group.rg_web.name") {
			t.Errorf("%s:\n%s", head, got)
		}
	}
}

func TestGroupIsChecked(t *testing.T) {
	tpl, _ := templates.Get("web-tier")
	for name, change := range map[string]func(r *ir.Resource) bool{
		"a group that's gone": func(r *ir.Resource) bool { r.ResourceGroup = "nope"; return r.ID == "vm-web1" },
		"not a group":         func(r *ir.Resource) bool { r.ResourceGroup = "vnet"; return r.ID == "vm-web1" },
		"a subnet's own":      func(r *ir.Resource) bool { r.ResourceGroup = "rg"; return r.ID == "snet-app" },
	} {
		d := tpl.Diagram
		d.Resources = append([]ir.Resource{}, d.Resources...)
		for i := range d.Resources {
			r := d.Resources[i]
			if change(&r) {
				d.Resources[i] = r
			}
		}
		found := false
		for _, is := range compiler.Issues(&d) {
			found = found || is.Field == "resource_group"
		}
		if !found {
			t.Errorf("%s: accepted", name)
		}
	}
}
