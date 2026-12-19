package mcp_test

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/templates"
)

// session runs the server on an in-memory pipe, the way an agent drives
// `rubixd mcp`: one JSON-RPC message per line each way.
type session struct {
	t   *testing.T
	in  *io.PipeWriter
	out *bufio.Scanner
	id  int
}

func start(t *testing.T) *session { return startWith(t, &mcp.Server{Version: "test"}) }

func startWith(t *testing.T, srv *mcp.Server) *session {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() { _ = srv.Serve(inR, outW); outW.Close() }()
	t.Cleanup(func() { inW.Close() })
	sc := bufio.NewScanner(outR)
	sc.Buffer(make([]byte, 1<<20), 32<<20)
	return &session{t: t, in: inW, out: sc}
}

func (s *session) call(method string, params any) map[string]any {
	s.t.Helper()
	s.id++
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": s.id, "method": method, "params": params})
	if _, err := s.in.Write(append(b, '\n')); err != nil {
		s.t.Fatal(err)
	}
	if !s.out.Scan() {
		s.t.Fatalf("%s: no answer", method)
	}
	var r map[string]any
	if err := json.Unmarshal(s.out.Bytes(), &r); err != nil {
		s.t.Fatal(err)
	}
	return r
}

// tool calls a tool and returns its structured result, or its error text.
func (s *session) tool(name string, args map[string]any) (map[string]any, string) {
	s.t.Helper()
	r := s.call("tools/call", map[string]any{"name": name, "arguments": args})
	res, _ := r["result"].(map[string]any)
	if res == nil {
		s.t.Fatalf("%s: %v", name, r)
	}
	if res["isError"] == true {
		return nil, res["content"].([]any)[0].(map[string]any)["text"].(string)
	}
	return res["structuredContent"].(map[string]any), ""
}

func TestProtocol(t *testing.T) {
	s := start(t)
	r := s.call("initialize", map[string]any{"protocolVersion": mcp.ProtocolVersion, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "t"}})
	if v := r["result"].(map[string]any)["protocolVersion"]; v != mcp.ProtocolVersion {
		t.Fatalf("initialize: %v", r)
	}
	// A notification gets no answer: the next line read is ping's.
	_, _ = s.in.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
	if r := s.call("ping", nil); r["error"] != nil {
		t.Fatalf("ping: %v", r)
	}
	list := s.call("tools/list", nil)["result"].(map[string]any)["tools"].([]any)
	names := []string{}
	for _, x := range list {
		tl := x.(map[string]any)
		names = append(names, tl["name"].(string))
		if tl["annotations"].(map[string]any)["readOnlyHint"] != (tl["name"] != "propose_change") {
			t.Errorf("%s isn't marked read-only", tl["name"])
		}
	}
	if got := strings.Join(names, ","); got != "describe_ir,list_templates,read_diagram,validate,review,compile,check_connectivity,open_diagram,propose_change,proposal_status,check_design,estimate_cost,live_options,last_plan" {
		t.Fatalf("tools: %s", got)
	}
	if r := s.call("nope", nil); r["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatalf("unknown method: %v", r)
	}
}

func TestTools(t *testing.T) {
	s := start(t)
	tp, _ := templates.Get("hpc-cluster")
	b, _ := json.Marshal(tp.Diagram)
	path := filepath.Join(t.TempDir(), "hpc.rbx")
	_ = os.WriteFile(path, b, 0o600)

	if out, _ := s.tool("list_templates", map[string]any{}); len(out["templates"].([]any)) == 0 {
		t.Fatal("no templates")
	}
	out, _ := s.tool("read_diagram", map[string]any{"path": path})
	if out["name"] != tp.Diagram.Metadata.Name || len(out["resources"].([]any)) != len(tp.Diagram.Resources) {
		t.Fatalf("read_diagram: %v", out)
	}
	if out, _ := s.tool("validate", map[string]any{"template": "hpc-cluster"}); out["valid"] != true {
		t.Fatalf("validate: %v", out)
	}
	if out, _ := s.tool("review", map[string]any{"path": path}); out["counts"] == nil {
		t.Fatalf("review: %v", out)
	}
	out, msg := s.tool("compile", map[string]any{"path": path})
	if msg != "" {
		t.Fatal(msg)
	}
	if !strings.Contains(out["files"].(map[string]any)["main.tf"].(string), "azurerm_") {
		t.Fatalf("compile: %v", out["order"])
	}
	out, _ = s.tool("check_connectivity", map[string]any{"path": path, "source": "vm-c1", "target": "vm-login", "port": 22})
	if out["allowed"] != true || !strings.Contains(out["rule"].(string), "nsg-mgmt rule ssh") {
		t.Fatalf("connectivity: %v", out)
	}

	// Failures come back as tool errors the agent can read.
	for args, want := range map[string]map[string]any{
		"isn't a Rubix diagram": {"path": "/etc/passwd"},
		"no template":           {"template": "nope"},
		"bad arguments":         {"path": path, "extra": 1},
		"Rubix isn't open":      {},
	} {
		if _, msg := s.tool("read_diagram", want); !strings.Contains(msg, args) {
			t.Errorf("%v: %q", want, msg)
		}
	}
}
