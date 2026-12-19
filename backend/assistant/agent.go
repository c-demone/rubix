package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// MaxRounds bounds how many times one request goes back to the model after
// running tools, so a confused model can't loop for ever.
const MaxRounds = 16

// Event is what a chat streams to the app.
type Event struct {
	Kind string `json:"-"` // text, tool, usage, done, error
	// text: one model turn's words. tool: a tool the model ran and whether it
	// failed. usage: running totals. error: why the chat stopped.
	Text    string `json:"text,omitempty"`
	Tool    string `json:"tool,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	Detail  string `json:"detail,omitempty"` // for tools: the proposal id, if any
	Usage   *Usage `json:"usage,omitempty"`
	Message string `json:"message,omitempty"`
}

// Agent runs a conversation: the model, its tools, and the instructions.
type Agent struct {
	Provider Provider
	Tools    Tools
	System   string
}

// Run answers the last user message in history, calling tools as the model
// asks, and streams what happens through emit. It ends with a done or an
// error event.
func (a *Agent) Run(ctx context.Context, history []Message, emit func(Event)) {
	msgs := append([]Message(nil), history...)
	tools := a.Tools.List()
	var total Usage
	for round := 0; ; round++ {
		if round == MaxRounds {
			emit(Event{Kind: "error", Message: fmt.Sprintf("stopped after %d rounds of tool calls without an answer; try a narrower request", MaxRounds)})
			return
		}
		r, err := a.Provider.Turn(ctx, a.System, msgs, tools)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				err = errors.New("stopped")
			}
			emit(Event{Kind: "error", Message: err.Error()})
			return
		}
		total.Input += r.Usage.Input
		total.Output += r.Usage.Output
		u := total
		emit(Event{Kind: "usage", Usage: &u})
		if r.Text != "" {
			emit(Event{Kind: "text", Text: r.Text})
		}
		for i := range r.ToolCalls {
			if len(r.ToolCalls[i].Args) == 0 {
				r.ToolCalls[i].Args = json.RawMessage("{}")
			}
		}
		msgs = append(msgs, Message{Role: Assistant, Text: r.Text, ToolCalls: r.ToolCalls})
		if len(r.ToolCalls) == 0 {
			emit(Event{Kind: "done"})
			return
		}
		results := make([]ToolResult, 0, len(r.ToolCalls))
		for _, c := range r.ToolCalls {
			if ctx.Err() != nil {
				emit(Event{Kind: "error", Message: "stopped"})
				return
			}
			text, failed := a.Tools.Call(ctx, c.Name, c.Args)
			ev := Event{Kind: "tool", Tool: c.Name, Failed: failed}
			if c.Name == "propose_change" && !failed {
				var p struct {
					ID string `json:"id"`
				}
				if json.Unmarshal([]byte(text), &p) == nil {
					ev.Detail = p.ID
				}
			}
			emit(ev)
			results = append(results, ToolResult{ID: c.ID, Name: c.Name, Content: text, IsError: failed})
		}
		msgs = append(msgs, Message{Role: ToolTurn, ToolResults: results})
	}
}

// SystemPrompt is the assistant's standing instructions.
const SystemPrompt = `You are the Rubix assistant, built into Rubix, a desktop app for designing Azure infrastructure as a diagram and deploying it with OpenTofu.

How you work:
- Rubix's tools are the source of truth. Use them instead of guessing: open_diagram for what the person has open, describe_ir for the diagram format, validate, review (Rubix's own rules and the person's rule packs), check_connectivity (whether traffic gets from one box to another, and the NSG rule that decides it), compile for the HCL. Quote what they return; never invent ports, rules, costs or findings.
- To change the design, edit the JSON from open_diagram and call propose_change with the whole diagram and a one- or two-sentence summary. Keep metadata.id and every unchanged resource's id. Give new resources canvas positions inside their container that don't overlap. Rubix validates it first; if it comes back invalid, fix the problems and propose again. The person accepts or rejects it in the app; you never apply anything yourself.
- When asked to build something from a description, design it secure by default (no public IPs unless needed, NSGs on subnets, private endpoints for storage and Key Vault, managed identities instead of keys), propose it, then run review and check_connectivity on what matters and say what you found.
- You can't plan, deploy or destroy, and you don't see cloud credentials or subscription ids. The person runs Plan and Deploy in Rubix.
- Be brief. Say what you changed and why, and what Review found. Prefer small proposals the person can judge at a glance.`
