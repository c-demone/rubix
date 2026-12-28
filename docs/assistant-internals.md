# How the Assistant is built

For people working on Rubix. To use the Assistant, see [Assistant](assistant.md).

## Principles
- **The model never sees or holds cloud credentials.** It only proposes diagrams. Deploys still go through the
  normal plan, review and apply path with the user's connection.
- **The model's API key lives in the OS keychain**, written by the backend. The renderer never stores or reads it back.
  Settings (provider, model, base URL) are non-secret and live in `localStorage`.
- **Proposals are validated before the user sees them.** The backend runs `ir.Validate` and a dry compile on every
  proposed diagram and feeds errors back to the model to fix, so the user is never offered a broken diagram.
- **Nothing is applied automatically.** Changes are proposals on the canvas; the person accepts or rejects them.
- Only the diagram (names, sizes, CIDRs) and the chat are sent to the model, never connections. `assistant.Private`
  swaps GUIDs (subscription, tenant and object ids, also inside resource ids), email addresses and secret
  properties for stand-ins in every tool result and message on the way out, and swaps them back in tool
  arguments and the model's words. A stand-in GUID is a valid GUID, so drafts still validate. A new property
  that can hold a secret goes in `privateKeys` and `Learn`.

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

`detail` is a proposal's id, or `draft:N` when Rubix's checks sent a draft back with N problems.

**The check before a proposal** lives in the shared tool set (`mcp/design.go`), so the assistant and
outside agents get the same: `CheckDesign` validates, runs Review and keeps only findings the draft
adds over the open diagram (errors always count; warnings unless accepted with a reason), then runs
each declared flow through the network model. `propose_change` sends a draft that isn't clean back as
an error carrying the report, up to `MaxDrafts` (4) times, then shows the next one with what's left
in its summary.

**More tools**: `estimate_cost`, `live_options` and `last_plan` reach the app through `mcp.LiveLink`:
in-process for the assistant, and over `POST /agent/cost`, `GET /agent/options/{field}` and
`GET /agent/last-plan` (agent token) for `rubixd mcp`.

In **demo mode** a scripted assistant answers without a model or key (`assistant.Demo`): it runs
Review, explains a finding from the rule's text, and for a build request runs `assistant.Scripted`,
which drafts from a template with deliberate mistakes, fixes what Rubix sends back and proposes.

## Design doc

`backend/docgen`: `Gather` computes the facts (resources, networks, NSG rules, `netmodel` exposure,
edges that carry traffic, Review, the price estimate, compile inputs, state and production settings;
never subscription ids). `Write` sends them to the model once, with no tools, asking for JSON prose per
section; `CheckNumbers` drops every sentence with a number not found in the facts. `Doc.Blocks` lays the
document out once, and the Markdown, Word (hand-written OOXML, no dependency) and HTML renderers walk it.
The app prints the HTML to PDF in a hidden, script-less Electron window (`electron/pdf.ts`); in a plain
browser it opens the print dialog.

- `POST /assistant/doc` `{"provider", "model", "base_url", "currency", "diagram"}` → `{"facts", "prose", "dropped", "writer"}`
- `POST /docs/render` `{"format": "md" | "docx" | "html", "name", "doc", "image"}` (image: the diagram as base64 PNG) → the file

## Eval set

`backend/assistant/eval` holds requests to build from a statement (a web app, a Slurm cluster, a
landing zone, CycleCloud) and grades the last proposal: valid, no Review errors, the resource types
asked for, and no SSH/RDP (or other listed port) reachable from the internet. CI runs it against the
scripted model, which must have its flawed first draft sent back and reach a clean proposal. To run it
against a real model (it costs tokens):

```bash
cd backend
RUBIX_EVAL_KEY=sk-... go run ./cmd/assistanteval -provider anthropic          # or openai, gemini, copilot
go run ./cmd/assistanteval -provider local -base-url http://localhost:11434/v1 -model llama3.1 -v
```

It prints, per case, pass or fail, the drafts sent back, turns, tokens and why it failed.

Tests: each wire format against a fake server, the loop (tool failures, usage, the round limit), the
draft check and the gate, the API end to end with a fake model that proposes a change, the demo
assistant's build and Explain, and the eval set.
