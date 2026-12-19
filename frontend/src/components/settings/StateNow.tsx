import { useCallback, useEffect, useState } from "react"
import { getBackend, getStateInfo, restoreState, unlockState, type StateInfo } from "../../lib/api"
import { useDiagramConnection } from "../../state/connections"
import { useDiagram } from "../../state/diagram"

const when = (s?: string) => (s ? new Date(s).toLocaleString() : "")

/**
 * The open diagram's state as it is now: where, its kept versions (Restore),
 * and a lock left behind (Force unlock). Both ask for the diagram's name.
 */
export function StateNow() {
  const conn = useDiagramConnection()
  const name = useDiagram((s) => s.diagram?.metadata.name ?? "")
  const [info, setInfo] = useState<StateInfo | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [done, setDone] = useState<string | null>(null)
  const [pick, setPick] = useState<string | null>(null) // version id, or "unlock"
  const [typed, setTyped] = useState("")

  const [tick, setTick] = useState(0)
  const load = useCallback(() => setTick((n) => n + 1), [])
  useEffect(() => {
    const d = useDiagram.getState().snapshot()
    if (!d || !conn) return
    let live = true
    void (async () => {
      try {
        const got = await getStateInfo(await getBackend(), d, conn.id)
        if (live) { setInfo(got); setError(null) }
      } catch (e) {
        if (live) setError((e as Error).message)
      }
    })()
    return () => { live = false }
  }, [conn, tick])

  if (!conn) return <p className="dim">Choose a connection for this diagram to see its state.</p>

  const confirm = async () => {
    const d = useDiagram.getState().snapshot()
    if (!d || !pick) return
    try {
      const b = await getBackend()
      if (pick === "unlock") {
        await unlockState(b, d, conn.id, typed)
        setDone("Lock released.")
      } else {
        const { serial } = await restoreState(b, d, conn.id, pick, typed)
        setDone(`Restored as serial ${serial}. Run Plan to see how it differs from what's in Azure.`)
      }
      setPick(null)
      setTyped("")
      load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  return (
    <>
      <h3>State now</h3>
      {error && <p className="rx-warn">{error}</p>}
      {done && <p>✓ {done}</p>}
      {info && (
        <>
          <p className="dim">{info.where} · <code>{info.key}</code></p>
          {info.locked && (
            <p className="rx-warn">
              Locked by {info.lock?.Who || "someone"}{info.lock?.Created ? ` since ${when(info.lock.Created)}` : ""}.{" "}
              <button className="rx-btn" onClick={() => { setPick("unlock"); setTyped(""); setDone(null) }}>Force unlock…</button>
            </p>
          )}
          {info.versions.length === 0 ? <p className="dim">Nothing deployed with this connection yet.</p> : (
            <table className="rx-table">
              <thead><tr><th>Written</th><th>By</th><th>Serial</th><th /></tr></thead>
              <tbody>
                {info.versions.map((v) => (
                  <tr key={v.id}>
                    <td>{when(v.written_at)}</td>
                    <td>{v.written_by || "—"}</td>
                    <td>{v.serial}</td>
                    <td>{v.current ? <span className="dim">current</span>
                      : <button className="rx-btn" onClick={() => { setPick(v.id); setTyped(""); setDone(null) }}>Restore…</button>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </>
      )}
      {pick && (
        <div className="rx-confirm">
          <p>{pick === "unlock"
            ? "Only force a lock open when no run is going anywhere: a run still going would carry on unlocked."
            : "This makes the chosen version the current state. The state it replaces stays in the list, so you can undo it."}</p>
          <label className="rx-field">Type <b>{name}</b> to confirm
            <input value={typed} onChange={(e) => setTyped(e.target.value)} autoFocus />
          </label>
          <button className="rx-btn" disabled={typed !== name} onClick={() => void confirm()}>{pick === "unlock" ? "Force unlock" : "Restore"}</button>{" "}
          <button className="rx-btn" onClick={() => setPick(null)}>Cancel</button>
        </div>
      )}
    </>
  )
}
