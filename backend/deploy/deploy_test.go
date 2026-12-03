package deploy

import (
	"context"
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
case "$1" in
 init) echo "Terraform has been successfully initialized!" ;;
 plan)
  echo '{"type":"planned_change","change":{"resource":{"addr":"azurerm_resource_group.rg"},"action":"create"}}'
  echo '{"type":"change_summary","changes":{"add":1,"change":0,"remove":0,"operation":"plan"}}'
  echo plan > tfplan ;;
 apply)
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

func TestDestroyNeedsTypedConfirmation(t *testing.T) {
	svc, conn, d := setup(t)
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	if _, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy}); err == nil {
		t.Fatal("destroy without confirmation accepted")
	}
	if _, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy, Confirm: "wrong"}); err == nil {
		t.Fatal("wrong confirmation accepted")
	}
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionDestroy, Confirm: "sub"})
	if err != nil {
		t.Fatal(err)
	}
	if ev := wait(t, run); stepStatus(ev, StepDestroy) != Done {
		t.Fatal("destroy did not run")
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
	fs  []options.Finding
	err error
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
