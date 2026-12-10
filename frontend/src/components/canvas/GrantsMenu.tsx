import { useEffect, useRef, useState } from "react"
import { useSettings, type GrantLines } from "../../state/settings"
import "./grants.css"

const OPTIONS: { value: GrantLines; label: string; hint: string }[] = [
  { value: "off", label: "Hide grant lines", hint: "Grants stay in each box's Access and Roles lists" },
  { value: "selected", label: "Selected box", hint: "Only the selected box's grants" },
  { value: "all", label: "All grants", hint: "Every role grant, on top of the diagram" },
  { value: "access", label: "Access view", hint: "Who can reach what: grants only, everything else faded" },
]

/**
 * Top bar: which role-grant lines the canvas draws. Off by default, since
 * grants are many and the canvas is busy enough; the inspector lists them.
 */
export function GrantsMenu() {
  const mode = useSettings((s) => s.grantLines)
  const set = useSettings((s) => s.setGrantLines)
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

  const on = mode !== "off"
  return (
    <div className="rx-grants" ref={root}>
      <button className={"rx-grants__btn" + (on ? " on" : "")} onClick={() => setOpen(!open)} aria-haspopup="menu" aria-expanded={open}
        title={on ? `Grant lines: ${OPTIONS.find((o) => o.value === mode)!.label.toLowerCase()}` : "Show role grant lines"}>
        <svg width="15" height="15" viewBox="0 0 24 24" aria-hidden><circle cx="8" cy="15" r="4" /><path d="M11 12l9-9M17 6l3 3M14 9l2 2" /></svg>
        Grants
      </button>
      {open && (
        <div className="rx-grants__menu" role="menu" aria-label="Role grant lines">
          {OPTIONS.map((o) => (
            <button key={o.value} role="menuitemradio" aria-checked={mode === o.value} className={mode === o.value ? "on" : ""}
              onClick={() => { set(o.value); setOpen(false) }}>
              <span className="rx-grants__dot" aria-hidden />
              <span><b>{o.label}</b><small>{o.hint}</small></span>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
