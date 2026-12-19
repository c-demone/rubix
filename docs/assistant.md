# Assistant (LLM) design

Goal: a chat sidebar that can propose architectures and give guidance, with the model of the user's choice.
Frontend shell exists (`AssistantPanel`, `lib/assistant.ts`, Settings dialog). The backend half is not built yet.

## Principles
- **The model never sees or holds cloud credentials.** It only proposes diagrams. Deploys still go through the
  normal plan, review and apply path with the user's connection.
- **The LLM API key lives in the OS keychain**, written by the backend. The renderer never stores or reads it back.
  Settings (provider, model, base URL) are non-secret and live in `localStorage`.
- **Proposals are validated before the user sees them.** The backend runs `ir.Validate` and a dry compile on every
  proposed diagram and feeds errors back to the model to fix, so the user is never offered a broken diagram.
- **Nothing is applied automatically.** The sidebar shows "Replace canvas"; the user clicks.
- Only the diagram (names, sizes, CIDRs) is sent to the model, never connections, tenant or subscription ids.

## Backend (built)

`backend/assistant`: a `Provider` interface (`Turn(ctx, system, messages, tools) -> Reply`) with three
wire formats covering five providers. A key for a cloud provider is only ever sent to that provider's
own address; only the local model's address can be changed.

| Provider | Wire format | Key | Default model |
|---|---|---|---|
| Anthropic Claude | Messages API | API key | `claude-sonnet-5-5` |
| OpenAI GPT | Chat Completions | API key | `gpt-4.1` |
| Google Gemini | `generateContent` | API key | `gemini-2.5-pro` |
| GitHub Copilot (GitHub Models) | Chat Completions at `models.github.ai` | GitHub token with Models (read) | `openai/gpt-4.1` |
| Local (Ollama or OpenAI-compatible) | Chat Completions, address editable | optional | `llama3.1` |

The **agent loop** (`Agent.Run`) sends the conversation, runs the tools the model asks for, feeds the
results back, and stops when the model answers without tools (or after 16 rounds). The tools are
**the MCP server's**, run in-process (`mcp.Server.CallTool`) against the app's hub, so the assistant
and outside agents read, check and propose the same way. Its proposals come from an internal session:
they appear on the canvas like any agent's, but the app doesn't show the assistant as a connected agent.

Endpoints (app token only; the agent token can't reach them):

- `GET /assistant/providers`: each provider, its default model and whether a key is saved (never the key)
- `PUT /assistant/keys/{provider}` `{"key": "…"}` and `DELETE /assistant/keys/{provider}`: keys in the OS keychain
- `POST /assistant/chat` `{"provider", "model", "base_url", "messages": [{"role", "text"}]}`: a Server-Sent Events
  stream of `text`, `tool` (`{"tool", "failed", "detail"}`, detail = a proposal's id), `usage` (running token
  totals), then `done` or `error`. Closing the request stops the chat.

In **demo mode** a scripted assistant answers without a model or key: it runs Review on the open diagram
and reports what it found.

Tests: each wire format against a fake server, the loop (tool failures, usage, the round limit), and the
API end to end with a fake model that reads the open diagram and proposes a change.
