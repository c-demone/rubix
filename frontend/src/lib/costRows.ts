import { KIND_BY_TYPE, KIND_CATEGORY, type Category, type IconKind } from "../components/canvas/iconKinds"
import type { Diagram } from "../types/ir"
import type { CostEstimate, CostLine, SpendReport } from "./api"

/** One line of the Costs page's table: a box, its estimate and what Azure billed. */
export interface CostRow {
  id: string
  name: string
  kind?: IconKind
  detail?: string
  /** Undefined when it's not on the canvas any more. */
  estimate?: CostLine
  /** Undefined when Azure billed nothing. */
  actual?: number
}

/**
 * Boxes that cost something, estimated or billed, dearest first. Free ones are
 * left out unless Azure charged for them after all.
 */
export function costRows(d: Diagram, e: CostEstimate | null, s: SpendReport | undefined): CostRow[] {
  const kinds = new Map(d.resources.map((r) => [r.id, KIND_BY_TYPE[r.type]]))
  const billed = new Map((s?.lines ?? []).map((l) => [l.resource, l]))
  const rows: CostRow[] = []
  for (const l of e?.lines ?? []) {
    const actual = billed.get(l.resource)?.this_month
    billed.delete(l.resource)
    if (l.kind === "free" && !actual) continue
    rows.push({ id: l.resource, name: l.name, kind: kinds.get(l.resource), detail: l.detail || l.note, estimate: l, actual })
  }
  for (const l of billed.values()) {
    if (l.this_month) rows.push({ id: l.resource, name: l.name, kind: kinds.get(l.resource), detail: kinds.has(l.resource) ? undefined : "No longer on the diagram", actual: l.this_month })
  }
  const size = (r: CostRow) => Math.max(r.estimate?.monthly ?? 0, r.actual ?? 0)
  return rows.sort((a, b) => size(b) - size(a) || a.name.localeCompare(b.name))
}

/** The estimate by category (Compute, Networking, …), largest first. */
export function costByCategory(d: Diagram, e: CostEstimate | null): { category: Category; monthly: number; share: number }[] {
  const sums = new Map<Category, number>()
  const types = new Map(d.resources.map((r) => [r.id, r.type]))
  for (const l of e?.lines ?? []) {
    const type = types.get(l.resource)
    const kind = type && KIND_BY_TYPE[type]
    if (kind && l.monthly > 0) sums.set(KIND_CATEGORY[kind], (sums.get(KIND_CATEGORY[kind]) ?? 0) + l.monthly)
  }
  const total = [...sums.values()].reduce((a, b) => a + b, 0)
  return [...sums].map(([category, monthly]) => ({ category, monthly, share: monthly / total })).sort((a, b) => b.monthly - a.monthly)
}
