package graph

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func res(id string, t ir.ResourceType, container string) ir.Resource {
	return ir.Resource{ID: id, Type: t, Name: id, Provider: ir.ProviderAzure, ContainerID: container}
}

func edge(src, dst string, rel ir.Relationship) ir.Edge {
	return ir.Edge{ID: src + "-" + dst, Source: src, Target: dst, Relationship: rel}
}

// testSpecs mirrors the shape of the Azure compiler's declarations.
var testSpecs = Specs{
	ir.TypeResourceGroup:  {Rank: 10},
	ir.TypeVPC:            {Rank: 20},
	ir.TypeSubnet:         {Rank: 30},
	ir.TypeSecurityGroup:  {Rank: 40},
	ir.TypeLoadBalancer:   {Rank: 50, Needs: Out(ir.RelRoutesTo)},
	ir.TypeVirtualMachine: {Rank: 60, Needs: Out(ir.RelProtectedBy)},
	ir.TypeBlockStorage:   {Rank: 70, Needs: In(ir.RelMounts, "attaches to")},
}

func ids(rs []ir.Resource) string {
	s := make([]string, len(rs))
	for i, r := range rs {
		s[i] = r.ID
	}
	return strings.Join(s, " ")
}

func TestOrder(t *testing.T) {
	// Listed backwards on purpose: order must come from the graph, not the file.
	d := &ir.Diagram{
		Resources: []ir.Resource{
			res("disk", ir.TypeBlockStorage, "rg"),
			res("lb", ir.TypeLoadBalancer, "snet"),
			res("vm", ir.TypeVirtualMachine, "snet"),
			res("nsg", ir.TypeSecurityGroup, "rg"),
			res("snet", ir.TypeSubnet, "vnet"),
			res("vnet", ir.TypeVPC, "rg"),
			res("rg", ir.TypeResourceGroup, ""),
		},
		Edges: []ir.Edge{
			edge("vm", "nsg", ir.RelProtectedBy),
			edge("lb", "vm", ir.RelRoutesTo),
			edge("vm", "disk", ir.RelMounts),
		},
	}
	order, err := Build(d, testSpecs).Order()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(order), "rg vnet snet nsg vm lb disk"; got != want {
		t.Fatalf("order\n got %s\nwant %s", got, want)
	}
}

func TestTieBreakRankThenName(t *testing.T) {
	d := &ir.Diagram{Resources: []ir.Resource{
		res("b-vm", ir.TypeVirtualMachine, ""),
		res("z-nsg", ir.TypeSecurityGroup, ""),
		res("a-vm", ir.TypeVirtualMachine, ""),
		res("odd", "custom.thing", ""), // no spec: DefaultRank, goes last
		res("a-nsg", ir.TypeSecurityGroup, ""),
	}}
	order, err := Build(d, testSpecs).Order()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(order), "a-nsg z-nsg a-vm b-vm odd"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestStructuralEdgesAndDependents(t *testing.T) {
	d := &ir.Diagram{
		Resources: []ir.Resource{
			res("vm", ir.TypeVirtualMachine, ""),
			res("snet", ir.TypeSubnet, ""),
			res("vnet", ir.TypeVPC, ""),
			res("nsg", ir.TypeSecurityGroup, ""),
		},
		Edges: []ir.Edge{
			edge("vm", "snet", ir.RelDeployedIn),
			edge("snet", "vnet", ir.RelBelongsTo),
			edge("vm", "nsg", ir.RelProtectedBy),
			edge("vm", "nsg", ir.RelProtectedBy),  // duplicate: counted once
			edge("vm", "ghost", ir.RelDeployedIn), // dangling: skipped
		},
	}
	g := Build(d, testSpecs)
	got := fmt.Sprint(g.Needs("vm"))
	if want := "[{snet is deployed in} {nsg is protected by}]"; got != want {
		t.Fatalf("needs(vm) = %s, want %s", got, want)
	}
	if got := fmt.Sprint(g.Dependents("vnet")); got != "[snet]" {
		t.Fatalf("dependents(vnet) = %s", got)
	}
	if got := fmt.Sprint(g.Dependents("nsg")); got != "[vm]" {
		t.Fatalf("dependents(nsg) = %s", got)
	}
}

func TestCycle(t *testing.T) {
	d := &ir.Diagram{
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, ""),
			res("vnet-b", ir.TypeVPC, "rg"),
			res("vnet-a", ir.TypeVPC, "rg"),
			res("vm", ir.TypeVirtualMachine, "vnet-a"), // waits on the loop, but is not in it
		},
		Edges: []ir.Edge{
			edge("vnet-b", "vnet-a", ir.RelBelongsTo),
			edge("vnet-a", "vnet-b", ir.RelBelongsTo),
		},
	}
	_, err := Build(d, testSpecs).Order()
	loop, ok := err.(*CycleError)
	if !ok {
		t.Fatalf("want *CycleError, got %v", err)
	}
	if want := "dependency loop: vnet-a belongs to vnet-b, which belongs to vnet-a"; loop.Error() != want {
		t.Fatalf("got  %q\nwant %q", loop.Error(), want)
	}
	issues := loop.Issues()
	if len(issues) != 2 || issues[0].Resource != "vnet-a" || issues[1].Resource != "vnet-b" ||
		!strings.Contains(issues[0].Message, "Remove one of the links") {
		t.Fatalf("issues: %+v", issues)
	}
}

