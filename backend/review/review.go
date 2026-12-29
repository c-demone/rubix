// Package review turns everything Rubix knows is wrong with a diagram into
// one list of findings for the Review panel: validation problems, problems
// only the provider's compiler can see (dependency loops, network settings
// Azure would reject) and, from the rule engine, Well-Architected findings.
//
// A finding says what is wrong, how bad it is, where (resource, edge, field),
// and when Rubix knows how, a Fix the editor applies as one undoable edit.
package review

import (
	"sort"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
)

// Severity of a finding. Errors block Plan and Deploy.
type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
	Info    Severity = "info"
)

// spotFallback is the size the compute.spot-burstable fix switches to. It
// matches azure.SpotFallbackSize (review can't import a provider package).
const spotFallback = "Standard_D2s_v5"

var rank = map[Severity]int{Error: 0, Warning: 1, Info: 2}

// Pillar is the Azure Well-Architected pillar a finding belongs to. Problems
// that stop a diagram deploying at all have none.
type Pillar string

const (
	Reliability Pillar = "reliability"
	Security    Pillar = "security"
	Cost        Pillar = "cost"
	Operations  Pillar = "operations"
	Performance Pillar = "performance"
)

// Finding is one item in the Review panel.
type Finding struct {
	Rule     string   `json:"rule"` // "schema", "graph.loop", "net.ssh-from-internet"…
	Severity Severity `json:"severity"`
	Pillar   Pillar   `json:"pillar,omitempty"`
	Message  string   `json:"message"`
	Hint     string   `json:"hint,omitempty"` // how to fix it, in words
	Source   string   `json:"source"`         // "Rubix" for built-in checks; a pack name later
	Resource string   `json:"resource,omitempty"`
	Edge     string   `json:"edge,omitempty"`
	Field    string   `json:"field,omitempty"`
	Path     []Hop    `json:"path,omitempty"` // for reachability findings
	Fix      *Fix     `json:"fix,omitempty"`
	// Acceptable: an error someone may deploy with anyway, once they've been
	// told what it risks. Never in production, and never a rule from a pack.
	Acceptable bool `json:"acceptable,omitempty"`
}

// Key names a finding, for saying which ones a person accepted.
func (f Finding) Key() string { return f.Rule + ":" + f.Resource }

// Hop is one step of a network path, for drawing it.
type Hop struct {
	At   string `json:"at"` // resource id, or "internet"
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
}

// Fix is a change the editor can make for the user.
type Fix struct {
	Label string `json:"label"` // "Restrict SSH to 10.0.0.0/8"
	Ops   []Op   `json:"ops"`
}

// Op is one step of a fix: set a field on a resource, or remove an edge.
type Op struct {
	Op       string `json:"op"` // "set" or "remove_edge"
	Resource string `json:"resource,omitempty"`
	Path     string `json:"path,omitempty"` // as in Issue.Field: "properties.ingress[0].cidr"
	Value    any    `json:"value,omitempty"`
	Edge     string `json:"edge,omitempty"`
}

// Report is what POST /review returns.
type Report struct {
	// Issues is what POST /validate returns, for the inspector's field messages.
	Issues   []ir.Issue     `json:"issues"`
	Findings []Finding      `json:"findings"`
	Counts   map[string]int `json:"counts"` // per severity
}

// Source adds findings to a review. The rule engine is one.
type Source func(d *ir.Diagram) []Finding

// Run reviews a diagram: every check, sorted most severe first, then in
// diagram order so findings about the same box sit together.
func Run(d *ir.Diagram, sources ...Source) Report {
	issues := compiler.Issues(d)
	var out []Finding
	for _, is := range issues {
		out = append(out, fromIssue(d, is))
	}
	// Rule-based findings need a diagram that is valid to begin with.
	if len(issues) == 0 {
		for _, src := range sources {
			out = append(out, src(d)...)
		}
	}
	order := map[string]int{}
	for i, r := range d.Resources {
		order[r.ID] = i
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank[a.Severity] != rank[b.Severity] {
			return rank[a.Severity] < rank[b.Severity]
		}
		return order[a.Resource] < order[b.Resource]
	})
	counts := map[string]int{string(Error): 0, string(Warning): 0, string(Info): 0}
	for _, f := range out {
		counts[string(f.Severity)]++
	}
	if out == nil {
		out = []Finding{}
	}
	return Report{Issues: issues, Findings: out, Counts: counts}
}

