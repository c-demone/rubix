package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/templates"
)

// BuildPlan is a scripted answer to "build me …": the template it drafts
// from, the mistakes its first draft makes on purpose (so Rubix's checks
// have something to send back), and the flows and warnings it declares.
// Demo mode and the eval set use it; a real model designs its own.
type BuildPlan struct {
	Name     string
	Keywords []string // any of these in the request picks this plan
	Template string
	Flaws    []string // see ApplyFlaw
	Flows    []mcp.Flow
	Accept   []mcp.Accept
}

// BuildPlans are tried in order; the first whose keyword is in the request wins.
var BuildPlans = []BuildPlan{
	{Name: "landing-zone", Keywords: []string{"landing zone", "hub and spoke", "hub-and-spoke", "firewall"}, Template: "secure-hpc-landing-zone",
		Flaws: []string{"vm-public-ip", "ssh-from-internet"},
		Flows: []mcp.Flow{
			{Source: "internet", Target: "vm-login", Port: 22, Expect: "blocked"},
			{Source: "vmss", Target: "vm-login", Port: 22, Expect: "allowed"},
		}},
	{Name: "cyclecloud", Keywords: []string{"cyclecloud"}, Template: "cyclecloud",
		Flaws: []string{"vm-public-ip"},
		Flows: []mcp.Flow{{Source: "internet", Target: "vm-cc", Port: 443, Expect: "blocked"}}},
	{Name: "slurm", Keywords: []string{"slurm", "hpc", "cluster", "compute nodes"}, Template: "hpc-cluster",
		Flaws: []string{"vm-public-ip", "ssh-from-internet"},
		Flows: []mcp.Flow{
			{Source: "internet", Target: "vm-login", Port: 22, Expect: "blocked"},
			{Source: "vm-c1", Target: "vm-login", Port: 22, Expect: "allowed"},
		}},
	{Name: "web-app", Keywords: []string{"web app", "website", "web site", "shop", "load balancer", "web server"}, Template: "small-business-web-app",
		Flaws: []string{"vm-public-ip", "ssh-from-internet", "kv-purge"},
		Flows: []mcp.Flow{
			{Source: "internet", Target: "lb", Port: 443, Expect: "allowed"},
			{Source: "internet", Target: "vm-web1", Port: 22, Expect: "blocked"},
			{Source: "internet", Target: "vm-web2", Port: 22, Expect: "blocked"},
		}},
}

// PlanFor picks the scripted plan for a request.
func PlanFor(request string) (BuildPlan, bool) {
	q := strings.ToLower(request)
	for _, p := range BuildPlans {
		for _, k := range p.Keywords {
			if strings.Contains(q, k) {
				return p, true
			}
		}
	}
	return BuildPlan{}, false
}

// IsBuildRequest says whether a message asks for a new design.
func IsBuildRequest(msg string) bool {
	q := strings.ToLower(msg)
	for _, v := range []string{"build", "design", "create", "draft", "set up", "make me", "i need"} {
		if strings.Contains(q, v) {
			return true
		}
	}
	return false
}

// ApplyFlaw makes a mistake a hurried designer makes: a public IP on the
// first VM, SSH open to the internet on the first NSG with inbound rules,
// purge protection off on Key Vaults.
func ApplyFlaw(d *ir.Diagram, flaw string) {
	switch flaw {
	case "vm-public-ip":
		for i := range d.Resources {
			if d.Resources[i].Type == ir.ResourceType("compute.virtual_machine") {
				d.Resources[i].Properties.PublicIP = true
				return
			}
		}
	case "ssh-from-internet":
		for i := range d.Resources {
			r := &d.Resources[i]
			if r.Type == ir.ResourceType("network.security_group") && len(r.Properties.IngressRules) > 0 {
				rule := r.Properties.IngressRules[0]
				rule.Name, rule.Protocol, rule.FromPort, rule.ToPort, rule.CIDR, rule.Action = "ssh-anywhere", "tcp", 22, 22, "0.0.0.0/0", "allow"
				rule.Description, rule.Priority = "SSH for admins", 0
				r.Properties.IngressRules = append(r.Properties.IngressRules, rule)
				return
			}
		}
	case "kv-purge":
		for i := range d.Resources {
			if d.Resources[i].Type == ir.ResourceType("security.key_vault") {
				d.Resources[i].Properties.KeyVaultPurgeProtectionOff = true
			}
		}
	}
}

// Draft is the plan's diagram for the open one: the template, with the open
// diagram's id (and name and region when it has them), and with its flaws
// when flawed.
func (p BuildPlan) Draft(open ir.Diagram, flawed bool) (ir.Diagram, error) {
	t, ok := templates.Get(p.Template)
	if !ok {
		return ir.Diagram{}, fmt.Errorf("no template %q", p.Template)
	}
	b, _ := json.Marshal(t.Diagram)
	var d ir.Diagram
	_ = json.Unmarshal(b, &d) // a deep copy
	d.Metadata.ID = open.Metadata.ID
	if n := open.Metadata.Name; n != "" && !strings.HasPrefix(strings.ToLower(n), "untitled") {
		d.Metadata.Name = n
	}
	if flawed {
		for _, f := range p.Flaws {
			ApplyFlaw(&d, f)
		}
	}
	return d, nil
}

