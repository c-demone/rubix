package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/rules"
)

// MaxDrafts is how many drafts propose_change sends back with problems
// before it shows one anyway, marked with what's still wrong, so a model that
// can't fix something still ends with something the person can judge.
const MaxDrafts = 4

// Flow is a connection the design must allow or block, as the model declares
// it: "the load balancer takes 443 from the internet", "nothing reaches the
// login node on 22 from the internet".
type Flow struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol,omitempty"`
	Expect   string `json:"expect"` // allowed or blocked
}

// Accept keeps a Review warning on purpose, with the reason the person will
// read: a public load balancer's 443 is meant to be open.
type Accept struct {
	Rule     string `json:"rule"`
	Resource string `json:"resource,omitempty"`
	Reason   string `json:"reason"`
}

// Problem is one thing that stops a draft being shown.
type Problem struct {
	Kind     string `json:"kind"` // invalid, review, flow
	Rule     string `json:"rule,omitempty"`
	Severity string `json:"severity,omitempty"`
	Resource string `json:"resource,omitempty"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
	Hint     string `json:"hint,omitempty"`
}

// FlowResult is a declared flow and what the network model says about it.
type FlowResult struct {
	Flow
	Allowed bool   `json:"allowed"`
	OK      bool   `json:"ok"`
	Reason  string `json:"reason"`
	Rule    string `json:"rule,omitempty"`
}

// DesignReport is what check_design returns, and what propose_change sends
// back for a draft that isn't clean.
type DesignReport struct {
	Clean    bool           `json:"clean"`
	Problems []Problem      `json:"problems"`
	Flows    []FlowResult   `json:"flows"`
	Accepted []Accept       `json:"accepted,omitempty"`
	Notes    []string       `json:"notes,omitempty"`
	Counts   map[string]int `json:"review_counts,omitempty"`
}

// DefaultReviewer is Review with Rubix's built-in rules and no rule packs.
func DefaultReviewer() Reviewer {
	sources := []review.Source{rules.Exposure, rules.RequiredTags}
	if e, err := rules.Builtin(); err == nil && e != nil {
		sources = append([]review.Source{e.Source()}, sources...)
	}
	return func(d *ir.Diagram) review.Report { return review.Run(d, sources...) }
}

// findingKey matches a finding across two versions of a diagram.
func findingKey(rule, resource string) string { return rule + "\x00" + resource }

// CheckDesign runs everything Rubix checks on a draft: validation, Review
// (only what the draft adds over before, when before is given) and the
// declared flows. Errors always block; new warnings block unless accepted with
// a reason; notes never do.
func CheckDesign(rev Reviewer, before, d *ir.Diagram, flows []Flow, accepts []Accept) DesignReport {
	out := DesignReport{Problems: []Problem{}, Flows: []FlowResult{}}
	if rev == nil {
		rev = DefaultReviewer()
	}
	for _, is := range compiler.Issues(d) {
		out.Problems = append(out.Problems, Problem{Kind: "invalid", Rule: is.Rule, Resource: is.Resource, Field: is.Field, Message: is.Message})
	}
	if len(out.Problems) > 0 {
		out.Notes = append(out.Notes, "Fix the validation problems first: Review and connectivity run on a valid diagram.")
		return out
	}

	had := map[string]bool{}
	if before != nil && len(before.Resources) > 0 && len(compiler.Issues(before)) == 0 {
		for _, f := range rev(before).Findings {
			had[findingKey(f.Rule, f.Resource)] = true
		}
	}
	ok := map[string]Accept{}
	for _, a := range accepts {
		if strings.TrimSpace(a.Reason) != "" {
			ok[findingKey(a.Rule, a.Resource)] = a
		}
	}
	rep := rev(d)
	out.Counts = rep.Counts
	for _, f := range rep.Findings {
		if had[findingKey(f.Rule, f.Resource)] {
			continue
		}
		switch f.Severity {
		case review.Error:
		case review.Warning:
			if a, found := ok[findingKey(f.Rule, f.Resource)]; found {
				out.Accepted = append(out.Accepted, a)
				continue
			}
		default:
			continue
		}
		out.Problems = append(out.Problems, Problem{Kind: "review", Rule: f.Rule, Severity: string(f.Severity),
			Resource: f.Resource, Field: f.Field, Message: f.Message, Hint: f.Hint})
	}

	ids := map[string]bool{"internet": true}
	for _, r := range d.Resources {
		ids[r.ID] = true
	}
	var net *netmodel.Model
	for _, fl := range flows {
		if fl.Protocol == "" {
			fl.Protocol = "tcp"
		}
		res := FlowResult{Flow: fl}
		switch {
		case fl.Expect != "allowed" && fl.Expect != "blocked":
			res.Reason = `expect must be "allowed" or "blocked"`
		case !ids[fl.Source] || !ids[fl.Target]:
			res.Reason = "no resource with that id in the draft"
		default:
			if net == nil {
				net = netmodel.Build(d)
			}
			r := net.Reachable(fl.Source, fl.Target, fl.Port, fl.Protocol)
			res.Allowed, res.Reason = r.Allowed, r.Reason
			if r.Decided != nil {
				res.Rule = r.Decided.String()
			}
			// Traffic handed to someone else's hub firewall is theirs to allow: no fault in the draft.
			res.OK = r.Allowed == (fl.Expect == "allowed") || r.LeavesTo != ""
		}
		out.Flows = append(out.Flows, res)
		if !res.OK {
			out.Problems = append(out.Problems, Problem{Kind: "flow", Resource: fl.Target,
				Message: fmt.Sprintf("%s → %s on %s/%d should be %s, but %s", fl.Source, fl.Target, fl.Protocol, fl.Port, fl.Expect, res.Reason)})
		}
	}
	if len(flows) == 0 && len(d.Resources) > 0 {
		out.Notes = append(out.Notes, "No flows declared: list the connections the design must allow and the ones it must block, so Rubix can check them.")
	}
	out.Clean = len(out.Problems) == 0
	return out
}

type designArgs struct {
	Diagram ir.Diagram `json:"diagram"`
	Flows   []Flow     `json:"flows"`
	Accept  []Accept   `json:"accept"`
}

var flowsSchema = map[string]any{"type": "array", "description": "Connections the design must allow or block; Rubix checks each with its network model.",
	"items": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"source", "target", "port", "expect"},
		"properties": map[string]any{
			"source":   map[string]any{"type": "string", "description": "Resource id, or \"internet\"."},
			"target":   map[string]any{"type": "string", "description": "Resource id, or \"internet\"."},
			"port":     map[string]any{"type": "integer", "minimum": 0, "maximum": 65535},
			"protocol": map[string]any{"type": "string", "enum": []string{"tcp", "udp", "icmp", "*"}},
			"expect":   map[string]any{"type": "string", "enum": []string{"allowed", "blocked"}},
		}}}

var acceptSchema = map[string]any{"type": "array", "description": "Review warnings kept on purpose (never errors), each with the reason the person will read.",
	"items": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"rule", "reason"},
		"properties": map[string]any{
			"rule":     map[string]any{"type": "string"},
			"resource": map[string]any{"type": "string"},
			"reason":   map[string]any{"type": "string"},
		}}}

// before is the open diagram, when there is one, so only what a draft adds
// counts against it.
func (s *Server) before() *ir.Diagram {
	if s.App == nil {
		return nil
	}
	o, err := s.App.Open()
	if err != nil {
		return nil
	}
	return &o.Diagram
}

var designTools = []tool{
	{
		info: toolInfo{Name: "check_design", Title: "Check a draft design",
			Description: "Everything Rubix checks before showing a proposal: validation, Review (errors, and warnings not accepted with a reason; only what the draft adds to the open diagram) " +
				"and the flows you declare (must be allowed or blocked). clean is true when nothing is left. propose_change runs the same check and sends a draft back until it's clean.",
			InputSchema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"diagram"},
				"properties": map[string]any{
					"diagram": map[string]any{"type": "object", "description": "The whole draft diagram (IR JSON)."},
					"flows":   flowsSchema,
					"accept":  acceptSchema,
				}}, Annotations: readOnly},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[designArgs](raw)
			if err != nil {
				return nil, err
			}
			return CheckDesign(s.Reviewer, s.before(), &a.Diagram, a.Flows, a.Accept), nil
		},
	},
}

// gate checks a proposal before it's shown. It returns an error carrying the
// report while drafts are left; after MaxDrafts it lets the proposal through
// with what's still wrong added to its summary.
func (s *Server) gate(summary string, d *ir.Diagram, flows []Flow, accepts []Accept) (string, *DesignReport, error) {
	ir.FlattenGroups(d) // a draft may still draw the resource group as a container
	rep := CheckDesign(s.Reviewer, s.before(), d, flows, accepts)
	s.mu.Lock()
	defer s.mu.Unlock()
	if rep.Clean {
		s.drafts = 0
		return summary, &rep, nil
	}
	s.drafts++
	if s.drafts < MaxDrafts {
		b, _ := json.Marshal(rep)
		return "", nil, &DraftError{Problems: len(rep.Problems), Report: string(b), Left: MaxDrafts - s.drafts}
	}
	s.drafts = 0
	return fmt.Sprintf("%s (Rubix: %d problems left after %d drafts; see Review)", summary, len(rep.Problems), MaxDrafts), &rep, nil
}

// DraftError is a draft sent back: not shown to the person.
type DraftError struct {
	Problems, Left int
	Report         string
}

func (e *DraftError) Error() string {
	return fmt.Sprintf("draft not shown: %d problems; fix them and propose again (%d more drafts before it's shown as it is). %s", e.Problems, e.Left, e.Report)
}

func init() {
	tools = append(tools, designTools...)
	for _, t := range designTools {
		byName[t.info.Name] = t
	}
}
