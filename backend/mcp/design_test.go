package mcp

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

func tpl(t *testing.T, id string) ir.Diagram {
	t.Helper()
	x, ok := templates.Get(id)
	if !ok {
		t.Fatalf("no template %s", id)
	}
	b, _ := json.Marshal(x.Diagram)
	var d ir.Diagram
	_ = json.Unmarshal(b, &d)
	return d
}

func vmByID(d *ir.Diagram, id string) *ir.Resource {
	for i := range d.Resources {
		if d.Resources[i].ID == id {
			return &d.Resources[i]
		}
	}
	return nil
}

func TestCheckDesign(t *testing.T) {
	d := tpl(t, "small-business-web-app")
	flows := []Flow{{Source: "internet", Target: "lb", Port: 443, Expect: "allowed"}, {Source: "internet", Target: "vm-web1", Port: 22, Expect: "blocked"}}
	if r := CheckDesign(nil, nil, &d, flows, nil); !r.Clean || len(r.Flows) != 2 || !r.Flows[0].Allowed {
		t.Fatalf("template isn't clean: %+v", r)
	}

	// A public IP is a warning: it blocks until accepted with a reason.
	vmByID(&d, "vm-web1").Properties.PublicIP = true
	r := CheckDesign(nil, nil, &d, nil, nil)
	if r.Clean || r.Problems[0].Rule != "net.public-ip-on-compute" {
		t.Fatalf("public IP: %+v", r)
	}
	if r := CheckDesign(nil, nil, &d, nil, []Accept{{Rule: "net.public-ip-on-compute", Resource: "vm-web1"}}); r.Clean {
		t.Fatal("accepted without a reason")
	}
	if r := CheckDesign(nil, nil, &d, nil, []Accept{{Rule: "net.public-ip-on-compute", Resource: "vm-web1", Reason: "legacy FTP"}}); !r.Clean || len(r.Accepted) != 1 {
		t.Fatalf("accepted warning: %+v", r)
	}
	// Only what the draft adds counts: the same warning in the open diagram doesn't block.
	before := d
	if r := CheckDesign(nil, &before, &d, nil, nil); !r.Clean {
		t.Fatalf("existing warning blocked: %+v", r.Problems)
	}

	// Errors can't be accepted; a flow that's wrong is a problem.
	for i := range d.Resources {
		if d.Resources[i].ID == "nsg-web" {
			d.Resources[i].Properties.IngressRules = append(d.Resources[i].Properties.IngressRules,
				ir.SecurityRule{Name: "ssh", Protocol: "tcp", FromPort: 22, ToPort: 22, CIDR: "0.0.0.0/0", Action: "allow"})
		}
	}
	r = CheckDesign(nil, nil, &d, flows, []Accept{{Rule: "net.ssh-from-internet", Resource: "vm-web1", Reason: "x"}, {Rule: "net.public-ip-on-compute", Resource: "vm-web1", Reason: "x"}})
	kinds := map[string]bool{}
	for _, p := range r.Problems {
		kinds[p.Kind+":"+p.Rule] = true
	}
	if !kinds["review:net.ssh-from-internet"] || !kinds["flow:"] {
		t.Fatalf("problems: %+v", r.Problems)
	}

	// Invalid drafts stop at validation.
	bad := ir.Diagram{Metadata: d.Metadata, Resources: []ir.Resource{{ID: "x", Type: "nope"}}}
	if r := CheckDesign(nil, nil, &bad, flows, nil); r.Clean || r.Problems[0].Kind != "invalid" || len(r.Flows) != 0 {
		t.Fatalf("invalid: %+v", r)
	}
	// Unknown ids and bad expectations are problems, not crashes.
	if r := CheckDesign(nil, nil, &before, []Flow{{Source: "nope", Target: "lb", Port: 1, Expect: "allowed"}, {Source: "internet", Target: "lb", Port: 443, Expect: "maybe"}}, nil); len(r.Problems) < 2 {
		t.Fatalf("bad flows: %+v", r.Problems)
	}
}

type fakeApp struct {
	open     ir.Diagram
	proposed []string
}

func (f *fakeApp) Open() (agent.Open, error) { return agent.Open{Diagram: f.open}, nil }
func (f *fakeApp) Propose(s string, _ ir.Diagram) (map[string]any, error) {
	f.proposed = append(f.proposed, s)
	return map[string]any{"id": "p"}, nil
}
func (f *fakeApp) Status(string) (map[string]any, error) { return nil, errors.New("x") }
func (f *fakeApp) Close()                                {}

// The gate sends drafts back MaxDrafts-1 times, then shows the next one
// marked with what's still wrong; a clean draft resets the count.
func TestGate(t *testing.T) {
	d := tpl(t, "small-business-web-app")
	app := &fakeApp{open: ir.Diagram{Metadata: d.Metadata}}
	s := &Server{App: app}
	bad := tpl(t, "small-business-web-app")
	vmByID(&bad, "vm-web1").Properties.PublicIP = true
	args := func(x ir.Diagram) json.RawMessage {
		b, _ := json.Marshal(map[string]any{"summary": "web", "diagram": x})
		return b
	}
	for i := 1; i < MaxDrafts; i++ {
		msg, failed := s.CallTool("propose_change", args(bad))
		if !failed || !strings.HasPrefix(msg, "draft not shown: 1 problems") || len(app.proposed) != 0 {
			t.Fatalf("draft %d: %v %q", i, failed, msg)
		}
	}
	if msg, failed := s.CallTool("propose_change", args(bad)); failed || len(app.proposed) != 1 || !strings.Contains(app.proposed[0], "1 problems left") {
		t.Fatalf("last draft: %q %v", msg, app.proposed)
	}
	if _, failed := s.CallTool("propose_change", args(bad)); !failed {
		t.Fatal("count wasn't reset after showing")
	}
	if msg, failed := s.CallTool("propose_change", args(d)); failed || !strings.Contains(msg, `"clean":true`) {
		t.Fatalf("clean draft: %q", msg)
	}
}
