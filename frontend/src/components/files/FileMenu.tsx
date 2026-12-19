import { useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { menuAction } from "../../lib/menuActions"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import "../canvas/menu.css"

const MOD = /mac/i.test(navigator.platform) ? "⌘" : "Ctrl+"

/**
 * File menu in the top bar, for when Rubix runs without a native menu (a
 * plain browser now, Rubix Server later). The desktop app uses its menu bar.
 */
export function FileMenu() {
  /** Where the menu opens: fixed to the window, so the top bar's glass layer can't hide it. */
  const [open, setOpen] = useState<{ x: number; y: number } | null>(null)
  const [recentOpen, setRecentOpen] = useState(false)
  const recent = useDocument((s) => s.recent)
  const hasDiagram = useDiagram((s) => !!s.diagram)
  const root = useRef<HTMLDivElement>(null)
  // The menu renders in a portal at the page root: the top bar's glass
  // (backdrop-filter) would otherwise clip it and keep it under the canvas.
  const panel = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !root.current?.contains(e.target as Node) && !panel.current?.contains(e.target as Node)) { setOpen(null); setRecentOpen(false) }
    }
    window.addEventListener("pointerdown", close, true)
    window.addEventListener("keydown", close, true)
    return () => { window.removeEventListener("pointerdown", close, true); window.removeEventListener("keydown", close, true) }
  }, [open])

  const run = (a: string) => () => { setOpen(null); setRecentOpen(false); menuAction(a) }
  const item = (label: string, a: string, hint?: string, disabled = false) => (
    <button role="menuitem" disabled={disabled} onClick={run(a)}><span>{label}</span>{hint && <kbd>{hint}</kbd>}</button>
  )

  return (
    <div className="rx-filemenu" ref={root}>
      <button className="rx-btn rx-filemenu__btn" aria-haspopup="menu" aria-expanded={!!open}
        onClick={(e) => {
          const r = e.currentTarget.getBoundingClientRect()
          setOpen(open ? null : { x: r.left, y: r.bottom + 6 })
          void useDocument.getState().refreshLists()
        }}>File</button>
      {open && createPortal(
        <div ref={panel} className="rx-menu" role="menu" aria-label="File" style={{ left: open.x, top: open.y }}>
          {item("New", "new", `${MOD}N`)}
          {item("New from Template…", "templates")}
          {item("Open…", "open", `${MOD}O`)}
          <button role="menuitem" aria-haspopup="menu" aria-expanded={recentOpen} disabled={!recent.length} onClick={() => setRecentOpen(!recentOpen)}>
            <span>Open Recent</span><i aria-hidden>›</i>
          </button>
          {recentOpen && recent.slice(0, 10).map((r) => (
            <button key={r.ref} role="menuitem" className="rx-filemenu__recent" onClick={run(`recent:${r.ref}`)}><span>{r.name}</span></button>
          ))}
          <hr />
          {item("Save", "save", `${MOD}S`, !hasDiagram)}
          {item("Save As…", "saveAs", `⇧${MOD}S`, !hasDiagram)}
          {item("Save as Template…", "saveTemplate", undefined, !hasDiagram)}
          {item("Make Dev Copy…", "devCopy", undefined, !hasDiagram)}
          <hr />
          {item("Export…", "export", `⇧${MOD}E`, !hasDiagram)}
          {item("Write Design Doc…", "designDoc", undefined, !hasDiagram)}
        </div>,
        document.body,
      )}
    </div>
  )
}
