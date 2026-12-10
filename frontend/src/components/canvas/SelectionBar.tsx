import { useDiagram } from "../../state/diagram"
import { useSchema } from "../../state/schema"
import { moveOptions } from "../../lib/ops"
import "./grants.css"

/**
 * With several boxes selected: how many, and what can be done with them all.
 * Floats over the canvas instead of opening the inspector, so the canvas
 * doesn't shift while you select.
 */
export function SelectionBar() {
  const ids = useDiagram((s) => s.nodes.filter((n) => n.selected).map((n) => n.id).join(","))
  const { diagram, removeMany, duplicateMany, moveManyTo, clearSelection } = useDiagram()
  const schema = useSchema((s) => s.schema)
  const sel = ids ? ids.split(",") : []
  if (sel.length < 2 || !diagram) return null
  // Places every selected box could move to (each has to allow it).
  const targets = schema ? sel.map((id) => moveOptions(diagram, id, schema)).reduce((a, b) => a.filter((x) => b.some((y) => y.id === x.id))) : []
  return (
    <div className="rx-selbar" role="toolbar" aria-label={`${sel.length} selected`}>
      <b>{sel.length} selected</b>
      {targets.length > 0 && (
        <select aria-label="Move to" value="" onChange={(e) => e.target.value && moveManyTo(sel, e.target.value)}>
          <option value="">Move to…</option>
          {targets.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
        </select>
      )}
      <button onClick={() => duplicateMany(sel)}>Duplicate</button>
      <button className="danger" onClick={() => { if (window.confirm(`Delete ${sel.length} items, and everything inside them?`)) removeMany(sel) }}>Delete</button>
      <button className="rx-x" aria-label="Clear selection" onClick={clearSelection}>✕</button>
    </div>
  )
}
