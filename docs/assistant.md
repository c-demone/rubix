# Assistant

The assistant designs, explains and changes diagrams with you, in a chat beside the canvas. It works
through Rubix's own tools, the same ones [your AI agent](agents.md) uses: it reads the open diagram and
checks designs with validation, Review and the network model. When it changes something, the change
appears on the canvas as a **proposal** for you to accept or reject.

## Set it up

Open **Settings › Assistant** (or the sparkle in the left rail, then **Set up the assistant**) and pick
a model:

| Choice | What you need |
|---|---|
| **Anthropic Claude** | An API key from console.anthropic.com |
| **OpenAI GPT** | An API key from platform.openai.com |
| **Google Gemini** | An API key from Google AI Studio |
| **GitHub Copilot** (GitHub Models) | A fine-grained GitHub token with the **Models (read)** permission |
| **Local model** | Ollama (or any OpenAI-compatible server) running on your machine. Nothing leaves it. |

Paste the key and click **Save key**. Rubix keeps it in your OS keychain and never shows it again.
**Model** starts from a sensible default (shown greyed); type any model your account has.

## Use it

Open the chat from the sparkle in the left rail, and ask:

- *"Build a Slurm cluster for 16 compute nodes with a login node behind Bastion and nothing public."*
- *"Review the open diagram and explain the errors."*
- *"Can the compute nodes reach the login node on port 22? Why?"*

Each step it takes shows as a line (✓ *Ran Review*, ✓ *Checked connectivity*, ✓ *Proposed a change*).
A proposal that doesn't validate goes back to the assistant to fix, and you never see a broken one.
The proposal card on the canvas lists what it adds, removes and changes, and what Review finds.
**Accept** applies it as one edit (Undo takes it back), and **Reject…** can say why. **Stop** ends a
long answer, and **New chat** starts over. The chat stays while Rubix is open, even if you close the
panel.

The footer counts the tokens the chat has used, which is what your provider bills you for.

**What it sends.** Your messages and the open diagram's design (names, sizes, address ranges, rules)
go to the provider you picked. Your cloud sign-in, subscription IDs, keys and Terraform state never
do. The assistant can't plan, deploy or destroy: you do that in Rubix, as always.

In **demo mode** a demo assistant answers without any setup. It can only run Review.

## How it's built

### Principles
- **The model never sees or holds cloud credentials.** It only proposes diagrams. Deploys still go through the
  normal plan, review and apply path with the user's connection.
- **The LLM API key lives in the OS keychain**, written by the backend. The renderer never stores or reads it back.
  Settings (provider, model, base URL) are non-secret and live in `localStorage`.
- **Proposals are validated before the user sees them.** The backend runs `ir.Validate` and a dry compile on every
  proposed diagram and feeds errors back to the model to fix, so the user is never offered a broken diagram.
- **Nothing is applied automatically.** Changes are proposals on the canvas; the person accepts or rejects them.
- Only the diagram (names, sizes, CIDRs) is sent to the model, never connections, tenant or subscription ids.

### Backend (built)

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
