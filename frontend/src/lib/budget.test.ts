import { describe, expect, it } from "vitest"
import { budgetFindings, budgetStatus } from "./budget"
import type { CostEstimate } from "./api"

const est = (monthly: number, currency: "CAD" | "USD" = "CAD") =>
  ({ monthly, currency, lines: [{ resource: "vm", name: "vm", kind: "priced", monthly }], missing: 0 }) as unknown as CostEstimate

describe("budget", () => {
  it("levels: under 80% ok, 80–100% near, over 100% over", () => {
    expect(budgetStatus({ monthly: 1000, currency: "CAD" }, est(500))?.level).toBe("ok")
    expect(budgetStatus({ monthly: 1000, currency: "CAD" }, est(800))?.level).toBe("near")
    expect(budgetStatus({ monthly: 1000, currency: "CAD" }, est(1001))?.level).toBe("over")
    expect(budgetStatus(undefined, est(1))).toBeUndefined()
    expect(budgetStatus({ monthly: 10, currency: "CAD" }, { ...est(0), lines: [] })).toBeUndefined() // nothing priced
  })
  it("converts a USD budget to a CAD estimate", () => {
    expect(budgetStatus({ monthly: 100, currency: "USD" }, est(138))?.pct).toBe(100)
  })
  it("findings: over is a warning, near is info, no email is info", () => {
    expect(budgetFindings({ monthly: 100, currency: "CAD", emails: ["a@b.ca"] }, est(150)).map((f) => [f.rule, f.severity])).toEqual([["cost.over-budget", "warning"]])
    expect(budgetFindings({ monthly: 100, currency: "CAD" }, est(90)).map((f) => f.rule)).toEqual(["cost.near-budget", "cost.budget-no-alerts"])
    expect(budgetFindings(undefined, est(90))).toEqual([])
  })
})
