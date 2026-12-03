import { useDeploy } from "../state/deploy"
import type { Action, DeployEvent } from "../lib/events"

/** Plays a believable deploy into the store so the UI can be built and judged
 *  without a backend. Returns a stop function. */
export function playMockRun(action: Action, nodes: { id: string; addr: string }[]): () => void {
  const t0 = Date.now()
  const timers: number[] = []
  let seq = 0
  const at = (ms: number, e: Omit<DeployEvent, "seq" | "time">) => {
    timers.push(window.setTimeout(() => useDeploy.getState().apply({ ...e, seq: ++seq, time: new Date(t0 + ms).toISOString() } as DeployEvent), ms))
  }
  const step = (ms: number, step: string, status: "running" | "done") => at(ms, { kind: "step", step, status })
  const log = (ms: number, message: string, level: "info" | "warn" | "error" = "info") => at(ms, { kind: "log", level, message })

  useDeploy.getState().begin(action)
  let t = 200
  for (const s of ["validate", "auth", "preflight", "compile", "init", "plan"]) {
    step(t, s, "running"); t += s === "init" ? 1400 : 500
    if (s === "auth") log(t - 200, "signed in as chris@corp.example (tenant 3f1c…a9d2, 8a77…41be)")
    if (s === "preflight") log(t - 200, "every VM size is offered here and the vCPU quota has room")
    if (s === "init") log(t - 900, "Initializing provider plugins… installing hashicorp/azurerm v3.100.0")
    step(t, s, "done")
  }
  nodes.forEach((n) => at(t, { kind: "resource", addr: n.addr, node_id: n.id, action: "create", status: "pending" }))
  at(t, { kind: "summary", step: "plan", add: nodes.length, change: 0, remove: 0 })
  at(t, { kind: "progress", done: 0, total: nodes.length })
  if (action === "plan") { step(t + 300, "done", "done"); at(t + 400, { kind: "end", status: "done" }); return stop }

  step(t, "apply", "running")
  nodes.forEach((n, i) => {
    const start = t + 400 + i * 900
    const dur = 1500 + (i % 3) * 1800
    at(start, { kind: "resource", addr: n.addr, node_id: n.id, action: "create", status: "running", elapsed: 0 })
    log(start, `${n.addr}: Creating...`)
    for (let e = 10; e < dur / 400; e += 10) log(start + e * 400, `${n.addr}: Still creating... [${e}s elapsed]`)
    if (i === 4) log(start + 600, "vm_worker: Standard_F16s_v2 quota 80% used in canadacentral", "warn")
    at(start + dur, { kind: "resource", addr: n.addr, node_id: n.id, action: "create", status: "done", elapsed: dur / 400 })
    log(start + dur, `${n.addr}: Creation complete after ${Math.round(dur / 400)}s`)
    at(start + dur, { kind: "progress", done: i + 1, total: nodes.length })
  })
  const end = t + 400 + nodes.length * 900 + 4000
  step(end, "apply", "done"); step(end + 100, "done", "done")
  at(end + 150, { kind: "end", status: "done" })

  function stop() { timers.forEach(clearTimeout) }
  return stop
}
