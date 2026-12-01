package faketf_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/c-demone/rubix/backend/compiler/azure"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/auth/demo"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/deploy/faketf"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

// The fake terraform is the test binary itself, re-run with the fake flag.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == faketf.Flag {
		wd, _ := os.Getwd()
		faketf.Delay = 0
		os.Exit(faketf.Main(os.Args[2:], wd, os.Stdout))
	}
	os.Exit(m.Run())
}

func TestDemoDeployOfHPCTemplate(t *testing.T) {
	m, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, demo.Method{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := demo.EnsureConnection(m)
	if err != nil {
		t.Fatal(err)
	}
	if c2, _ := demo.EnsureConnection(m); c2.ID != c.ID {
		t.Fatal("demo connection should be created once")
	}
	exe, _ := os.Executable()
	svc := &deploy.Service{Auth: m, WorkRoot: t.TempDir(), TF: deploy.Terraform{Bin: exe, Prefix: []string{faketf.Flag}}}

	tp, _ := templates.Get("hpc-cluster")
	d := tp.Diagram
	d.Metadata.Target = &ir.Target{Connection: c.ID, Tenant: demo.Tenant, Scope: demo.Scope}
	run, err := svc.Start(deploy.Request{Diagram: &d, Connection: c.ID, Action: deploy.ActionApply,
		SSHPublicKey: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIGq7lL1tqm1cJrTqJ0pS0bK4sM2v8F8xYw3s9a2k1BcD demo@rubix"})
	if err != nil {
		t.Fatal(err)
	}
	past, ch := run.Hub.Subscribe()
	ev := past
	timeout := time.After(20 * time.Second)
loop:
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				break loop
			}
			ev = append(ev, e)
		case <-timeout:
			t.Fatal("demo run did not finish")
		}
	}
	last := ev[len(ev)-1]
	if last.Kind != deploy.KindEnd || last.Status != deploy.Done {
		t.Fatalf("run ended badly: %+v", last)
	}
	if _, err := os.Stat(filepath.Join(run.Dir, "main.tf")); err != nil {
		t.Fatal(err)
	}
}
