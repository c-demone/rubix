package api_test

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/chats"
)

func TestChatHistory(t *testing.T) {
	h, err := api.New(api.Config{Token: token, Version: "t", AgentToken: "agent-token-0123456789", Chats: &chats.Store{Dir: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	q := "?diagram=" + url.QueryEscape("my diagram/1")
	chat := map[string]any{"title": "Review it", "items": []map[string]any{{"kind": "user", "text": "Review it"}, {"kind": "tool", "tool": "propose_change", "draftProblems": 4}},
		"usage": map[string]int{"input": 12, "output": 3}}

	if r, b := do(t, "PUT", ts.URL+"/assistant/chats/c1"+q, chat, token); r.StatusCode != 200 {
		t.Fatalf("save: %d %s", r.StatusCode, b)
	}
	if _, b := do(t, "GET", ts.URL+"/assistant/chats"+q, nil, token); !strings.Contains(string(b), `"title":"Review it"`) {
		t.Fatalf("list: %s", b)
	}
	if _, b := do(t, "GET", ts.URL+"/assistant/chats/c1"+q, nil, token); !strings.Contains(string(b), `"draftProblems":4`) || !strings.Contains(string(b), `"input":12`) {
		t.Fatalf("get: %s", b)
	}
	if _, b := do(t, "POST", ts.URL+"/assistant/chats/prune", map[string]int{"days": 30}, token); !strings.Contains(string(b), `"removed":0`) {
		t.Fatalf("prune: %s", b)
	}
	// Another diagram doesn't see it, and connected agents can't read chats.
	if r, _ := do(t, "GET", ts.URL+"/assistant/chats/c1?diagram=other", nil, token); r.StatusCode != 404 {
		t.Fatalf("other diagram: %d", r.StatusCode)
	}
	if r, _ := do(t, "GET", ts.URL+"/assistant/chats"+q, nil, "agent-token-0123456789"); r.StatusCode != 401 {
		t.Fatalf("agent token: %d", r.StatusCode)
	}
	if r, _ := do(t, "PUT", ts.URL+"/assistant/chats/c1", chat, token); r.StatusCode != 400 {
		t.Fatalf("no diagram: %d", r.StatusCode)
	}
	if r, _ := do(t, "DELETE", ts.URL+"/assistant/chats/c1"+q, nil, token); r.StatusCode != 204 {
		t.Fatalf("delete: %d", r.StatusCode)
	}
	if r, _ := do(t, "DELETE", ts.URL+"/assistant/chats", nil, token); r.StatusCode != 204 {
		t.Fatalf("clear: %d", r.StatusCode)
	}
}
