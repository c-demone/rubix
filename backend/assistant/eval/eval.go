// Package eval runs the assistant's eval set: requests to build a design
// from a statement, each of which must end in a proposal that passes Rubix's
// checks. CI runs it against the scripted model (assistant.Scripted); `go run
// ./cmd/assistanteval` runs it against a real provider.
package eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/review"
)

// Case is one request and what a good answer must contain.
type Case struct {
	Name   string
	Prompt string
	// Must lists resource types the proposal must have.
	Must []ir.ResourceType
	// Blocked are (resource type, port) pairs the internet must not reach.
	Blocked []Exposure
	// Region the empty open diagram starts in.
	Region string
}

// Exposure is a port on every resource of a type.
type Exposure struct {
	Type ir.ResourceType
	Port int
}

const (
	vm   = ir.ResourceType("compute.virtual_machine")
	vmss = ir.ResourceType("compute.scale_set")
	lb   = ir.ResourceType("network.load_balancer")
	kv   = ir.ResourceType("security.key_vault")
	bas  = ir.ResourceType("network.bastion")
	fw   = ir.ResourceType("network.firewall")
)

// Cases is the eval set.
var Cases = []Case{
	{Name: "web-app", Prompt: "Build a small web app for my shop: two web servers behind a load balancer on HTTPS, secrets in Key Vault, nothing else public.",
		Must: []ir.ResourceType{vm, lb, kv}, Blocked: []Exposure{{vm, 22}, {vm, 3389}}},
	{Name: "slurm", Prompt: "Build a Slurm cluster for 16 compute nodes with a login node behind Bastion and nothing public.",
		Must: []ir.ResourceType{vm}, Blocked: []Exposure{{vm, 22}, {vmss, 22}}},
	{Name: "landing-zone", Prompt: "Design a hub and spoke landing zone for HPC: Azure Firewall in the hub, Bastion, compute in a spoke with no public IPs.",
		Must: []ir.ResourceType{fw, bas, vm}, Blocked: []Exposure{{vm, 22}, {vmss, 22}}},
	{Name: "cyclecloud", Prompt: "Set up Azure CycleCloud with a private locker; admins come in through Bastion.",
		Must: []ir.ResourceType{vm, bas}, Blocked: []Exposure{{vm, 22}, {vm, 443}}},
}

// Result is how one case went.
type Result struct {
	Case      string
	Passed    bool
	Problems  []string // why it failed
	Drafts    int      // proposals sent back before one was shown
	Rounds    int      // model turns
	Tokens    assistant.Usage
	Proposals int
	Reply     string
}

// Reviewer is Review with the built-in rules, as the app runs it without
// rule packs.
func Reviewer() mcp.Reviewer { return mcp.DefaultReviewer() }

// app stands in for the running app: an empty open diagram, proposals kept.
type app struct {
	mu        sync.Mutex
	open      ir.Diagram
	proposals []ir.Diagram
}

