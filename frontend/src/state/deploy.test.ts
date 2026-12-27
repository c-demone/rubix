import { describe, expect, it } from "vitest"
import { stepsFor } from "./deploy"

describe("stepsFor", () => {
  it("names the engine in use", () => {
    const labels = (engine?: string) => stepsFor("plan", {}, engine).map((s) => s.label).join(", ")
    expect(labels()).toContain("Start OpenTofu")
    expect(labels()).not.toMatch(/terraform|ENGINE/i)
    expect(labels("Terraform")).toContain("Start Terraform")
  })
  it("adds the change window's steps around the apply once they start", () => {
    expect(stepsFor("apply", {}).map((s) => s.id)).not.toContain("unlock")
    const ids = stepsFor("apply", { unlock: { status: "running" } }).map((s) => s.id)
    expect(ids.slice(ids.indexOf("plan"))).toEqual(["plan", "unlock", "apply", "relock", "done"])
    expect(stepsFor("plan", { unlock: { status: "done" } }).map((s) => s.id)).not.toContain("unlock")
  })
})
