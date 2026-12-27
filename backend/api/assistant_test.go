package api_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

const privateSub = "12345678-1234-1234-1234-123456789abc"

// renamer reads the open diagram, renames the login VM and proposes it.
type renamer struct{}

func (renamer) Turn(_ context.Context, _ string, msgs []assistant.Message, _ []assistant.Tool) (assistant.Reply, error) {
	last := msgs[len(msgs)-1]
	switch {
	case last.Role == assistant.User:
		return assistant.Reply{ToolCalls: []assistant.ToolCall{{ID: "1", Name: "open_diagram", Args: json.RawMessage("{}")}}}, nil
	case last.ToolResults[0].Name == "open_diagram":
		if strings.Contains(last.ToolResults[0].Content, privateSub) || strings.Contains(msgs[0].Text, privateSub) {
			return assistant.Reply{}, errors.New("a subscription ID reached the provider")
		}
		var o struct {
			Diagram map[string]any `json:"diagram"`
		}
		_ = json.Unmarshal([]byte(last.ToolResults[0].Content), &o)
		for _, r := range o.Diagram["resources"].([]any) {
			if r.(map[string]any)["id"] == "vm-login" {
				r.(map[string]any)["name"] = "vm-login-2"
			}
		}
		args, _ := json.Marshal(map[string]any{"summary": "Rename the login node", "diagram": o.Diagram})
		return assistant.Reply{ToolCalls: []assistant.ToolCall{{ID: "2", Name: "propose_change", Args: args}}}, nil
	}
	return assistant.Reply{Text: "Proposed the rename.", Usage: assistant.Usage{Input: 3, Output: 1}}, nil
}

func TestAssistantChat(t *testing.T) {
	hub := &agent.Hub{}
	keys := &keystore.Memory{}
	h, err := api.New(api.Config{Token: token, Version: "t", Agents: hub, AgentToken: "agent-token-0123456789", Secrets: keys, AssistantProvider: renamer{}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	// Keys go into the keychain and are never sent back.
	if r, _ := do(t, "PUT", ts.URL+"/assistant/keys/anthropic", map[string]string{"key": "sk-secret"}, token); r.StatusCode != 204 {
		t.Fatalf("set key: %d", r.StatusCode)
	}
	if k, _ := keys.Get("rubix-assistant", "anthropic"); k != "sk-secret" {
		t.Fatalf("keychain: %q", k)
	}
	_, b := do(t, "GET", ts.URL+"/assistant/providers", nil, token)
	if strings.Contains(string(b), "sk-secret") || !strings.Contains(string(b), `"id":"anthropic"`) || !strings.Contains(string(b), `"has_key":true`) {
		t.Fatalf("providers: %s", b)
	}
	// The agent token can't use the assistant.
	if r, _ := do(t, "GET", ts.URL+"/assistant/providers", nil, "agent-token-0123456789"); r.StatusCode != 401 {
		t.Fatalf("agent token: %d", r.StatusCode)
	}

	tp, _ := templates.Get("hpc-cluster")
	tp.Diagram.Metadata.Target = &ir.Target{Scope: privateSub}
	hub.SetOpen("HPC", &tp.Diagram)
	body, _ := json.Marshal(map[string]any{"provider": "anthropic", "messages": []map[string]string{{"role": "user", "text": "rename the login node in " + privateSub}}})
	req, _ := http.NewRequest("POST", ts.URL+"/assistant/chat", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var events []string
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		if l := sc.Text(); strings.HasPrefix(l, "event: ") {
			events = append(events, strings.TrimPrefix(l, "event: "))
		} else if strings.HasPrefix(l, "data: ") && strings.Contains(l, `"tool":"propose_change"`) && strings.Contains(l, `"failed"`) {
			t.Fatalf("proposal failed: %s", l)
		}
	}
	if got := strings.Join(events, ","); got != "usage,tool,usage,tool,usage,text,done" {
		t.Fatalf("events: %s", got)
	}
	st := hub.Snapshot()
	if len(st.Proposals) != 1 || st.Proposals[0].Client != "Rubix assistant" || len(st.Sessions) != 0 {
		t.Fatalf("hub: %+v sessions=%v", st.Proposals, st.Sessions)
	}
	// Hidden from the provider, but the proposal still deploys to the same place.
	if tg := st.Proposals[0].Diagram.Metadata.Target; tg == nil || tg.Scope != privateSub {
		t.Fatalf("the proposal's target: %+v", tg)
	}
}

// chat sends one message and returns the stream's data lines.
func chat(t *testing.T, url, msg string) []string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"provider": "anthropic", "messages": []map[string]string{{"role": "user", "text": msg}}})
	req, _ := http.NewRequest("POST", url+"/assistant/chat", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var data []string
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		if l := sc.Text(); strings.HasPrefix(l, "data: ") {
			data = append(data, strings.TrimPrefix(l, "data: "))
		}
	}
	return data
}