// Scripted is a model that follows a BuildPlan: it reads the open diagram,
// proposes a flawed first draft, fixes what Rubix sends back, and reports.
// The eval set runs it in CI; demo mode uses it to show the loop.
type Scripted struct{}

// since returns the messages after the last user message.
func since(msgs []Message) (string, []Message) {
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == User {
			return msgs[i].Text, msgs[i+1:]
		}
	}
	return "", nil
}

func call(id, name string, args any) []ToolCall {
	b, _ := json.Marshal(args)
	return []ToolCall{{ID: id, Name: name, Args: b}}
}

func (Scripted) Turn(_ context.Context, _ string, msgs []Message, _ []Tool) (Reply, error) {
	request, after := since(msgs)
	plan, ok := PlanFor(request)
	if !ok {
		return Reply{Text: "I can draft a web app, a Slurm cluster, a CycleCloud environment or a hub-and-spoke landing zone in this mode. Say which."}, nil
	}
	if len(after) == 0 {
		return Reply{Text: "I'll draft it, then have Rubix validate it, run Review and check the flows that matter before you see it.",
			ToolCalls: call("s-1", "open_diagram", map[string]any{})}, nil
	}
	last := after[len(after)-1]
	if last.Role != ToolTurn || len(last.ToolResults) == 0 {
		return Reply{Text: "Done."}, nil
	}
	res := last.ToolResults[0]
	drafts := 0
	var open ir.Diagram
	for _, m := range after {
		for _, r := range m.ToolResults {
			switch r.Name {
			case "propose_change":
				drafts++
			case "open_diagram":
				var o struct {
					Diagram ir.Diagram `json:"diagram"`
				}
				_ = json.Unmarshal([]byte(r.Content), &o)
				open = o.Diagram
			}
		}
	}
	propose := func(flawed bool, text string) (Reply, error) {
		d, err := plan.Draft(open, flawed)
		if err != nil {
			return Reply{}, err
		}
		t, _ := templates.Get(plan.Template)
		args := map[string]any{"summary": fmt.Sprintf("%s: %s", t.Name, firstSentence(t.Description)), "diagram": d, "flows": plan.Flows, "accept": plan.Accept}
		return Reply{Text: text, ToolCalls: call(fmt.Sprintf("s-%d", drafts+2), "propose_change", args)}, nil
	}
	switch res.Name {
	case "open_diagram":
		if res.IsError {
			return Reply{Text: "Open or create a diagram first (File › New), then ask again: the design goes in as a proposal on it."}, nil
		}
		return propose(len(plan.Flaws) > 0, "")
	case "propose_change":
		if res.IsError {
			problems := draftProblems(res.Content)
			if problems == nil || drafts >= mcp.MaxDrafts {
				return Reply{Text: "I couldn't get the design through Rubix's checks: " + res.Content}, nil
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Rubix sent my first draft back with %d problems:", len(problems))
			for _, p := range problems {
				fmt.Fprintf(&b, "\n- %s", p.Message)
			}
			b.WriteString("\n\nFixing them: no public IPs on the VMs, SSH only from inside the network (Bastion for admins), purge protection on.")
			return propose(false, b.String())
		}
		var out struct {
			Checks mcp.DesignReport `json:"checks"`
		}
		_ = json.Unmarshal([]byte(res.Content), &out)
		var b strings.Builder
		if n := len(out.Checks.Problems); n > 0 && !out.Checks.Clean {
			fmt.Fprintf(&b, "The design is on the canvas as a proposal, but Rubix still finds %d problems that the demo assistant can't fix, such as your company's own rules. They're marked in Review. The flows:", n)
		} else {
			b.WriteString("The design is on the canvas as a proposal. Rubix's checks are clean:")
		}
		for _, f := range out.Checks.Flows {
			fmt.Fprintf(&b, "\n- %s → %s :%d is %s", f.Source, f.Target, f.Port, map[bool]string{true: "allowed", false: "blocked"}[f.Allowed])
			if f.Rule != "" {
				fmt.Fprintf(&b, " (%s)", f.Rule)
			}
		}
		c := out.Checks.Counts
		fmt.Fprintf(&b, "\n- Review: %d errors, %d warnings, %d notes", c["error"], c["warning"], c["info"])
		b.WriteString("\n\nAccept it to apply it as one undoable edit.")
		return Reply{Text: b.String()}, nil
	}
	return Reply{Text: "Done."}, nil
}

// draftProblems reads the problems from a draft sent back by propose_change.
func draftProblems(msg string) []mcp.Problem {
	i := strings.Index(msg, `{"clean"`)
	if !strings.HasPrefix(msg, "draft not shown") || i < 0 {
		return nil
	}
	var rep mcp.DesignReport
	if json.Unmarshal([]byte(msg[i:]), &rep) != nil {
		return nil
	}
	return rep.Problems
}

func firstSentence(s string) string {
	if i := strings.Index(s, ". "); i > 0 {
		return s[:i+1]
	}
	return s
}
