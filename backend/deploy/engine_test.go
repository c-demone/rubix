package deploy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/engine"
	"github.com/c-demone/rubix/backend/ir"
)

type fakeEngine struct {
	bin string
	st  engine.Status
}

func (f fakeEngine) Bin() string                         { return f.bin }
func (f fakeEngine) Check(context.Context) engine.Status { return f.st }

func TestStartRefusesAMissingEngine(t *testing.T) {
	svc, conn, d := setup(t)
	svc.Engine = fakeEngine{st: engine.Status{Message: "OpenTofu wasn't found on your PATH"}}
	_, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err == nil || !strings.Contains(err.Error(), "OpenTofu wasn't found") {
		t.Fatalf("err = %v", err)
	}
}

func TestStartRunsTheChosenEngine(t *testing.T) {
	svc, conn, d := setup(t)
	svc.Engine = fakeEngine{bin: svc.TF.Bin, st: engine.Status{OK: true}}
	svc.TF = Terraform{Bin: "/nonexistent/terraform"} // must not be used
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	if end := wait(t, run); end[len(end)-1].Status != Done {
		t.Fatalf("end = %+v", end[len(end)-1])
	}
}

func TestDemoModeSkipsTheEngineCheck(t *testing.T) {
	svc := &Service{TF: Terraform{Bin: "rubixd", Prefix: []string{"--fake"}}, Engine: fakeEngine{}}
	tf, err := svc.engineFor(context.Background())
	if err != nil || tf.Bin != "rubixd" {
		t.Fatalf("tf = %+v, err %v", tf, err)
	}
}

func TestLockedMajorReadsBothRegistries(t *testing.T) {
	cases := map[string]string{
		"": "",
		`provider "registry.terraform.io/hashicorp/azurerm" {` + "\n  version = \"3.117.0\"\n}": "3",
		`provider "registry.opentofu.org/hashicorp/azurerm" {` + "\n  version = \"4.81.0\"\n}":  "4",
		// Run with both engines: the older entry wins, so init upgrades.
		`provider "registry.opentofu.org/hashicorp/azurerm" {` + "\n  version = \"4.81.0\"\n}\n" +
			`provider "registry.terraform.io/hashicorp/azurerm" {` + "\n  version = \"3.117.0\"\n}": "3",
	}
	for lock, want := range cases {
		dir := t.TempDir()
		if lock != "" {
			if err := os.WriteFile(filepath.Join(dir, ".terraform.lock.hcl"), []byte(lock), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got := lockedMajor(dir, "hashicorp/azurerm"); got != want {
			t.Errorf("lockedMajor(%q) = %q, want %q", lock, got, want)
		}
	}
}
