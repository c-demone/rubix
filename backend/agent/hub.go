// Package agent links AI agents (through `rubixd mcp`) to the running app:
// which diagram is open, which agents are connected, and the changes they
// propose. A proposal is only ever a suggestion: it waits until the person
// accepts or rejects it in the app, and the app applies it as an undoable edit.
package agent

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// Seen is how long an agent counts as connected after its last call, in case
// it ends without saying goodbye.
const Seen = 10 * time.Minute

// Kept is how many answered proposals are remembered for proposal_status.
const Kept = 50

// Session is one connected agent.
type Session struct {
	ID       string    `json:"id"`
	Client   string    `json:"client"` // "Claude Code", from the agent's MCP clientInfo
	Started  time.Time `json:"started"`
	LastSeen time.Time `json:"last_seen"`
	// Internal is Rubix's own assistant: its proposals show like any
	// agent's, but the app doesn't show it as a connected agent.
	Internal bool `json:"-"`
}

// Status of a proposal.
type Status string

const (
	Pending  Status = "pending"
	Accepted Status = "accepted"
	Rejected Status = "rejected"
	// Stale: the diagram it was proposed for was closed or replaced.
	Stale Status = "stale"
)

// Change is one line of a proposal's summary of what it changes.
type Change struct {
	Kind string `json:"kind"` // added, removed, changed
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// Proposal is a whole diagram an agent suggests in place of the open one.
type Proposal struct {
	ID       string         `json:"id"`
	Session  string         `json:"session"`
	Client   string         `json:"client"`
	Summary  string         `json:"summary"`
	Diagram  ir.Diagram     `json:"diagram"`
	Changes  []Change       `json:"changes"`
	Edges    int            `json:"edges_changed"`
	Counts   map[string]int `json:"counts"` // Review findings by severity
	Status   Status         `json:"status"`
	Note     string         `json:"note,omitempty"` // why it was rejected, if the person said
	Created  time.Time      `json:"created"`
	Answered *time.Time     `json:"answered,omitempty"`
	// For is the open diagram's id and revision it was proposed against.
	For    string `json:"for"`
	ForRev int    `json:"for_rev"`
}

// Open is the diagram the app has open, as last sent by the app.
type Open struct {
	Name    string     `json:"name"`
	Diagram ir.Diagram `json:"diagram"`
	Rev     int        `json:"rev"`
}

// Hub holds the shared state. The zero value is ready to use.
type Hub struct {
	mu        sync.Mutex
	open      *Open
	rev       int
	sessions  map[string]*Session
	proposals []*Proposal
	now       func() time.Time
}

// ErrNothingOpen means the app has no diagram open.
var ErrNothingOpen = errors.New("no diagram is open in Rubix: open one, or give a path")

func (h *Hub) clock() time.Time {
	if h.now != nil {
		return h.now()
	}
	return time.Now()
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SetOpen records the app's open diagram (nil when it closes). Proposals for
// a different diagram go stale.
func (h *Hub) SetOpen(name string, d *ir.Diagram) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if d == nil {
		h.open = nil
		h.staleExcept("")
		return
	}
	h.rev++
	h.open = &Open{Name: name, Diagram: *d, Rev: h.rev}
	h.staleExcept(d.Metadata.ID)
}

func (h *Hub) staleExcept(id string) {
	for _, p := range h.proposals {
		if p.Status == Pending && (id == "" || p.For != id) {
			p.Status = Stale
		}
	}
}

// GetOpen returns the open diagram.
func (h *Hub) GetOpen() (Open, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.open == nil {
		return Open{}, ErrNothingOpen
	}
	return *h.open, nil
}

// Hello starts a session for an agent.
func (h *Hub) Hello(client string) Session {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.sessions == nil {
		h.sessions = map[string]*Session{}
	}
	if client == "" {
		client = "An agent"
	}
	now := h.clock()
	s := &Session{ID: newID(), Client: client, Started: now, LastSeen: now}
	h.sessions[s.ID] = s
	return *s
}

// HelloInternal starts a session for the built-in assistant.
func (h *Hub) HelloInternal(client string) Session {
	s := h.Hello(client)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sessions[s.ID].Internal = true
	s.Internal = true
	return s
}

// Touch marks a session as just seen. An unknown session is an error: the
// app restarted, and the agent should say hello again.
func (h *Hub) Touch(id string) (Session, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[id]
	if s == nil {
		return Session{}, false
	}
	s.LastSeen = h.clock()
	return *s, true
}

// Bye ends a session.
func (h *Hub) Bye(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.sessions, id)
}

