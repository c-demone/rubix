package templates_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/c-demone/rubix/backend/compiler/azure"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

func TestEveryTemplateValidatesAndCompiles(t *testing.T) {
	all, err := templates.All()
	if err != nil || len(all) < 3 {
		t.Fatalf("templates: %v (%d)", err, len(all))
	}
	if all[0].ID != "network-starter" {
		t.Fatalf("the simplest template should be first, got %s", all[0].ID)
	}
	for _, tp := range all {
		d := tp.Diagram
		if err := ir.Validate(&d); err != nil {
			t.Errorf("%s does not validate: %v", tp.ID, err)
			continue
		}
		c, _ := compiler.New(d.Metadata.Provider)
		res, err := c.Compile(&d)
		if err != nil {
			t.Errorf("%s does not compile: %v", tp.ID, err)
			continue
		}
		// every resource in the diagram must produce something in the index
		produced := map[string]bool{}
		for _, id := range res.Index {
			produced[id] = true
		}
		for _, r := range d.Resources {
			if !produced[r.ID] {
				t.Errorf("%s: %s (%s) has no Terraform address", tp.ID, r.ID, r.Name)
			}
		}
		if strings.Contains(res.Files["main.tf"], "client_secret") {
			t.Errorf("%s leaks credentials", tp.ID)
		}
	}
}

func TestHPCTemplateShape(t *testing.T) {
	tp, ok := templates.Get("hpc-cluster")
	if !ok {
		t.Fatal("missing")
	}
	counts := map[ir.ResourceType]int{}
	for _, r := range tp.Diagram.Resources {
		counts[r.Type]++
	}
	if counts[ir.TypeVirtualMachine] != 6 || counts[ir.TypeSubnet] != 3 || counts[ir.TypeFileShare] != 1 || counts[ir.TypePrivateEndpoint] != 1 {
		t.Fatalf("unexpected shape: %v", counts)
	}
	if len(tp.Needs) == 0 {
		t.Fatal("HPC template must tell the user what to fill in")
	}
}

// With RUBIX_EMIT_DIR set, writes each template's compiled main.tf to
// <dir>/<template-id>/ so CI can run terraform against it offline.
func TestEmitForTerraformCI(t *testing.T) {
	dir := os.Getenv("RUBIX_EMIT_DIR")
	if dir == "" {
		t.Skip("RUBIX_EMIT_DIR not set")
	}
	all, _ := templates.All()
	for _, tp := range all {
		d := tp.Diagram
		c, _ := compiler.New(d.Metadata.Provider)
		res, err := c.Compile(&d)
		if err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, tp.ID)
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, body := range res.Files {
			if err := os.WriteFile(filepath.Join(out, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := writeMockTest(filepath.Join(out, "tests"), &d, res.Index); err != nil {
			t.Fatal(err)
		}
	}
}

// writeMockTest writes the shared mock test, plus an override for each subnet
// whose name Azure fixes: azurerm checks that the subnet a firewall or Bastion
// gets is named AzureFirewallSubnet or AzureBastionSubnet, and the mock's
// default subnet ID isn't.
func writeMockTest(dir string, d *ir.Diagram, index map[string]string) error {
	body, err := os.ReadFile(filepath.Join("tftest", "mock.tftest.hcl"))
	if err != nil {
		return err
	}
	byID := map[string]string{}
	for addr, id := range index {
		if strings.HasPrefix(addr, "azurerm_subnet.") {
			byID[id] = addr
		}
	}
	var extra strings.Builder
	for _, r := range d.Resources {
		fixed := r.Name == ir.FirewallSubnetName || r.Name == ir.BastionSubnetName || r.Name == ir.FirewallManagementSubnetName
		if addr := byID[r.ID]; r.Type == ir.TypeSubnet && fixed && addr != "" {
			fmt.Fprintf(&extra, "\noverride_resource {\n  target = %s\n  values = { id = \"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg-mock/providers/Microsoft.Network/virtualNetworks/vnet-mock/subnets/%s\" }\n}\n", addr, r.Name)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "mock.tftest.hcl"), append(body, extra.String()...), 0o644)
}

// Templates with Linux VMs and placeholder keys must ask the deploy for the
// SSH key from the connection, so a real deploy gets TF_VAR_admin_ssh_public_key.
func TestLinuxTemplatesRequestSSHKey(t *testing.T) {
	for _, id := range []string{"hpc-cluster", "web-tier", "secure-hpc-landing-zone", "small-business-web-app", "cyclecloud"} {
		tp, _ := templates.Get(id)
		d := tp.Diagram
		c, _ := compiler.New(d.Metadata.Provider)
		res, err := c.Compile(&d)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Inputs) != 1 || res.Inputs[0] != compiler.InputSSHPublicKey {
			t.Errorf("%s: inputs = %v, want [%s]", id, res.Inputs, compiler.InputSSHPublicKey)
		}
	}
}

func TestTemplatesHaveCostEstimates(t *testing.T) {
	all, _ := templates.All()
	for _, tp := range all {
		if tp.ApproxMonthlyUSD < 0 {
			t.Errorf("%s: negative cost", tp.ID)
		}
	}
	if tp, _ := templates.Get("hpc-cluster"); tp.ApproxMonthlyUSD == 0 {
		t.Error("HPC template should carry a cost estimate")
	}
}

// Templates place every resource in a container its type allows.
func TestTemplateParentsMatchSchema(t *testing.T) {
	parents := map[ir.ResourceType][]ir.ResourceType{}
	for _, ti := range ir.EditorSchema().Types {
		parents[ti.Type] = ti.Parents
	}
	all, err := templates.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, tpl := range all {
		byID := map[string]ir.Resource{}
		for _, r := range tpl.Diagram.Resources {
			byID[r.ID] = r
		}
		for _, r := range tpl.Diagram.Resources {
			if r.ContainerID == "" {
				continue
			}
			ok := false
			for _, p := range parents[r.Type] {
				ok = ok || byID[r.ContainerID].Type == p
			}
			if !ok {
				t.Errorf("%s: %s (%s) sits in %s", tpl.ID, r.ID, r.Type, byID[r.ContainerID].Type)
			}
		}
	}
}

// The start screen lists templates under their group's heading, each with a
// one-line summary. A new template must say both and take a place in the order.
func TestEveryTemplateIsListed(t *testing.T) {
	all, _ := templates.All()
	seen, last := map[string]bool{}, ""
	for i, tp := range all {
		if n := len(tp.Summary); n < 20 || n > 64 {
			t.Errorf("%s: summary should be one short line, got %d characters", tp.ID, n)
		}
		if tp.Group == "" {
			t.Errorf("%s has no group", tp.ID)
		}
		if tp.Group != last && seen[tp.Group] {
			t.Errorf("%s: group %q is split up; check the order", tp.ID, tp.Group)
		}
		if i > 0 && tp.ID == all[i-1].ID {
			t.Errorf("%s is listed twice", tp.ID)
		}
		seen[tp.Group], last = true, tp.Group
		if !templates.Ordered(tp.ID) {
			t.Errorf("%s isn't in the start screen's order", tp.ID)
		}
	}
}
