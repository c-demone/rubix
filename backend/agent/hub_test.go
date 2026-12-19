package agent

import (
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func diagram(id string, names ...string) ir.Diagram {
	d := ir.Diagram{Metadata: ir.Metadata{ID: id, Name: id}}
	for _, n := range names {
		d.Resources = append(d.Resources, ir.Resource{ID: n, Name: n, Type: ir.TypeVirtualMachine})
	}
	return d
}

func TestDiff(t *testing.T) {
	a, b := diagram("d", "x", "y"), diagram("d", "y", "z")
	b.Resources[0].Canvas.X = 500 // moving a box isn't a change
	ch, _ := Diff(&a, &b)
	if len(ch) != 2 || ch[0].Kind != "added" || ch[0].ID != "z" || ch[1].Kind != "removed" || ch[1].ID != "x" {
		t.Fatalf("%+v", ch)
	}
	b.Resources[0].Name = "y2"
	if ch, _ = Diff(&a, &b); len(ch) != 3 || ch[0].Kind != "changed" {
		t.Fatalf("%+v", ch)
	}
}

func TestProposals(t *testing.T) {
	var h Hub
	s := h.Hello("Claude Code")
	if _, err := h.Propose(s.ID, "x", diagram("d", "a"), nil); err != ErrNothingOpen {
		t.Fatalf("nothing open: %v", err)
	}
	open := diagram("d", "a")
	h.SetOpen("D", &open)
	if _, err := h.Propose(s.ID, "same", open, nil); err == nil {
		t.Fatal("a proposal that changes nothing was kept")
	}
	if _, err := h.Propose(s.ID, "other", diagram("e", "a", "b"), nil); err == nil {
		t.Fatal("a proposal for another diagram was kept")
	}
	p1, _ := h.Propose(s.ID, "add b", diagram("d", "a", "b"), nil)
	p2, _ := h.Propose(s.ID, "add c", diagram("d", "a", "c"), nil)
	if got, _ := h.Get(p1.ID); got.Status != Stale {
		t.Fatalf("an agent's newer proposal should replace its pending one: %s", got.Status)
	}
	if st := h.Snapshot(); len(st.Proposals) != 1 || st.Proposals[0].ID != p2.ID {
		t.Fatalf("pending: %+v", st.Proposals)
	}
	if _, err := h.Answer(p2.ID, true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Answer(p2.ID, false, ""); err == nil {
		t.Fatal("answered twice")
	}
	p3, _ := h.Propose(s.ID, "add d", diagram("d", "a", "d"), nil)
	other := diagram("e")
	h.SetOpen("E", &other)
	if got, _ := h.Get(p3.ID); got.Status != Stale {
		t.Fatalf("opening another diagram should make proposals stale: %s", got.Status)
	}
}