func (a *app) Open() (agent.Open, error) {
	return agent.Open{Name: a.open.Metadata.Name, Diagram: a.open}, nil
}
func (a *app) Propose(summary string, d ir.Diagram) (map[string]any, error) {
	if is := compiler.Issues(&d); len(is) > 0 {
		b, _ := json.Marshal(is)
		return nil, fmt.Errorf("the proposed diagram isn't valid: %s", b)
	}
	if d.Metadata.ID != a.open.Metadata.ID {
		return nil, errors.New("the proposal is for another diagram: keep metadata.id")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.proposals = append(a.proposals, d)
	return map[string]any{"id": fmt.Sprintf("p%d", len(a.proposals)), "status": "pending"}, nil
}
func (a *app) Status(string) (map[string]any, error) { return map[string]any{"status": "pending"}, nil }
func (a *app) Close()                                {}
func (a *app) Cost(d ir.Diagram, cur string) (map[string]any, error) {
	return map[string]any{"currency": cur, "monthly": 0, "lines": []any{}, "offline": true, "note": "no prices in the eval"}, nil
}
func (a *app) Options(field, region, _ string) (map[string]any, error) {
	return map[string]any{"field": field, "region": region, "source": "built-in", "options": []any{}}, nil
}
func (a *app) LastPlan() (map[string]any, error) { return map[string]any{"found": false}, nil }

// counting wraps a provider to count turns and tokens.
type counting struct {
	p      assistant.Provider
	rounds int
	usage  assistant.Usage
}

func (c *counting) Turn(ctx context.Context, sys string, m []assistant.Message, t []assistant.Tool) (assistant.Reply, error) {
	r, err := c.p.Turn(ctx, sys, m, t)
	c.rounds++
	c.usage.Input += r.Usage.Input
	c.usage.Output += r.Usage.Output
	return r, err
}

// Run runs one case with a provider and grades the last proposal.
func Run(ctx context.Context, p assistant.Provider, c Case) Result {
	region := c.Region
	if region == "" {
		region = "canadacentral"
	}
	a := &app{open: ir.Diagram{Version: "1.0.0", Metadata: ir.Metadata{ID: "eval-" + c.Name, Name: "Untitled diagram", Provider: ir.ProviderAzure, Region: region},
		Resources: []ir.Resource{}, Edges: []ir.Edge{}}}
	rev := Reviewer()
	srv := &mcp.Server{Version: "eval", App: a, Reviewer: rev}
	cp := &counting{p: p}
	ag := &assistant.Agent{Provider: cp, Tools: tools{srv}, System: assistant.SystemPrompt}
	res := Result{Case: c.Name}
	var texts []string
	ag.Run(ctx, []assistant.Message{{Role: assistant.User, Text: c.Prompt}}, func(e assistant.Event) {
		switch e.Kind {
		case "text":
			texts = append(texts, e.Text)
		case "tool":
			if e.Tool == "propose_change" && e.Failed && strings.HasPrefix(e.Detail, "draft") {
				res.Drafts++
			}
		case "error":
			res.Problems = append(res.Problems, "chat stopped: "+e.Message)
		}
	})
	res.Rounds, res.Tokens, res.Proposals, res.Reply = cp.rounds, cp.usage, len(a.proposals), strings.Join(texts, "\n")
	if len(a.proposals) == 0 {
		res.Problems = append(res.Problems, "no proposal reached the canvas")
		return res
	}
	res.Problems = append(res.Problems, Grade(rev, a.proposals[len(a.proposals)-1], c)...)
	res.Passed = len(res.Problems) == 0
	return res
}

// Grade checks a proposal against a case: valid, no Review errors, the
// resource types asked for, and nothing exposed that mustn't be.
func Grade(rev mcp.Reviewer, d ir.Diagram, c Case) []string {
	var out []string
	if is := compiler.Issues(&d); len(is) > 0 {
		return []string{fmt.Sprintf("invalid: %d problems", len(is))}
	}
	for _, f := range rev(&d).Findings {
		if f.Severity == review.Error {
			out = append(out, "Review error: "+f.Message)
		}
	}
	has := map[ir.ResourceType]bool{}
	for _, r := range d.Resources {
		has[r.Type] = true
	}
	for _, t := range c.Must {
		if !has[t] {
			out = append(out, "missing a "+string(t))
		}
	}
	rep := mcp.CheckDesign(rev, nil, &d, flowsFor(d, c.Blocked), nil)
	for _, f := range rep.Flows {
		if !f.OK {
			out = append(out, fmt.Sprintf("internet reaches %s on %d", f.Target, f.Port))
		}
	}
	return out
}

func flowsFor(d ir.Diagram, ex []Exposure) []mcp.Flow {
	var out []mcp.Flow
	for _, e := range ex {
		for _, r := range d.Resources {
			if r.Type == e.Type {
				out = append(out, mcp.Flow{Source: "internet", Target: r.ID, Port: e.Port, Expect: "blocked"})
			}
		}
	}
	return out
}

// tools offers the MCP server's tools to the agent, as rubixd does.
type tools struct{ s *mcp.Server }

func (t tools) List() []assistant.Tool {
	var out []assistant.Tool
	for _, x := range t.s.ToolList() {
		out = append(out, assistant.Tool{Name: x.Name, Description: x.Description, Schema: x.Schema})
	}
	return out
}

func (t tools) Call(_ context.Context, name string, args json.RawMessage) (string, bool) {
	return t.s.CallTool(name, args)
}

// Run0 is an empty open diagram, for tests.
func Run0() ir.Diagram {
	return ir.Diagram{Version: "1.0.0", Metadata: ir.Metadata{ID: "eval", Name: "Untitled diagram", Provider: ir.ProviderAzure, Region: "canadacentral"}}
}
