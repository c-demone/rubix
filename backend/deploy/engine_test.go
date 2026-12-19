package deploy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/engine"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/state"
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
	tf, _, err := svc.engineFor(context.Background())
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

func TestEncryptedStateBackend(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	svc.State = &state.Local{Dir: t.TempDir(), Keys: &state.Keychain{Secrets: &keystore.Memory{}}}
	// Wrap the fake engine: record the backend's address and print its
	// token, which must not reach the log.
	wrap := filepath.Join(t.TempDir(), "tofu")
	script := "#!/bin/sh\necho \"$TF_HTTP_ADDRESS\" >> backend-addr\necho \"token $TF_HTTP_PASSWORD\" >&2\nexec " + svc.TF.Bin + " \"$@\"\n"
	if err := os.WriteFile(wrap, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	svc.TF.Bin = wrap

	// State from before encryption, in the run folder.
	dir := filepath.Join(svc.WorkRoot, d.Metadata.ID+"-"+conn)
	_ = os.MkdirAll(dir, 0o700)
	old := `{"version":4,"serial":7,"lineage":"abc","resources":[]}`
	_ = os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(old), 0o600)

	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	if end := ev[len(ev)-1]; end.Status != Done {
		t.Fatalf("end = %+v", end)
	}
	if _, err := os.Stat(filepath.Join(dir, "terraform.tfstate")); !os.IsNotExist(err) {
		t.Error("plain state left in the run folder")
	}
	if got, err := svc.State.Get(filepath.Base(dir)); err != nil || string(got) != old {
		t.Errorf("imported state = %s, %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, backendFile)); !strings.Contains(string(b), `backend "http"`) {
		t.Errorf("backend.tf = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "backend-addr")); !strings.Contains(string(b), "http://127.0.0.1:") {
		t.Errorf("engine got no backend address: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calls")); !strings.Contains(string(b), "init -input=false -no-color -reconfigure") {
		t.Errorf("calls = %q", b)
	}
	seen := false
	for _, e := range ev {
		if strings.HasPrefix(e.Message, "token ") {
			seen = true
			if e.Message != "token ***" {
				t.Errorf("backend token in the log: %q", e.Message)
			}
		}
	}
	if !seen {
		t.Error("the engine's stderr line never reached the log")
	}
	// Backups are the encrypted file as stored.
	svc.BackupRoot = t.TempDir()
	path, err := svc.backupState(run, "destroy")
	if err != nil || !strings.HasSuffix(path, state.Ext) {
		t.Fatalf("backup %q, %v", path, err)
	}
	if b, _ := os.ReadFile(path); !strings.Contains(string(b), state.Format) {
		t.Error("backup isn't encrypted")
	}
}

func TestMoveStateToSharedStore(t *testing.T) {
	keys := &state.Keychain{Secrets: &keystore.Memory{}}
	local := &state.Local{Dir: t.TempDir(), Keys: keys}
	shared := &state.Local{Dir: t.TempDir(), Keys: keys} // stands in for Azure
	h := NewHub()
	old := `{"version":4,"serial":2,"lineage":"L","resources":[]}`

	// Nothing local: nothing to move.
	if err := moveState(h, local, "d1-c1", shared, "d1", "me"); err != nil {
		t.Fatal(err)
	}
	_ = local.Put("d1-c1", []byte(old), "me")
	if err := moveState(h, local, "d1-c1", shared, "d1", "me"); err != nil {
		t.Fatal(err)
	}
	if got, _ := shared.Get("d1"); string(got) != old {
		t.Fatal("not moved")
	}
	if got, _ := local.Get("d1-c1"); got != nil {
		t.Fatal("local copy left after the move")
	}
	// State in both places is refused, and nothing is deleted.
	_ = local.Put("d1-c1", []byte(old), "me")
	if err := moveState(h, local, "d1-c1", shared, "d1", "me"); err == nil || !strings.Contains(err.Error(), "won't pick") {
		t.Fatalf("both: %v", err)
	}
	if got, _ := local.Get("d1-c1"); got == nil {
		t.Fatal("local copy deleted on refusal")
	}
}

func TestProductionNeedsSharedStateWhenAsked(t *testing.T) {
	svc, conn, d := setup(t)
	d.Metadata.Environment = ir.EnvProduction
	req := Request{Diagram: d, Connection: conn, Action: ActionApply, SharedStateForProduction: true}
	if _, err := svc.Start(req); err != ErrProductionLocalState {
		t.Fatalf("err = %v", err)
	}
	req.Action = ActionPlan // planning is still allowed
	run, err := svc.Start(req)
	if err != nil {
		t.Fatalf("plan refused: %v", err)
	}
	wait(t, run) // let it finish before the next test registers compilers
}

func TestStateChecksStopOnlyProductionDeploys(t *testing.T) {
	bad := []options.Finding{{Rule: options.RuleStateStorage, Error: true, Message: "stx accepts storage account keys", Hint: "Turn it off."}}
	role := []options.Finding{{Rule: options.RuleDeployerRole, Message: "deploys as Owner"}}
	for _, prod := range []bool{false, true} {
		svc, conn, d := setup(t)
		svc.Preflight = fakePreflight{state: bad, role: role}
		if prod {
			d.Metadata.Environment = ir.EnvProduction
		}
		run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply})
		if err != nil {
			t.Fatal(err)
		}
		ev := wait(t, run)
		end := ev[len(ev)-1]
		log := ""
		for _, e := range ev {
			log += e.Message + "\n"
		}
		if prod && (end.Status != Failed || !strings.Contains(end.Message, "accepts storage account keys")) {
			t.Errorf("production: %+v", end)
		}
		if !prod && end.Status != Done {
			t.Errorf("development: %+v", end)
		}
		if !strings.Contains(log, "deploys as Owner") || !strings.Contains(log, "(Turn it off.)") {
			t.Errorf("log lacks the warnings:\n%s", log)
		}
	}
}

func TestShippedLockFileIsUsed(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	svc.Engine = fakeEngine{bin: svc.TF.Bin, st: engine.Status{OK: true, Engine: engine.OpenTofu}}
	old := lockFile
	defer func() { lockFile = old }()
	lockFile = func(kind string) []byte {
		if kind != "tofu" {
			t.Errorf("asked for the %q lock file", kind)
		}
		return []byte("# shipped lock\n")
	}
	dir := filepath.Join(svc.WorkRoot, d.Metadata.ID+"-"+conn)
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, ".terraform.lock.hcl"), []byte(`provider "registry.opentofu.org/hashicorp/azurerm" {`+"\n  version = \"3.117.0\"\n}\n"), 0o600)
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	wait(t, run)
	if b, _ := os.ReadFile(filepath.Join(dir, ".terraform.lock.hcl")); string(b) != "# shipped lock\n" {
		t.Errorf("lock file = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "calls")); strings.Contains(string(b), "-upgrade") {
		t.Errorf("init upgraded despite the lock file: %s", b)
	}
}
