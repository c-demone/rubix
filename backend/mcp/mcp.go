// Package mcp serves Rubix to AI agents over the Model Context Protocol:
// JSON-RPC 2.0, one message per line on stdin and stdout (`rubixd mcp`).
//
// Every tool is read-only. Each reads a diagram (.rbx) or a shipped template
// fresh on every call and answers from it: what's in it, whether it's valid,
// what Review finds, the Terraform it compiles to, and whether traffic gets
// from one box to another. Nothing is written, deployed or sent to Azure.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// ProtocolVersion is the MCP revision this server speaks. A client asking
// for another gets this one back, as the spec allows; it decides whether to
// carry on.
const ProtocolVersion = "2025-06-18"

// Server answers MCP requests. Tools are listed in tools.go.
type Server struct {
	Version string
	// Reviewer runs Review on a diagram (built-in rules plus installed packs).
	Reviewer Reviewer
	// App reaches the running app for open_diagram and proposals: over
	// HTTP for `rubixd mcp` (*App), or in-process for the built-in assistant.
	// nil leaves those tools answering that Rubix isn't open.
	App AppLink

	mu  sync.Mutex
	out *json.Encoder
	// drafts counts proposals sent back with problems since the last one shown.
	drafts int
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// JSON-RPC error codes.
const (
	codeParse          = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
)

// Serve reads requests from r until it closes and writes answers to w.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	s.out = json.NewEncoder(w)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 32<<20) // a big diagram can be sent inline
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var q request
		if err := json.Unmarshal(line, &q); err != nil {
			s.send(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{codeParse, "not JSON: " + err.Error()}})
			continue
		}
		if q.JSONRPC != "2.0" || q.Method == "" {
			if q.ID != nil {
				s.send(response{JSONRPC: "2.0", ID: q.ID, Error: &rpcError{codeInvalidRequest, "expected a JSON-RPC 2.0 request"}})
			}
			continue
		}
		res, rerr := s.handle(q)
		if q.ID == nil { // a notification: no answer
			continue
		}
		s.send(response{JSONRPC: "2.0", ID: q.ID, Result: res, Error: rerr})
	}
	if s.App != nil {
		s.App.Close() // the app stops showing this agent
	}
	return sc.Err()
}

func (s *Server) send(r response) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.out.Encode(r)
}

func (s *Server) handle(q request) (any, *rpcError) {
	switch q.Method {
	case "initialize":
		var p struct {
			ClientInfo struct {
				Name  string `json:"name"`
				Title string `json:"title"`
			} `json:"clientInfo"`
		}
		_ = json.Unmarshal(q.Params, &p)
		if a, ok := s.App.(*App); ok {
			a.Client = clientName(p.ClientInfo.Title, p.ClientInfo.Name)
		}
		return map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "rubix", "title": "Rubix", "version": s.Version},
			"instructions": "Rubix designs Azure infrastructure as a diagram (.rbx, JSON). " +
				"Call describe_ir first to learn the resource types, fields and relationships. " +
				"Tools read the diagram open in the Rubix app (when no path or template is given), a .rbx file, or a shipped template. " +
				"Only propose_change suggests anything, and it only shows the change in the app: the person accepts or rejects it. Nothing is ever deployed.",
		}, nil
	case "notifications/initialized", "notifications/cancelled":
		return nil, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		list := make([]toolInfo, 0, len(tools))
		for _, t := range tools {
			list = append(list, t.info)
		}
		return map[string]any{"tools": list}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(q.Params, &p); err != nil {
			return nil, &rpcError{codeInvalidParams, err.Error()}
		}
		t, ok := byName[p.Name]
		if !ok {
			return nil, &rpcError{codeInvalidParams, fmt.Sprintf("no tool %q", p.Name)}
		}
		if len(p.Arguments) == 0 {
			p.Arguments = json.RawMessage("{}")
		}
		v, err := t.run(s, p.Arguments)
		if err != nil {
			// A tool's own failure is an answer the agent can read and act on.
			return toolResult{Content: []content{{Type: "text", Text: err.Error()}}, IsError: true}, nil
		}
		b, _ := json.MarshalIndent(v, "", "  ")
		return toolResult{Content: []content{{Type: "text", Text: string(b)}}, Structured: v}, nil
	}
	return nil, &rpcError{codeMethodNotFound, "no method " + q.Method}
}

type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type toolResult struct {
	Content    []content `json:"content"`
	Structured any       `json:"structuredContent,omitempty"`
	IsError    bool      `json:"isError,omitempty"`
}

// clientName turns MCP clientInfo into what the app shows: "Claude Code",
// not "claude-code".
func clientName(title, name string) string {
	if title != "" {
		return title
	}
	known := map[string]string{"claude-code": "Claude Code", "claude-ai": "Claude", "Visual Studio Code": "VS Code", "cursor-vscode": "Cursor"}
	if k, ok := known[name]; ok {
		return k
	}
	return name
}

// ToolInfo is a tool as offered to a model.
type ToolInfo struct {
	Name, Description string
	Schema            map[string]any
	ReadOnly          bool
}

// ToolList returns every tool, for the built-in assistant.
func (s *Server) ToolList() []ToolInfo {
	out := make([]ToolInfo, 0, len(tools))
	for _, t := range tools {
		ro, _ := t.info.Annotations["readOnlyHint"].(bool)
		out = append(out, ToolInfo{Name: t.info.Name, Description: t.info.Description, Schema: t.info.InputSchema, ReadOnly: ro})
	}
	return out
}

// CallTool runs one tool and returns its result as JSON text, or the
// failure as text with isError set: the same answer an MCP client gets.
func (s *Server) CallTool(name string, args json.RawMessage) (string, bool) {
	t, ok := byName[name]
	if !ok {
		return fmt.Sprintf("no tool %q", name), true
	}
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}
	v, err := t.run(s, args)
	if err != nil {
		return err.Error(), true
	}
	b, _ := json.Marshal(v)
	return string(b), false
}
