package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ProviderInfo describes a provider for Settings › Assistant.
type ProviderInfo struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	DefaultModel string `json:"default_model"`
	// NeedsKey: the provider needs an API key (a GitHub token for Copilot).
	NeedsKey bool   `json:"needs_key"`
	KeyHelp  string `json:"key_help"`
	// BaseURL can be changed only for local models: a key for a cloud
	// provider is only ever sent to that provider's own address.
	BaseURL  string `json:"base_url"`
	Editable bool   `json:"base_url_editable"`
}

// Providers lists what the assistant can use. Default models are starting
// points; the person picks any model their account has.
var Providers = []ProviderInfo{
	{ID: "anthropic", Name: "Anthropic Claude", DefaultModel: "claude-sonnet-5-5", NeedsKey: true,
		KeyHelp: "An API key from console.anthropic.com", BaseURL: "https://api.anthropic.com/v1"},
	{ID: "openai", Name: "OpenAI GPT", DefaultModel: "gpt-4.1", NeedsKey: true,
		KeyHelp: "An API key from platform.openai.com", BaseURL: "https://api.openai.com/v1"},
	{ID: "gemini", Name: "Google Gemini", DefaultModel: "gemini-2.5-pro", NeedsKey: true,
		KeyHelp: "An API key from Google AI Studio", BaseURL: "https://generativelanguage.googleapis.com/v1beta"},
	{ID: "copilot", Name: "GitHub Copilot (GitHub Models)", DefaultModel: "openai/gpt-4.1", NeedsKey: true,
		KeyHelp: "A fine-grained GitHub token with the Models (read) permission", BaseURL: "https://models.github.ai/inference"},
	{ID: "local", Name: "Local model (Ollama or OpenAI-compatible)", DefaultModel: "llama3.1", NeedsKey: false,
		KeyHelp: "Optional: only if your server asks for one", BaseURL: "http://localhost:11434/v1", Editable: true},
}

// Info returns a provider's description.
func Info(id string) (ProviderInfo, bool) {
	for _, p := range Providers {
		if p.ID == id {
			return p, true
		}
	}
	return ProviderInfo{}, false
}

// Config picks a provider and model for one chat.
type Config struct {
	Provider string
	Model    string
	BaseURL  string // local only
	Key      string
	HTTP     *http.Client
	// Endpoint replaces the provider's own address. Tests only: rubixd
	// never sets it, so a key only goes to its provider.
	Endpoint string
}

// New returns the provider for c.
func New(c Config) (Provider, error) {
	info, ok := Info(c.Provider)
	if !ok {
		return nil, fmt.Errorf("unknown provider %q", c.Provider)
	}
	if c.Model == "" {
		c.Model = info.DefaultModel
	}
	base := info.BaseURL
	if info.Editable && c.BaseURL != "" {
		u, err := url.Parse(c.BaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("the local model's address must be an http(s) URL, like http://localhost:11434/v1")
		}
		base = strings.TrimRight(c.BaseURL, "/")
	}
	if c.Endpoint != "" {
		base = c.Endpoint
	}
	if info.NeedsKey && c.Key == "" {
		return nil, fmt.Errorf("no API key for %s: add one in Settings › Assistant", info.Name)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 5 * time.Minute}
	}
	w := web{http: hc}
	switch c.Provider {
	case "anthropic":
		return &anthropic{web: w, base: base, model: c.Model, key: c.Key}, nil
	case "gemini":
		return &gemini{web: w, base: base, model: c.Model, key: c.Key}, nil
	default: // openai, copilot and local speak OpenAI's chat completions
		return &openAI{web: w, base: base, model: c.Model, key: c.Key, github: c.Provider == "copilot"}, nil
	}
}

type web struct{ http *http.Client }

