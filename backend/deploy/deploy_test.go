package deploy

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/auth/azure"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/options"
)

// ---- translator -------------------------------------------------------------

func TestTranslatorProgressFromTerraformJSON(t *testing.T) {
	h := NewHub()
	tr := NewTranslator(h, map[string]string{"azurerm_virtual_machine.vm": "res-vm"})
	for _, l := range []string{
		`{"type":"planned_change","change":{"resource":{"addr":"azurerm_virtual_machine.vm"},"action":"create"}}`,
		`{"type":"change_summary","changes":{"add":2,"change":0,"remove":0,"operation":"plan"}}`,
		`{"type":"apply_start","hook":{"resource":{"addr":"azurerm_virtual_machine.vm"},"action":"create"}}`,
		`{"type":"apply_progress","hook":{"resource":{"addr":"azurerm_virtual_machine.vm"},"action":"create","elapsed_seconds":10}}`,
		`{"type":"apply_complete","hook":{"resource":{"addr":"azurerm_virtual_machine.vm"},"action":"create","elapsed_seconds":14}}`,
		`{"type":"apply_errored","hook":{"resource":{"addr":"azurerm_subnet.s"},"action":"create","elapsed_seconds":2}}`,
		`not json at all`,
	} {
		tr.Line(l)
	}
	var progress []Event
	var vmStates []Status
	var sawText, sawErr bool
	for _, e := range h.Events() {
		if e.Kind == KindProgress {
			progress = append(progress, e)
		}
		if e.Kind == KindResource && e.Addr == "azurerm_virtual_machine.vm" {
			if e.NodeID != "res-vm" {
				t.Fatalf("node id not mapped: %+v", e)
			}
			vmStates = append(vmStates, e.Status)
		}
		if e.Kind == KindLog && e.Message == "not json at all" {
			sawText = true
		}
		if e.Kind == KindResource && e.Status == Failed {
			sawErr = true
		}
	}
	last := progress[len(progress)-1]
	if last.Done != 1 || last.Total != 2 {
		t.Fatalf("progress = %d/%d, want 1/2", last.Done, last.Total)
	}
	want := []Status{Pending, Running, Running, Done}
	if len(vmStates) != len(want) {
		t.Fatalf("vm states %v", vmStates)
	}
	for i := range want {
		if vmStates[i] != want[i] {
			t.Fatalf("vm states %v, want %v", vmStates, want)
		}
	}
	if !sawText || !sawErr {
		t.Fatalf("plain text kept=%v failure surfaced=%v", sawText, sawErr)
	}
}

func TestSensitiveOutputsAreMasked(t *testing.T) {
	h := NewHub()
	NewTranslator(h, nil).Line(`{"type":"outputs","outputs":{"ip":{"value":"1.2.3.4","sensitive":false},"pw":{"value":"hunter2","sensitive":true}}}`)
	o := h.Events()[0].Outputs
	if o["ip"] != "1.2.3.4" || o["pw"] != "(sensitive)" {
		t.Fatalf("%v", o)
	}
}

func TestRedactor(t *testing.T) {
	r := NewRedactor([]string{"ARM_CLIENT_SECRET=s3cr3t-value", "ARM_TENANT_ID=abc", "ARM_CLIENT_CERTIFICATE_PATH=/tmp/x.pfx"})
	got := r.Clean("auth failed for s3cr3t-value in /tmp/x.pfx")
	if strings.Contains(got, "s3cr3t-value") || !strings.Contains(got, "/tmp/x.pfx") {
		t.Fatalf("%q", got)
	}
}

func TestHubReplayForLateSubscriber(t *testing.T) {
	h := NewHub()
	h.Log("info", "one")
	h.Log("info", "two")
	past, ch := h.Subscribe()
	if len(past) != 2 {
		t.Fatal("no replay")
	}
	h.Log("info", "three")
	if e := <-ch; e.Message != "three" || e.Seq != 3 {
		t.Fatalf("%+v", e)
	}
	h.Close()
	if _, ok := <-ch; ok {
		t.Fatal("channel not closed")
	}
	_, ch2 := h.Subscribe()
	if _, ok := <-ch2; ok {
		t.Fatal("post-close subscribe should be closed")
	}
}

// ---- pipeline with a fake terraform -------------------------------------------

type fakeCompiler struct{}

func (fakeCompiler) Compile(d *ir.Diagram) (*compiler.Result, error) {
	return &compiler.Result{
		Files: map[string]string{"main.tf": "# fake"},
		Index: map[string]string{"azurerm_resource_group.rg": "rg-1"},
	}, nil
}

