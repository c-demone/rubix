import { groupDestroy, type DestroyRow } from "../../lib/destroyList"
import type { DestroyItem } from "../../lib/events"
import "../panels.css"

interface Props {
  items: DestroyItem[]
  boxName: (id: string) => string | undefined
  /** Production: the deploy was refused; the dialog only explains. */
  refused?: boolean
  onConfirm: () => void
  onCancel: () => void
}

/**
 * A deploy can delete too: a box removed from the canvas, or a change Azure
 * can only make by replacing. The deploy stops before applying and lists
 * them here (data first); confirming deploys again with exactly this list.
 * In production nothing here can happen: the dialog says why and how.
 */
export function ConfirmDeletes({ items, boxName, refused, onConfirm, onCancel }: Props) {
  const deleted = items.filter((i) => !i.replace)
  const replaced = items.filter((i) => i.replace)
  const n = items.length
  return (
    <div className="rx-modal" role="alertdialog" aria-modal="true" aria-label={refused ? "Deploy refused" : "Confirm deletes"}>
      <div className="rx-modal__card rx-confirm rx-destroy">
        <header><h2>{refused ? "Production can't delete or replace" : `This deploy removes ${n} resource${n === 1 ? "" : "s"}`}</h2></header>
        {refused
          ? <p>This diagram is production: its resource groups are locked against deletion, so nothing was changed. To make this change, take the diagram out of production and deploy (that removes the locks), deploy this change, then put it back in production.</p>
          : <p>Nothing has been applied yet. Check what goes before deploying.</p>}
        <div className="rx-destroy__list">
          {deleted.length > 0 && <Part title="Deleted" items={deleted} boxName={boxName} />}
          {replaced.length > 0 && <Part title="Replaced: deleted, then created again" items={replaced} boxName={boxName} />}
        </div>
        <footer>
          {refused
            ? <button className="rx-btn" autoFocus onClick={onCancel}>Close</button>
            : <>
              <button className="rx-btn" autoFocus onClick={onCancel}>Cancel</button>
              <button className="rx-btn destroy" onClick={onConfirm}>Deploy and remove {n}</button>
            </>}
        </footer>
      </div>
    </div>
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
