// Package assistant is Rubix's built-in AI assistant: a model of the user's
// choice (OpenAI, Anthropic, Google Gemini, GitHub Copilot through GitHub
// Models, or a local model) working through the same tools as the MCP
// server. The model reads the open diagram, checks designs with Rubix's own
// validation, Review and network model, and proposes changes the person
// accepts or rejects in the app. It never sees cloud credentials or
// subscription ids, and it can't plan, deploy or destroy.
package assistant

import (
	"context"
	"encoding/json"
)

// Message is one turn of a conversation, in a form every provider maps to
// its own: user text; assistant text and tool calls; tool results.
type Message struct {
	Role        Role
	Text        string
	ToolCalls   []ToolCall   // assistant turns
	ToolResults []ToolResult // tool turns
}

// Role is who a message is from.
type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
	ToolTurn  Role = "tool"
)

// ToolCall is the model asking to run a tool.
type ToolCall struct {
	ID   string
	Name string
	Args json.RawMessage
}

// ToolResult is what a tool returned, for the call with the same ID.
type ToolResult struct {
	ID      string
	Name    string
	Content string
	IsError bool
}

// Tool is a tool offered to the model: its JSON Schema input.
type Tool struct {
	Name        string
	Description string
	Schema      map[string]any
}

// Usage counts tokens, as the provider reports them.
type Usage struct {
	Input  int `json:"input"`
	Output int `json:"output"`
}

// Reply is one model turn.
type Reply struct {
	Text      string
	ToolCalls []ToolCall
	Usage     Usage
}

// Provider runs one model turn.
type Provider interface {
	Turn(ctx context.Context, system string, msgs []Message, tools []Tool) (Reply, error)
}

// Tools runs the tools the model may call.
type Tools interface {
	List() []Tool
	// Call runs a tool. A failure the model should read (a missing file,
	// an invalid proposal) comes back as text with isError set.
	Call(ctx context.Context, name string, args json.RawMessage) (text string, isError bool)
}
