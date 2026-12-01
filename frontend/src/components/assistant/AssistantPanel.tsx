import { useRef, useState } from "react"
import { streamChat, type ChatMessage } from "../../lib/assistant"
import { useDiagram } from "../../state/diagram"
import { useSettings } from "../../state/settings"
import type { Diagram } from "../../types/ir"
import "../panels.css"

/** Right-hand chat sidebar. Proposed diagrams are applied only when the user clicks. */
export function AssistantPanel({ onOpenSettings }: { onOpenSettings: () => void }) {
  const provider = useSettings((s) => s.llm.provider)
  const toggle = useSettings((s) => s.toggleAssistant)
  const load = useDiagram((s) => s.load)
  const [msgs, setMsgs] = useState<ChatMessage[]>([])
  const [proposal, setProposal] = useState<Diagram>()
  const [text, setText] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string>()
  const abort = useRef<AbortController>(undefined)

  async function send() {
    const q = text.trim()
    if (!q || busy) return
    const history: ChatMessage[] = [...msgs, { role: "user", text: q }]
    setMsgs([...history, { role: "assistant", text: "" }])
    setText(""); setError(undefined); setProposal(undefined); setBusy(true)
    abort.current = new AbortController()
    try {
      await streamChat(history, useDiagram.getState().snapshot(), {
        delta: (t) => setMsgs((m) => m.map((x, i) => (i === m.length - 1 ? { ...x, text: x.text + t } : x))),
        diagram: setProposal,
      }, abort.current.signal)
    } catch (e) {
      if ((e as Error).name !== "AbortError") setError((e as Error).message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <aside className="rx-assist" aria-label="Assistant">
      <header>
        <b>Assistant</b>
        <span className="sp" />
        <button className="rx-x" onClick={() => toggle(false)} aria-label="Close assistant">✕</button>
      </header>

      {provider === "none" ? (
        <div className="rx-assist__empty">
          <p>Connect a model to get help designing architectures.</p>
          <button className="rx-btn" onClick={onOpenSettings}>Open settings</button>
        </div>
      ) : (
        <>
          <div className="rx-assist__log">
            {!msgs.length && <p className="dim">Ask for an architecture (&ldquo;an HPC cluster with 8 GPU nodes and shared scratch&rdquo;) or for advice on the open diagram.</p>}
            {msgs.map((m, i) => <div key={i} className={`rx-msg ${m.role}`}>{m.text || (busy ? "…" : "")}</div>)}
            {proposal && (
              <div className="rx-msg proposal">
                <b>Proposed diagram</b> · {proposal.resources.length} resources
                <div><button className="rx-btn apply" onClick={() => { load(proposal); setProposal(undefined) }}>Replace canvas</button></div>
              </div>
            )}
            {error && <p className="rx-err">{error}</p>}
          </div>
          <form className="rx-assist__in" onSubmit={(e) => { e.preventDefault(); void send() }}>
            <textarea value={text} rows={3} placeholder="Ask Rubix…" onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); void send() } }} />
            {busy ? <button type="button" className="rx-btn destroy" onClick={() => abort.current?.abort()}>Stop</button>
              : <button className="rx-btn apply" disabled={!text.trim()}>Send</button>}
          </form>
        </>
      )}
    </aside>
  )
}
