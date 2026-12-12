import { describe, expect, it } from "vitest"
import { byDay, runChanges, runLabel, runOutcome } from "./runs"
import type { RunRecord } from "./api"

const r = (p: Partial<RunRecord>): RunRecord => ({ id: "x", started: "2026-12-11T20:00:00Z", ended: "2026-12-11T20:01:00Z", action: "apply",
  diagram_id: "d", diagram_name: "hpc", connection: "c", status: "done", add: 0, change: 0, remove: 0, events: true, ...p })

describe("runs", () => {
  it("labels, outcomes and changes", () => {
    expect(runLabel(r({ change_window: true }))).toBe("Deploy (change window)")
    expect(runOutcome(r({ waiting: true })).text).toBe("Waiting for review")
    expect(runOutcome(r({ status: "failed" })).tone).toBe("err")
    expect(runChanges(r({ add: 3, remove: 2 }))).toBe("+3 −2")
    expect(runChanges(r({}))).toBe("no changes")
    expect(runChanges(r({ action: "destroy_preview" }))).toBe("")
  })
  it("groups by day", () => {
    const g = byDay([r({ id: "a", started: "2026-12-11T20:00:00" }), r({ id: "b", started: "2026-12-11T09:00:00" }), r({ id: "c", started: "2026-12-10T09:00:00" })])
    expect(g.map(([, rs]) => rs.map((x) => x.id).join(""))).toEqual(["ab", "c"])
  })
})
