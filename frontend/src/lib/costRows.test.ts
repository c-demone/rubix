import { describe, expect, it } from "vitest"
import type { Diagram } from "../types/ir"
import type { CostEstimate, SpendReport } from "./api"
import { shareOfBudget } from "./budget"
import { costByCategory, costRows } from "./costRows"

const d = { resources: [
  { id: "vm", type: "compute.virtual_machine", name: "vm-web" }, { id: "st", type: "storage.object", name: "stassets" },
  { id: "net", type: "network.vpc", name: "vnet" }, { id: "lb", type: "network.load_balancer", name: "lb" },
] } as unknown as Diagram
const e: CostEstimate = { currency: "CAD", monthly: 80, missing: 0, lines: [
  { resource: "net", name: "vnet", monthly: 0, kind: "free" }, { resource: "lb", name: "lb", monthly: 20, kind: "priced" },
  { resource: "st", name: "stassets", monthly: 0, kind: "usage" }, { resource: "vm", name: "vm-web", monthly: 60, kind: "priced", detail: "B2s" },
] }
const spend = (lines: SpendReport["lines"]): SpendReport => ({ status: "ok", this_month: 0, last_month: 0, fetched: "", lines })

describe("the Costs page's figures", () => {
  it("lists what costs something, dearest first, and leaves out what's free", () => {
    expect(costRows(d, e, undefined).map((r) => r.name)).toEqual(["vm-web", "lb", "stassets"])
  })
  it("puts what Azure billed beside the estimate", () => {
    const rows = costRows(d, e, spend([
      { resource: "st", name: "stassets", this_month: 95, last_month: 0 }, { resource: "net", name: "vnet", this_month: 3, last_month: 0 },
      { resource: "gone", name: "vm-old", this_month: 7, last_month: 0 }, { resource: "past", name: "vm-past", this_month: 0, last_month: 9 },
    ]))
    expect(rows.map((r) => [r.name, r.actual])).toEqual([["stassets", 95], ["vm-web", undefined], ["lb", undefined], ["vm-old", 7], ["vnet", 3]])
    expect(rows[3]).toMatchObject({ detail: "No longer on the diagram" })
  })
  it("adds the estimate up by category", () => {
    expect(costByCategory(d, e)).toEqual([{ category: "compute", monthly: 60, share: 0.75 }, { category: "networking", monthly: 20, share: 0.25 }])
    expect(costByCategory(d, null)).toEqual([])
  })
  it("compares spend with the budget only in a currency it knows", () => {
    const b = { monthly: 100, currency: "CAD" as const }
    expect(shareOfBudget(b, 85, "CAD")).toEqual({ pct: 85, level: "near" })
    expect(shareOfBudget(b, 100, "USD")?.level).toBe("over")
    expect(shareOfBudget(b, 85, "EUR")).toBeUndefined()
    expect(shareOfBudget(b, undefined, "CAD")).toBeUndefined()
  })
})
