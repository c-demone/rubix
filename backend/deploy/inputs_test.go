package deploy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/auth/demo"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
)

const testKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGq7lL1tqm1cJrTqJ0pS0bK4sM2v8F8xYw3s9a2k1BcD chris@mac"

// sshCompiler declares the SSH key variable, like a Linux VM without key text.
type sshCompiler struct{}

func (sshCompiler) Compile(d *ir.Diagram) (*compiler.Result, error) {
	return &compiler.Result{
		Files:  map[string]string{"main.tf": "# fake"},
		Index:  map[string]string{},
		Inputs: []string{compiler.InputSSHPublicKey},
	}, nil
}

// echoTF prints the variable Terraform would receive.
const echoTF = `#!/bin/sh
case "$1" in
 plan) echo "got key: $TF_VAR_admin_ssh_public_key"; echo plan > tfplan ;;
esac
`

func setupSSH(t *testing.T) (*Service, string, *ir.Diagram) {
	t.Helper()
	svc, conn, d := setup(t)
	compiler.Register(ir.ProviderAzure, func() compiler.Compiler { return sshCompiler{} })
	t.Cleanup(func() { compiler.Register(ir.ProviderAzure, func() compiler.Compiler { return fakeCompiler{} }) })
	bin := filepath.Join(t.TempDir(), "terraform")
	if err := os.WriteFile(bin, []byte(echoTF), 0o755); err != nil {
		t.Fatal(err)
	}
	svc.TF = Terraform{Bin: bin}
	d.Resources = []ir.Resource{{ID: "rg-1", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg", Region: "canadacentral"}}
	return svc, conn, d
}

func TestSSHKeyReachesTerraform(t *testing.T) {
	svc, conn, d := setupSSH(t)
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan, SSHPublicKey: testKey + "\n"})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	if end := ev[len(ev)-1]; end.Status != Done {
		t.Fatalf("run failed: %+v", end)
	}
	var got bool
	for _, e := range ev {
		if e.Kind == KindLog && e.Message == "got key: "+testKey {
			got = true
		}
	}
	if !got {
		t.Fatal("TF_VAR_admin_ssh_public_key did not reach terraform (or was trimmed/redacted wrongly)")
	}
}

func TestMissingSSHKeyFailsAtCompile(t *testing.T) {
	svc, conn, d := setupSSH(t)
	run, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan})
	if err != nil {
		t.Fatal(err)
	}
	ev := wait(t, run)
	if stepStatus(ev, StepCompile) != Failed || stepStatus(ev, StepInit) != "" {
		t.Fatalf("compile=%q init=%q, want compile to fail before terraform runs", stepStatus(ev, StepCompile), stepStatus(ev, StepInit))
	}
	if end := ev[len(ev)-1]; !strings.Contains(end.Message, "Connections page") {
		t.Fatalf("error should point at the Connections page: %q", end.Message)
	}
}

func TestInvalidSSHKeyRejectedAtStart(t *testing.T) {
	svc, conn, d := setupSSH(t)
	for _, k := range []string{"REPLACE_WITH_YOUR_SSH_PUBLIC_KEY", "/Users/chris/.ssh/id_ed25519.pub", "-----BEGIN OPENSSH PRIVATE KEY-----", testKey + "\n" + testKey} {
		if _, err := svc.Start(Request{Diagram: d, Connection: conn, Action: ActionPlan, SSHPublicKey: k}); err == nil {
			t.Errorf("accepted %q", k)
		}
	}
}

// Demo connections supply a throwaway key, so a simulated deploy of a
// template with Linux VMs needs nothing from the user. A key the user did
// set still wins.
func TestDemoSuppliesSSHKey(t *testing.T) {
	svc, _, d := setupSSH(t)
	m, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, demo.Method{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := demo.EnsureConnection(m)
	if err != nil {
		t.Fatal(err)
	}
	svc.Auth = m
	d.Metadata.Target = &ir.Target{Tenant: demo.Tenant, Scope: demo.Scope}

	for _, tc := range []struct{ req, want string }{{"", demo.SSHPublicKey}, {testKey, testKey}} {
		run, err := svc.Start(Request{Diagram: d, Connection: c.ID, Action: ActionPlan, SSHPublicKey: tc.req})
		if err != nil {
			t.Fatal(err)
		}
		ev := wait(t, run)
		if end := ev[len(ev)-1]; end.Status != Done {
			t.Fatalf("demo run failed: %+v", end)
		}
		var got bool
		for _, e := range ev {
			got = got || (e.Kind == KindLog && e.Message == "got key: "+tc.want)
		}
		if !got {
			t.Fatalf("want key %.30s… to reach terraform", tc.want)
		}
	}
	if !ValidSSHPublicKey(demo.SSHPublicKey) {
		t.Fatal("demo key is not a valid public key")
	}
}
