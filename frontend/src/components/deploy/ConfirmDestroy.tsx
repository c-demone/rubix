import { useState } from "react"
import { groupDestroy } from "../../lib/destroyList"
import type { DestroyItem } from "../../lib/events"
import { Modal } from "../shell/Modal"
import "../panels.css"

interface Props {
  /** The diagram's name: what the user must type. */
  name: string
  /** What Destroy would remove, from the preview. */
  items: DestroyItem[]
  boxName: (id: string) => string | undefined
  onConfirm: () => void
  onCancel: () => void
}

/**
 * Destroy is irreversible. The preview's list shows exactly what goes (what
 * holds data first), and the user types the diagram's name to go ahead. The
 * name differs per diagram, unlike the subscription, and can't be pasted.
 */
export function ConfirmDestroy({ name, items, boxName, onConfirm, onCancel }: Props) {
  const [v, setV] = useState("")
  const [pasted, setPasted] = useState(false)
  const ok = v === name
  if (items.length === 0) {
    return (
      <Modal role="alertdialog" aria-label="Nothing to destroy" onClose={onCancel}>
        <div className="rx-modal__card rx-confirm">
          <header><h2>Nothing to destroy</h2></header>
          <p>Nothing from <b>{name}</b> is deployed with this connection, so Destroy has nothing to remove.</p>
          <footer><button className="rx-btn" autoFocus onClick={onCancel}>Close</button></footer>
        </div>
      </Modal>
    )
  }
  const { data, rest } = groupDestroy(items, boxName)
  return (
    <Modal role="alertdialog" aria-label="Confirm destroy" onClose={onCancel}>
      <div className="rx-modal__card rx-confirm rx-destroy">
        <header><h2>Destroy {items.length} resource{items.length === 1 ? "" : "s"}?</h2></header>
        <p>This deletes everything below from Azure. It can't be undone.</p>
        <div className="rx-destroy__list">
          {data.length > 0 && (
            <section className="rx-destroy__data">
              <h3>Holds data: deleted for good</h3>
              <ul>{data.map((r) => (
                <li key={r.addr} title={r.addr}>{r.label}{r.parts && <small className="dim"> and {r.parts} part{r.parts === 1 ? "" : "s"}</small>}</li>
              ))}</ul>
            </section>
          )}
          {rest.map((g) => (
            <section key={g.title}>
              <h3>{g.title} <small>{g.rows.length}</small></h3>
              <ul>{g.rows.map((r) => (
                <li key={r.addr} title={r.addr}>{r.label}{r.parts && <small className="dim"> and {r.parts} part{r.parts === 1 ? "" : "s"}</small>}</li>
              ))}</ul>
            </section>
          ))}
        </div>
        <label className="rx-destroy__confirm">
          <span>To confirm, type the diagram's name: <b>{name}</b></span>
          <input autoFocus value={v} spellCheck={false} autoComplete="off" aria-label="Diagram name"
            onChange={(e) => { setV(e.target.value); setPasted(false) }}
            onPaste={(e) => { e.preventDefault(); setPasted(true) }} onDrop={(e) => e.preventDefault()}
            onKeyDown={(e) => { if (e.key === "Enter" && ok) onConfirm() }} />
          {pasted && <small className="dim">Type it rather than pasting, so it's a deliberate step.</small>}
        </label>
        <footer>
          <button className="rx-btn" onClick={onCancel}>Cancel</button>
          <button className="rx-btn destroy" disabled={!ok} onClick={onConfirm}>Destroy</button>
        </footer>
      </div>
    </Modal>
  )
}
