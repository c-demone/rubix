package deploy

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// keepRunEvents is how many runs keep their full event stream (logs, plan
// changes) on disk; older ones keep only their record.
const keepRunEvents = 200

// RunRecord is one run, as the Deployments page lists it.
type RunRecord struct {
	ID           string    `json:"id"`
	Started      time.Time `json:"started"`
	Ended        time.Time `json:"ended"`
	Action       Action    `json:"action"`
	DiagramID    string    `json:"diagram_id"`
	DiagramName  string    `json:"diagram_name"`
	Environment  string    `json:"environment,omitempty"`
	Connection   string    `json:"connection"`
	Principal    string    `json:"principal,omitempty"`
	Subscription string    `json:"subscription,omitempty"`
	// Status: done, failed or cancelled; Waiting: a deploy that stopped to
	// have its deletes reviewed (nothing applied).
	Status  Status `json:"status"`
	Waiting bool   `json:"waiting,omitempty"`
	Error   string `json:"error,omitempty"`
	// What the plan said: to add, change and remove.
	Add    int `json:"add"`
	Change int `json:"change"`
	Remove int `json:"remove"`
	// Version kept by a deploy (0: none); ChangeWindow: applied through one.
	Version      int  `json:"version,omitempty"`
	ChangeWindow bool `json:"change_window,omitempty"`
	// Events: whether the full event stream is still kept.
	Events bool `json:"events"`
}

var historyMu sync.Mutex

// recordRun keeps a finished run's record and events. Failing to keep them
// never affects the run.
func (s *Service) recordRun(run *Run, end Event) {
	if s.HistoryDir == "" {
		return
	}
	events, _ := run.Hub.Subscribe()
	d := run.Req.Diagram
	rec := RunRecord{ID: run.ID, Started: run.Started.UTC(), Ended: s.clock().UTC(), Action: run.Req.Action,
		DiagramID: d.Metadata.ID, DiagramName: d.Metadata.Name, Environment: string(d.Metadata.Environment),
		Connection: run.Req.Connection, Principal: run.identity.Principal, Subscription: run.identity.Scope,
		Status: end.Status, Error: end.Message, Version: run.Version, ChangeWindow: run.ChangeWindow, Events: true}
	if rec.Subscription == "" && d.Metadata.Target != nil {
		rec.Subscription = d.Metadata.Target.Scope
	}
	if end.Status == Failed && strings.Contains(strings.ToLower(end.Message), "cancel") {
		rec.Status = "cancelled"
	}
	for _, e := range events {
		switch e.Kind {
		case KindSummary:
			rec.Add, rec.Change, rec.Remove = e.Add, e.Change, e.Remove
		case KindDeleteList:
			rec.Waiting = end.Status == Done && run.Req.Action == ActionApply
		}
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	if err := os.MkdirAll(filepath.Join(s.HistoryDir, "events"), 0o700); err != nil {
		return
	}
	if b, err := json.Marshal(events); err == nil {
		_ = os.WriteFile(filepath.Join(s.HistoryDir, "events", run.ID+".json"), b, 0o600)
	}
	if f, err := os.OpenFile(filepath.Join(s.HistoryDir, "runs.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		b, _ := json.Marshal(rec)
		_, _ = f.Write(append(b, '\n'))
		f.Close()
	}
	// Keep the newest keepRunEvents event files.
	ents, _ := os.ReadDir(filepath.Join(s.HistoryDir, "events"))
	if len(ents) > keepRunEvents {
		type ft struct {
			name string
			t    time.Time
		}
		var fs []ft
		for _, e := range ents {
			if i, err := e.Info(); err == nil {
				fs = append(fs, ft{e.Name(), i.ModTime()})
			}
		}
		sort.Slice(fs, func(i, j int) bool { return fs[i].t.Before(fs[j].t) })
		for _, f := range fs[:len(fs)-keepRunEvents] {
			_ = os.Remove(filepath.Join(s.HistoryDir, "events", f.name))
		}
	}
}

// History lists runs newest first, for one diagram or all ("").
func (s *Service) History(diagramID string, limit int) ([]RunRecord, error) {
	out := []RunRecord{}
	if s.HistoryDir == "" {
		return out, nil
	}
	historyMu.Lock()
	defer historyMu.Unlock()
	f, err := os.Open(filepath.Join(s.HistoryDir, "runs.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		var r RunRecord
		if json.Unmarshal(sc.Bytes(), &r) == nil && (diagramID == "" || r.DiagramID == diagramID) {
			out = append(out, r)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	for i := range out {
		_, err := os.Stat(filepath.Join(s.HistoryDir, "events", safeName(out[i].ID)+".json"))
		out[i].Events = err == nil
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, sc.Err()
}

// RunEvents returns a run's events: live from memory, else from disk.
func (s *Service) RunEvents(id string) ([]Event, error) {
	if run, ok := s.Get(id); ok {
		evs, _ := run.Hub.Subscribe()
		return evs, nil
	}
	if s.HistoryDir == "" {
		return nil, errors.New("no run history kept")
	}
	b, err := os.ReadFile(filepath.Join(s.HistoryDir, "events", safeName(id)+".json"))
	if err != nil {
		return nil, errors.New("this run's details are no longer kept")
	}
	var evs []Event
	return evs, json.Unmarshal(b, &evs)
}
