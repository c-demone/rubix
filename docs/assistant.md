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

- *"Build a small web app for my shop: two web servers behind a load balancer, secrets in Key Vault, nothing else public."*
- *"Review the open diagram and explain the errors."*
- *"Can the compute nodes reach the login node on port 22? Why?"*
- *"What would a D8s v5 cost instead, and is it available in my subscription?"*

Each step it takes shows as a line (✓ *Ran Review*, ✓ *Checked connectivity*, ✓ *Priced it*).
The proposal card on the canvas lists what it adds, removes and changes, and what Review finds.
**Accept** applies it as one edit (Undo takes it back), and **Reject…** can say why. **Stop** ends a
long answer, and **New chat** starts over. Closing the
Assistant's tab keeps the chat and anything half typed.

### Earlier chats

Each diagram has its own chats. Open a diagram and its last chat is back, also after you quit Rubix;
the clock at the top of the chat lists the earlier ones, to reopen or delete. Carrying on an old chat
sends its messages to the provider you have picked now.

![The clock's list of earlier chats about the open diagram](assets/screenshots/assistant-history.png)

Chats are saved on this computer only, in Rubix's [data folder](files.md#where-things-are-kept-desktop).
API keys are never part of them. **Settings › Assistant › Keep chats for** sets how many days a chat is
kept after its last message (30 unless you change it; 0 saves none), and **Delete all chats…** removes
every diagram's. A copy made with Save As shares its original's chats; a dev copy or a diagram made
from a template starts with none.

### Build from a statement

Describe what you need and the assistant drafts the whole design. Before you see anything, Rubix
checks the draft: it **validates** it, runs **Review**, and **checks connectivity** for the flows the
assistant says must work (users to the load balancer on 443) and must not (SSH from the internet).
Errors, new warnings and wrong flows go back to the assistant to fix (*↺ Rubix checked the draft and
sent it back: 4 problems to fix*), until the draft is clean. Then it's proposed, with the flows and
Review counts it passed. A warning stays only when the design needs it, with a reason you'll read on
the card. If the model can't fix something after four drafts, you see the last one marked with what's
still wrong.

![The assistant's first draft sent back by Rubix's checks, then the clean proposal](assets/screenshots/assistant-build.png)

![The accepted design on the canvas](assets/screenshots/assistant-accepted.png)

The assistant follows a design playbook: subnets by role with an NSG each, no public IPs on VMs,
Bastion for admin access, internet traffic only to a load balancer, NAT gateway for outbound, private
endpoints for storage and Key Vault, managed identities instead of keys, two zones for what users
depend on, Log Analytics, and a reference-architecture layout. It prices the result from the live
price list and looks up sizes your subscription can use, instead of guessing.

### Explain a finding

Every finding in **Review** has **Explain**: it opens the chat with the finding, and the assistant
says what it means for this design, why the rule exists and the smallest fix, and offers to propose it.

![Explain on a Review finding](assets/screenshots/review-explain.png)

### Write the design doc

**File › Write Design Doc…** (or **Design doc** at the top of the chat, or just ask for it) writes a
design document for the diagram that's open, however it got there: drawn by hand, opened from a
file, or built by the assistant. It has:

- **Overview**, with the diagram's picture (drawn as File › Export draws it)
- **Architecture**, with every resource, where it sits and its main settings
- **Network flows**: networks and subnets with their address ranges, NSGs and outbound path; what the
  internet reaches and through which rule (from Rubix's network model); traffic between resources; every NSG rule
- **Security posture**: exposure, public IPs, NSG coverage, Bastion, private endpoints, identities,
  Key Vault and storage settings, and Review's findings
- **Cost**: the estimate from Azure's price list, line by line, against the budget
- **Deploy and operate**: how it's deployed, where state is kept, production protections, budget,
  logs, required tags, and the inputs to fill in

**Rubix computes every fact and number; the model only writes the prose around them.** Before the
document is shown, Rubix removes any sentence with a number that didn't come from its own facts. Preview
it in the window, then download it as **Word** (.docx), **PDF**, or **Markdown** (a .zip with the
`.md` and the picture beside it, so it works in Git hosts and wikis). In demo mode a demo writer
writes plain prose from the facts.

![The design doc for the small-business web app, written in demo mode](assets/screenshots/design-doc.png)

The footer counts the tokens the chat has used, which is what your provider bills you for.

**What it sends.** Your messages and the open diagram's design (names, sizes, address ranges, rules)
go to the provider you picked. Your cloud sign-in, subscription IDs, keys and Terraform state never
do. Prices and pick lists are looked up by Rubix, not the model. The assistant can't plan, deploy or
destroy: you do that in Rubix, as always.

In **demo mode** a demo assistant answers without any setup. It runs Review, explains findings from
the rule's own text, and builds a few designs (a web app, a Slurm cluster, CycleCloud, a landing zone)
through the same checks, so you can see the loop.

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

### Design doc

`backend/docgen`: `Gather` computes the facts (resources, networks, NSG rules, `netmodel` exposure,
edges that carry traffic, Review, the price estimate, compile inputs, state and production settings;
never subscription ids). `Write` sends them to the model once, with no tools, asking for JSON prose per
section; `CheckNumbers` drops every sentence with a number not found in the facts. `Doc.Blocks` lays the
document out once, and the Markdown, Word (hand-written OOXML, no dependency) and HTML renderers walk it.
The app prints the HTML to PDF in a hidden, script-less Electron window (`electron/pdf.ts`); in a plain
browser it opens the print dialog.

- `POST /assistant/doc` `{"provider", "model", "base_url", "currency", "diagram"}` → `{"facts", "prose", "dropped", "writer"}`
- `POST /docs/render` `{"format": "md" | "docx" | "html", "name", "doc", "image"}` (image: the diagram as base64 PNG) → the file

### Eval set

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
