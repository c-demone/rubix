import { getBackend } from "./api"

export interface ChatMessage { role: "user" | "assistant"; text: string }
export interface ChatUsage { input: number; output: number }
export interface ChatModel { provider: string; model: string; baseUrl: string }

/** What one chat request streams back (POST /assistant/chat, Server-Sent Events). */
export interface ChatEvents {
  /** One model turn's words. */
  text: (t: string) => void
  /** A tool the model ran; detail is a proposal's id. */
  tool: (name: string, failed: boolean, detail?: string) => void
  /** Running token totals for this request. */
  usage: (u: ChatUsage) => void
}

/**
 * Sends the conversation and streams the answer. The model works through
 * rubixd's tools; changes come back as proposals on the canvas, never as
 * diagrams to load. Resolves on done, rejects on error or abort.
 */
export async function streamChat(messages: ChatMessage[], model: ChatModel, on: ChatEvents, signal?: AbortSignal) {
  const b = await getBackend()
  const res = await fetch(`${b.baseUrl}/assistant/chat`, {
    method: "POST",
    headers: { Authorization: `Bearer ${b.token}`, "Content-Type": "application/json" },
    body: JSON.stringify({ provider: model.provider, model: model.model, base_url: model.baseUrl, messages }),
    signal,
  })
  if (!res.ok || !res.body) throw new Error((await res.json().catch(() => ({}))).error ?? res.statusText)
  await readEvents(res.body, on)
}

/** Parses the event stream; exported for tests. */
export async function readEvents(body: ReadableStream<Uint8Array>, on: ChatEvents) {
  const reader = body.getReader()
  const dec = new TextDecoder()
  let buf = ""
  for (;;) {
    const { value, done } = await reader.read()
    if (done) break
    buf += dec.decode(value, { stream: true })
    let i: number
    while ((i = buf.indexOf("\n\n")) >= 0) {
      const block = buf.slice(0, i)
      buf = buf.slice(i + 2)
      const ev = /^event: (.*)$/m.exec(block)?.[1]
      const data = /^data: (.*)$/m.exec(block)?.[1]
      if (!ev || !data) continue
      const j = JSON.parse(data)
      if (ev === "text") on.text(j.text ?? "")
      else if (ev === "tool") on.tool(j.tool, !!j.failed, j.detail)
      else if (ev === "usage" && j.usage) on.usage(j.usage)
      else if (ev === "error") throw new Error(j.message ?? "the assistant stopped")
      else if (ev === "done") return
    }
  }
}

/** What a tool step says in the chat. */
export const TOOL_LABEL: Record<string, string> = {
  describe_ir: "Read the diagram format",
  list_templates: "Looked at the templates",
  read_diagram: "Read the diagram",
  open_diagram: "Read the open diagram",
  validate: "Validated",
  review: "Ran Review",
  compile: "Compiled to OpenTofu",
  check_connectivity: "Checked connectivity",
  propose_change: "Proposed a change",
  proposal_status: "Checked the proposal",
}

/** 1234 → "1.2k". */
export const tokens = (n: number) => (n < 1000 ? String(n) : `${(n / 1000).toFixed(n < 10000 ? 1 : 0)}k`)
