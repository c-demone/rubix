import { useEffect, useMemo, useRef, useState } from "react"
import type { TypeInfo } from "../../lib/api"
import { useDiagram } from "../../state/diagram"
import { useSchema } from "../../state/schema"
import { useToolbox } from "../../state/toolbox"
import { KIND_BY_TYPE } from "../canvas/iconKinds"
import { ResourceIcon } from "../canvas/ResourceIcon"
import { BLURB, CATEGORY_ORDER, DRAG_MIME, placementHint } from "../../lib/toolbox"
import "./toolbox.css"

/**
 * Toolbox: a panel left of the canvas listing every resource type by
 * category, with search. Drag an item onto the canvas, or click it (or press
 * Enter) to add it to the selected container, or the first one it fits in.
 */
export function Toolbox() {
  const { open, setOpen, setDragging, say } = useToolbox()
  const { schema } = useSchema()
  const [q, setQ] = useState("")
  const search = useRef<HTMLInputElement>(null)

  useEffect(() => { if (open) search.current?.focus() }, [open])

  const groups = useMemo(() => {
    const needle = q.trim().toLowerCase()
    const match = (t: TypeInfo) => !needle || [t.label, t.category, t.type, BLURB[t.type] ?? ""].some((s) => s.toLowerCase().includes(needle))
    const types = (schema?.types ?? []).filter((t) => !t.off_canvas && match(t))
    return CATEGORY_ORDER.map((c) => ({ c, items: types.filter((t) => t.category === c) })).filter((g) => g.items.length)
  }, [schema, q])

  if (!open) return null

  /** Adds by click: into the selected container if it fits, else the first container that does. */
  function add(t: TypeInfo) {
    const st = useDiagram.getState()
    const d = st.diagram
    if (!d || !schema) return
    const parents = t.parents ?? []
    const sel = st.nodes.find((n) => n.selected)
    const selected = sel && d.resources.find((r) => r.id === sel.id)
    // The selected box, or the container it sits in.
    const near = [selected, selected?.container_id ? d.resources.find((r) => r.id === selected.container_id) : undefined]
    const target = near.find((r) => r && parents.includes(r.type)) ?? d.resources.find((r) => parents.includes(r.type))
    if (parents.length && !target) return say(placementHint(t))
    st.add(schema, t.type, target?.id)
  }

  const first = groups[0]?.items[0]

  return (
    <aside className="rx-toolbox" aria-label="Toolbox">
      <header>
        <b>Add resource</b>
        <span className="sp" />
        <button className="rx-x" onClick={() => setOpen(false)} aria-label="Close toolbox">✕</button>
      </header>
      <input ref={search} className="rx-toolbox__search" type="search" placeholder="Search…" value={q} onChange={(e) => setQ(e.target.value)}
        aria-label="Search resources"
        onKeyDown={(e) => {
          if (e.key === "Enter" && first) { e.preventDefault(); add(first) }
          if (e.key === "Escape") { e.stopPropagation(); if (q) setQ(""); else setOpen(false) }
        }} />
      {!schema && <p className="dim rx-toolbox__empty">The toolbox needs rubixd running.</p>}
      {schema && groups.length === 0 && <p className="dim rx-toolbox__empty">Nothing matches “{q}”.</p>}
      <div className="rx-toolbox__list">
        {groups.map(({ c, items }) => (
          <section key={c}>
            <h3>{c}</h3>
            {items.map((t) => (
              <button key={t.type} className="rx-toolbox__item" draggable title={placementHint(t) || t.label}
                onDragStart={(e) => {
                  e.dataTransfer.setData(DRAG_MIME, t.type)
                  e.dataTransfer.effectAllowed = "copy"
                  setDragging(t.type)
                }}
                onDragEnd={() => setDragging(null)}
                onClick={() => add(t)}>
                <ResourceIcon kind={KIND_BY_TYPE[t.type] ?? "rg"} size={26} />
                <span><b>{t.label}</b><small>{BLURB[t.type]}</small></span>
              </button>
            ))}
          </section>
        ))}
      </div>
      <p className="rx-toolbox__tip dim">Drag onto the canvas, or click to add to the selected container.</p>
    </aside>
  )
}
