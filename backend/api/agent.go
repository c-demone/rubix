package api

import (
	"net/http"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// Agent routes. /agent/* is what `rubixd mcp` calls with the agent token;
// /agent/app/* is the app's side (the open diagram, the state it shows, the
// person's answers) and needs the app's own token.
func (s *server) agentRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /agent/session", s.agentHello)
	mux.HandleFunc("DELETE /agent/session/{id}", s.agentBye)
	mux.HandleFunc("GET /agent/diagram", s.agentDiagram)
	mux.HandleFunc("POST /agent/proposals", s.agentPropose)
	mux.HandleFunc("GET /agent/proposals/{id}", s.agentProposal)
	s.agentLiveRoutes(mux)

	mux.HandleFunc("PUT /agent/app/open", s.appOpen)
	mux.HandleFunc("DELETE /agent/app/open", s.appClose)
	mux.HandleFunc("GET /agent/app/state", s.appState)
	mux.HandleFunc("POST /agent/app/proposals/{id}/answer", s.appAnswer)
}

func (s *server) hub(w http.ResponseWriter) *agent.Hub {
	if s.cfg.Agents == nil {
		writeErr(w, http.StatusServiceUnavailable, "agents are turned off")
	}
	return s.cfg.Agents
}

// session checks the X-Rubix-Session header an agent sends on every call.
func (s *server) session(w http.ResponseWriter, r *http.Request) (*agent.Hub, agent.Session, bool) {
	h := s.hub(w)
	if h == nil {
		return nil, agent.Session{}, false
	}
	sess, ok := h.Touch(r.Header.Get("X-Rubix-Session"))
	if !ok {
		writeErr(w, http.StatusUnauthorized, "unknown session: Rubix may have restarted; start a new session")
		return nil, agent.Session{}, false
	}
	return h, sess, true
}

func (s *server) agentHello(w http.ResponseWriter, r *http.Request) {
	h := s.hub(w)
	if h == nil {
		return
	}
	var q struct {
		Client string `json:"client"`
	}
	if !decode(w, r, &q) {
		return
	}
	if len(q.Client) > 80 {
		q.Client = q.Client[:80]
	}
	writeJSON(w, 200, h.Hello(q.Client))
}

func (s *server) agentBye(w http.ResponseWriter, r *http.Request) {
	if h := s.hub(w); h != nil {
		h.Bye(r.PathValue("id"))
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *server) agentDiagram(w http.ResponseWriter, r *http.Request) {
	h, _, ok := s.session(w, r)
	if !ok {
		return
	}
	o, err := h.GetOpen()
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, 200, o)
}

// agentPropose checks a proposed diagram before the person sees it: an
// invalid one is sent back with its problems and never shown.
func (s *server) agentPropose(w http.ResponseWriter, r *http.Request) {
	h, sess, ok := s.session(w, r)
	if !ok {
		return
	}
	var q struct {
		Summary string     `json:"summary"`
		Diagram ir.Diagram `json:"diagram"`
	}
	if !decode(w, r, &q) {
		return
	}
	if q.Summary == "" {
		writeErr(w, http.StatusBadRequest, "summary is required: one or two sentences the person reads before deciding")
		return
	}
	out, invalid, err := s.propose(h, sess.ID, q.Summary, q.Diagram)
	switch {
	case invalid != nil:
		writeJSON(w, http.StatusUnprocessableEntity, invalid)
	case err != nil:
		writeErr(w, http.StatusConflict, err.Error())
	default:
		writeJSON(w, 200, out)
	}
}

// propose checks a proposal and adds it to the hub. invalid is the answer
// for a diagram that doesn't validate: the agent fixes it; nobody sees it.
func (s *server) propose(h *agent.Hub, session, summary string, d ir.Diagram) (out, invalid map[string]any, err error) {
	if len(summary) > 600 {
		summary = summary[:600]
	}
	if issues := compiler.Issues(&d); len(issues) > 0 {
		return nil, map[string]any{"error": "the proposed diagram isn't valid; fix these and propose again", "issues": issues}, nil
	}
	rep := review.Run(&d, s.reviewSources()...)
	p, err := h.Propose(session, summary, d, rep.Counts)
	if err != nil {
		return nil, nil, err
	}
	return map[string]any{"id": p.ID, "status": p.Status, "changes": p.Changes, "edges_changed": p.Edges, "review": rep.Findings}, nil, nil
}

func (s *server) agentProposal(w http.ResponseWriter, r *http.Request) {
	h, sess, ok := s.session(w, r)
	if !ok {
		return
	}
	p, found := h.Get(r.PathValue("id"))
	if !found || p.Session != sess.ID {
		writeErr(w, http.StatusNotFound, "no such proposal from this session")
		return
	}
	writeJSON(w, 200, map[string]any{"id": p.ID, "status": p.Status, "note": p.Note, "answered": p.Answered})
}

func (s *server) appOpen(w http.ResponseWriter, r *http.Request) {
	h := s.hub(w)
	if h == nil {
		return
	}
	var q struct {
		Name    string     `json:"name"`
		Diagram ir.Diagram `json:"diagram"`
	}
	if !decode(w, r, &q) {
		return
	}
	h.SetOpen(q.Name, &q.Diagram)
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) appClose(w http.ResponseWriter, _ *http.Request) {
	if h := s.hub(w); h != nil {
		h.SetOpen("", nil)
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *server) appState(w http.ResponseWriter, _ *http.Request) {
	if h := s.hub(w); h != nil {
		writeJSON(w, 200, h.Snapshot())
	}
}

func (s *server) appAnswer(w http.ResponseWriter, r *http.Request) {
	h := s.hub(w)
	if h == nil {
		return
	}
	var q struct {
		Accept bool   `json:"accept"`
		Note   string `json:"note"`
	}
	if !decode(w, r, &q) {
		return
	}
	p, err := h.Answer(r.PathValue("id"), q.Accept, q.Note)
	if err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, 200, p)
}
