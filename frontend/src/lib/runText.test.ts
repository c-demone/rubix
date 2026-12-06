import { describe, expect, it } from "vitest"
import { planCounts, planWord, progressNote } from "./runText"

describe("plan wording", () => {
  it("says what a Plan will do to each resource", () => {
    expect(planWord("create")).toBe("will create")
    expect(planWord("update")).toBe("will change")
    expect(planWord("delete")).toBe("will be destroyed")
    expect(planWord("replace")).toBe("will be replaced")
  })
  it("counts a Plan instead of showing 0/30", () => {
    const res = { a: { action: "create" }, b: { action: "create" }, c: { action: "replace" }, d: { action: "update" } }
    const counts = planCounts(res)
    expect(counts).toEqual({ add: 3, change: 1, remove: 1 })
    expect(progressNote("plan", 0, 4, counts)).toBe("3 to create · 1 to change · 1 to destroy")
    expect(planCounts(res, { add: 30, change: 0, remove: 0 })).toEqual({ add: 30, change: 0, remove: 0 })
  })
  it("keeps the count and percentage for Deploy and Destroy", () => {
    expect(progressNote("apply", 3, 4, { add: 4, change: 0, remove: 0 })).toBe("3/4 · 75%")
    expect(progressNote("destroy", 0, 0, { add: 0, change: 0, remove: 0 })).toBe("")
  })
})
