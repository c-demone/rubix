package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Demo is the assistant in demo mode: no model, no key. It runs Review and
// reports what it found, explains a Review finding from the rule's own
// words, and builds the designs Scripted knows, through Rubix's real checks,
// so the chat can be tried (and filmed) without an account.
type Demo struct{}

// ExplainPrefix starts the message the Review panel's Explain button sends.
const ExplainPrefix = "Explain this finding"

var ruleRe = regexp.MustCompile("rule `([^`]+)`(?: on `([^`]+)`)?")

func (Demo) Turn(ctx context.Context, sys string, msgs []Message, tools []Tool) (Reply, error) {
	req, after := since(msgs)
	if _, ok := PlanFor(req); ok && !strings.HasPrefix(req, ExplainPrefix) && IsBuildRequest(req) {
		return Scripted{}.Turn(ctx, sys, msgs, tools)
	}
	if len(after) == 0 {
		return Reply{Text: "Let me check the open diagram.", ToolCalls: []ToolCall{{ID: "demo-1", Name: "review", Args: json.RawMessage("{}")}}}, nil
	}
	r := after[len(after)-1].ToolResults[0]
	if r.IsError {
		return Reply{Text: "I couldn't read the diagram: " + r.Content}, nil
	}
	var rep struct {
		Counts   map[string]int `json:"counts"`
		Findings []struct {
			Rule     string `json:"rule"`
			Severity string `json:"severity"`
			Resource string `json:"resource"`
			Message  string `json:"message"`
			Hint     string `json:"hint"`
			Fix      *struct {
				Label string `json:"label"`
			} `json:"fix"`
		} `json:"findings"`
	}
	_ = json.Unmarshal([]byte(r.Content), &rep)

	if strings.HasPrefix(req, ExplainPrefix) {
		m := ruleRe.FindStringSubmatch(req)
		for _, f := range rep.Findings {
			if m == nil || f.Rule != m[1] || (m[2] != "" && f.Resource != m[2]) {
				continue
			}
			text := fmt.Sprintf("**%s** (%s, `%s`)\n\n%s", f.Message, f.Severity, f.Rule, f.Hint)
			if f.Fix != nil {
				text += fmt.Sprintf("\n\nReview has a fix for it: **%s**. Use Fix in the Review panel to apply it as one undoable edit.", f.Fix.Label)
			}
			text += "\n\nThis is the demo assistant, which explains from the rule's own text. A model in Settings › Assistant explains it for your design and can propose the change."
			return Reply{Text: text}, nil
		}
		return Reply{Text: "Review no longer reports that finding on the open diagram: it may have been fixed already."}, nil
	}

	text := fmt.Sprintf("Review finds %d errors, %d warnings and %d notes.", rep.Counts["error"], rep.Counts["warning"], rep.Counts["info"])
	for i, f := range rep.Findings {
		if i == 3 {
			text += fmt.Sprintf("\n- and %d more in the Review panel", len(rep.Findings)-3)
			break
		}
		text += "\n- " + f.Message
	}
	text += "\n\nThis is the demo assistant: it runs Review, explains findings and builds a few designs (try \"Build a small web app for my shop\"). Add a model in Settings › Assistant to design anything, explain and change diagrams."
	return Reply{Text: text}, nil
}
