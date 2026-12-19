package mcp_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/templates"
)

const appToken, agentToken = "app-token-0123456789", "agent-token-0123456789"

// app runs an app-side rubixd and writes its discovery file, as the app does.
func app(t *testing.T) (string, string) {
	t.Helper()
	h, err := api.New(api.Config{Token: appToken, Version: "t", Agents: &agent.Hub{}, AgentToken: agentToken})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	dir := t.TempDir()
	if err := mcp.WriteDiscovery(dir, ts.Listener.Addr().(*net.TCPAddr).Port, agentToken); err != nil {
		t.Fatal(err)
	}
	return ts.URL, dir
}

func req(t *testing.T, method, url, tok string, body any) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	q, _ := http.NewRequest(method, url, r)
	q.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(q)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func TestAgentTokenOnlyOpensAgentRoutes(t *testing.T) {
	url, _ := app(t)
	for _, p := range []string{"/status", "/agent/app/state", "/connections"} {
		if code, _ := req(t, "GET", url+p, agentToken, nil); code != 401 {
			t.Errorf("%s with the agent token: %d", p, code)
		}
	}
	if code, _ := req(t, "POST", url+"/agent/session", agentToken, map[string]string{"client": "x"}); code != 200 {
		t.Errorf("agent session: %d", code)
	}
}

func TestProposeAndAnswer(t *testing.T) {
	url, dir := app(t)
	s := startWith(t, &mcp.Server{Version: "t", App: &mcp.App{DataDir: dir}})
	s.call("initialize", map[string]any{"clientInfo": map[string]any{"name": "claude-code"}})

	if _, msg := s.tool("open_diagram", map[string]any{}); !strings.Contains(msg, "no diagram is open") {
		t.Fatalf("nothing open: %q", msg)
	}
	tp, _ := templates.Get("hpc-cluster")
	if code, _ := req(t, "PUT", url+"/agent/app/open", appToken, map[string]any{"name": "HPC", "diagram": tp.Diagram}); code != 204 {
		t.Fatalf("open: %d", code)
	}
	out, msg := s.tool("open_diagram", map[string]any{})
	if msg != "" || out["name"] != "HPC" {
		t.Fatalf("open_diagram: %v %q", out, msg)
	}
	// Tools with no path use the open diagram.
	if out, _ := s.tool("validate", map[string]any{}); out["valid"] != true {
		t.Fatalf("validate open: %v", out)
	}

	d := out["diagram"].(map[string]any)
	for _, r := range d["resources"].([]any) {
		if r.(map[string]any)["id"] == "vm-login" {
			r.(map[string]any)["name"] = "vm-login-2"
		}
	}
	// An invalid proposal comes back with its problems and isn't shown.
	bad := map[string]any{"metadata": d["metadata"], "resources": []any{map[string]any{"id": "x", "type": "nope"}}, "edges": []any{}}
	if _, msg := s.tool("propose_change", map[string]any{"summary": "bad", "diagram": bad}); !strings.Contains(msg, "draft not shown") || !strings.Contains(msg, `"kind":"invalid"`) {
		t.Fatalf("invalid proposal: %q", msg)
	}
	out, msg = s.tool("propose_change", map[string]any{"summary": "Rename the login node", "diagram": d})
	if msg != "" || out["status"] != "pending" {
		t.Fatalf("propose: %v %q", out, msg)
	}
	id := out["id"].(string)
	if ch := out["changes"].([]any); len(ch) != 1 || ch[0].(map[string]any)["kind"] != "changed" {
		t.Fatalf("changes: %v", ch)
	}

	_, st := req(t, "GET", url+"/agent/app/state", appToken, nil)
	if ss := st["sessions"].([]any); len(ss) != 1 || ss[0].(map[string]any)["client"] != "Claude Code" {
		t.Fatalf("sessions: %v", ss)
	}
	if ps := st["proposals"].([]any); len(ps) != 1 || ps[0].(map[string]any)["summary"] != "Rename the login node" {
		t.Fatalf("proposals: %v", ps)
	}
	if code, _ := req(t, "POST", url+"/agent/app/proposals/"+id+"/answer", appToken, map[string]any{"accept": false, "note": "keep the name"}); code != 200 {
		t.Fatalf("answer: %d", code)
	}
	if out, _ := s.tool("proposal_status", map[string]any{"id": id}); out["status"] != "rejected" || out["note"] != "keep the name" {
		t.Fatalf("status: %v", out)
	}

	// Closing the agent ends its session in the app.
	s.in.Close()
	s.out.Scan()
	if _, st = req(t, "GET", url+"/agent/app/state", appToken, nil); len(st["sessions"].([]any)) != 0 {
		t.Fatalf("session left after close: %v", st["sessions"])
	}
}

func TestNoApp(t *testing.T) {
	s := startWith(t, &mcp.Server{Version: "t", App: &mcp.App{DataDir: t.TempDir()}})
	if _, msg := s.tool("open_diagram", map[string]any{}); !strings.Contains(msg, "Rubix isn't open") {
		t.Fatalf("%q", msg)
	}
}

// estimate_cost, live_options and last_plan reach the app over HTTP.
func TestLiveTools(t *testing.T) {
	url, dir := app(t)
	s := startWith(t, &mcp.Server{Version: "t", App: &mcp.App{DataDir: dir}})
	s.call("initialize", map[string]any{"clientInfo": map[string]any{"name": "claude-code"}})
	tp, _ := templates.Get("web-tier")
	if code, _ := req(t, "PUT", url+"/agent/app/open", appToken, map[string]any{"name": "Web", "diagram": tp.Diagram}); code != 204 {
		t.Fatalf("open: %d", code)
	}
	if _, msg := s.tool("estimate_cost", map[string]any{"template": "web-tier"}); !strings.Contains(msg, "cost estimates are turned off") {
		t.Fatalf("cost without prices: %q", msg)
	}
	if _, msg := s.tool("estimate_cost", map[string]any{"currency": "EUR"}); !strings.Contains(msg, "CAD or USD") {
		t.Fatalf("currency: %q", msg)
	}
	out, msg := s.tool("live_options", map[string]any{"field": "vm_size", "search": "D2"})
	if msg != "" || out["source"] != "built-in" || out["region"] != tp.Diagram.Metadata.Region || len(out["options"].([]any)) == 0 {
		t.Fatalf("live_options: %v %q", out, msg)
	}
	for _, o := range out["options"].([]any) {
		if !strings.Contains(o.(map[string]any)["value"].(string), "D2") {
			t.Fatalf("search kept %v", o)
		}
	}
	if out, msg := s.tool("last_plan", map[string]any{}); msg != "" || out["found"] != false {
		t.Fatalf("last_plan: %v %q", out, msg)
	}
}
