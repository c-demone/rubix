import { useEffect, useMemo, useRef, useState } from "react"
import { planCounts, progressNote, runTitle } from "../../lib/runText"
import { stepsFor, useDeploy } from "../../state/deploy"
import { useEngine } from "../../state/engine"
import type { Target } from "../../types/ir"
import { VersionsTab } from "./VersionsTab"
import { TerminalTab } from "./TerminalTab"
import { useTerminal } from "../../state/terminal"
import "./dock.css"

type Tab = "log" | "plan" | "outputs" | "errors" | "versions" | "terminal"

function clock(ms: number) {
  const s = Math.max(0, Math.floor(ms / 1000))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`
}

function useElapsed(startedAt: number | undefined, running: boolean) {
  const [now, setNow] = useState(0)
  useEffect(() => {
    if (!running) return
    const t = setInterval(() => setNow(Date.now()), 500)
    return () => clearInterval(t)
  }, [running])
  return startedAt && now > startedAt ? now - startedAt : 0
}

interface Props {
  target?: Target
  estimatedMonthly?: string
  onCancel: () => void
  /** Deploy again after a failed deploy (a change window opens if it still deletes). */
  onRetry: () => void
}

/**
 * The deploy dock: a step list, overall progress, and a log, pinned under the
 * canvas. Resource state is not shown here; it lights up the canvas nodes.
 */
export function DeployDock({ target, estimatedMonthly, onCancel, onRetry }: Props) {
  const s = useDeploy()
  const engine = useEngine((e) => e.status?.label)
  const [tab, setTab] = useState<Tab>(() => (useTerminal.getState().opening ? "terminal" : "log"))
  // Opening a terminal shows its tab.
  useEffect(() => useTerminal.subscribe((t, prev) => { if (t.opening && !prev.opening) setTab("terminal") }), [])
  const [follow, setFollow] = useState(true)
  const logRef = useRef<HTMLDivElement>(null)
  const elapsed = useElapsed(s.startedAt, s.active)

  const steps = stepsFor(s.action, s.steps, engine)
  const finished = steps.filter((x) => s.steps[x.id]?.status === "done").length
  const errors = useMemo(() => s.logs.filter((l) => l.level === "error"), [s.logs])
  const pct = s.total > 0 ? Math.round((s.done / s.total) * 100) : 0
  const running = Object.values(s.resources).filter((r) => r.status === "running").length

  useEffect(() => {
    if (follow && logRef.current) logRef.current.scrollTop = logRef.current.scrollHeight
  }, [s.logs.length, follow, tab])

  if (!s.open) return null

  // The run's steps and progress: not when there was no run (the dock opened for a
  // terminal), nor beside a terminal unless something is running.
  const showRun = s.startedAt !== undefined && (tab !== "terminal" || s.active)
  const title = runTitle(s.action)
  const state = s.error ? "failed" : s.ended ? "done" : "running"

  return (
    <section className={"rx-dock" + (showRun ? "" : " no-run")} aria-label={showRun ? "Deploy progress" : "Dock"}>
      {showRun && <aside className="rx-dock__steps">
        <h4>{title} · {Math.min(finished + (s.active ? 1 : 0), steps.length)} of {steps.length}</h4>
        <ol>
          {steps.map((st) => {
            const x = s.steps[st.id]
            const status = x?.status ?? "pending"
            return (
              <li key={st.id} className={`is-${status}`}>
                <span className="rx-dot" aria-hidden>{status === "done" ? "✓" : status === "failed" ? "✕" : ""}</span>
                <span className="rx-step__label">{st.label}</span>
                <i>{status === "done" && x?.seconds !== undefined ? `${x.seconds < 10 ? x.seconds.toFixed(1) : Math.round(x.seconds)}s` : status === "running" ? "…" : ""}</i>
              </li>
            )
          })}
        </ol>
        {target && (
          <div className="rx-dock__target">
            <h4>Target</h4>
            {target.tenant && <div title={target.tenant}><span>tenant</span> {short(target.tenant)}</div>}
            {target.scope && <div title={target.scope}><span>scope</span> {short(target.scope)}</div>}
          </div>
        )}
        {estimatedMonthly && (
          <div className="rx-dock__cost">
            <h4>Cost</h4>
            <b>{estimatedMonthly}</b> <small>/mo est.</small>
          </div>
        )}
      </aside>}

      <div className="rx-dock__main">
        <div className="rx-dock__tabs" role="tablist">
          {(["log", "plan", "outputs", "errors", "versions", "terminal"] as Tab[]).map((t) => (
            <button key={t} role="tab" aria-selected={tab === t} className={tab === t ? "on" : ""} onClick={() => setTab(t)}>
              {t === "plan" ? "Plan diff" : t[0].toUpperCase() + t.slice(1)}
              {t === "errors" && <span className={errors.length ? "bad" : ""}> {errors.length}</span>}
            </button>
          ))}
          {showRun && <span className="rx-dock__elapsed">elapsed {clock(elapsed)}</span>}
          <button className="rx-dock__hide" onClick={() => s.setMinimized(true)} aria-label="Hide dock">▾ Hide</button>
          {s.active ? (
            <button className="rx-dock__cancel" onClick={onCancel}>Cancel</button>
          ) : (
            <button className="rx-dock__close" onClick={() => useDeploy.getState().toggle(false)} aria-label="Close dock">✕</button>
          )}
        </div>

        {showRun && <>
        <div className="rx-dock__progress">
          <span>
            {state === "failed" ? <b className="bad">● Failed</b>
              : state === "done" ? <b className="ok">● Finished</b>
              : <><b className="run">●</b> {s.total ? `Working on ${running || 1} of ${s.total} resources` : "Preparing…"}</>}
          </span>
          <span className="dim">{progressNote(s.action, s.done, s.total, planCounts(s.resources, s.summary))}</span>
        </div>
        {state === "failed" && s.action === "apply" && (
          <div className="rx-dock__failed" role="alert">
            <span>The deploy stopped partway: what finished stays, the rest didn't happen. Retry, or roll back to a deployed version.</span>
            <button className="rx-btn" onClick={onRetry}>Retry</button>
            <button className="rx-btn" onClick={() => setTab("versions")}>Roll back…</button>
          </div>
        )}
        <div className="rx-bar" role="progressbar" aria-label={`${title} progress`} aria-valuenow={pct} aria-valuemin={0} aria-valuemax={100}>
          <i className={state} style={{ width: `${s.ended && !s.error ? 100 : pct}%` }} />
        </div>
        </>}

        {tab === "log" && (
          <div className="rx-log" ref={logRef} onScroll={(e) => {
            const el = e.currentTarget
            setFollow(el.scrollTop + el.clientHeight >= el.scrollHeight - 24)
          }}>
            {s.logs.map((l) => (
              <div key={l.seq} className={`l-${l.level}`}>
                <time>{new Date(l.time).toLocaleTimeString([], { hour12: false })}</time> {colorize(l.message)}
              </div>
            ))}
            {!s.logs.length && <div className="dim">{s.startedAt === undefined ? "Nothing has run yet. Plan or Deploy shows its log here." : "Waiting for output…"}</div>}
          </div>
        )}

        {tab === "plan" && (
          <div className="rx-log">
            {s.summary ? (
              <div className="rx-sum">
                <div className="add"><b>{s.summary.add}</b> to add</div>
                <div className="chg"><b>{s.summary.change}</b> to change</div>
                <div className="rem"><b>{s.summary.remove}</b> to destroy</div>
              </div>
            ) : <div className="dim">No plan yet.</div>}
            {Object.values(s.resources).map((r) => (
              <div key={r.addr}>
                <span className={`rx-act a-${r.action}`}>{r.action === "create" ? "+" : r.action === "delete" ? "−" : "~"}</span> {r.addr}
              </div>
            ))}
          </div>
        )}

        {tab === "outputs" && (
          <div className="rx-log">
            {s.outputs ? Object.entries(s.outputs).map(([k, v]) => <div key={k}><span className="dim">{k} =</span> {JSON.stringify(v)}</div>)
              : <div className="dim">Outputs appear after a successful apply.</div>}
          </div>
        )}

        {tab === "versions" && <VersionsTab ended={s.ended} />}
        {tab === "terminal" && <TerminalTab />}

        {tab === "errors" && (
          <div className="rx-log">
            {errors.length ? errors.map((l) => <div key={l.seq} className="l-error">{l.message}</div>) : <div className="dim">No errors.</div>}
          </div>
        )}
      </div>
    </section>
  )
}

const short = (v: string) => (v.length > 20 ? `${v.slice(0, 8)}…${v.slice(-6)}` : v)

/** Colour the Terraform address at the start of a line. */
function colorize(msg: string) {
  const m = /^((?:azurerm|aws|google)_\w+\.\w+)(.*)$/.exec(msg)
  if (!m) return msg
  return <><span className="addr">{m[1]}</span>{m[2]}</>
}