// post sends JSON and decodes the answer, turning an error answer into a
// message the person can act on (never echoing the key).
func (w web) post(ctx context.Context, url string, headers map[string]string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := w.http.Do(req)
	if err != nil {
		return fmt.Errorf("couldn't reach the model: %w", err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if res.StatusCode >= 300 {
		var e struct {
			Error json.RawMessage `json:"error"`
		}
		_ = json.Unmarshal(raw, &e)
		msg := string(e.Error)
		var obj struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(e.Error, &obj) == nil && obj.Message != "" {
			msg = obj.Message
		} else if s := strings.Trim(msg, `"`); s != "" && s != "null" {
			msg = s
		} else {
			msg = res.Status
		}
		switch res.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("the provider refused the key (%s): check it in Settings › Assistant", msg)
		case http.StatusTooManyRequests:
			return fmt.Errorf("the provider's rate limit: %s", msg)
		}
		return fmt.Errorf("the model answered %s: %s", res.Status, msg)
	}
	return json.Unmarshal(raw, out)
}

// ── OpenAI chat completions (OpenAI, GitHub Models, local) ──────────────────

type openAI struct {
	web
	base, model, key string
	github           bool
}

type oaMsg struct {
	Role       string       `json:"role"`
	Content    *string      `json:"content"`
	ToolCalls  []oaToolCall `json:"tool_calls,omitempty"`
	ToolCallID string       `json:"tool_call_id,omitempty"`
}

type oaToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func str(s string) *string { return &s }

func (p *openAI) Turn(ctx context.Context, system string, msgs []Message, tools []Tool) (Reply, error) {
	out := []oaMsg{{Role: "system", Content: str(system)}}
	for _, m := range msgs {
		switch m.Role {
		case User:
			out = append(out, oaMsg{Role: "user", Content: str(m.Text)})
		case Assistant:
			om := oaMsg{Role: "assistant", Content: str(m.Text)}
			for _, c := range m.ToolCalls {
				tc := oaToolCall{ID: c.ID, Type: "function"}
				tc.Function.Name, tc.Function.Arguments = c.Name, string(c.Args)
				om.ToolCalls = append(om.ToolCalls, tc)
			}
			out = append(out, om)
		case ToolTurn:
			for _, r := range m.ToolResults {
				out = append(out, oaMsg{Role: "tool", ToolCallID: r.ID, Content: str(r.Content)})
			}
		}
	}
	var ts []map[string]any
	for _, t := range tools {
		ts = append(ts, map[string]any{"type": "function", "function": map[string]any{"name": t.Name, "description": t.Description, "parameters": t.Schema}})
	}
	body := map[string]any{"model": p.model, "messages": out}
	if len(ts) > 0 {
		body["tools"] = ts
	}
	headers := map[string]string{}
	if p.key != "" {
		headers["Authorization"] = "Bearer " + p.key
	}
	if p.github {
		headers["Accept"] = "application/vnd.github+json"
		headers["X-GitHub-Api-Version"] = "2022-11-28"
	}
	var res struct {
		Choices []struct {
			Message struct {
				Content   *string      `json:"content"`
				ToolCalls []oaToolCall `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			Prompt     int `json:"prompt_tokens"`
			Completion int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := p.post(ctx, p.base+"/chat/completions", headers, body, &res); err != nil {
		return Reply{}, err
	}
	if len(res.Choices) == 0 {
		return Reply{}, errors.New("the model sent no answer")
	}
	m := res.Choices[0].Message
	r := Reply{Usage: Usage{Input: res.Usage.Prompt, Output: res.Usage.Completion}}
	if m.Content != nil {
		r.Text = *m.Content
	}
	for _, c := range m.ToolCalls {
		args := json.RawMessage(c.Function.Arguments)
		if !json.Valid(args) {
			args = json.RawMessage("{}")
		}
		r.ToolCalls = append(r.ToolCalls, ToolCall{ID: c.ID, Name: c.Function.Name, Args: args})
	}
	return r, nil
}

// ── Anthropic Messages ───────────────────────────────────────────────────────

type anthropic struct {
	web
	base, model, key string
}

func (p *anthropic) Turn(ctx context.Context, system string, msgs []Message, tools []Tool) (Reply, error) {
	var out []map[string]any
	for _, m := range msgs {
		switch m.Role {
		case User:
			out = append(out, map[string]any{"role": "user", "content": m.Text})
		case Assistant:
			var blocks []map[string]any
			if m.Text != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": m.Text})
			}
			for _, c := range m.ToolCalls {
				blocks = append(blocks, map[string]any{"type": "tool_use", "id": c.ID, "name": c.Name, "input": c.Args})
			}
			out = append(out, map[string]any{"role": "assistant", "content": blocks})
		case ToolTurn:
			var blocks []map[string]any
			for _, r := range m.ToolResults {
				blocks = append(blocks, map[string]any{"type": "tool_result", "tool_use_id": r.ID, "content": r.Content, "is_error": r.IsError})
			}
			out = append(out, map[string]any{"role": "user", "content": blocks})
		}
	}
	var ts []map[string]any
	for _, t := range tools {
		ts = append(ts, map[string]any{"name": t.Name, "description": t.Description, "input_schema": t.Schema})
	}
	body := map[string]any{"model": p.model, "max_tokens": 8192, "system": system, "messages": out}
	if len(ts) > 0 {
		body["tools"] = ts
	}
	var res struct {
		Content []struct {
			Type  string          `json:"type"`
			Text  string          `json:"text"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		} `json:"content"`
		Usage struct {
			Input  int `json:"input_tokens"`
			Output int `json:"output_tokens"`
		} `json:"usage"`
	}
	headers := map[string]string{"x-api-key": p.key, "anthropic-version": "2023-06-01"}
	if err := p.post(ctx, p.base+"/messages", headers, body, &res); err != nil {
		return Reply{}, err
	}
	r := Reply{Usage: Usage{Input: res.Usage.Input, Output: res.Usage.Output}}
	var text []string
	for _, b := range res.Content {
		switch b.Type {
		case "text":
			text = append(text, b.Text)
		case "tool_use":
			r.ToolCalls = append(r.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Args: b.Input})
		}
	}
	r.Text = strings.Join(text, "\n\n")
	return r, nil
}

// ── Google Gemini ────────────────────────────────────────────────────────────

type gemini struct {
	web
	base, model, key string
}

// geminiSchema drops JSON Schema keywords Gemini's function declarations
// don't accept.
func geminiSchema(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if k == "additionalProperties" || k == "default" || k == "$schema" {
				continue
			}
			out[k] = geminiSchema(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = geminiSchema(val)
		}
		return out
	case []string:
		return x
	}
	return v
}