const fakeTF = `#!/bin/sh
echo "$@" >> calls
case "$1" in
 init) echo "Terraform has been successfully initialized!" ;;
 plan)
  if [ "$2" = "-destroy" ]; then
   for a in $(cat deployed 2>/dev/null || echo azurerm_resource_group.rg); do
    echo "{\"type\":\"planned_change\",\"change\":{\"resource\":{\"addr\":\"$a\"},\"action\":\"delete\"}}"
   done
   echo destroy > tfplan
   exit 0
  fi
  echo '{"type":"planned_change","change":{"resource":{"addr":"azurerm_resource_group.rg"},"action":"create"}}'
  for c in $(cat changes 2>/dev/null); do
   echo "{\"type\":\"planned_change\",\"change\":{\"resource\":{\"addr\":\"${c#*:}\"},\"action\":\"${c%%:*}\"}}"
  done
  echo '{"type":"change_summary","changes":{"add":1,"change":0,"remove":0,"operation":"plan"}}'
  echo plan > tfplan ;;
 apply)
  if [ "$(cat tfplan)" = destroy ]; then
   echo '{"type":"change_summary","changes":{"add":0,"change":0,"remove":1,"operation":"destroy"}}'
   exit 0
  fi
  echo '{"type":"apply_start","hook":{"resource":{"addr":"azurerm_resource_group.rg"},"action":"create"}}'
  echo "token is $ARM_CLIENT_SECRET" >&2
  echo '{"type":"apply_complete","hook":{"resource":{"addr":"azurerm_resource_group.rg"},"action":"create","elapsed_seconds":3}}'
  echo '{"type":"change_summary","changes":{"add":1,"change":0,"remove":0,"operation":"apply"}}' ;;
 destroy) echo '{"type":"change_summary","changes":{"add":0,"change":0,"remove":1,"operation":"destroy"}}' ;;
esac
`

// needShell skips tests whose fake terraform is a #!/bin/sh script. On
// Windows the pipeline is covered end to end by deploy/faketf, a Go fake.
func needShell(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell-script fake terraform; on Windows the pipeline is covered by deploy/faketf")
	}
}

func setup(t *testing.T) (*Service, string, *ir.Diagram) {
	t.Helper()
	needShell(t)
	compiler.Register(ir.ProviderAzure, func() compiler.Compiler { return fakeCompiler{} })
	bin := filepath.Join(t.TempDir(), "terraform")
	if err := os.WriteFile(bin, []byte(fakeTF), 0o755); err != nil {
		t.Fatal(err)
	}
	m, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, azure.Methods()...)
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.Create(auth.NewConnection{Name: "t", Provider: ir.ProviderAzure, Method: "sp-secret", Tenant: "ten", Scope: "sub",
		Params: map[string]string{"client_id": "cid", "client_secret": "super-secret-value"}})
	if err != nil {
		t.Fatal(err)
	}
	d := &ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d1", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral",
		Target: &ir.Target{Tenant: "ten", Scope: "sub"}}}
	return &Service{Auth: m, TF: Terraform{Bin: bin}, WorkRoot: t.TempDir()}, c.ID, d
}

func wait(t *testing.T, r *Run) []Event {
	t.Helper()
	past, ch := r.Hub.Subscribe()
	ev := past
	timeout := time.After(10 * time.Second)
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				return ev
			}
			ev = append(ev, e)
		case <-timeout:
			t.Fatal("run did not finish")
		}
	}
}

func stepStatus(ev []Event, step string) Status {
	var s Status
	for _, e := range ev {
		if e.Kind == KindStep && e.Step == step {
			s = e.Status
		}
	}
	return s
}

func TestPipelinePlanOnly(t *testing.T) {
	svc, conn, d := setup(t)
	// ir.Validate requires a valid diagram; use one resource group.
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	end := ev[len(ev)-1]
	if end.Kind != KindEnd || end.Status != Done {
		t.Fatalf("end = %+v", end)
	}
	for _, s := range []string{StepValidate, StepAuth, StepCompile, StepInit, StepPlan} {
		if stepStatus(ev, s) != Done {
			t.Errorf("step %s = %q", s, stepStatus(ev, s))
		}
	}
	if stepStatus(ev, StepApply) != "" {
		t.Error("plan-only run must not apply")
	}
	if _, err := os.Stat(filepath.Join(run.Dir, "tfplan")); !os.IsNotExist(err) {
		t.Error("plan file left on disk")
	}
}

