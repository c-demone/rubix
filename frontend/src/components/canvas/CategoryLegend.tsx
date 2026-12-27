import { useState } from "react"
import { useDiagram } from "../../state/diagram"
import { useSettings } from "../../state/settings"
import { OFF_CANVAS } from "../../lib/offCanvas"
import { CATEGORY_COLOR, CATEGORY_LABEL, KIND_BY_TYPE, KIND_CATEGORY, type Category } from "./iconKinds"

/**
 * The legend for category colours: a small "Colours" chip in the canvas's
 * corner that opens the list of categories this diagram uses. Out of the
 * way by default, and gone when colours are off.
 */
export function CategoryLegend() {
  const on = useSettings((s) => s.categoryColours)
  // Select the list itself: a selector that builds a new array each time
  // never settles, and React stops with "Maximum update depth exceeded".
  const resources = useDiagram((s) => s.diagram?.resources)
  const view = useDiagram((s) => s.view)
  // Resource groups have their own colours, and aren't boxes on the network view.
  const types = resources?.filter((r) => r.type !== "management.resource_group" && (view === "groups" || !OFF_CANVAS.has(r.type))).map((r) => r.type)
  const [open, setOpen] = useState(false)
  if (!on || !types?.length) return null
  const used = new Set<Category>()
  for (const t of types) {
    const k = KIND_BY_TYPE[t]
    if (k) used.add(KIND_CATEGORY[k])
  }
  const order = (Object.keys(CATEGORY_LABEL) as Category[]).filter((c) => used.has(c))
  return (
    <div className="rx-colours nodrag nopan">
      {open && (
        <ul className="rx-colours__list" aria-label="Box colours">
          {order.map((c) => <li key={c}><i style={{ background: CATEGORY_COLOR[c] }} />{CATEGORY_LABEL[c]}</li>)}
        </ul>
      )}
      <button className="rx-colours__chip" aria-expanded={open} onClick={() => setOpen(!open)} title="What the box colours mean">
        <span className="rx-colours__dots">{order.slice(0, 4).map((c) => <i key={c} style={{ background: CATEGORY_COLOR[c] }} />)}</span>
        Colours
      </button>
    </div>
  )
}
