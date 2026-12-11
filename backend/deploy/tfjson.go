package deploy

import (
	"encoding/json"
	"fmt"
	"strings"
)

// tfLine is the subset of Terraform's machine-readable (-json) output Rubix uses.
type tfLine struct {
	Level   string `json:"@level"`
	Message string `json:"@message"`
	Type    string `json:"type"`

	Hook   *tfHook   `json:"hook"`
	Change *tfChange `json:"change"`

	Changes *struct {
		Add       int    `json:"add"`
		Change    int    `json:"change"`
		Remove    int    `json:"remove"`
		Operation string `json:"operation"`
	} `json:"changes"`

	Diagnostic *struct {
		Severity string `json:"severity"`
		Summary  string `json:"summary"`
		Detail   string `json:"detail"`
	} `json:"diagnostic"`

	Outputs map[string]struct {
		Value     any  `json:"value"`
		Sensitive bool `json:"sensitive"`
	} `json:"outputs"`
}

type tfResource struct {
	Addr string `json:"addr"`
}

type tfHook struct {
	Resource tfResource `json:"resource"`
	Action   string     `json:"action"`
	Elapsed  float64    `json:"elapsed_seconds"`
}

type tfChange struct {
	Resource tfResource `json:"resource"`
	Action   string     `json:"action"`
}

// Translator turns Terraform JSON lines into Rubix events and tracks progress.
type Translator struct {
	Index map[string]string // terraform address -> IR resource id
	Hub   *Hub

	total, done int
	deletes     []string        // addresses a plan deletes, in plan order
	replaces    map[string]bool // those of them it replaces (delete, then create again)
}

// Deletes are the addresses the last plan would delete (or replace).
func (t *Translator) Deletes() []string { return append([]string{}, t.deletes...) }

// Replaces reports whether the last plan replaces addr rather than deleting it.
func (t *Translator) Replaces(addr string) bool { return t.replaces[addr] }

// NewTranslator creates a translator that emits to hub.
func NewTranslator(hub *Hub, index map[string]string) *Translator {
	return &Translator{Hub: hub, Index: index}
}

// Line handles one line of Terraform output. Lines that are not JSON are
// forwarded as plain log text, so nothing is silently lost.
func (t *Translator) Line(raw string) {
	raw = strings.TrimRight(raw, "\r\n")
	if raw == "" {
		return
	}
	var l tfLine
	if !strings.HasPrefix(raw, "{") || json.Unmarshal([]byte(raw), &l) != nil || l.Type == "" {
		t.Hub.Log("info", raw)
		return
	}
	switch l.Type {
	case "planned_change":
		if l.Change != nil && l.Change.Action != "no-op" {
			if a := l.Change.Action; a == "delete" || a == "replace" {
				t.deletes = append(t.deletes, l.Change.Resource.Addr)
				if a == "replace" {
					if t.replaces == nil {
						t.replaces = map[string]bool{}
					}
					t.replaces[l.Change.Resource.Addr] = true
				}
			}
			t.res(l.Change.Resource.Addr, l.Change.Action, Pending, 0)
		}
	case "change_summary":
		if l.Changes == nil {
			return
		}
		c := l.Changes
		t.Hub.Emit(Event{Kind: KindSummary, Step: c.Operation, Add: c.Add, Change: c.Change, Remove: c.Remove})
		if c.Operation == "plan" {
			t.total = c.Add + c.Change + c.Remove
			t.done = 0
		}
		t.Hub.Emit(Event{Kind: KindProgress, Done: t.done, Total: t.total})
	case "apply_start":
		if l.Hook != nil {
			t.res(l.Hook.Resource.Addr, l.Hook.Action, Running, 0)
		}
	case "apply_progress":
		if l.Hook != nil {
			t.res(l.Hook.Resource.Addr, l.Hook.Action, Running, l.Hook.Elapsed)
		}
	case "apply_complete":
		if l.Hook != nil {
			t.res(l.Hook.Resource.Addr, l.Hook.Action, Done, l.Hook.Elapsed)
			t.done++
			t.Hub.Emit(Event{Kind: KindProgress, Done: t.done, Total: t.total})
		}
	case "apply_errored":
		if l.Hook != nil {
			t.res(l.Hook.Resource.Addr, l.Hook.Action, Failed, l.Hook.Elapsed)
		}
	case "diagnostic":
		if l.Diagnostic != nil {
			lvl := "warn"
			if l.Diagnostic.Severity == "error" {
				lvl = "error"
			}
			msg := l.Diagnostic.Summary
			if l.Diagnostic.Detail != "" {
				msg += ": " + l.Diagnostic.Detail
			}
			t.Hub.Log(lvl, msg)
		}
	case "outputs":
		out := map[string]any{}
		for k, v := range l.Outputs {
			if v.Sensitive {
				out[k] = "(sensitive)"
			} else {
				out[k] = v.Value
			}
		}
		t.Hub.Emit(Event{Kind: KindOutputs, Outputs: out})
	default:
		// version, refresh_*, provision_*, log: show the human message.
		if l.Message != "" && l.Type != "version" {
			t.Hub.Log(level(l.Level), l.Message)
		}
	}
}

func level(s string) string {
	switch s {
	case "error":
		return "error"
	case "warn":
		return "warn"
	}
	return "info"
}

func (t *Translator) res(addr, action string, st Status, elapsed float64) {
	e := Event{Kind: KindResource, Addr: addr, NodeID: t.Index[addr], Action: action, Status: st, Elapsed: elapsed}
	t.Hub.Emit(e)
	// Mirror state changes into the log, except repeating progress ticks.
	if st != Running || elapsed == 0 || int(elapsed)%10 == 0 {
		msg := fmt.Sprintf("%s: %s", addr, verb(st, action, elapsed))
		lvl := "info"
		if st == Failed {
			lvl = "error"
		}
		t.Hub.Log(lvl, msg)
	}
}

func verb(st Status, action string, elapsed float64) string {
	switch st {
	case Pending:
		return "planned to " + action
	case Running:
		if elapsed == 0 {
			return actionIng(action) + "..."
		}
		return fmt.Sprintf("still %s... [%ds elapsed]", actionIng(action), int(elapsed))
	case Done:
		return fmt.Sprintf("%s complete after %ds", action, int(elapsed))
	}
	return action + " failed"
}

func actionIng(a string) string {
	switch a {
	case "create":
		return "creating"
	case "delete":
		return "destroying"
	case "update":
		return "modifying"
	case "replace":
		return "replacing"
	}
	return a
}