// fromIssue: a problem the validator or compiler found. They stop a deploy,
// so they are errors.
func fromIssue(d *ir.Diagram, is ir.Issue) Finding {
	rule := is.Rule
	if rule == "" {
		rule = "schema"
	}
	f := Finding{Rule: rule, Severity: Error, Message: is.Message, Source: "Rubix",
		Resource: is.Resource, Edge: is.Edge, Field: is.Field}
	switch {
	case rule == "graph.loop":
		f.Pillar = Reliability
		f.Hint = "Remove one of the links in the loop, for example with Move to… or by deleting a connection."
	case rule == "schema" && is.Field != "":
		f.Hint = "Open the resource to fix the highlighted field."
	case rule == "net.subnet-outside-vnet":
		f.Pillar = Reliability
		f.Hint = "Pick an address range inside the VNet's address space, or add a range to the VNet."
	case rule == "net.subnet-overlap":
		f.Pillar = Reliability
		f.Hint = "Give each subnet its own range; Azure rejects overlapping subnets in one VNet."
	case rule == "net.lb-backend-vnet":
		f.Pillar = Reliability
		f.Hint = "Put the load balancer in a subnet of the backends' network, or connect it to VMs in its own network instead."
	case rule == "net.one-route-table":
		f.Pillar = Reliability
		f.Hint = "A subnet follows one route table. Put all its routes in one table."
		f.Fix = keepFirst(d, is.Resource, ir.RelRoutedBy)
	case rule == "net.peering-overlap":
		f.Pillar = Reliability
		f.Hint = "Peered networks need address spaces that don't overlap. Change one network's address range, or remove the peering."
	case rule == "net.rule-priority":
		f.Pillar = Security
		f.Hint = "Give each rule a unique priority between 100 and 4096, or leave it empty to number rules automatically."
	case rule == "net.one-nsg":
		f.Pillar = Security
		f.Hint = "Move the rules you need into one NSG, then remove the other connections."
		f.Fix = keepFirst(d, is.Resource, ir.RelProtectedBy)
	case rule == "net.one-nat":
		f.Pillar = Reliability
		f.Hint = "A subnet's outbound traffic can leave through only one NAT gateway. To add addresses, give that NAT gateway more public IPs."
		f.Fix = keepFirst(d, is.Resource, ir.RelEgressVia)
	case rule == "identity.no-identity":
		f.Pillar = Security
		f.Hint = "A role needs an identity to hold it. Turn on the system-assigned identity, or grant the role to a managed identity this resource uses instead."
		f.Fix = &Fix{Label: "Turn on its system-assigned identity", Ops: []Op{{Op: "set", Resource: is.Resource, Path: "properties.azure.identity_type", Value: "system_assigned"}}}
	case rule == "compute.spot-burstable":
		f.Pillar = Reliability
		f.Hint = "Pick a size that can run as Spot (D, E, F, HB, HC series…), or turn Spot off."
		f.Fix = &Fix{Label: "Use " + spotFallback, Ops: []Op{{Op: "set", Resource: is.Resource, Path: "properties.azure.size", Value: spotFallback}}}
	case rule == "net.nat-basic":
		f.Pillar = Reliability
		f.Hint = "Basic public IPs and load balancers can't share a subnet with a NAT gateway, and Azure is retiring them. Switch to Standard."
		if is.Field != "" {
			f.Fix = &Fix{Label: "Use Standard", Ops: []Op{{Op: "set", Resource: is.Resource, Path: is.Field, Value: "standard"}}}
		}
	}
	return f
}

// keepFirst removes every connection of one kind from a resource but its
// first: a VM's or subnet's NSGs (protected_by) or a subnet's NAT gateways
// (egress_via). The compiler and the network model use the first one, so the
// result is what the rules were already checked against.
func keepFirst(d *ir.Diagram, vm string, rel ir.Relationship) *Fix {
	name := map[string]string{}
	for _, r := range d.Resources {
		name[r.ID] = r.Name
	}
	var keep string
	var ops []Op
	for _, e := range d.Edges {
		if e.Source != vm || e.Relationship != rel {
			continue
		}
		if keep == "" {
			keep = e.Target
			continue
		}
		ops = append(ops, Op{Op: "remove_edge", Edge: e.ID})
	}
	if len(ops) == 0 {
		return nil
	}
	return &Fix{Label: "Keep only " + name[keep] + " on " + name[vm], Ops: ops}
}