func TestSelfLoopAndContainerLoop(t *testing.T) {
	self := &ir.Diagram{
		Resources: []ir.Resource{res("vnet", ir.TypeVPC, "")},
		Edges:     []ir.Edge{edge("vnet", "vnet", ir.RelBelongsTo)},
	}
	if _, err := Build(self, testSpecs).Order(); err == nil || err.Error() != "dependency loop: vnet belongs to vnet" {
		t.Fatalf("self loop: %v", err)
	}
	boxes := &ir.Diagram{Resources: []ir.Resource{
		res("rg", ir.TypeResourceGroup, "vnet"),
		res("vnet", ir.TypeVPC, "rg"),
	}}
	if _, err := Build(boxes, testSpecs).Order(); err == nil || err.Error() != "dependency loop: rg is inside vnet, which is inside rg" {
		t.Fatalf("container loop: %v", err)
	}
}

// ── Property tests ────────────────────────────────────────────────────────────

var types = []ir.ResourceType{ir.TypeResourceGroup, ir.TypeVPC, ir.TypeSubnet, ir.TypeSecurityGroup, ir.TypeVirtualMachine}

// randomDAG makes n resources where each may need some earlier ones, through
// a mix of containers and belongs_to edges, then shuffles the list.
func randomDAG(rng *rand.Rand, n int) *ir.Diagram {
	d := &ir.Diagram{}
	for i := 0; i < n; i++ {
		r := res(fmt.Sprintf("r%02d", i), types[rng.Intn(len(types))], "")
		if i > 0 && rng.Intn(3) == 0 {
			r.ContainerID = fmt.Sprintf("r%02d", rng.Intn(i))
		}
		for j := 0; j < i; j++ {
			if rng.Intn(6) == 0 {
				d.Edges = append(d.Edges, edge(r.ID, fmt.Sprintf("r%02d", j), ir.RelBelongsTo))
			}
		}
		d.Resources = append(d.Resources, r)
	}
	rng.Shuffle(len(d.Resources), func(i, j int) { d.Resources[i], d.Resources[j] = d.Resources[j], d.Resources[i] })
	return d
}

func TestPropertyRandomDAGsSort(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 300; trial++ {
		d := randomDAG(rng, 1+rng.Intn(25))
		g := Build(d, testSpecs)
		order, err := g.Order()
		if err != nil {
			t.Fatalf("trial %d: acyclic diagram reported %v", trial, err)
		}
		if len(order) != len(d.Resources) {
			t.Fatalf("trial %d: %d of %d resources placed", trial, len(order), len(d.Resources))
		}
		at := map[string]int{}
		for i, r := range order {
			at[r.ID] = i
		}
		for _, r := range order {
			for _, dep := range g.Needs(r.ID) {
				if at[dep.On] >= at[r.ID] {
					t.Fatalf("trial %d: %s placed before %s, which it needs", trial, r.ID, dep.On)
				}
			}
		}
		// Same diagram, different listing order: same result.
		rng.Shuffle(len(d.Resources), func(i, j int) { d.Resources[i], d.Resources[j] = d.Resources[j], d.Resources[i] })
		again, _ := Build(d, testSpecs).Order()
		if ids(again) != ids(order) {
			t.Fatalf("trial %d: order depends on listing order\n%s\n%s", trial, ids(order), ids(again))
		}
	}
}

func TestPropertyRandomCyclesReported(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	for trial := 0; trial < 300; trial++ {
		d := randomDAG(rng, 2+rng.Intn(20))
		// Close a loop by linking two resources both ways (a == b is a self-loop).
		a := d.Resources[rng.Intn(len(d.Resources))].ID
		b := d.Resources[rng.Intn(len(d.Resources))].ID
		d.Edges = append(d.Edges, edge(a, b, ir.RelBelongsTo), edge(b, a, ir.RelBelongsTo))

		g := Build(d, testSpecs)
		_, err := g.Order()
		loop, ok := err.(*CycleError)
		if !ok {
			t.Fatalf("trial %d: loop between %s and %s not reported (%v)", trial, a, b, err)
		}
		// Every step must really need the next one.
		for i, s := range loop.Loop {
			next := loop.Loop[(i+1)%len(loop.Loop)]
			found := false
			for _, dep := range g.Needs(s.ID) {
				if dep.On == next.ID && dep.Why == s.Why {
					found = true
				}
			}
			if !found {
				t.Fatalf("trial %d: reported loop step %s → %s is not a dependency", trial, s.ID, next.ID)
			}
		}
	}
}
