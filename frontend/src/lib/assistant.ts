import { getBackend } from "./api"
import type { Diagram } from "../types/ir"

export interface ChatMessage { role: "user" | "assistant"; text: string }

/**
 * Wire format for POST /assistant/chat (backend not built yet, see docs/assistant.md):
 * the request carries the conversation plus the current diagram; the response is
 * a Server-Sent Events stream with
 *   event: delta    data: {"text": "..."}      streamed reply text
 *   event: diagram  data: { ...Diagram }       a proposed diagram, already validated by the backend
 *   event: done
 *   event: error    data: {"error": "..."}
 * The model never holds cloud credentials. It only proposes diagrams; the user applies them.
 */
export async function streamChat(
  messages: ChatMessage[],
  diagram: Diagram | null,
  on: { delta: (t: string) => void; diagram: (d: Diagram) => void },
  signal?: AbortSignal,
) {
  const b = await getBackend()
  const res = await fetch(`${b.baseUrl}/assistant/chat`, {
    method: "POST",
    headers: { Authorization: `Bearer ${b.token}`, "Content-Type": "application/json" },
    body: JSON.stringify({ messages, diagram }),
    signal,
  })
  if (res.status === 404) throw new Error("The assistant is not available in this build of the backend yet.")
  if (!res.ok || !res.body) throw new Error((await res.json().catch(() => ({}))).error ?? res.statusText)

  const reader = res.body.getReader()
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
      if (ev === "delta") on.delta(j.text)
      else if (ev === "diagram") on.diagram(j as Diagram)
      else if (ev === "error") throw new Error(j.error)
    }
  }
}
