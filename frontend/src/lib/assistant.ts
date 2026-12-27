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
  check_design: "Checked the draft",
  estimate_cost: "Priced it",
  live_options: "Looked up what the subscription offers",
  last_plan: "Read the last Plan",
}

/** A tool step's detail: a proposal's id, or "draft:3" when Rubix's checks sent a draft back. */
export function stepDetail(detail?: string): { proposal?: string; draftProblems?: number } {
  if (!detail) return {}
  const m = /^draft:(\d+)$/.exec(detail)
  return m ? { draftProblems: Number(m[1]) } : { proposal: detail }
}

/** The message the Review panel's Explain button sends; the demo assistant reads the rule from it. */
export function explainMessage(f: { rule: string; message: string; resource?: string; severity: string }, resourceName?: string) {
  const on = f.resource ? ` on \`${f.resource}\`${resourceName && resourceName !== f.resource ? ` (${resourceName})` : ""}` : ""
  return `Explain this finding: ${f.message} (${f.severity}, rule \`${f.rule}\`${on}). What does it mean for this design, why does it matter, and what's the smallest fix?`
}

export type Inline = { t: "text" | "b" | "code"; s: string }
export type Block = { kind: "p"; parts: Inline[] } | { kind: "li"; parts: Inline[] }

/**
 * The little Markdown models write: paragraphs, "- " and "1. " lists,
 * **bold** and `code`. Everything else stays text; nothing becomes HTML.
 */
export function miniMarkdown(text: string): Block[] {
  const inline = (line: string): Inline[] => {
    const out: Inline[] = []
    const re = /\*\*([^*]+)\*\*|`([^`]+)`/g
    let at = 0
    for (let m; (m = re.exec(line)); ) {
      if (m.index > at) out.push({ t: "text", s: line.slice(at, m.index) })
      out.push(m[1] !== undefined ? { t: "b", s: m[1] } : { t: "code", s: m[2] })
      at = m.index + m[0].length
    }
    if (at < line.length) out.push({ t: "text", s: line.slice(at) })
    return out
  }
  const blocks: Block[] = []
  let para: string[] = []
  const flush = () => { if (para.length) blocks.push({ kind: "p", parts: inline(para.join("\n")) }); para = [] }
  for (const raw of text.split("\n")) {
    const line = raw.replace(/^#{1,6}\s+/, "")
    const li = /^\s*(?:[-*•]|\d+\.)\s+(.*)$/.exec(line)
    if (li) { flush(); blocks.push({ kind: "li", parts: inline(li[1]) }) }
    else if (!line.trim()) flush()
    else para.push(line)
  }
  flush()
  return blocks
}

/** 1234 → "1.2k". */
export const tokens = (n: number) => (n < 1000 ? String(n) : `${(n / 1000).toFixed(n < 10000 ? 1 : 0)}k`)

/** A chat's name in the list: the first thing asked, on one line. */
export function chatTitle(items: { kind: string; text?: string }[]): string {
  const t = (items.find((i) => i.kind === "user")?.text ?? "").replace(/\s+/g, " ").trim()
  return t.length > 80 ? `${t.slice(0, 79).trimEnd()}…` : t
}

/** When a chat was last added to: the time today, "Yesterday", otherwise the date. */
export function chatWhen(iso: string, now = new Date()): string {
  const d = new Date(iso)
  const day = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const days = Math.round((day(now) - day(d)) / 86_400_000)
  const time = d.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" })
  if (days <= 0) return `Today, ${time}`
  if (days === 1) return `Yesterday, ${time}`
  return d.toLocaleDateString(undefined, { day: "numeric", month: "short", ...(d.getFullYear() !== now.getFullYear() ? { year: "numeric" } : {}) })
}
