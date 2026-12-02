import { describe, expect, it } from "vitest"
import { empty, GROUP_MS, LIMIT, record, redo, undo } from "./history"

describe("history", () => {
  it("undoes and redoes in order", () => {
    let h = record(empty<number>(), "a", 0, 1, undefined, 0)
    h = record(h, "b", 1, 2, undefined, 10)

    const u1 = undo(h)!
    expect(u1.state).toBe(1)
    expect(u1.label).toBe("b")
    const u2 = undo(u1.history)!
    expect(u2.state).toBe(0)
    expect(undo(u2.history)).toBeNull()

    const r1 = redo(u2.history)!
    expect(r1.state).toBe(1)
    const r2 = redo(r1.history)!
    expect(r2.state).toBe(2)
    expect(redo(r2.history)).toBeNull()
  })

  it("drops redo entries after a new edit", () => {
    let h = record(empty<number>(), "a", 0, 1, undefined, 0)
    h = undo(h)!.history
    expect(h.future).toHaveLength(1)
    h = record(h, "c", 0, 5, undefined, 10)
    expect(h.future).toHaveLength(0)
    expect(redo(h)).toBeNull()
  })

  it("merges edits of the same group made close together", () => {
    let h = record(empty<string>(), "Rename", "", "w", "name:vm1", 0)
    h = record(h, "Rename", "w", "we", "name:vm1", 300)
    h = record(h, "Rename", "we", "web", "name:vm1", 600)
    expect(h.past).toHaveLength(1)
    expect(h.past[0]).toMatchObject({ before: "", after: "web" })
    expect(undo(h)!.state).toBe("")
  })

  it("does not merge across groups, gaps or a redo", () => {
    let h = record(empty<string>(), "Rename", "", "a", "name:vm1", 0)
    h = record(h, "Rename", "a", "b", "name:vm2", 100) // other field
    h = record(h, "Rename", "b", "c", "name:vm2", 100 + GROUP_MS + 1) // pause
    expect(h.past).toHaveLength(3)

    // An entry brought back by redo never absorbs the next edit.
    h = redo(undo(h)!.history)!.history
    h = record(h, "Rename", "c", "d", "name:vm2", 100 + GROUP_MS + 2)
    expect(h.past).toHaveLength(4)
  })

  it("keeps at most LIMIT entries", () => {
    let h = empty<number>()
    for (let i = 0; i < LIMIT + 20; i++) h = record(h, "e", i, i + 1, undefined, i * 10_000)
    expect(h.past).toHaveLength(LIMIT)
    expect(h.past[0].before).toBe(20)
  })
})
