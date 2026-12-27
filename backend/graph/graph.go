// Package graph works out which resources in a diagram must exist before
// others, and puts them in an order that respects that.
//
// A resource needs another to exist first when:
//   - it sits inside it (container_id: a subnet inside a VNet),
//   - it has a structural edge to it (belongs_to, deployed_in), or
//   - its provider's compiler says so, for references that only exist in the
//     generated code (a VM's network interface uses its NSG). Each compiler
//     declares these per resource type, next to the code that emits the type.
//
// Order is Kahn's algorithm, O(V + E). When several resources are ready at
// once, the one with the lowest rank goes first, then by name, then by id, so
// the same diagram always gives the same order. A loop is reported as a
// CycleError naming every resource in it.
//
// The graph is also what later features build on: the impact view before
// Delete or Destroy (Dependents), deploy waves, auto-layout, and the helpers
// the rule engine and network model use.
package graph

import (
	"container/heap"
	"fmt"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Dep says that a resource needs another one to exist first.
type Dep struct {
	On  string // id of the resource needed first
	Why string // how they are linked, read as "<resource> <why> <other>": "is inside", "belongs to"
}

// Needs lists what a resource needs first, beyond its container and its
// structural edges (those are added for every type).
type Needs func(r ir.Resource, ix *Index) []Dep

// Spec is what a compiler declares for one resource type.
type Spec struct {
	// Rank decides the order among resources that are ready at the same time:
	// lower goes first. It only breaks ties; it never overrides a dependency.
	Rank int
	// Needs adds the type's own dependencies. May be nil.
	Needs Needs
}

// Specs maps each resource type to its Spec. A type with no entry has rank
// DefaultRank and only the dependencies every type gets.
type Specs map[ir.ResourceType]Spec

// DefaultRank is the rank of a type that has no Spec.
const DefaultRank = 1000

// Out says a resource needs the targets of its own edges of one relationship,
// e.g. Out(ir.RelProtectedBy): a VM needs the NSG it is protected by.
func Out(rel ir.Relationship) Needs {
	why := label(rel)
	return func(r ir.Resource, ix *Index) []Dep {
		var out []Dep
		for _, e := range ix.Out(r.ID, rel) {
			out = append(out, Dep{On: e.Target, Why: why})
		}
		return out
	}
}

// In says a resource needs the sources of edges of one relationship that
// point at it, e.g. In(ir.RelMounts, "attaches to"): a disk's attachment
// needs the VM that mounts it.
func In(rel ir.Relationship, why string) Needs {
	return func(r ir.Resource, ix *Index) []Dep {
		var out []Dep
		for _, e := range ix.In(r.ID, rel) {
			out = append(out, Dep{On: e.Source, Why: why})
		}
		return out
	}
}

// All combines several Needs.
func All(ns ...Needs) Needs {
	return func(r ir.Resource, ix *Index) []Dep {
		var out []Dep
		for _, n := range ns {
			if n != nil {
				out = append(out, n(r, ix)...)
			}
		}
		return out
	}
}

// label phrases a relationship to read after a name: "belongs to", "routes
// to", and "is protected by" for labels that start with a past participle.
func label(rel ir.Relationship) string {
	l := strings.ReplaceAll(string(rel), "_", " ")
	if rule, ok := ir.RelationshipRuleFor(rel); ok && rule.Label != "" {
		l = rule.Label
	}
	if first, _, _ := strings.Cut(l, " "); strings.HasSuffix(first, "ed") {
		return "is " + l
	}
	return l
}

// ─────────────────────────────────────────────────────────────────────────────
// INDEX
// ─────────────────────────────────────────────────────────────────────────────

// Index gives fast lookups of resources and edges by id.
type Index struct {
	res  map[string]ir.Resource
	pos  map[string]int
	out  map[string][]ir.Edge
	in   map[string][]ir.Edge
	list []ir.Resource
}

// NewIndex indexes a diagram.
func NewIndex(d *ir.Diagram) *Index {
	ix := &Index{
		res: map[string]ir.Resource{}, pos: map[string]int{},
		out: map[string][]ir.Edge{}, in: map[string][]ir.Edge{},
	}
	for _, r := range d.Resources {
		if _, dup := ix.res[r.ID]; dup || r.ID == "" {
			continue // the validator reports these
		}
		ix.res[r.ID] = r
		ix.pos[r.ID] = len(ix.list)
		ix.list = append(ix.list, r)
	}
	for _, e := range d.Edges {
		ix.out[e.Source] = append(ix.out[e.Source], e)
		ix.in[e.Target] = append(ix.in[e.Target], e)
	}
	return ix
}

// All returns the resources in diagram order.
func (ix *Index) All() []ir.Resource { return ix.list }

// Resource returns the resource with an id.
func (ix *Index) Resource(id string) (ir.Resource, bool) {
	r, ok := ix.res[id]
	return r, ok
}

// Out returns a resource's edges of one relationship ("" for all).
func (ix *Index) Out(id string, rel ir.Relationship) []ir.Edge { return filter(ix.out[id], rel) }

// In returns the edges of one relationship ("" for all) that point at a resource.
func (ix *Index) In(id string, rel ir.Relationship) []ir.Edge { return filter(ix.in[id], rel) }

func filter(es []ir.Edge, rel ir.Relationship) []ir.Edge {
	if rel == "" {
		return es
	}
	var out []ir.Edge
	for _, e := range es {
		if e.Relationship == rel {
			out = append(out, e)
		}
	}
	return out
}

// ─────────────────────────────────────────────────────────────────────────────
// GRAPH
// ─────────────────────────────────────────────────────────────────────────────

// Graph holds, for every resource, what it needs first and what needs it.
type Graph struct {
	ix    *Index
	specs Specs
	needs map[string][]Dep
	users map[string][]string
}

// Build works out the dependencies of every resource in a diagram. References
// to resources that do not exist are skipped: the validator reports them.
func Build(d *ir.Diagram, specs Specs) *Graph {
	ix := NewIndex(d)
	g := &Graph{ix: ix, specs: specs, needs: map[string][]Dep{}, users: map[string][]string{}}
	for _, r := range ix.list {
		var deps []Dep
		if r.ContainerID != "" {
			deps = append(deps, Dep{On: r.ContainerID, Why: "is inside"})
		}
		if r.ResourceGroup != "" {
			deps = append(deps, Dep{On: r.ResourceGroup, Why: "is in resource group"})
		}
		for _, rule := range ir.Relationships {
			if rule.Structural {
				deps = append(deps, Out(rule.Relationship)(r, ix)...)
			}
		}
		if s, ok := specs[r.Type]; ok && s.Needs != nil {
			deps = append(deps, s.Needs(r, ix)...)
		}
		seen := map[string]bool{}
		for _, dep := range deps {
			if _, ok := ix.res[dep.On]; !ok || seen[dep.On] {
				continue
			}
			seen[dep.On] = true
			g.needs[r.ID] = append(g.needs[r.ID], dep)
			g.users[dep.On] = append(g.users[dep.On], r.ID)
		}
	}
	for id := range g.users {
		sort.Slice(g.users[id], func(i, j int) bool { return g.less(g.users[id][i], g.users[id][j]) })
	}
	return g
}

// Needs returns what a resource needs to exist first.
func (g *Graph) Needs(id string) []Dep { return g.needs[id] }

// Dependents returns the resources that directly need this one.
func (g *Graph) Dependents(id string) []string { return g.users[id] }

func (g *Graph) rank(id string) int {
	if s, ok := g.specs[g.ix.res[id].Type]; ok {
		return s.Rank
	}
	return DefaultRank
}

// less is the tie-break: rank, then name, then id.
func (g *Graph) less(a, b string) bool {
	if ra, rb := g.rank(a), g.rank(b); ra != rb {
		return ra < rb
	}
	if na, nb := g.ix.res[a].Name, g.ix.res[b].Name; na != nb {
		return na < nb
	}
	return a < b
}

// Order returns the resources with every resource after the ones it needs.
// If there is a loop it returns a *CycleError and no order.
func (g *Graph) Order() ([]ir.Resource, error) {
	waiting := make(map[string]int, len(g.ix.list))
	ready := &queue{less: g.less}
	for _, r := range g.ix.list {
		waiting[r.ID] = len(g.needs[r.ID])
		if waiting[r.ID] == 0 {
			heap.Push(ready, r.ID)
		}
	}
	out := make([]ir.Resource, 0, len(g.ix.list))
	for ready.Len() > 0 {
		id := heap.Pop(ready).(string)
		out = append(out, g.ix.res[id])
		for _, u := range g.users[id] {
			if waiting[u]--; waiting[u] == 0 {
				heap.Push(ready, u)
			}
		}
	}
	if len(out) < len(g.ix.list) {
		return nil, g.findLoop(waiting)
	}
	return out, nil
}

// findLoop picks a loop among the resources Order could not place. Each of
// them still needs at least one other unplaced resource, so following those
// needs from any of them must come back round.
func (g *Graph) findLoop(waiting map[string]int) *CycleError {
	var left []string
	for id, n := range waiting {
		if n > 0 {
			left = append(left, id)
		}
	}
	sort.Slice(left, func(i, j int) bool { return g.less(left[i], left[j]) })

	step := map[string]int{}
	var path []Dep // path[i].On is where step i leads; path[i].Why is how
	var ids []string
	id := left[0]
	for {
		if at, seen := step[id]; seen {
			ids, path = ids[at:], path[at:]
			break
		}
		step[id] = len(ids)
		ids = append(ids, id)
		for _, dep := range g.needs[id] {
			if waiting[dep.On] > 0 {
				path = append(path, dep)
				id = dep.On
				break
			}
		}
	}

	// Start the loop at its first resource in tie-break order, so the same
	// diagram always reports the same message.
	first := 0
	for i := range ids {
		if g.less(ids[i], ids[first]) {
			first = i
		}
	}
	loop := make([]Step, len(ids))
	for i := range ids {
		j := (first + i) % len(ids)
		loop[i] = Step{ID: ids[j], Name: g.ix.res[ids[j]].Name, Why: path[j].Why}
	}
	return &CycleError{Loop: loop}
}

// queue is a min-heap of resource ids.
type queue struct {
	ids  []string
	less func(a, b string) bool
}

func (q *queue) Len() int           { return len(q.ids) }
func (q *queue) Less(i, j int) bool { return q.less(q.ids[i], q.ids[j]) }
func (q *queue) Swap(i, j int)      { q.ids[i], q.ids[j] = q.ids[j], q.ids[i] }
func (q *queue) Push(x any)         { q.ids = append(q.ids, x.(string)) }
func (q *queue) Pop() any {
	n := len(q.ids) - 1
	x := q.ids[n]
	q.ids = q.ids[:n]
	return x
}

// ─────────────────────────────────────────────────────────────────────────────
// LOOPS
// ─────────────────────────────────────────────────────────────────────────────

// Step is one resource in a loop. Why says how it needs the next step (the
// last step needs the first).
type Step struct {
	ID, Name, Why string
}

// CycleError reports resources that need each other, so none can be created
// first.
type CycleError struct {
	Loop []Step
}

func (e *CycleError) Error() string { return "dependency loop: " + e.describe() }

// describe reads "vnet-a belongs to vnet-b, which belongs to vnet-a".
func (e *CycleError) describe() string {
	var b strings.Builder
	for i, s := range e.Loop {
		next := e.Loop[(i+1)%len(e.Loop)]
		if i == 0 {
			fmt.Fprintf(&b, "%s %s %s", s.Name, s.Why, next.Name)
		} else {
			fmt.Fprintf(&b, ", which %s %s", s.Why, next.Name)
		}
	}
	return b.String()
}

// Issues returns one validation issue per resource in the loop, so every box
// involved shows it.
func (e *CycleError) Issues() []ir.Issue {
	msg := "These resources need each other, so none can be created first: " + e.describe() + ". Remove one of the links."
	out := make([]ir.Issue, len(e.Loop))
	for i, s := range e.Loop {
		out[i] = ir.Issue{Rule: "graph.loop", Resource: s.ID, Message: msg}
	}
	return out
}
