import { useEffect, useRef, useState } from "react"
import { useDiagram, type CanvasView } from "../../state/diagram"
import { useSettings, type GrantLines } from "../../state/settings"
import "./grants.css"

const VIEWS: { value: CanvasView; label: string; hint: string }[] = [
  { value: "network", label: "Network", hint: "What connects to what" },
  { value: "groups", label: "Resource groups", hint: "The same boxes, by resource group" },
  { value: "access", label: "Access", hint: "Who can reach what, and with which role" },
]
const LINES: { value: GrantLines; label: string; hint: string }[] = [
  { value: "off", label: "Hide grant lines", hint: "Roles stay in each box's Access list" },
  { value: "selected", label: "Show the selected box's", hint: "Who it can reach, and who can reach it" },
  { value: "all", label: "Show every grant line", hint: "On top of the diagram" },
]

/**
 * Top bar: what the canvas shows. Network is the default and the one you
 * draw on; the button lights up and says so while it's another one. Below,
 * which role-grant lines are drawn on top (off by default: grants are many).
 */
export function ViewMenu() {
  const view = useDiagram((s) => s.view)
  const setView = useDiagram((s) => s.setView)
  const lines = useSettings((s) => s.grantLines)
  const setLines = useSettings((s) => s.setGrantLines)
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !root.current?.contains(e.target as Node)) setOpen(false)
    }
    window.addEventListener("pointerdown", close)
    window.addEventListener("keydown", close)
    return () => { window.removeEventListener("pointerdown", close); window.removeEventListener("keydown", close) }
  }, [open])

  const now = VIEWS.find((v) => v.value === view)!
  const item = (key: string, on: boolean, o: { label: string; hint: string }, pick: () => void) => (
    <button key={key} role="menuitemradio" aria-checked={on} className={on ? "on" : ""} onClick={() => { pick(); setOpen(false) }}>
      <span className="rx-grants__dot" aria-hidden />
      <span><b>{o.label}</b><small>{o.hint}</small></span>
    </button>
  )
  return (
    <div className="rx-grants" ref={root}>
      <button className={"rx-grants__btn" + (view !== "network" ? " on" : "")} onClick={() => setOpen(!open)} aria-haspopup="menu" aria-expanded={open}
        title={`Showing: ${now.label.toLowerCase()}. Choose what the canvas shows`}>
        <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden><path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" /></svg>
        {view === "network" ? "View" : now.label}
      </button>
      {open && (
        <div className="rx-grants__menu" role="menu" aria-label="View">
          {VIEWS.map((v) => item(v.value, view === v.value, v, () => setView(v.value)))}
          {view !== "access" && <>
            <hr />
            {LINES.map((l) => item(l.value, lines === l.value, l, () => setLines(l.value)))}
          </>}
        </div>
      )}
    </div>
  )
}