// Propose adds a proposal against the open diagram. counts is Review's
// findings by severity for the proposed diagram.
func (h *Hub) Propose(session, summary string, d ir.Diagram, counts map[string]int) (Proposal, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[session]
	if s == nil {
		return Proposal{}, errors.New("unknown session")
	}
	if h.open == nil {
		return Proposal{}, ErrNothingOpen
	}
	if d.Metadata.ID != h.open.Diagram.Metadata.ID {
		return Proposal{}, errors.New("the proposal is for a different diagram than the one open in Rubix (metadata.id differs); read open_diagram again")
	}
	// Compared in one form, so a group drawn as a container isn't a change.
	open := h.open.Diagram
	ir.FlattenGroups(&open)
	ir.FlattenGroups(&d)
	changes, edges := Diff(&open, &d)
	if len(changes) == 0 && edges == 0 && d.Metadata.Name == h.open.Diagram.Metadata.Name {
		return Proposal{}, errors.New("the proposal changes nothing")
	}
	// A newer proposal from the same agent replaces its pending one.
	for _, p := range h.proposals {
		if p.Session == session && p.Status == Pending {
			p.Status = Stale
		}
	}
	p := &Proposal{ID: newID(), Session: session, Client: s.Client, Summary: summary, Diagram: d, Changes: changes, Edges: edges,
		Counts: counts, Status: Pending, Created: h.clock(), For: d.Metadata.ID, ForRev: h.open.Rev}
	h.proposals = append(h.proposals, p)
	h.trim()
	return *p, nil
}

// trim forgets the oldest answered proposals past Kept.
func (h *Hub) trim() {
	answered := 0
	for _, p := range h.proposals {
		if p.Status != Pending {
			answered++
		}
	}
	out := h.proposals[:0]
	for _, p := range h.proposals {
		if p.Status != Pending && answered > Kept {
			answered--
			continue
		}
		out = append(out, p)
	}
	h.proposals = out
}

// Get returns a proposal.
func (h *Hub) Get(id string) (Proposal, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range h.proposals {
		if p.ID == id {
			return *p, true
		}
	}
	return Proposal{}, false
}

// Answer records the person's decision on a pending proposal.
func (h *Hub) Answer(id string, accept bool, note string) (Proposal, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range h.proposals {
		if p.ID != id {
			continue
		}
		if p.Status != Pending {
			return *p, errors.New("this proposal was already " + string(p.Status))
		}
		p.Status, p.Note = Rejected, note
		if accept {
			p.Status = Accepted
		}
		t := h.clock()
		p.Answered = &t
		return *p, nil
	}
	return Proposal{}, errors.New("no such proposal")
}

// State is what the app shows: connected agents and pending proposals.
type State struct {
	Sessions  []Session  `json:"sessions"`
	Proposals []Proposal `json:"proposals"`
}

// Snapshot returns the agents seen within Seen and the pending proposals,
// oldest first.
func (h *Hub) Snapshot() State {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.clock()
	st := State{Sessions: []Session{}, Proposals: []Proposal{}}
	for id, s := range h.sessions {
		if now.Sub(s.LastSeen) > Seen {
			delete(h.sessions, id)
			continue
		}
		if !s.Internal {
			st.Sessions = append(st.Sessions, *s)
		}
	}
	sort.Slice(st.Sessions, func(i, j int) bool { return st.Sessions[i].Started.Before(st.Sessions[j].Started) })
	for _, p := range h.proposals {
		if p.Status == Pending {
			st.Proposals = append(st.Proposals, *p)
		}
	}
	return st
}

// Diff lists the resources a proposal adds, removes or changes, and how many
// connections differ.
func Diff(from, to *ir.Diagram) ([]Change, int) {
	before := map[string]ir.Resource{}
	for _, r := range from.Resources {
		before[r.ID] = r
	}
	var out []Change
	seen := map[string]bool{}
	for _, r := range to.Resources {
		seen[r.ID] = true
		old, ok := before[r.ID]
		switch {
		case !ok:
			out = append(out, Change{"added", r.ID, r.Name, string(r.Type)})
		case !same(old, r):
			out = append(out, Change{"changed", r.ID, r.Name, string(r.Type)})
		}
	}
	for _, r := range from.Resources {
		if !seen[r.ID] {
			out = append(out, Change{"removed", r.ID, r.Name, string(r.Type)})
		}
	}
	key := func(e ir.Edge) string {
		return e.Source + "|" + e.Target + "|" + string(e.Relationship) + "|" + mustJSON(e.Properties)
	}
	edges := map[string]int{}
	for _, e := range from.Edges {
		edges[key(e)]++
	}
	for _, e := range to.Edges {
		edges[key(e)]--
	}
	n := 0
	for _, v := range edges {
		if v < 0 {
			v = -v
		}
		n += v
	}
	return out, n
}

// same compares what a person would call the resource, not where its box sits.
func same(a, b ir.Resource) bool {
	a.Canvas, b.Canvas = ir.CanvasPosition{}, ir.CanvasPosition{}
	return mustJSON(a) == mustJSON(b)
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
