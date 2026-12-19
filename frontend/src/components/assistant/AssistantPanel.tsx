import { useEffect, useRef, useState } from "react"
import { TOOL_LABEL, miniMarkdown, tokens } from "../../lib/assistant"
import { RubixThinking } from "../brand/RubixThinking"
import { useAgents } from "../../state/agents"
import { useAssistant } from "../../state/assistant"
import { useDesignDoc } from "../../state/designDoc"
import { useDiagram } from "../../state/diagram"
import { useEngine } from "../../state/engine"
import { useSettings } from "../../state/settings"
import "../panels.css"
import "./assistant.css"

const PROVIDER_NAME: Record<string, string> = {
  anthropic: "Claude", openai: "GPT", gemini: "Gemini", copilot: "Copilot", local: "Local model",
}

const EXAMPLES = [
  "Build a small web app for my shop: two web servers behind a load balancer, secrets in Key Vault, nothing else public",
  "Build a Slurm cluster for 16 compute nodes with a login node behind Bastion and nothing public",
  "Review the open diagram and explain the errors",
  "Can the compute nodes reach the login node on port 22? Why?",
]

/**
 * The assistant's chat, beside the canvas. It works through Rubix's own
 * tools; when it changes the design, the change appears on the canvas as a
 * proposal to accept or reject, as an outside agent's would.
 */
export function AssistantPanel({ onOpenSettings }: { onOpenSettings: () => void }) {
  const llm = useSettings((s) => s.llm)
  const toggle = useSettings((s) => s.toggleAssistant)
  const demo = useEngine((s) => !!s.status?.demo)
  const { items, busy, usage, send, stop, clear } = useAssistant()
  const pending = useAgents((s) => s.proposals)
  const [text, setText] = useState("")
  const openDoc = useDesignDoc((s) => s.setOpen)
  const hasDiagram = useDiagram((s) => !!s.diagram && s.diagram.resources.length > 0)
  const log = useRef<HTMLDivElement>(null)

  useEffect(() => { log.current?.scrollTo({ top: log.current.scrollHeight }) }, [items.length, busy])

  const ready = demo || llm.provider !== "none"
  const who = demo ? "Demo assistant" : `${PROVIDER_NAME[llm.provider] ?? ""}${llm.model ? ` · ${llm.model}` : ""}`
  // "Write the design doc" opens the writer rather than going to the chat.
  const ask = (q: string) => {
    if (!q.trim() || busy) return
    if (/\b(write|make|generate|create)\b.*\bdesign doc/i.test(q) && hasDiagram) openDoc(true)
    else void send(q)
  }
  const submit = () => { ask(text); setText("") }

  return (
    <aside className="rx-assist" aria-label="Assistant">
      <header>
        <b>Assistant</b>
        {ready && <button className="rx-assist__model" onClick={onOpenSettings} title="Change the model in Settings › Assistant">{who}</button>}
        <span className="sp" />
        {ready && hasDiagram && <button className="rx-link" onClick={() => openDoc(true)} title="Write a design document for the open diagram">Design doc</button>}
        {items.length > 0 && <button className="rx-link" onClick={clear} disabled={busy}>New chat</button>}
        <button className="rx-x" onClick={() => toggle(false)} aria-label="Close assistant">✕</button>
      </header>

      {!ready ? (
        <div className="rx-assist__empty">
          <p>Pick a model to design, explain and change diagrams with: Claude, GPT, Gemini, GitHub Copilot, or a model on your own machine.</p>
          <button className="rx-btn" onClick={onOpenSettings}>Set up the assistant</button>
        </div>
      ) : (
        <>
          <div className="rx-assist__log" ref={log} aria-live="polite">
            {!items.length && (
              <div className="rx-assist__start">
                <p className="dim">Ask for an architecture or about the open diagram. Changes come back as proposals on the canvas for you to accept.</p>
                {EXAMPLES.map((e) => <button key={e} className="rx-assist__example" onClick={() => ask(e)}>{e}</button>)}
                {hasDiagram && <button className="rx-assist__example" onClick={() => ask("Write the design doc for the open diagram")}>Write the design doc for the open diagram</button>}
              </div>
            )}
            {items.map((it, i) => {
              if (it.kind === "tool") {
                const label = TOOL_LABEL[it.tool] ?? it.tool
                const open = it.proposal && pending.some((p) => p.id === it.proposal)
                if (it.draftProblems) {
                  return (
                    <div key={i} className="rx-step draft">
                      <i aria-hidden>↺</i>Rubix checked the draft and sent it back: {it.draftProblems} {it.draftProblems === 1 ? "problem" : "problems"} to fix
                    </div>
                  )
                }
                return (
                  <div key={i} className={`rx-step${it.failed ? " failed" : ""}`}>
                    <i aria-hidden>{it.failed ? "!" : "✓"}</i>{it.tool === "propose_change" && !it.failed ? "Checks clean: proposed it" : label}{it.failed ? ": it came back with problems, so the assistant is fixing them" : ""}
                    {open && <span className="dim"> · on the canvas</span>}
                  </div>
                )
              }
              if (it.kind === "error") return <p key={i} className="rx-err" role="alert">{it.text}</p>
              if (it.kind === "user") return <div key={i} className="rx-msg user">{it.text}</div>
              return (
                <div key={i} className="rx-msg assistant rx-md">
                  {miniMarkdown(it.text).map((b, j) => {
                    const parts = b.parts.map((p, k) => p.t === "b" ? <b key={k}>{p.s}</b> : p.t === "code" ? <code key={k}>{p.s}</code> : p.s)
                    return b.kind === "li" ? <div key={j} className="li">{parts}</div> : <p key={j}>{parts}</p>
                  })}
                </div>
              )
            })}
            {busy && (
              <div className="rx-step working" role="status">
                <span className="rx-assist__thinking" aria-hidden><RubixThinking size={26} /></span>Thinking…
              </div>
            )}
          </div>
          <form className="rx-assist__in" onSubmit={(e) => { e.preventDefault(); submit() }}>
            <textarea value={text} rows={3} placeholder="Ask Rubix…" aria-label="Message"
              onChange={(e) => setText(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); submit() } }} />
            {busy ? <button type="button" className="rx-btn destroy" onClick={stop}>Stop</button>
              : <button className="rx-btn apply" disabled={!text.trim()}>Send</button>}
          </form>
          {(usage.input > 0 || usage.output > 0) && (
            <footer className="rx-assist__usage dim" title="Tokens this chat has used, as the provider counts them. Your provider bills by these.">
              {tokens(usage.input)} in · {tokens(usage.output)} out
            </footer>
          )}
        </>
      )}
    </aside>
  )
}
