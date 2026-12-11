import { useEffect, useState } from "react"
import { getBackend, getDeployedVersion, getDeployedVersions, type DeployedVersion } from "../../lib/api"
import { rolledBack } from "../../lib/rollback"
import { useDiagram } from "../../state/diagram"

/**
 * The dock's Versions tab: the designs of the open diagram's last successful
 * deploys (kept by rubixd as .rbx files), newest first. Rolling back makes the
 * diagram match one, as an undoable edit; Deploy then applies it (through a
 * change window when it deletes or replaces anything).
 */
export function VersionsTab({ ended }: { ended: boolean }) {
  const id = useDiagram((s) => s.diagram?.metadata.id)
  const [list, setList] = useState<DeployedVersion[] | "error" | undefined>()
  const [done, setDone] = useState<number>()
  const [busy, setBusy] = useState<number>()

  useEffect(() => {
    if (!id) return
    let live = true
    void (async () => {
      try {
        const l = await getDeployedVersions(await getBackend(), id)
        if (live) setList(l)
      } catch {
        if (live) setList("error")
      }
    })()
    return () => { live = false }
  }, [id, ended])

  const rollBack = async (v: DeployedVersion) => {
    if (!id) return
    setBusy(v.number)
    try {
      const old = await getDeployedVersion(await getBackend(), id, v.number)
      useDiagram.getState().edit(`Roll back to deployed version ${v.number}`, (d) => rolledBack(d, old))
      setDone(v.number)
    } catch {
      setList("error")
    } finally {
      setBusy(undefined)
    }
  }

  if (list === undefined) return <div className="rx-log dim">Loading…</div>
  if (list === "error") return <div className="rx-log dim">Couldn't read the deployed versions: is rubixd running?</div>
  if (!list.length) return <div className="rx-log dim">No deployed versions yet. Each successful deploy that changes the design is kept here for rollback.</div>
  return (
    <div className="rx-log rx-versions">
      {done !== undefined && (
        <p className="rx-versions__done">The diagram now matches version {done} (undo to go back). Plan to check it, then Deploy to apply it.</p>
      )}
      <ol>
        {list.map((v, i) => (
          <li key={v.number}>
            <b>v{v.number}</b>
            <span>{new Date(v.time).toLocaleString()}</span>
            <span className="dim">{[v.principal, v.environment, v.change_window && "change window", i === 0 && "deployed now"].filter(Boolean).join(" · ")}</span>
            <small className="dim" title={v.file}>{v.file}</small>
            {i > 0 && <button className="rx-btn" disabled={busy !== undefined} onClick={() => rollBack(v)}>{busy === v.number ? "…" : "Roll back to this"}</button>}
          </li>
        ))}
      </ol>
    </div>
  )
}
