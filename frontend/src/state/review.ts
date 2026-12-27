import { create } from "zustand"
import type { Finding, Severity } from "../lib/api"
import { useRightPanel } from "./rightPanel"

interface ReviewState {
  /** Findings for the current diagram; null until rubixd has answered. */
  findings: Finding[] | null
  counts: Record<Severity, number>
  /** Review is open as a tab of the right-hand panel (maybe behind another). */
  open: boolean
  /** Shown at the top of the panel, e.g. why Deploy didn't start. */
  notice: string | null
  /** A request to zoom the canvas to a box; n changes on every request. */
  focus: { id: string; n: number } | null
  /** Findings from POST /review (rules, exposure, validation). */
  base: Finding[] | null
  /** Findings from POST /preflight (sizes and quota in the connection's subscription). */
  preflight: Finding[]
  /** Findings about the diagram's budget, worked out in the app from the cost estimate. */
  budget: Finding[]
  setBudget: (findings: Finding[]) => void
  setReport: (findings: Finding[] | null, counts?: Record<Severity, number>) => void
  setPreflight: (findings: Finding[]) => void
  setOpen: (open: boolean, notice?: string | null) => void
  focusOn: (id: string) => void
}

const none = { error: 0, warning: 0, info: 0 }
const order: Severity[] = ["error", "warning", "info"]

/** Review's findings with preflight's added, most severe first (stable within a severity). */
export function merge(base: Finding[] | null, preflight: Finding[]): { findings: Finding[] | null; counts: Record<Severity, number> } {
  if (!base) return { findings: null, counts: none }
  const findings = [...base, ...preflight].map((f, i) => ({ f, i }))
    .sort((a, b) => order.indexOf(a.f.severity) - order.indexOf(b.f.severity) || a.i - b.i).map((x) => x.f)
  const counts = { ...none }
  for (const f of findings) counts[f.severity]++
  return { findings, counts }
}

export const useReview = create<ReviewState>()((set) => ({
  findings: null,
  counts: none,
  base: null,
  preflight: [],
  open: false,
  notice: null,
  focus: null,
  budget: [],
  setReport: (findings) => set((s) => ({ base: findings, ...merge(findings, [...s.preflight, ...s.budget]) })),
  setPreflight: (preflight) => set((s) => ({ preflight, ...merge(s.base, [...preflight, ...s.budget]) })),
  setBudget: (budget) => set((s) => (JSON.stringify(budget) === JSON.stringify(s.budget) ? s : { budget, ...merge(s.base, [...s.preflight, ...budget]) })),
  setOpen: (open, notice = null) => {
    if (open) useRightPanel.getState().bring("review")
    set({ open, notice })
  },
  focusOn: (id) => set((s) => ({ focus: { id, n: (s.focus?.n ?? 0) + 1 } })),
}))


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
