import { describe, expect, it } from "vitest"
import { stepsFor } from "./deploy"

describe("stepsFor", () => {
  it("adds the change window's steps around the apply once they start", () => {
    expect(stepsFor("apply", {}).map((s) => s.id)).not.toContain("unlock")
    const ids = stepsFor("apply", { unlock: { status: "running" } }).map((s) => s.id)
    expect(ids.slice(ids.indexOf("plan"))).toEqual(["plan", "unlock", "apply", "relock", "done"])
    expect(stepsFor("plan", { unlock: { status: "done" } }).map((s) => s.id)).not.toContain("unlock")
  })
})