// The demo assistant builds through Rubix's real checks: its flawed first
// draft is sent back, the fixed one reaches the canvas; and it explains a
// Review finding.
func TestAssistantDemoBuildAndExplain(t *testing.T) {
	hub := &agent.Hub{}
	h, err := api.New(api.Config{Token: token, Version: "t", Agents: hub, AgentToken: "agent-token-0123456789", AssistantProvider: assistant.Demo{}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	blank := templates.Template{}.Diagram
	blank.Version, blank.Metadata.ID, blank.Metadata.Name, blank.Metadata.Provider, blank.Metadata.Region = "1.0.0", "d1", "Untitled diagram", "azure", "canadacentral"
	hub.SetOpen("Untitled", &blank)
	got := strings.Join(chat(t, ts.URL, "Build a small web app for my shop behind a load balancer"), "\n")
	if !strings.Contains(got, `"tool":"propose_change","failed":true,"detail":"draft:`) || !strings.Contains(got, "checks are clean") {
		t.Fatalf("build:\n%s", got)
	}
	st := hub.Snapshot()
	if len(st.Proposals) != 1 || st.Proposals[0].Counts["error"] != 0 {
		t.Fatalf("proposals: %+v", st.Proposals)
	}

	tp, _ := templates.Get("hpc-cluster")
	tp.Diagram.Resources[0].Name = "x" // naming finding on the resource group
	hub.SetOpen("HPC", &tp.Diagram)
	got = strings.Join(chat(t, ts.URL, "Explain this finding: rule `naming.caf-prefix` on `"+tp.Diagram.Resources[0].ID+"`"), "\n")
	if !strings.Contains(got, "naming.caf-prefix") || strings.Contains(got, "no longer reports") {
		t.Fatalf("explain:\n%s", got)
	}
}

// The design document: facts and the demo writer's prose, then each format.
func TestDesignDoc(t *testing.T) {
	h, err := api.New(api.Config{Token: token, Version: "t", Agents: &agent.Hub{}, AssistantProvider: assistant.Demo{}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	tp, _ := templates.Get("small-business-web-app")
	r, b := do(t, "POST", ts.URL+"/assistant/doc", map[string]any{"provider": "anthropic", "diagram": tp.Diagram, "currency": "USD"}, token)
	if r.StatusCode != 200 {
		t.Fatalf("doc: %d %s", r.StatusCode, b)
	}
	var doc map[string]any
	_ = json.Unmarshal(b, &doc)
	if doc["writer"] != "demo" || doc["prose"].(map[string]any)["overview"] == "" || doc["facts"].(map[string]any)["name"] != tp.Diagram.Metadata.Name {
		t.Fatalf("doc: %s", b)
	}
	for format, want := range map[string]string{"md": "application/zip", "docx": "application/vnd.openxmlformats", "html": "text/html"} {
		r, b := do(t, "POST", ts.URL+"/docs/render", map[string]any{"format": format, "name": "Shop / web", "doc": doc}, token)
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), want) || len(b) < 200 {
			t.Fatalf("%s: %d %s", format, r.StatusCode, r.Header.Get("Content-Type"))
		}
		if !strings.Contains(r.Header.Get("Content-Disposition"), `"Shop  web.`) {
			t.Errorf("%s name: %s", format, r.Header.Get("Content-Disposition"))
		}
	}
	if r, _ := do(t, "POST", ts.URL+"/docs/render", map[string]any{"format": "docx", "doc": doc, "image": "bm90IGEgcG5n"}, token); r.StatusCode != 400 {
		t.Fatalf("bad picture: %d", r.StatusCode)
	}
	if r, _ := do(t, "POST", ts.URL+"/assistant/doc", map[string]any{"diagram": map[string]any{}}, token); r.StatusCode != 400 {
		t.Fatalf("empty diagram: %d", r.StatusCode)
	}
}
