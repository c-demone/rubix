import type { RunRecord } from "./api"

/** How a run reads on the Deployments page. */
export function runLabel(r: RunRecord): string {
  switch (r.action) {
    case "plan": return "Plan"
    case "apply": return r.change_window ? "Deploy (change window)" : "Deploy"
    case "destroy_preview": return "Destroy preview"
    case "destroy": return "Destroy"
  }
}

/** done, failed, cancelled, or waiting (a deploy that stopped for its deletes to be reviewed). */
export function runOutcome(r: RunRecord): { text: string; tone: "ok" | "err" | "warn" | "dim" } {
  if (r.waiting) return { text: "Waiting for review", tone: "warn" }
  if (r.status === "cancelled") return { text: "Cancelled", tone: "dim" }
  if (r.status === "failed") return { text: "Failed", tone: "err" }
  return { text: "Done", tone: "ok" }
}

/** "+3 ~1 −2", or "no changes"; nothing for a destroy preview. */
export function runChanges(r: RunRecord): string {
  if (r.action === "destroy_preview") return ""
  if (!r.add && !r.change && !r.remove) return r.status === "done" ? "no changes" : ""
  return [r.add && `+${r.add}`, r.change && `~${r.change}`, r.remove && `−${r.remove}`].filter(Boolean).join(" ")
}

/** Runs grouped by day (local), newest first. */
export function byDay(runs: RunRecord[]): [string, RunRecord[]][] {
  const out: [string, RunRecord[]][] = []
  for (const r of runs) {
    const day = new Date(r.started).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric", year: "numeric" })
    const last = out[out.length - 1]
    if (last && last[0] === day) last[1].push(r)
    else out.push([day, [r]])
  }
  return out
}
