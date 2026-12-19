package assistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fake records the last request and answers with a canned body.
func fake(t *testing.T, answer string) (*httptest.Server, *http.Request, *map[string]any) {
	t.Helper()
	var last http.Request
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = *r
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &body)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	return srv, &last, &body
}

var history = []Message{
	{Role: User, Text: "check it"},
	{Role: Assistant, Text: "Checking.", ToolCalls: []ToolCall{{ID: "c1", Name: "review", Args: json.RawMessage(`{}`)}}},
	{Role: ToolTurn, ToolResults: []ToolResult{{ID: "c1", Name: "review", Content: `{"counts":{}}`}}},
}
var tools = []Tool{{Name: "review", Description: "Review", Schema: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}}}

func turn(t *testing.T, provider, answer string) (Reply, *http.Request, map[string]any) {
	t.Helper()
	srv, req, body := fake(t, answer)
	p, err := New(Config{Provider: provider, Key: "k-123", Endpoint: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.Turn(context.Background(), "be brief", history, tools)
	if err != nil {
		t.Fatal(err)
	}
	return r, req, *body
}

func TestOpenAI(t *testing.T) {
	r, req, body := turn(t, "openai", `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c2","type":"function","function":{"name":"validate","arguments":"{\"path\":\"a.rbx\"}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
	if req.URL.Path != "/chat/completions" || req.Header.Get("Authorization") != "Bearer k-123" {
		t.Fatalf("request: %s %v", req.URL.Path, req.Header)
	}
	msgs := body["messages"].([]any)
	if len(msgs) != 4 || msgs[0].(map[string]any)["role"] != "system" || msgs[3].(map[string]any)["tool_call_id"] != "c1" {
		t.Fatalf("messages: %v", msgs)
	}
	if len(r.ToolCalls) != 1 || r.ToolCalls[0].Name != "validate" || string(r.ToolCalls[0].Args) != `{"path":"a.rbx"}` || r.Usage != (Usage{10, 3}) {
		t.Fatalf("reply: %+v", r)
	}
}

func TestCopilotUsesGitHubHeaders(t *testing.T) {
	_, req, body := turn(t, "copilot", `{"choices":[{"message":{"content":"hi"}}]}`)
	if req.Header.Get("X-GitHub-Api-Version") == "" || body["model"] != "openai/gpt-4.1" {
		t.Fatalf("copilot: %v %v", req.Header, body["model"])
	}
}

func TestAnthropic(t *testing.T) {
	r, req, body := turn(t, "anthropic", `{"content":[{"type":"text","text":"Found two."},{"type":"tool_use","id":"t9","name":"review","input":{}}],"usage":{"input_tokens":7,"output_tokens":2}}`)
	if req.URL.Path != "/messages" || req.Header.Get("x-api-key") != "k-123" || req.Header.Get("anthropic-version") == "" {
		t.Fatalf("request: %s %v", req.URL.Path, req.Header)
	}
	msgs := body["messages"].([]any)
	last := msgs[2].(map[string]any)["content"].([]any)[0].(map[string]any)
	if body["system"] != "be brief" || last["type"] != "tool_result" || last["tool_use_id"] != "c1" {
		t.Fatalf("body: %v", body)
	}
	if r.Text != "Found two." || r.ToolCalls[0].ID != "t9" || r.Usage != (Usage{7, 2}) {
		t.Fatalf("reply: %+v", r)
	}
}

func TestGemini(t *testing.T) {
	r, req, body := turn(t, "gemini", `{"candidates":[{"content":{"parts":[{"text":"OK "},{"functionCall":{"name":"review","args":{}}}]}}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":1}}`)
	if req.URL.Path != "/models/gemini-2.5-pro:generateContent" || req.Header.Get("x-goog-api-key") != "k-123" {
		t.Fatalf("request: %s", req.URL.Path)
	}
	b, _ := json.Marshal(body["tools"])
	if strings.Contains(string(b), "additionalProperties") {
		t.Fatalf("schema keyword Gemini rejects: %s", b)
	}
	if r.Text != "OK " || r.ToolCalls[0].Name != "review" || r.Usage != (Usage{5, 1}) {
		t.Fatalf("reply: %+v", r)
	}
}

func TestProviderErrors(t *testing.T) {
	if _, err := New(Config{Provider: "openai"}); err == nil || !strings.Contains(err.Error(), "Settings › Assistant") {
		t.Fatalf("no key: %v", err)
	}
	if _, err := New(Config{Provider: "local", BaseURL: "file:///etc"}); err == nil {
		t.Fatal("local address must be http(s)")
	}
	// A cloud provider's address can't be changed, so its key can't be sent elsewhere.
	p, _ := New(Config{Provider: "openai", Key: "k", BaseURL: "http://evil.example"})
	if p.(*openAI).base != "https://api.openai.com/v1" {
		t.Fatal("base URL honoured for a cloud provider")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid x-api-key"}}`))
	}))
	defer srv.Close()
	p, _ = New(Config{Provider: "anthropic", Key: "k", Endpoint: srv.URL})
	if _, err := p.Turn(context.Background(), "", history, nil); err == nil || !strings.Contains(err.Error(), "refused the key (invalid x-api-key)") {
		t.Fatalf("401: %v", err)
	}
}