func (p *gemini) Turn(ctx context.Context, system string, msgs []Message, tools []Tool) (Reply, error) {
	var contents []map[string]any
	for _, m := range msgs {
		switch m.Role {
		case User:
			contents = append(contents, map[string]any{"role": "user", "parts": []any{map[string]any{"text": m.Text}}})
		case Assistant:
			var parts []any
			if m.Text != "" {
				parts = append(parts, map[string]any{"text": m.Text})
			}
			for _, c := range m.ToolCalls {
				parts = append(parts, map[string]any{"functionCall": map[string]any{"name": c.Name, "args": c.Args}})
			}
			contents = append(contents, map[string]any{"role": "model", "parts": parts})
		case ToolTurn:
			var parts []any
			for _, r := range m.ToolResults {
				parts = append(parts, map[string]any{"functionResponse": map[string]any{"name": r.Name,
					"response": map[string]any{"result": r.Content, "error": r.IsError}}})
			}
			contents = append(contents, map[string]any{"role": "user", "parts": parts})
		}
	}
	var decls []any
	for _, t := range tools {
		decls = append(decls, map[string]any{"name": t.Name, "description": t.Description, "parameters": geminiSchema(t.Schema)})
	}
	body := map[string]any{"systemInstruction": map[string]any{"parts": []any{map[string]any{"text": system}}}, "contents": contents}
	if len(decls) > 0 {
		body["tools"] = []any{map[string]any{"functionDeclarations": decls}}
	}
	var res struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text         string `json:"text"`
					FunctionCall *struct {
						Name string          `json:"name"`
						Args json.RawMessage `json:"args"`
					} `json:"functionCall"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		Usage struct {
			Prompt     int `json:"promptTokenCount"`
			Candidates int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	u := fmt.Sprintf("%s/models/%s:generateContent", p.base, url.PathEscape(p.model))
	if err := p.post(ctx, u, map[string]string{"x-goog-api-key": p.key}, body, &res); err != nil {
		return Reply{}, err
	}
	if len(res.Candidates) == 0 {
		return Reply{}, errors.New("the model sent no answer (it may have been blocked by Gemini's safety settings)")
	}
	r := Reply{Usage: Usage{Input: res.Usage.Prompt, Output: res.Usage.Candidates}}
	var text []string
	for i, part := range res.Candidates[0].Content.Parts {
		if part.FunctionCall != nil {
			args := part.FunctionCall.Args
			if len(args) == 0 {
				args = json.RawMessage("{}")
			}
			// Gemini has no call ids; the position keeps calls apart.
			r.ToolCalls = append(r.ToolCalls, ToolCall{ID: fmt.Sprintf("call-%d", i), Name: part.FunctionCall.Name, Args: args})
		} else if part.Text != "" {
			text = append(text, part.Text)
		}
	}
	r.Text = strings.Join(text, "")
	return r, nil
}