func TestPipelineApplyRedactsSecretsAndMapsNodes(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	if ev[len(ev)-1].Status != Done {
		t.Fatalf("failed: %+v", ev[len(ev)-1])
	}
	var mapped, leaked bool
	var lastProg Event
	for _, e := range ev {
		if strings.Contains(e.Message, "super-secret-value") {
			leaked = true
		}
		if e.Kind == KindResource && e.NodeID == "rg-1" && e.Status == Done {
			mapped = true
		}
		if e.Kind == KindProgress {
			lastProg = e
		}
	}
	if leaked {
		t.Fatal("secret reached the event stream")
	}
	if !mapped {
		t.Fatal("resource event not mapped to diagram node")
	}
	if lastProg.Done != 1 || lastProg.Total != 1 {
		t.Fatalf("progress %d/%d", lastProg.Done, lastProg.Total)
	}
}

func TestPipelineStopsOnWrongTarget(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	d.Metadata.Target = &ir.Target{Tenant: "some-other-tenant", Scope: "sub"}
	run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply})
	ev := wait(t, run)
	if stepStatus(ev, StepAuth) != Failed || stepStatus(ev, StepCompile) != "" {
		t.Fatalf("must fail at auth and never compile; auth=%q compile=%q", stepStatus(ev, StepAuth), stepStatus(ev, StepCompile))
	}
	if ev[len(ev)-1].Status != Failed {
		t.Fatal("run should end failed")
	}
}

// A diagram that doesn't say which subscription it deploys to never runs,
// even though the connection has a default one.
func TestPipelineNeedsTheDiagramsSubscription(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	for _, tg := range []*ir.Target{nil, {Tenant: "ten"}} {
		d.Metadata.Target = tg
		run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
		ev := wait(t, run)
		if stepStatus(ev, StepAuth) != Failed || !strings.Contains(ev[len(ev)-1].Message, "choose a subscription") {
			t.Fatalf("%+v: %+v", tg, ev[len(ev)-1])
		}
	}
}

// Destroy needs the diagram's name typed (not the subscription, which every
// diagram in it shares) and the list the user reviewed in the preview.
func TestDestroyNeedsTypedConfirmation(t *testing.T) {
	svc, conn, d := setup(t)
	d.Metadata.Name = "hpc-prod"
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	reviewed := []string{"azurerm_resource_group.rg"}
	for name, req := range map[string]Request{
		"no confirmation":        {Expect: reviewed},
		"subscription, not name": {Confirm: "sub", Expect: reviewed},
		"wrong case":             {Confirm: "HPC-prod", Expect: reviewed},
		"no reviewed list":       {Confirm: "hpc-prod"},
	} {
		req.Diagram, req.Connection, req.Action = d, conn, ActionDestroy
		if _, err := svc.Start(req); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := svc.Start(Request{Diagram: d, Connection: conn, Action: "wipe"}); err == nil {
		t.Error("unknown action accepted")
	}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy, Confirm: "hpc-prod", Expect: reviewed})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	if stepStatus(ev, StepPlan) != Done || stepStatus(ev, StepDestroy) != Done || ev[len(ev)-1].Status != Done {
		t.Fatalf("destroy did not run: plan=%q destroy=%q", stepStatus(ev, StepPlan), stepStatus(ev, StepDestroy))
	}
}

// The preview plans the destroy and lists it, data first; it removes nothing.
func TestDestroyPreview(t *testing.T) {
	svc, conn, d := setup(t)
	deployed(t, svc, conn, d, "azurerm_resource_group.rg", "azurerm_storage_account.st", "azurerm_virtual_network.vnet")
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroyPreview})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	var list []DestroyItem
	for _, e := range ev {
		if e.Kind == KindDestroyList {
			list = e.Items
		}
	}
	if stepStatus(ev, StepDestroy) != "" || stepStatus(ev, StepPreflight) != "" {
		t.Error("the preview must not destroy (or run preflight)")
	}
	if len(list) != 3 || list[0].Addr != "azurerm_storage_account.st" || !list[0].Data ||
		list[1].Type != "azurerm_resource_group" || list[1].NodeID != "rg-1" || list[1].Data {
		t.Fatalf("list: %+v", list)
	}
}

