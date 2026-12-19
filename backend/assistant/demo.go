package assistant

import (
	"context"
	"encoding/json"
	"fmt"
)

// Demo is the assistant in demo mode: no model, no key. It runs Review on
// the open diagram and reports what it found, so the chat can be tried (and
// filmed) without an account.
type Demo struct{}

func (Demo) Turn(_ context.Context, _ string, msgs []Message, _ []Tool) (Reply, error) {
	last := msgs[len(msgs)-1]
	if last.Role != ToolTurn {
		return Reply{Text: "Let me check the open diagram.", ToolCalls: []ToolCall{{ID: "demo-1", Name: "review", Args: json.RawMessage("{}")}}}, nil
	}
	r := last.ToolResults[0]
	if r.IsError {
		return Reply{Text: "I couldn't read the diagram: " + r.Content}, nil
	}
	var rep struct {
		Counts   map[string]int `json:"counts"`
		Findings []struct {
			Message string `json:"message"`
		} `json:"findings"`
	}
	_ = json.Unmarshal([]byte(r.Content), &rep)
	text := fmt.Sprintf("Review finds %d errors, %d warnings and %d notes.", rep.Counts["error"], rep.Counts["warning"], rep.Counts["info"])
	for i, f := range rep.Findings {
		if i == 3 {
			text += fmt.Sprintf("\n- and %d more in the Review panel", len(rep.Findings)-3)
			break
		}
		text += "\n- " + f.Message
	}
	text += "\n\nThis is the demo assistant, which can only run Review. Add a model in Settings › Assistant to design, explain and change diagrams."
	return Reply{Text: text}, nil
}
