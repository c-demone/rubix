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

// Demo mode: Destroy previews what it would remove, then removes exactly
// that, confirmed with the diagram's name.
func TestDemoDestroyPreviewThenDestroy(t *testing.T) {
	m, _ := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, demo.Method{})
	c, _ := demo.EnsureConnection(m)
	exe, _ := os.Executable()
	svc := &deploy.Service{Auth: m, WorkRoot: t.TempDir(), TF: deploy.Terraform{Bin: exe, Prefix: []string{faketf.Flag}}}
	tp, _ := templates.Get("network-starter")
	d := tp.Diagram
	d.Metadata.Target = &ir.Target{Connection: c.ID, Tenant: demo.Tenant, Scope: demo.Scope}

	finish := func(r *deploy.Run) []deploy.Event {
		past, ch := r.Hub.Subscribe()
		ev := past
		for e := range ch {
			ev = append(ev, e)
		}
		return ev
	}
	run, err := svc.Start(deploy.Request{Diagram: &d, Connection: c.ID, Action: deploy.ActionDestroyPreview})
	if err != nil {
		t.Fatal(err)
	}
	var addrs []string
	for _, e := range finish(run) {
		if e.Kind == deploy.KindDestroyList {
			for _, it := range e.Items {
				addrs = append(addrs, it.Addr)
			}
		}
	}
	if len(addrs) == 0 {
		t.Fatal("preview listed nothing")
	}
	run, err = svc.Start(deploy.Request{Diagram: &d, Connection: c.ID, Action: deploy.ActionDestroy, Confirm: d.Metadata.Name, Expect: addrs})
	if err != nil {
		t.Fatal(err)
	}
	ev := finish(run)
	deleted := 0
	for _, e := range ev {
		if e.Kind == deploy.KindResource && e.Action == "delete" && e.Status == deploy.Done {
			deleted++
		}
	}
	if last := ev[len(ev)-1]; last.Status != deploy.Done || deleted != len(addrs) {
		t.Fatalf("end %+v, deleted %d of %d", last, deleted, len(addrs))
	}
}