// If what would be destroyed changed since the review, nothing is destroyed.
func TestDestroyStopsWhenTheListChanged(t *testing.T) {
	svc, conn, d := setup(t)
	deployed(t, svc, conn, d, "azurerm_resource_group.rg", "azurerm_storage_account.st")
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy, Confirm: "d", Expect: []string{"azurerm_resource_group.rg"}})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	end := ev[len(ev)-1]
	if stepStatus(ev, StepDestroy) != "" || end.Status != Failed || !strings.Contains(end.Message, "changed since you reviewed it (1 new, 0 no longer there)") {
		t.Fatalf("destroy=%q end=%+v", stepStatus(ev, StepDestroy), end)
	}
}

// deployed tells the fake terraform what a destroy plan would remove: a file
// in the run's folder (terraform gets no environment Rubix didn't set).
func deployed(t *testing.T, svc *Service, conn string, d *ir.Diagram, addrs ...string) {
	t.Helper()
	dir := filepath.Join(svc.WorkRoot, d.Metadata.ID+"-"+conn)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "deployed"), []byte(strings.Join(addrs, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDestroyList(t *testing.T) {
	got := DestroyList([]string{"azurerm_subnet.a", "module.m.azurerm_managed_disk.d[0]", "azurerm_key_vault_secret.s", "azurerm_lb.lb"},
		map[string]string{"azurerm_subnet.a": "snet"})
	want := []string{"azurerm_key_vault_secret.s", "module.m.azurerm_managed_disk.d[0]", "azurerm_lb.lb", "azurerm_subnet.a"}
	for i, it := range got {
		if it.Addr != want[i] {
			t.Fatalf("order: %+v", got)
		}
	}
	if got[1].Type != "azurerm_managed_disk" || !got[1].Data || got[3].NodeID != "snet" || got[2].Data {
		t.Errorf("%+v", got)
	}
}

func TestCancelInterruptsRun(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	slow := filepath.Join(t.TempDir(), "terraform")
	_ = os.WriteFile(slow, []byte("#!/bin/sh\nexec sleep 30\n"), 0o755)
	svc.TF = Terraform{Bin: slow}
	run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	time.Sleep(300 * time.Millisecond)
	run.Cancel()
	ev := wait(t, run)
	if ev[len(ev)-1].Status != Failed {
		t.Fatal("cancelled run should end failed")
	}
}

var _ = context.Background

type fakePreflight struct {
	fs    []options.Finding
	err   error
	state []options.Finding
	role  []options.Finding
}

func (f fakePreflight) CheckState(context.Context, *ir.Diagram, string) ([]options.Finding, error) {
	return f.state, nil
}

func (f fakePreflight) CheckDeployerRole(context.Context, *ir.Diagram, string) ([]options.Finding, error) {
	return f.role, nil
}

func (f fakePreflight) Preflight(context.Context, *ir.Diagram, string) ([]options.Finding, error) {
	return f.fs, f.err
}

// Preflight: a size the subscription can't use stops Deploy before Terraform
// runs, but only warns on Plan; quota is always a warning; connections that
// can't look things up skip it.
func TestPipelinePreflight(t *testing.T) {
	cases := []struct {
		name   string
		pf     fakePreflight
		action Action
		status Status // the run's end
		log    string
	}{
		{"apply blocked", fakePreflight{fs: []options.Finding{{Resource: "rg-1", Error: true, Message: "vm: Standard_X isn't offered in canadacentral"}}},
			ActionApply, Failed, "error vm: Standard_X isn't offered in canadacentral"},
		{"plan warned", fakePreflight{fs: []options.Finding{{Resource: "rg-1", Error: true, Message: "vm: Standard_X isn't offered in canadacentral"}}},
			ActionPlan, Done, "warn vm: Standard_X isn't offered in canadacentral"},
		{"quota warns", fakePreflight{fs: []options.Finding{{Resource: "rg-1", Message: "need 8 vCPUs"}}}, ActionApply, Done, "warn need 8 vCPUs"},
		{"all good", fakePreflight{}, ActionApply, Done, "info every VM size is offered here and the vCPU quota has room"},
		{"no token", fakePreflight{err: auth.ErrNoToken}, ActionApply, Done, "info skipped the size and quota check"},
	}
	for _, c := range cases {
		svc, conn, d := setup(t)
		svc.Preflight = c.pf
		d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
		run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: c.action})
		if err != nil {
			t.Fatal(err)
		}
		ev := wait(t, run)
		var logs []string
		for _, e := range ev {
			if e.Kind == KindLog {
				logs = append(logs, e.Level+" "+e.Message)
			}
		}
		if end := ev[len(ev)-1]; end.Status != c.status || !strings.Contains(strings.Join(logs, "\n"), c.log) {
			t.Errorf("%s: end %s, logs:\n%s", c.name, end.Status, strings.Join(logs, "\n"))
		}
		if c.status == Failed && (stepStatus(ev, StepPreflight) != Failed || stepStatus(ev, StepCompile) != "") {
			t.Errorf("%s: preflight %q, compile %q", c.name, stepStatus(ev, StepPreflight), stepStatus(ev, StepCompile))
		}
	}
}

