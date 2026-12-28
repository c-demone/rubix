package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// script is a provider that plays back replies in order.
type script struct {
	replies []Reply
	seen    [][]Message
}

func (s *script) Turn(_ context.Context, _ string, msgs []Message, _ []Tool) (Reply, error) {
	s.seen = append(s.seen, append([]Message(nil), msgs...))
	if len(s.replies) == 0 {
		return Reply{ToolCalls: []ToolCall{{ID: "again", Name: "review"}}}, nil
	}
	r := s.replies[0]
	s.replies = s.replies[1:]
	return r, nil
}

type fakeTools struct{ calls []string }

func (f *fakeTools) List() []Tool { return []Tool{{Name: "review"}, {Name: "propose_change"}} }
func (f *fakeTools) Call(_ context.Context, name string, _ json.RawMessage) (string, bool) {
	f.calls = append(f.calls, name)
	if name == "propose_change" {
		return `{"id":"p1","status":"pending"}`, false
	}
	if name == "nope" {
		return "no tool", true
	}
	return `{"counts":{"error":0}}`, false
}

func run(p Provider, tools Tools) []Event {
	var evs []Event
	(&Agent{Provider: p, Tools: tools}).Run(context.Background(), []Message{{Role: User, Text: "add a VM"}}, func(e Event) { evs = append(evs, e) })
	return evs
}

func kinds(evs []Event) string {
	var k []string
	for _, e := range evs {
		k = append(k, e.Kind)
	}
	return strings.Join(k, ",")
}

func TestAgentLoop(t *testing.T) {
	p := &script{replies: []Reply{
		{Text: "Looking.", ToolCalls: []ToolCall{{ID: "1", Name: "review"}, {ID: "2", Name: "nope"}}, Usage: Usage{10, 2}},
		{ToolCalls: []ToolCall{{ID: "3", Name: "propose_change", Args: json.RawMessage(`{}`)}}, Usage: Usage{20, 5}},
		{Text: "Proposed.", Usage: Usage{30, 4}},
	}}
	tools := &fakeTools{}
	evs := run(p, tools)
	if got := kinds(evs); got != "usage,text,tool,tool,usage,tool,usage,text,done" {
		t.Fatalf("events: %s", got)
	}
	if !evs[3].Failed || evs[5].Detail != "p1" || *evs[6].Usage != (Usage{60, 11}) {
		t.Fatalf("events: %+v", evs)
	}
	// The model saw its own calls (args filled in) and every result.
	second := p.seen[1]
	if len(second) != 3 || string(second[1].ToolCalls[0].Args) != "{}" || len(second[2].ToolResults) != 2 || !second[2].ToolResults[1].IsError {
		t.Fatalf("second turn: %+v", second)
	}
}

func TestAgentStopsLooping(t *testing.T) {
	evs := run(&script{}, &fakeTools{})
	if last := evs[len(evs)-1]; last.Kind != "error" || !strings.Contains(last.Message, "rounds") {
		t.Fatalf("last: %+v", last)
	}
}

func TestDemo(t *testing.T) {
	evs := run(Demo{}, &fakeTools{})
	if kinds(evs) != "usage,text,tool,usage,text,done" || !strings.Contains(evs[4].Text, "Review finds 0 errors") {
		t.Fatalf("demo: %+v", evs)
	}
}

// A finding's own words ("add", "hub", "firewall") must not read as "build me a hub".
func TestDemoExplainsRatherThanBuilds(t *testing.T) {
	req := ExplainPrefix + " (rule `company.egress` on `vm`): add a route through the firewall"
	r, err := Demo{}.Turn(context.Background(), "", []Message{{Role: "user", Text: req}}, nil)
	if err != nil || len(r.ToolCalls) != 1 || r.ToolCalls[0].Name != "review" {
		t.Fatalf("explain: %+v %v", r, err)
	}
}

// A draft let through with problems left must not be reported as clean.
func TestScriptedSaysWhatIsLeft(t *testing.T) {
	msgs := []Message{{Role: User, Text: "Build a small web app"}, {Role: ToolTurn, ToolResults: []ToolResult{{Name: "propose_change",
		Content: `{"checks":{"clean":false,"problems":[{"message":"lb is open to the internet"}],"flows":[],"counts":{"error":1}}}`}}}}
	r, err := Scripted{}.Turn(context.Background(), "", msgs, nil)
	if err != nil || strings.Contains(r.Text, "clean") || !strings.Contains(r.Text, "1 problems") {
		t.Fatalf("%q %v", r.Text, err)
	}
}
