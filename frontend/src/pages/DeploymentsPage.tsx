import { useEffect, useState } from "react"
import { getBackend, getRunHistory, getRunRecord, type RunRecord } from "../lib/api"
import type { DeployEvent } from "../lib/events"
import { byDay, runChanges, runLabel, runOutcome } from "../lib/runs"
import { useDeploy } from "../state/deploy"
import "./deployments.css"

/**
 * Every plan, deploy and destroy, newest first, for the open diagram or all
 * of them. Pick one to see its log and what changed. rubixd keeps the record
 * of every run and the full log of the newest 200.
 */
export function DeploymentsPage({ diagramId, diagramName }: { diagramId?: string; diagramName?: string }) {
  const [scope, setScope] = useState<"this" | "all">(diagramId ? "this" : "all")
  const [runs, setRuns] = useState<RunRecord[] | "error" | undefined>()
  const [open, setOpen] = useState<string>()
  const ended = useDeploy((s) => s.ended)
  const forId = scope === "this" ? diagramId : undefined

  useEffect(() => {
    let live = true
    void (async () => {
      try {
        const l = await getRunHistory(await getBackend(), forId)
        if (live) setRuns(l)
      } catch {
        if (live) setRuns("error")
      }
    })()
    return () => { live = false }
  }, [forId, ended])

  return (
    <div className="rx-runs">
      <header className="rx-runs__head">
        <h1>Deployments</h1>
        <div className="rx-seg" role="radiogroup" aria-label="Which runs">
          <button role="radio" aria-checked={scope === "this"} className={scope === "this" ? "on" : ""} disabled={!diagramId} onClick={() => setScope("this")}>
            {diagramName ? `This diagram (${diagramName})` : "This diagram"}
          </button>
          <button role="radio" aria-checked={scope === "all"} className={scope === "all" ? "on" : ""} onClick={() => setScope("all")}>All diagrams</button>
        </div>
      </header>
      {runs === undefined && <p className="dim">Loading…</p>}
      {runs === "error" && <p className="dim">Couldn't read the run history: is rubixd running?</p>}
      {Array.isArray(runs) && !runs.length && <p className="dim">No runs yet. Every Plan, Deploy and Destroy is listed here once it finishes.</p>}
      {Array.isArray(runs) && byDay(runs).map(([day, rs]) => (
        <section key={day}>
          <h2>{day}</h2>
          <ul className="rx-runs__list">
            {rs.map((r) => {
              const o = runOutcome(r)
              return (
                <li key={r.id} className={open === r.id ? "open" : ""}>
                  <button className="rx-runs__row" onClick={() => setOpen(open === r.id ? undefined : r.id)} aria-expanded={open === r.id}>
                    <span className="time">{new Date(r.started).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}</span>
                    <span className="what"><b>{runLabel(r)}</b> {scope === "all" && <span className="dim">{r.diagram_name}</span>}</span>
                    {r.environment === "production" ? <span className="env prod">Production</span> : <span />}
                    <span className={`outcome ${o.tone}`}><i />{o.text}</span>
                    <span className="changes">{runChanges(r)}</span>
                    <span className="ver">{r.version ? `v${r.version}` : ""}</span>
                    <span className="who dim" title={r.subscription}>{r.principal ?? ""}</span>
                  </button>
                  {open === r.id && <RunDetail run={r} />}
                </li>
              )
            })}
          </ul>
        </section>
      ))}
    </div>
  )
}

/** One run's log and resource changes. */
function RunDetail({ run }: { run: RunRecord }) {
  const [events, setEvents] = useState<DeployEvent[] | string>()
  useEffect(() => {
    let live = true
    void (async () => {
      try {
        const e = await getRunRecord(await getBackend(), run.id)
        if (live) setEvents(e)
      } catch (err) {
        if (live) setEvents(err instanceof Error ? err.message : String(err))
      }
    })()
    return () => { live = false }
  }, [run.id])

  const took = Math.max(0, Math.round((Date.parse(run.ended) - Date.parse(run.started)) / 1000))
  const resources = Array.isArray(events) ? latestByAddr(events) : []
  return (
    <div className="rx-runs__detail">
      <dl>
        <dt>Subscription</dt><dd>{run.subscription || "—"}</dd>
        <dt>Signed in as</dt><dd>{run.principal || "—"}</dd>
        <dt>Took</dt><dd>{took < 90 ? `${took} s` : `${Math.round(took / 60)} min`}</dd>
        {run.error && <><dt>Error</dt><dd className="err">{run.error}</dd></>}
      </dl>
      {typeof events === "string" && <p className="dim">{events}</p>}
      {resources.length > 0 && (
        <>
          <h3>Resources</h3>
          <ul className="rx-runs__res">
            {resources.map((e) => <li key={e.addr}><code>{e.addr}</code> <span className="dim">{e.action}</span> <span className={`st ${e.status}`}>{e.status}</span></li>)}
          </ul>
        </>
      )}
      {Array.isArray(events) && (
        <>
          <h3>Log</h3>
          <pre className="rx-runs__log">{events.filter((e) => e.kind === "log").map((e) => `${e.level === "info" ? "" : `[${e.level}] `}${e.message}`).join("\n") || "No log lines."}</pre>
        </>
      )}
    </div>
  )
}

/** The last event per Terraform address. */
function latestByAddr(evs: DeployEvent[]): DeployEvent[] {
  const m = new Map<string, DeployEvent>()
  for (const e of evs) if (e.kind === "resource" && e.addr) m.set(e.addr, e)
  return [...m.values()]
}
