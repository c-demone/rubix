import { create } from "zustand"
import type { Finding, Severity } from "../lib/api"

interface ReviewState {
  /** Findings for the current diagram; null until rubixd has answered. */
  findings: Finding[] | null
  counts: Record<Severity, number>
  /** The Review panel is showing (it takes the inspector's place). */
  open: boolean
  /** Shown at the top of the panel, e.g. why Deploy didn't start. */
  notice: string | null
  /** A request to zoom the canvas to a box; n changes on every request. */
  focus: { id: string; n: number } | null
  setReport: (findings: Finding[] | null, counts?: Record<Severity, number>) => void
  setOpen: (open: boolean, notice?: string | null) => void
  focusOn: (id: string) => void
}

const none = { error: 0, warning: 0, info: 0 }

export const useReview = create<ReviewState>()((set) => ({
  findings: null,
  counts: none,
  open: false,
  notice: null,
  focus: null,
  setReport: (findings, counts) => set({ findings, counts: counts ?? none }),
  setOpen: (open, notice = null) => set({ open, notice }),
  focusOn: (id) => set((s) => ({ focus: { id, n: (s.focus?.n ?? 0) + 1 } })),
}))

const order: Severity[] = ["error", "warning", "info"]

/** The most severe finding on each resource, for the markers on the boxes. */
export function worstByResource(findings: Finding[] | null): Map<string, Severity> {
  const m = new Map<string, Severity>()
  for (const f of findings ?? []) {
    if (!f.resource) continue
    const cur = m.get(f.resource)
    if (!cur || order.indexOf(f.severity) < order.indexOf(cur)) m.set(f.resource, f.severity)
  }
  return m
}
