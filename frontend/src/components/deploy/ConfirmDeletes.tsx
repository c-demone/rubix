import { useState } from "react"
import { groupDestroy, type DestroyRow } from "../../lib/destroyList"
import type { DestroyItem } from "../../lib/events"
import { Modal } from "../shell/Modal"
import "../panels.css"

interface Props {
  items: DestroyItem[]
  boxName: (id: string) => string | undefined
  /** Production: a change window (type the name, release data one by one). */
  production?: boolean
  /** The diagram's name, typed to open a change window. */
  name: string
  /** release: the data-holding addresses the user agreed to lose (production only). */
  onConfirm: (release?: string[]) => void
  onCancel: () => void
}

/**
 * A deploy can delete too: a box removed from the canvas, or a change Azure
 * can only make by replacing. The deploy stops before applying and lists them
 * here (data first); confirming deploys again with exactly this list.
 *
 * Production opens a change window instead: type the diagram's name, and tick
 * each data-holding resource you agree to lose. One run then removes the
 * delete locks, applies, and puts the locks back.
 */
export function ConfirmDeletes({ items, boxName, production, name, onConfirm, onCancel }: Props) {
  const [typed, setTyped] = useState("")
  const [released, setReleased] = useState<Set<string>>(new Set())
  const deleted = items.filter((i) => !i.replace)
  const replaced = items.filter((i) => i.replace)
  const data = items.filter((i) => i.data)
  const n = items.length
  const ok = !production || (typed === name && data.every((d) => released.has(d.addr)))
  const toggle = (addr: string) => setReleased((s) => {
    const next = new Set(s)
    if (next.has(addr)) next.delete(addr); else next.add(addr)
    return next
  })

  return (
    <Modal role="alertdialog" aria-label={production ? "Change window" : "Confirm deletes"} onClose={onCancel}>
      <div className="rx-modal__card rx-confirm rx-destroy">
        <header><h2>{production ? `Change window: ${n} resource${n === 1 ? "" : "s"} removed` : `This deploy removes ${n} resource${n === 1 ? "" : "s"}`}</h2></header>
        {production
          ? <p>This diagram is production. Rubix will remove its delete locks, apply this change, and put the locks back, all in this run (even if the change fails). Nothing has been applied yet.</p>
          : <p>Nothing has been applied yet. Check what goes before deploying.</p>}
        {replaced.length > 0 && (
          <p className="rx-downtime">Each replacement is deleted before the new one is created, so it's down in between. If creating the new one fails, it stays down until you <b>Retry</b> or <b>Roll back</b> from the dock.</p>
        )}
        <div className="rx-destroy__list">
          {deleted.length > 0 && <Part title="Deleted" items={deleted} boxName={boxName} />}
          {replaced.length > 0 && <Part title="Replaced: down until recreated" items={replaced} boxName={boxName} />}
        </div>
        {production && data.length > 0 && (
          <fieldset className="rx-release">
            <legend>Holds data: tick each one you agree to lose</legend>
            {data.map((d) => (
              <label key={d.addr}>
                <input type="checkbox" checked={released.has(d.addr)} onChange={() => toggle(d.addr)} />
                <span>{(d.node_id && boxName(d.node_id)) || d.addr} <small className="dim">{d.addr}</small></span>
              </label>
            ))}
          </fieldset>
        )}
        {production && (
          <label className="rx-destroy__confirm">
            <span>To open the change window, type the diagram's name: <b>{name}</b></span>
            <input value={typed} spellCheck={false} autoComplete="off" aria-label="Diagram name"
              onChange={(e) => setTyped(e.target.value)} onPaste={(e) => e.preventDefault()} onDrop={(e) => e.preventDefault()}
              onKeyDown={(e) => { if (e.key === "Enter" && ok) onConfirm([...released]) }} />
          </label>
        )}
        <footer>
          <button className="rx-btn" autoFocus onClick={onCancel}>Cancel</button>
          <button className="rx-btn destroy" disabled={!ok} onClick={() => onConfirm(production ? [...released] : undefined)}>
            {production ? "Unlock, deploy, relock" : `Deploy and remove ${n}`}
          </button>
        </footer>
      </div>
    </Modal>
  )
}

function Part({ title, items, boxName }: { title: string; items: DestroyItem[]; boxName: Props["boxName"] }) {
  const { data, rest } = groupDestroy(items, boxName)
  const rows = (rs: DestroyRow[]) => rs.map((r) => (
    <li key={r.addr} title={r.addr}>{r.label}{r.parts && <small className="dim"> and {r.parts} part{r.parts === 1 ? "" : "s"}</small>}</li>
  ))
  return (
    <>
      {data.length > 0 && (
        <section className="rx-destroy__data">
          <h3>{title} · holds data: lost for good</h3>
          <ul>{rows(data)}</ul>
        </section>
      )}
      {rest.length > 0 && (
        <section>
          <h3>{title} <small>{rest.reduce((k, g) => k + g.rows.length, 0)}</small></h3>
          <ul>{rest.flatMap((g) => rows(g.rows))}</ul>
        </section>
      )}
    </>
  )
}
