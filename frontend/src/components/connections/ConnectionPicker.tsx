import { STATUS_LABEL, useConnections } from "../../state/connections"
import "../../pages/connections.css"

/**
 * Top-bar picker for the connection Plan/Deploy/Destroy use, with its status
 * dot and a link to the Connections page.
 */
export function ConnectionPicker({ onManage }: { onManage: () => void }) {
  const { list, selected, status, select } = useConnections()
  const s = status[selected]
  const { text, tone } = STATUS_LABEL[s?.state ?? "unknown"]

  if (!list.length) {
    return (
      <button className="rx-status warn" onClick={onManage} title="Add a connection to plan and deploy for real">
        <i />no connection · add one
      </button>
    )
  }
  return (
    <span className="rx-connpick">
      <label className={`rx-status ${tone === "ok" ? "" : tone}`} title={s?.identity?.principal ? `${text} as ${s.identity.principal}` : text}><i />
        <select value={selected} onChange={(e) => select(e.target.value)} aria-label="Connection">
          {list.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
        </select>
      </label>
      <button className="rx-iconbtn" onClick={onManage} aria-label="Manage connections" title="Manage connections">
        <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M9 15l6-6M10 6l1-1a4 4 0 0 1 6 6l-1 1M14 18l-1 1a4 4 0 0 1-6-6l1-1" /></svg>
      </button>
    </span>
  )
}
