import { planCounts, progressNote, runTitle } from "../../lib/runText"
import { stepsFor, useDeploy } from "../../state/deploy"
import { useEngine } from "../../state/engine"

const R = 8
const C = 2 * Math.PI * R

/**
 * What the dock collapses to: one slim bar at the bottom of the window with a
 * progress wheel, the current step and a resource count. Click to restore.
 */
export function DockBar() {
  const s = useDeploy()
  const engine = useEngine((e) => e.status?.label)
  const steps = stepsFor(s.action, s.steps, engine)
  const title = runTitle(s.action)

  const state = s.error ? "failed" : s.ended ? "done" : "running"
  const pct = s.ended && !s.error ? 100 : s.total > 0 ? Math.round((s.done / s.total) * 100) : 0
  // No resource count yet (validate/auth/compile/init/plan): show a spinning arc.
  const indeterminate = state === "running" && s.total === 0

  const current = steps.find((x) => s.steps[x.id]?.status === "running")
    ?? [...steps].reverse().find((x) => s.steps[x.id]?.status === "done")
  const label = state === "failed" ? "Failed" : state === "done" ? "Finished" : current?.label ?? "Preparing…"

  const arc = indeterminate ? C * 0.3 : (C * pct) / 100

  return (
    <button className="rx-dockbar" onClick={() => s.setMinimized(false)} aria-label={`${title}: ${label}. Show deploy dock`}>
      <svg className={`rx-wheel ${state}${indeterminate ? " spin" : ""}`} width="20" height="20" viewBox="0 0 20 20" aria-hidden>
        <circle className="trk" cx="10" cy="10" r={R} />
        <circle className="arc" cx="10" cy="10" r={R} strokeDasharray={`${arc} ${C}`} transform="rotate(-90 10 10)" />
      </svg>
      <span className="rx-dockbar__what">{title} · {label}</span>
      {(s.total > 0 || s.action === "plan") && <span className="rx-dockbar__sub">{progressNote(s.action, s.done, s.total, planCounts(s.resources, s.summary))}</span>}
      <span className="rx-dockbar__sp" />
      <span className="rx-dockbar__open">▴ Show</span>
    </button>
  )
}
