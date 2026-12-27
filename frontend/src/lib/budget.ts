import type { CostEstimate, Finding } from "./api"
import { formatAmount, USD_TO_CAD } from "./money"
import type { Budget } from "../types/ir"

/** Where the estimate is against the budget. near: 80% or more. */
export type BudgetLevel = "ok" | "near" | "over"

/** The budget in the estimate's currency (converted at the app's rate when they differ). */
function inCurrency(b: Budget, to: CostEstimate["currency"]): number {
  if (b.currency === to) return b.monthly
  return to === "CAD" ? b.monthly * USD_TO_CAD : b.monthly / USD_TO_CAD
}

/** Any monthly amount as a share of the budget. Undefined for a currency Rubix can't compare. */
export function shareOfBudget(b: Budget | undefined, amount: number | undefined, currency: string | undefined): { pct: number; level: BudgetLevel } | undefined {
  if (!b || b.monthly <= 0 || amount === undefined || (currency !== "CAD" && currency !== "USD")) return undefined
  const ratio = amount / inCurrency(b, currency)
  return { pct: Math.round(ratio * 100), level: ratio > 1 ? "over" : ratio >= 0.8 ? "near" : "ok" }
}

/** The estimate as a share of the budget. Undefined without a budget or a priced estimate. */
export function budgetStatus(b: Budget | undefined, e: CostEstimate | null | undefined): { pct: number; level: BudgetLevel; budget: number } | undefined {
  // Nothing priced (offline): no share to show rather than a misleading 0%.
  if (!b || !e || b.monthly <= 0 || !e.lines.some((l) => l.kind === "priced")) return undefined
  const budget = inCurrency(b, e.currency)
  const ratio = e.monthly / budget
  return { pct: Math.round(ratio * 100), budget, level: ratio > 1 ? "over" : ratio >= 0.8 ? "near" : "ok" }
}

/** Review findings for the budget: over (warning), near (info), and no email for Azure alerts (info). */
export function budgetFindings(b: Budget | undefined, e: CostEstimate | null | undefined): Finding[] {
  if (!b) return []
  const out: Finding[] = []
  const st = budgetStatus(b, e)
  if (st && e) {
    const est = formatAmount(e.monthly, e.currency), bud = formatAmount(st.budget, e.currency)
    if (st.level === "over") {
      out.push({ rule: "cost.over-budget", severity: "warning", pillar: "cost", source: "budget",
        message: `The estimate (${est} a month) is over this diagram's budget (${bud}), at ${st.pct}%.`,
        hint: "Pick smaller sizes, use Spot for pools, or raise the budget in the cost breakdown." })
    } else if (st.level === "near") {
      out.push({ rule: "cost.near-budget", severity: "info", pillar: "cost", source: "budget",
        message: `The estimate (${est} a month) is ${st.pct}% of this diagram's budget (${bud}).` })
    }
  }
  if (!b.emails?.length) {
    out.push({ rule: "cost.budget-no-alerts", severity: "info", pillar: "cost", source: "budget",
      message: "The budget has no email for Azure's alerts, so Rubix warns here but creates no Azure budget.",
      hint: "Add an email in the cost breakdown's Budget section." })
  }
  return out
}
