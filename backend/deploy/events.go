// Package deploy runs a diagram through validate, compile, init, plan and
// apply, and reports progress as a stream of events. The UI's deploy dock is a
// direct view of this stream: a step list, a progress bar, per-resource state
// for the canvas, and log lines.
package deploy

import (
	"sync"
	"time"
)

// Step names, in pipeline order. The UI renders them as the dock's step list.
const (
	StepValidate  = "validate"
	StepAuth      = "auth"
	StepPreflight = "preflight"
	StepCompile   = "compile"
	StepInit      = "init"
	StepPlan      = "plan"
	StepApply     = "apply"
	StepDestroy   = "destroy"
	StepUnlock    = "unlock" // change window: remove the delete locks
	StepRelock    = "relock" // change window: put them back
	StepDone      = "done"
)

// Status of a step or a resource.
type Status string

const (
	Pending Status = "pending"
	Running Status = "running"
	Done    Status = "done"
	Failed  Status = "failed"
)

// Event kinds.
const (
	KindStep     = "step"
	KindResource = "resource"
	KindLog      = "log"
	KindProgress = "progress"
	KindSummary  = "summary"
	KindOutputs  = "outputs"
	KindEnd      = "end"
	// KindDestroyList ends a destroy preview: what Destroy would remove.
	KindDestroyList = "destroy_list"
	// KindDeleteList: a deploy's plan deletes or replaces these, and it
	// stopped before applying. Deploy again with them as Expect to go on.
	KindDeleteList = "delete_list"
)

// Event is one thing that happened during a run.
type Event struct {
	Seq  int       `json:"seq"`
	Time time.Time `json:"time"`
	Kind string    `json:"kind"`

	Step   string `json:"step,omitempty"`
	Status Status `json:"status,omitempty"`

	// Resource events: Addr is the Terraform address, NodeID the IR resource id.
	Addr    string  `json:"addr,omitempty"`
	NodeID  string  `json:"node_id,omitempty"`
	Action  string  `json:"action,omitempty"`
	Elapsed float64 `json:"elapsed,omitempty"`

	// Log events.
	Level   string `json:"level,omitempty"` // info, warn, error
	Message string `json:"message,omitempty"`

	// Progress and summary events.
	Done   int `json:"done,omitempty"`
	Total  int `json:"total,omitempty"`
	Add    int `json:"add,omitempty"`
	Change int `json:"change,omitempty"`
	Remove int `json:"remove,omitempty"`

	Outputs map[string]any `json:"outputs,omitempty"`

	// Destroy list events.
	Items []DestroyItem `json:"items,omitempty"`
}

// Hub stores a run's events and fans them out to subscribers. A late
// subscriber, such as the UI reconnecting, receives everything from the start.
type Hub struct {
	mu     sync.Mutex
	events []Event
	subs   map[chan Event]struct{}
	closed bool
	now    func() time.Time
}

// NewHub creates an empty hub.
func NewHub() *Hub { return &Hub{subs: map[chan Event]struct{}{}, now: time.Now} }

// Emit records an event and delivers it to every subscriber.
func (h *Hub) Emit(e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	e.Seq = len(h.events) + 1
	e.Time = h.now().UTC()
	h.events = append(h.events, e)
	for ch := range h.subs {
		select {
		case ch <- e:
		default: // never let a slow client stall a deploy; it can replay by seq
		}
	}
}

// Close ends the run. Subscriber channels are closed.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for ch := range h.subs {
		close(ch)
	}
	h.subs = map[chan Event]struct{}{}
}

// Subscribe returns past events plus a channel for new ones. The channel is
// closed when the run ends, or immediately if it already has.
func (h *Hub) Subscribe() ([]Event, <-chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	past := append([]Event(nil), h.events...)
	ch := make(chan Event, 256)
	if h.closed {
		close(ch)
		return past, ch
	}
	h.subs[ch] = struct{}{}
	return past, ch
}

// Events returns a copy of everything emitted so far.
func (h *Hub) Events() []Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]Event(nil), h.events...)
}

// Step is a helper for step transitions.
func (h *Hub) Step(step string, st Status, msg string) {
	h.Emit(Event{Kind: KindStep, Step: step, Status: st, Message: msg})
}

// Log is a helper for log lines.
func (h *Hub) Log(level, msg string) { h.Emit(Event{Kind: KindLog, Level: level, Message: msg}) }

// Closed reports whether the run has ended.
func (h *Hub) Closed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}
