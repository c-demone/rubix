package terminal

import (
	"crypto/ed25519"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/ir"
	"golang.org/x/crypto/ssh"
)

func diagram(sku string, tunnel bool, peered bool) *ir.Diagram {
	r := func(id string, t ir.ResourceType, name, parent string, p ir.Properties) ir.Resource {
		return ir.Resource{ID: id, Type: t, Name: name, ContainerID: parent, Provider: ir.ProviderAzure, Properties: p}
	}
	d := &ir.Diagram{Metadata: ir.Metadata{Target: &ir.Target{Tenant: "t", Scope: "sub1"}}, Resources: []ir.Resource{
		r("rg", ir.TypeResourceGroup, "rg-app", "", ir.Properties{}),
		r("vnet", ir.TypeVPC, "vnet-app", "rg", ir.Properties{}),
		r("snet", ir.TypeSubnet, "snet-app", "vnet", ir.Properties{}),
		r("vm", ir.TypeVirtualMachine, "vm-app", "snet", ir.Properties{OS: "ubuntu-24.04", AdminUsername: "ops"}),
		r("hrg", ir.TypeResourceGroup, "rg-hub", "", ir.Properties{}),
		r("hub", ir.TypeVPC, "vnet-hub", "hrg", ir.Properties{}),
		r("bsn", ir.TypeSubnet, ir.BastionSubnetName, "hub", ir.Properties{}),
		r("bas", ir.TypeBastion, "bas-hub", "bsn", ir.Properties{BastionSKU: sku, BastionTunneling: tunnel}),
	}}
	if peered {
		d.Edges = []ir.Edge{{ID: "p", Source: "vnet", Target: "hub", Relationship: ir.RelPeeredWith}}
	}
	return d
}

func TestResolve(t *testing.T) {
	got, err := Resolve(diagram(ir.BastionStandard, true, true), "vm")
	if err != nil {
		t.Fatal(err)
	}
	want := Target{Subscription: "sub1", VMName: "vm-app", BastionName: "bas-hub", BastionRG: "rg-hub", AdminUsername: "ops",
		VMID: "/subscriptions/sub1/resourceGroups/rg-app/providers/Microsoft.Compute/virtualMachines/vm-app"}
	if got != want {
		t.Fatalf("%+v", got)
	}
	for _, tc := range []struct {
		d    *ir.Diagram
		vm   string
		want string
	}{
		{diagram(ir.BastionStandard, true, false), "vm", "no Azure Bastion can reach"},
		{diagram(ir.BastionBasic, true, true), "vm", "only connects from the Azure portal"},
		{diagram(ir.BastionStandard, false, true), "vm", "turn on Native client"},
		{diagram(ir.BastionStandard, true, true), "rg", "isn't a virtual machine"},
		{&ir.Diagram{}, "vm", "doesn't say where it deploys"},
	} {
		if _, err := Resolve(tc.d, tc.vm); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("want %q, got %v", tc.want, err)
		}
	}
	w := diagram(ir.BastionStandard, true, true)
	w.Resources[3].Properties.OS = "windows-2022"
	if _, err := Resolve(w, "vm"); err == nil || !strings.Contains(err.Error(), "RDP") {
		t.Errorf("windows: %v", err)
	}
}

// read collects output until it contains want, or fails after a while.
func read(t *testing.T, out <-chan []byte, want string) string {
	t.Helper()
	var got strings.Builder
	deadline := time.After(3 * time.Second)
	for !strings.Contains(got.String(), want) {
		select {
		case b := <-out:
			got.Write(b)
		case <-deadline:
			t.Fatalf("waited for %q, got %q", want, got.String())
		}
	}
	return got.String()
}

func TestManagerWithDemoShell(t *testing.T) {
	m := NewManager()
	id := m.Add(NewDemo(Target{VMName: "vm-app", BastionName: "bas-hub", AdminUsername: "ops"}))
	out, done, err := m.Output(id)
	if err != nil {
		t.Fatal(err)
	}
	read(t, out, "ops@vm-app")
	if err := m.Input(id, []byte("hostname\r")); err != nil {
		t.Fatal(err)
	}
	read(t, out, "vm-app\r\n")
	if err := m.Resize(id, 1, 1); err == nil {
		t.Error("tiny size accepted")
	}
	_ = m.Input(id, []byte("exit\r"))
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("exit didn't end the session")
	}
	if err := m.Input(id, []byte("x")); err != ErrNoSession {
		t.Errorf("after exit: %v", err)
	}
}

var _ io.ReadWriter = (*Demo)(nil)

func TestHostKeyTrustedOnFirstUse(t *testing.T) {
	b := &Bastion{HostsFile: t.TempDir() + "/hosts.json"}
	k1, k2 := testKey(t), testKey(t)
	fp, err := b.checkHost("/subscriptions/s/VM", k1)
	if err != nil || !strings.HasPrefix(fp, "SHA256:") {
		t.Fatal(fp, err)
	}
	if _, err := b.checkHost("/subscriptions/s/vm", k1); err != nil {
		t.Errorf("same key again: %v", err)
	}
	if _, err := b.checkHost("/subscriptions/s/vm", k2); err == nil || !strings.Contains(err.Error(), "host key changed") {
		t.Errorf("changed key: %v", err)
	}
}

func testKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	k, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
