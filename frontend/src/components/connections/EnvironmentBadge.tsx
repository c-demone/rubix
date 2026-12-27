import { useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { ENV_LABEL, environmentOf } from "../../lib/target"
import { useDiagramConnection } from "../../state/connections"
import { useDiagram } from "../../state/diagram"
import type { Environment } from "../../types/ir"
import { Modal } from "../shell/Modal"
import "../panels.css"
import "../canvas/grants.css"

const ORDER: { env: Environment; hint: string }[] = [
  { env: "development", hint: "Plan, Deploy and Destroy as usual" },
  { env: "test", hint: "Same as development; marks the diagram as a test system" },
  { env: "production", hint: "No Destroy, Azure delete locks on its resource groups, data can't be deleted by a deploy" },
]

/**
 * Top bar, next to the diagram's name: its environment. Production is shown
 * in the danger colour, always; the others only as a quiet chip. Leaving
 * production is a deliberate step (type the diagram's name), and takes effect
 * in Azure with the next Deploy, which removes the delete locks.
 */
export function EnvironmentBadge() {
  const d = useDiagram((s) => s.diagram)
  const conn = useDiagramConnection()
  const [open, setOpen] = useState(false)
  const [leaving, setLeaving] = useState<Environment | null>(null)
  const root = useRef<HTMLSpanElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !root.current?.contains(e.target as Node)) setOpen(false)
    }
    window.addEventListener("pointerdown", close)
    window.addEventListener("keydown", close)
    return () => { window.removeEventListener("pointerdown", close); window.removeEventListener("keydown", close) }
  }, [open])

  if (!d) return null
  const { env, byConnection } = environmentOf(d, conn)
  const own = d.metadata.environment ?? "development"
  const set = (e: Environment) => useDiagram.getState().edit(`Set environment to ${ENV_LABEL[e].toLowerCase()}`, (x) => ({
    ...x, metadata: { ...x.metadata, environment: e === "development" ? undefined : e },
  }))
  const choose = (e: Environment) => {
    setOpen(false)
    if (e === own) return
    if (own === "production") setLeaving(e)
    else set(e)
  }

  return (
    <span className="rx-env" ref={root}>
      <button className={`rx-env__chip ${env}`} onClick={() => setOpen(!open)} aria-haspopup="menu" aria-expanded={open}
        title={byConnection ? `Production because ${conn?.name} is a production connection` : `${ENV_LABEL[env]} diagram: click to change`}>
        {env === "production" && <svg width="11" height="11" viewBox="0 0 24 24" aria-hidden><rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V7a4 4 0 0 1 8 0v4" /></svg>}
        {ENV_LABEL[env]}
      </button>
      {open && (
        <div className="rx-grants__menu rx-env__menu" role="menu" aria-label="Environment">
          {byConnection && <p className="rx-env__note">{conn?.name} is a production connection, so this diagram deploys as production whatever it says here.</p>}
          {ORDER.map((o) => (
            <button key={o.env} role="menuitemradio" aria-checked={own === o.env} className={own === o.env ? "on" : ""} onClick={() => choose(o.env)}>
              <span className={`rx-env__dot ${o.env}`} aria-hidden />
              <span><b>{ENV_LABEL[o.env]}</b><small>{o.hint}</small></span>
            </button>
          ))}
        </div>
      )}
      {/* The top bar's blur would trap a fixed modal inside it: render at the root. */}
      {leaving && createPortal(<LeaveProduction name={d.metadata.name} to={leaving} onCancel={() => setLeaving(null)} onConfirm={() => { set(leaving); setLeaving(null) }} />, document.body)}
    </span>
  )
}

/** Taking a diagram out of production: type its name, like Destroy. */
function LeaveProduction({ name, to, onConfirm, onCancel }: { name: string; to: Environment; onConfirm: () => void; onCancel: () => void }) {
  const [v, setV] = useState("")
  const ok = v === name
  return (
    <Modal role="alertdialog" aria-label="Take out of production" onClose={onCancel}>
      <div className="rx-modal__card rx-confirm">
        <header><h2>Take {name} out of production?</h2></header>
        <p>It becomes {ENV_LABEL[to].toLowerCase()}. The next Deploy removes its Azure delete locks and stops protecting its data from being deleted by a deploy, and Destroy is turned back on.</p>
        <label className="rx-destroy__confirm">
          <span>To confirm, type the diagram's name: <b>{name}</b></span>
          <input autoFocus value={v} spellCheck={false} autoComplete="off" aria-label="Diagram name"
            onChange={(e) => setV(e.target.value)} onPaste={(e) => e.preventDefault()} onDrop={(e) => e.preventDefault()}
            onKeyDown={(e) => { if (e.key === "Enter" && ok) onConfirm() }} />
        </label>
        <footer>
          <button className="rx-btn" onClick={onCancel}>Cancel</button>
          <button className="rx-btn destroy" disabled={!ok} onClick={onConfirm}>Take out of production</button>
        </footer>
      </div>
    </Modal>
  )
}
