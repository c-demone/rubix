import { describe, expect, it } from "vitest"
import { rolledBack } from "./rollback"
import type { Diagram } from "../types/ir"

describe("rolledBack", () => {
  it("takes the version's design and keeps where and how the diagram deploys now", () => {
    const cur = { metadata: { id: "d", name: "hpc", region: "eastus", environment: "production", target: { scope: "now" } }, resources: [{ id: "a" }], edges: [] } as unknown as Diagram
    const v6 = { metadata: { id: "d", name: "old name", region: "canadacentral", target: { scope: "then" } }, resources: [{ id: "b" }], edges: [{ id: "e" }] } as unknown as Diagram
    const d = rolledBack(cur, v6)
    expect(d.metadata).toMatchObject({ name: "hpc", region: "canadacentral", environment: "production", target: { scope: "now" } })
    expect(d.resources).toEqual([{ id: "b" }])
    expect(d.edges).toEqual([{ id: "e" }])
  })
})
