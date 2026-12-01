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

## Backend (to build)
`backend/assistant/`: a `Provider` interface (`Chat(ctx, messages, tools) -> stream`) with adapters for Anthropic,
OpenAI-compatible endpoints and Ollama (local, nothing leaves the machine). One tool, `propose_diagram`, takes an IR
diagram. Endpoints: `PUT /assistant/key` (stores in keychain), `POST /assistant/chat` (SSE, format in `lib/assistant.ts`).
Tests use an `httptest` fake provider, as the deploy tests use a fake terraform.
