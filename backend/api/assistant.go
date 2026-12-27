package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/mcp"
	"github.com/c-demone/rubix/backend/review"
)

// keyNamespace is where assistant API keys live in the OS keychain.
const keyNamespace = "rubix-assistant"

func (s *server) assistantRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /assistant/providers", s.assistantProviders)
	mux.HandleFunc("PUT /assistant/keys/{provider}", s.assistantSetKey)
	mux.HandleFunc("DELETE /assistant/keys/{provider}", s.assistantDeleteKey)
	mux.HandleFunc("POST /assistant/chat", s.assistantChat)
	s.chatRoutes(mux)
}

type providerState struct {
	assistant.ProviderInfo
	HasKey bool `json:"has_key"`
}

// assistantProviders lists the providers and whether each has a key; keys
// are never sent back.
func (s *server) assistantProviders(w http.ResponseWriter, _ *http.Request) {
	out := []providerState{}
	for _, p := range assistant.Providers {
		st := providerState{ProviderInfo: p}
		if s.cfg.Secrets != nil {
			k, err := s.cfg.Secrets.Get(keyNamespace, p.ID)
			st.HasKey = err == nil && k != ""
		}
		out = append(out, st)
	}
	writeJSON(w, 200, out)
}

func (s *server) assistantSetKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("provider")
	if _, ok := assistant.Info(id); !ok {
		writeErr(w, http.StatusNotFound, "unknown provider")
		return
	}
	var q struct {
		Key string `json:"key"`
	}
	if !decode(w, r, &q) {
		return
	}
	q.Key = strings.TrimSpace(q.Key)
	if q.Key == "" || len(q.Key) > 4096 {
		writeErr(w, http.StatusBadRequest, "paste the key")
		return
	}
	if s.cfg.Secrets == nil {
		writeErr(w, http.StatusServiceUnavailable, "no keychain")
		return
	}
	if err := s.cfg.Secrets.Set(keyNamespace, id, q.Key); err != nil {
		writeErr(w, http.StatusInternalServerError, "couldn't save the key in the keychain: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) assistantDeleteKey(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Secrets != nil {
		if err := s.cfg.Secrets.Delete(keyNamespace, r.PathValue("provider")); err != nil && !errors.Is(err, auth.ErrNotFound) {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// chatRequest is one turn of a chat: the conversation so far (text only;
// the app keeps it) and which model to ask.
type chatRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"base_url"`
	Messages []struct {
		Role string `json:"role"`
		Text string `json:"text"`
	} `json:"messages"`
}

// provider is the model a request asked for, with its key from the
// keychain; tests and demo mode set one for every request.
func (s *server) provider(id, model, baseURL string) (assistant.Provider, error) {
	if s.cfg.AssistantProvider != nil {
		return s.cfg.AssistantProvider, nil
	}
	key := ""
	if s.cfg.Secrets != nil {
		key, _ = s.cfg.Secrets.Get(keyNamespace, id)
	}
	return assistant.New(assistant.Config{Provider: id, Model: model, BaseURL: baseURL, Key: key})
}

// maxHistory is how many earlier messages go back to the model.
const maxHistory = 40

// assistantChat answers the last message as a Server-Sent Events stream:
// text, tool, usage, then done or error. Closing the request stops it.
func (s *server) assistantChat(w http.ResponseWriter, r *http.Request) {
	var q chatRequest
	if !decode(w, r, &q) {
		return
	}
	if len(q.Messages) == 0 || q.Messages[len(q.Messages)-1].Role != "user" {
		writeErr(w, http.StatusBadRequest, "the last message must be the person's")
		return
	}
	prov, err := s.provider(q.Provider, q.Model, q.BaseURL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(q.Messages) > maxHistory {
		q.Messages = q.Messages[len(q.Messages)-maxHistory:]
	}
	tools := s.assistantTools()
	private := tools.private
	tools.learn()
	var history []assistant.Message
	for _, m := range q.Messages {
		role := assistant.User
		if m.Role == "assistant" {
			role = assistant.Assistant
		}
		history = append(history, assistant.Message{Role: role, Text: private.Hide(m.Text)})
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	emit := func(e assistant.Event) {
		e.Text, e.Message = private.Show(e.Text), private.Show(e.Message)
		b, _ := json.Marshal(e)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.Kind, b)
		fl.Flush()
	}

	a := &assistant.Agent{Provider: prov, Tools: tools, System: assistant.SystemPrompt}
	a.Run(r.Context(), history, emit)
}

// assistantTools are the MCP tools, run in-process against the app's hub.
type assistantTools struct {
	srv     *mcp.Server
	link    *inProcess
	private *assistant.Private // IDs and secrets stay here; the provider gets stand-ins
}

func (s *server) assistantTools() *assistantTools {
	link := &inProcess{s: s}
	return &assistantTools{srv: &mcp.Server{Version: s.cfg.Version, App: link, Reviewer: func(d *ir.Diagram) review.Report {
		return review.Run(d, s.reviewSources()...)
	}}, link: link, private: s.private()}
}

func (s *server) private() *assistant.Private {
	s.asstMu.Lock()
	defer s.asstMu.Unlock()
	if s.asstPrivate == nil {
		s.asstPrivate = assistant.NewPrivate()
	}
	return s.asstPrivate
}

// learn takes note of the open diagram's secrets, so they can be hidden.
func (t *assistantTools) learn() {
	if o, err := t.link.Open(); err == nil {
		t.private.Learn(&o.Diagram)
	}
}

func (t *assistantTools) List() []assistant.Tool {
	var out []assistant.Tool
	for _, x := range t.srv.ToolList() {
		out = append(out, assistant.Tool{Name: x.Name, Description: x.Description, Schema: x.Schema})
	}
	return out
}

func (t *assistantTools) Call(_ context.Context, name string, args json.RawMessage) (string, bool) {
	t.learn()
	out, isErr := t.srv.CallTool(name, t.private.Restore(args))
	return t.private.Hide(out), isErr
}

// inProcess is the assistant's link to the app: the hub directly, through
// one session for the assistant that isn't shown as a connected agent, so a
// newer proposal replaces its pending one as an agent's would.
type inProcess struct {
	s       *server
	session string
}

func (l *inProcess) hub() (*agent.Hub, error) {
	h := l.s.cfg.Agents
	if h == nil {
		return nil, errors.New("agents are turned off")
	}
	l.s.asstMu.Lock()
	defer l.s.asstMu.Unlock()
	if _, ok := h.Touch(l.s.asstSession); !ok {
		l.s.asstSession = h.HelloInternal("Rubix assistant").ID
	}
	l.session = l.s.asstSession
	return h, nil
}

func (l *inProcess) Open() (agent.Open, error) {
	h, err := l.hub()
	if err != nil {
		return agent.Open{}, err
	}
	return h.GetOpen()
}

func (l *inProcess) Propose(summary string, d ir.Diagram) (map[string]any, error) {
	h, err := l.hub()
	if err != nil {
		return nil, err
	}
	out, invalid, err := l.s.propose(h, l.session, summary, d)
	if invalid != nil {
		b, _ := json.Marshal(invalid["issues"])
		return nil, fmt.Errorf("%s: %s", invalid["error"], b)
	}
	return out, err
}

func (l *inProcess) Status(id string) (map[string]any, error) {
	h, err := l.hub()
	if err != nil {
		return nil, err
	}
	p, ok := h.Get(id)
	if !ok || p.Session != l.session {
		return nil, errors.New("no such proposal from this chat")
	}
	return map[string]any{"id": p.ID, "status": p.Status, "note": p.Note}, nil
}

// Close does nothing: the assistant's session outlives one chat turn.
func (l *inProcess) Close() {}