// Production can't be destroyed, by the diagram's own setting or because its
// connection is production; rubixd refuses before anything runs.
func TestProductionCantBeDestroyed(t *testing.T) {
	svc, conn, d := setup(t)
	d.Metadata.Name = "hpc"
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	try := func() error {
		for _, a := range []Action{ActionDestroyPreview, ActionDestroy} {
			if _, err := svc.Start(Request{Diagram: d, Connection: conn, Action: a, Confirm: "hpc", Expect: []string{"azurerm_resource_group.rg"}}); !errors.Is(err, ErrProductionDestroy) {
				return fmt.Errorf("%s: %v", a, err)
			}
		}
		return nil
	}
	d.Metadata.Environment = ir.EnvProduction
	if err := try(); err != nil {
		t.Fatal(err)
	}
	// Plan and Deploy still run.
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	if ev := wait(t, run); ev[len(ev)-1].Status != Done {
		t.Fatalf("plan in production: %+v", ev[len(ev)-1])
	}

	d.Metadata.Environment = ir.EnvDevelopment
	if _, err := svc.Auth.SetProduction(conn, true); err != nil {
		t.Fatal(err)
	}
	if err := try(); err != nil {
		t.Fatalf("production connection: %v", err)
	}
	if d.Metadata.Environment != ir.EnvDevelopment {
		t.Fatal("the caller's diagram was changed")
	}
}

