package api_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/templates"
)

// renamer reads the open diagram, renames the login VM and proposes it.
type renamer struct{}

func (renamer) Turn(_ context.Context, _ string, msgs []assistant.Message, _ []assistant.Tool) (assistant.Reply, error) {
	last := msgs[len(msgs)-1]
	switch {
	case last.Role == assistant.User:
		return assistant.Reply{ToolCalls: []assistant.ToolCall{{ID: "1", Name: "open_diagram", Args: json.RawMessage("{}")}}}, nil
	case last.ToolResults[0].Name == "open_diagram":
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
	hub.SetOpen("HPC", &tp.Diagram)
	body, _ := json.Marshal(map[string]any{"provider": "anthropic", "messages": []map[string]string{{"role": "user", "text": "rename the login node"}}})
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
}
