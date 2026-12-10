import type { Action } from "./events"

/** What a Plan says will happen to a resource ("create" → "will create"). */
export function planWord(action?: string): string {
  switch (action) {
    case "create": return "will create"
    case "update": return "will change"
    case "delete": return "will be destroyed"
    case "replace": return "will be replaced"
    default: return action ? `will ${action}` : "no change"
  }
}

/** Counts of what a run will do or did, by Terraform action. */
export function planCounts(resources: Record<string, { action?: string }>, summary?: { add: number; change: number; remove: number }) {
  if (summary) return summary
  const c = { add: 0, change: 0, remove: 0 }
  for (const r of Object.values(resources)) {
    if (r.action === "create") c.add++
    else if (r.action === "update") c.change++
    else if (r.action === "delete") c.remove++
    else if (r.action === "replace") { c.add++; c.remove++ }
  }
  return c
}

/**
 * The dock's progress note. A Plan creates nothing, so instead of "0/30 · 0%"
 * it says what it found: "30 to create · 0 to change · 0 to destroy".
 */
export function progressNote(action: Action, done: number, total: number, counts: { add: number; change: number; remove: number }): string {
  if (action === "plan" || action === "destroy_preview") {
    if (!total && !counts.add && !counts.change && !counts.remove) return ""
    return `${counts.add} to create · ${counts.change} to change · ${counts.remove} to destroy`
  }
  if (!total) return ""
  return `${done}/${total} · ${Math.round((done / total) * 100)}%`
}

/** The dock's title for a run. */
export const runTitle = (a: Action) =>
  a === "plan" ? "Plan" : a === "apply" ? "Apply" : a === "destroy_preview" ? "Destroy preview" : "Destroy"