// changes makes the fake plan also delete or replace these ("delete:addr").
func changes(t *testing.T, svc *Service, conn string, d *ir.Diagram, cs ...string) string {
	t.Helper()
	dir := filepath.Join(svc.WorkRoot, d.Metadata.ID+"-"+conn)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "changes"), []byte(strings.Join(cs, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte(`{"version":4}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func kinds(ev []Event, kind string) []Event {
	var out []Event
	for _, e := range ev {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// A deploy that deletes or replaces stops before applying and lists them;
// deployed again with that list, it backs up the state, applies and logs it.
func TestDeployThatDeletesStopsForConfirmation(t *testing.T) {
	svc, conn, d := setup(t)
	svc.BackupRoot, svc.LogPath = t.TempDir(), filepath.Join(t.TempDir(), "log.jsonl")
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	changes(t, svc, conn, d, "delete:azurerm_storage_account.st", "replace:azurerm_linux_virtual_machine.vm")

	run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply})
	ev := wait(t, run)
	lists := kinds(ev, KindDeleteList)
	if len(lists) != 1 || stepStatus(ev, StepApply) != "" || ev[len(ev)-1].Status != Done {
		t.Fatalf("must stop before apply with the list: %+v", ev[len(ev)-1])
	}
	items := lists[0].Items
	if len(items) != 2 || items[0].Addr != "azurerm_storage_account.st" || !items[0].Data || items[0].Replace || !items[1].Replace {
		t.Fatalf("items %+v", items)
	}
	if got, _ := svc.Log(0); len(got) != 0 {
		t.Fatal("nothing happened, so nothing is logged")
	}

	// Confirmed with a different list (the plan changed since): stops again.
	run, _ = svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply, Expect: []string{"azurerm_storage_account.st"}})
	if ev := wait(t, run); len(kinds(ev, KindDeleteList)) != 1 || stepStatus(ev, StepApply) != "" {
		t.Fatal("a stale confirmation must not apply")
	}

	run, _ = svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply, Expect: []string{"azurerm_storage_account.st", "azurerm_linux_virtual_machine.vm"}})
	ev = wait(t, run)
	if stepStatus(ev, StepApply) != Done || len(kinds(ev, KindDeleteList)) != 0 {
		t.Fatalf("confirmed deploy didn't apply: %+v", ev[len(ev)-1])
	}
	backups, _ := os.ReadDir(filepath.Join(svc.BackupRoot, "d1"))
	if len(backups) != 1 || !strings.HasSuffix(backups[0].Name(), "-deploy.tfstate") {
		t.Fatalf("backups %v", backups)
	}
	if fi, _ := backups[0].Info(); fi.Mode().Perm() != 0o600 {
		t.Errorf("backup mode %v", fi.Mode())
	}
	log, _ := svc.Log(0)
	if len(log) != 1 || log[0].Action != ActionApply || log[0].Status != Done || log[0].Subscription != "sub" ||
		strings.Join(log[0].Removed, ",") != "azurerm_storage_account.st,azurerm_linux_virtual_machine.vm (replaced)" || log[0].Backup == "" {
		t.Fatalf("log %+v", log)
	}
}

type lockCompiler struct{ prot []compiler.Protection }

func (l *lockCompiler) Compile(d *ir.Diagram) (*compiler.Result, error) {
	return l.CompileProtected(d, compiler.Protection{})
}

func (l *lockCompiler) CompileProtected(d *ir.Diagram, p compiler.Protection) (*compiler.Result, error) {
	l.prot = append(l.prot, p)
	return &compiler.Result{Files: map[string]string{"main.tf": "# fake"},
		Index: map[string]string{"azurerm_resource_group.rg": "rg-1", "azurerm_management_lock.rg_no_delete": "rg-1"}}, nil
}

// In production a deploy that deletes or replaces needs a change window: the
// reviewed list, the diagram's name, and each data-holding item released.
// Then one run unlocks, applies and locks again.
func TestProductionChangeWindow(t *testing.T) {
	svc, conn, d := setup(t)
	lc := &lockCompiler{}
	compiler.Register(ir.ProviderAzure, func() compiler.Compiler { return lc })
	svc.LogPath = filepath.Join(t.TempDir(), "log.jsonl")
	d.Metadata.Name, d.Metadata.Environment = "hpc", ir.EnvProduction
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	dir := changes(t, svc, conn, d, "replace:azurerm_linux_virtual_machine.vm", "delete:azurerm_storage_account.st")
	expect := []string{"azurerm_linux_virtual_machine.vm", "azurerm_storage_account.st"}
	stops := func(req Request, why string) {
		t.Helper()
		run, err := svc.Start(req)
		if err != nil {
			t.Fatal(err)
		}
		ev := wait(t, run)
		if len(kinds(ev, KindDeleteList)) != 1 || stepStatus(ev, StepApply) != "" || stepStatus(ev, StepUnlock) != "" {
			t.Fatalf("%s: must stop with the list", why)
		}
	}
	base := Request{Diagram: d, Connection: conn, Action: ActionApply}
	stops(base, "nothing reviewed")
	r := base
	r.Expect = expect
	stops(r, "no name typed")
	r.Confirm = "hpc"
	stops(r, "data not released")

	_ = os.Remove(filepath.Join(dir, "calls"))
	r.Release = []string{"azurerm_storage_account.st"}
	run, _ := svc.Start(r)
	ev := wait(t, run)
	for _, st := range []string{StepUnlock, StepApply, StepRelock} {
		if stepStatus(ev, st) != Done {
			t.Fatalf("%s = %q; end %+v", st, stepStatus(ev, st), ev[len(ev)-1])
		}
	}
	calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
	var tf []string
	for _, l := range strings.Split(strings.TrimSpace(string(calls)), "\n") {
		if !strings.HasPrefix(l, "init") {
			tf = append(tf, strings.Fields(l)[0]+" "+strings.Join(filter(strings.Fields(l), "-destroy", "-target=", "-auto-approve", "tfplan"), " "))
		}
	}
	want := []string{
		"plan ", // review plan
		"apply -destroy -auto-approve -target=azurerm_management_lock.rg_no_delete", // unlock
		"plan ",        // change plan, locks left out
		"apply tfplan", // the change
		"apply -auto-approve -target=azurerm_management_lock.rg_no_delete", // relock
	}
	if strings.Join(tf, "\n") != strings.Join(want, "\n") {
		t.Fatalf("terraform calls:\n%s", strings.Join(tf, "\n"))
	}
	// Review plan: locks kept, prevent_destroy out; change: locks out, only st released; relock: everything.
	p := lc.prot[len(lc.prot)-3:]
	if !p[0].NoPreventDestroy || !p[1].NoLocks || !p[1].Release["azurerm_storage_account.st"] || len(p[1].Release) != 1 || p[2].NoLocks || p[2].NoPreventDestroy {
		t.Fatalf("protections %+v", p)
	}
	if log, _ := svc.Log(0); len(log) != 1 || !log[0].ChangeWindow || log[0].Status != Done {
		t.Fatalf("log %+v", log)
	}
}

// filter keeps the fields that start with one of the prefixes.
func filter(fs []string, prefixes ...string) []string {
	var out []string
	for _, f := range fs {
		for _, p := range prefixes {
			if strings.HasPrefix(f, p) {
				out = append(out, f)
				break
			}
		}
	}
	return out
}

// The locks go back even when the change fails.
func TestChangeWindowRelocksAfterFailure(t *testing.T) {
	svc, conn, d := setup(t)
	compiler.Register(ir.ProviderAzure, func() compiler.Compiler { return &lockCompiler{} })
	d.Metadata.Name, d.Metadata.Environment = "hpc", ir.EnvProduction
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	changes(t, svc, conn, d, "replace:azurerm_linux_virtual_machine.vm")
	// The change plan (second plan) finds something new: the apply must not run.
	svc.TF.Bin = writeScript(t, strings.Replace(fakeTF, " plan)\n", " plan)\n  n=$(cat plans 2>/dev/null || echo 0); n=$((n+1)); echo $n > plans\n  [ $n = 2 ] && echo vm2 >> changes && sed -i.bak 's/^vm2$/delete:azurerm_virtual_network.vnet/' changes\n", 1))
	run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply, Confirm: "hpc", Expect: []string{"azurerm_linux_virtual_machine.vm"}})
	ev := wait(t, run)
	if ev[len(ev)-1].Status != Failed || stepStatus(ev, StepRelock) != Done || !strings.Contains(ev[len(ev)-1].Message, "differs from what you reviewed") {
		t.Fatalf("end %+v relock %q", ev[len(ev)-1], stepStatus(ev, StepRelock))
	}
}

func writeScript(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "terraform")
	if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// Destroy backs up the state first and is logged.
func TestDestroyIsBackedUpAndLogged(t *testing.T) {
	svc, conn, d := setup(t)
	svc.BackupRoot, svc.LogPath = t.TempDir(), filepath.Join(t.TempDir(), "log.jsonl")
	d.Metadata.Name = "hpc"
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	deployed(t, svc, conn, d, "azurerm_resource_group.rg")
	changes(t, svc, conn, d) // writes the state file
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy, Confirm: "hpc", Expect: []string{"azurerm_resource_group.rg"}})
	if err != nil {
		t.Fatal(err)
	}
	if ev := wait(t, run); ev[len(ev)-1].Status != Done {
		t.Fatalf("%+v", ev[len(ev)-1])
	}
	log, _ := svc.Log(0)
	if len(log) != 1 || log[0].Action != ActionDestroy || log[0].DiagramName != "hpc" || !strings.HasSuffix(log[0].Backup, "-destroy.tfstate") {
		t.Fatalf("log %+v", log)
	}
}

func TestBackupsAreCapped(t *testing.T) {
	svc := &Service{BackupRoot: t.TempDir()}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "terraform.tfstate"), []byte("{}"), 0o600)
	run := &Run{Dir: dir, Req: Request{Diagram: &ir.Diagram{Metadata: ir.Metadata{ID: "../x"}}}}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	svc.Now = func() time.Time { at = at.Add(time.Minute); return at }
	for i := 0; i < keepBackups+3; i++ {
		if _, err := svc.backupState(run, "deploy"); err != nil {
			t.Fatal(err)
		}
	}
	ents, _ := os.ReadDir(filepath.Join(svc.BackupRoot, "___x"))
	if len(ents) != keepBackups || ents[0].Name() != "20261201T000400Z-deploy.tfstate" {
		t.Fatalf("%d backups, oldest %s", len(ents), ents[0].Name())
	}
}

// Each successful deploy keeps its design as a numbered .rbx for rollback,
// unless the design didn't change; only the newest KeepVersions stay.
func TestDeployedVersions(t *testing.T) {
	svc, conn, d := setup(t)
	svc.VersionRoot = t.TempDir()
	at := time.Date(2026, 12, 11, 19, 22, 33, 0, time.UTC)
	svc.Now = func() time.Time { at = at.Add(time.Minute); return at }
	d.Metadata.Name = "hpc"
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	deploy := func(keep int) {
		t.Helper()
		run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply, KeepVersions: keep})
		if err != nil {
			t.Fatal(err)
		}
		if ev := wait(t, run); ev[len(ev)-1].Status != Done {
			t.Fatalf("%+v", ev[len(ev)-1])
		}
	}
	deploy(0)
	deploy(0)                                         // same design: no new version
	d.Resources[0].Canvas = ir.CanvasPosition{X: 500} // layout only: still the same
	deploy(0)
	vs, _ := svc.Versions("d1")
	if len(vs) != 1 || vs[0].Number != 1 || vs[0].File != "v0001-20261211T192433Z.rbx" || vs[0].Subscription != "sub" || vs[0].DiagramName != "hpc" {
		t.Fatalf("%+v", vs)
	}
	for i := 0; i < 4; i++ {
		d.Resources[0].Name = fmt.Sprintf("rg%d", i)
		deploy(3)
	}
	vs, _ = svc.Versions("d1")
	if len(vs) != 3 || vs[0].Number != 5 || vs[2].Number != 3 {
		t.Fatalf("kept %+v", vs)
	}
	files, _ := os.ReadDir(filepath.Join(svc.VersionRoot, "d1"))
	if len(files) != 4 { // three .rbx and versions.json
		t.Fatalf("%d files", len(files))
	}
	old, err := svc.VersionDiagram("d1", 4)
	if err != nil || old.Resources[0].Name != "rg2" {
		t.Fatalf("v4: %v %+v", err, old)
	}
	if _, err := svc.VersionDiagram("d1", 1); err == nil {
		t.Error("v1 was dropped")
	}
	// A failed deploy is never a version.
	svc.TF.Bin = writeScript(t, "#!/bin/sh\n[ \"$1\" = apply ] && exit 1\nexit 0\n")
	d.Resources[0].Name = "broken"
	run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionApply})
	wait(t, run)
	if vs, _ := svc.Versions("d1"); vs[0].Number != 5 {
		t.Fatal("a failed deploy became a version")
	}
}

// A diagram deployed with azurerm 3 moves to 4 on its next run (init -upgrade);
// one already on 4 doesn't.
func TestProviderMajorUpgrade(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	dir := changes(t, svc, conn, d)
	lock := func(v string) {
		_ = os.WriteFile(filepath.Join(dir, ".terraform.lock.hcl"), []byte("provider \"registry.terraform.io/hashicorp/azurerm\" {\n  version     = \""+v+"\"\n}\n"), 0o600)
	}
	for _, tc := range []struct {
		v       string
		upgrade bool
	}{{"3.116.0", true}, {"4.30.0", false}} {
		lock(tc.v)
		_ = os.Remove(filepath.Join(dir, "calls"))
		run, _ := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
		wait(t, run)
		calls, _ := os.ReadFile(filepath.Join(dir, "calls"))
		if got := strings.Contains(string(calls), "init -input=false -no-color -upgrade"); got != tc.upgrade {
			t.Errorf("%s: upgrade %v\n%s", tc.v, got, calls)
		}
	}
}

// Every run is recorded for the Deployments page, newest first, with its
// plan counts, version and events.
func TestRunHistory(t *testing.T) {
	svc, conn, d := setup(t)
	svc.HistoryDir, svc.VersionRoot = t.TempDir(), t.TempDir()
	d.Metadata.Name = "hpc"
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	for _, a := range []Action{ActionPlan, ActionApply} {
		run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: a})
		if err != nil {
			t.Fatal(err)
		}
		wait(t, run)
	}
	var got []RunRecord
	for i := 0; i < 50 && len(got) < 2; i++ { // recorded just after the end event
		time.Sleep(10 * time.Millisecond)
		got, _ = svc.History("", 0)
	}
	if len(got) != 2 || got[0].Action != ActionApply || got[1].Action != ActionPlan || got[0].Status != Done ||
		got[0].Add != 1 || got[0].Version != 1 || got[0].DiagramName != "hpc" || got[0].Subscription != "sub" || !got[0].Events {
		t.Fatalf("%+v", got)
	}
	if other, _ := svc.History("nope", 0); len(other) != 0 {
		t.Error("filtered by diagram")
	}
	svc.mu.Lock()
	delete(svc.runs, got[0].ID) // as after a restart: from disk
	svc.mu.Unlock()
	evs, err := svc.RunEvents(got[0].ID)
	if err != nil || len(evs) == 0 || evs[len(evs)-1].Kind != KindEnd {
		t.Fatalf("events: %v %d", err, len(evs))
	}
	if _, err := svc.RunEvents("../x"); err == nil {
		t.Error("unknown run")
	}
}
