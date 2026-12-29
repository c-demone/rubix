import { describe, expect, it } from "vitest"
import { changeList, devCopyOf, noChanges, promoted, promoteProblem } from "./promote"
import { toText } from "./diagramFile"
import type { Diagram } from "../types/ir"

const prod = {
  version: "1.0.0",
  metadata: { id: "prod-1", name: "hpc", provider: "azure", region: "canadacentral", environment: "production",
    target: { tenant: "t", scope: "prod-sub" }, created_at: "x", updated_at: "x" },
  resources: [
    { id: "rg", type: "management.resource_group", name: "rg", provider: "azure", properties: {}, canvas: { x: 0, y: 0 } },
    { id: "vm", type: "compute.virtual_machine", name: "vm-1", provider: "azure", properties: { azure: { size: "Standard_B1s" } }, canvas: { x: 5, y: 5 } },
    { id: "old", type: "storage.block", name: "disk", provider: "azure", properties: {}, canvas: { x: 9, y: 9 } },
  ],
  edges: [{ id: "e1", source: "vm", target: "old", relationship: "mounts" }],
} as unknown as Diagram

describe("promote", () => {
  it("makes a dev copy: new id, (dev) name, development, no target, pointing at production", () => {
    const dev = devCopyOf(prod)
    expect(dev.metadata.id).not.toBe("prod-1")
    expect(dev.metadata).toMatchObject({ name: "hpc (dev)", promotes_to: { id: "prod-1", name: "hpc" } })
    expect(dev.metadata.environment).toBeUndefined()
    expect(dev.metadata.target).toBeUndefined()
    expect(dev.resources).toEqual(prod.resources)
  })

  it("lists what changes by resource id, ignoring layout", () => {
    const dev = devCopyOf(prod)
    dev.metadata.region = "canadaeast"
    dev.resources = [
      { ...prod.resources[0], canvas: { x: 400, y: 0 } }, // moved only
      { ...prod.resources[1], properties: { azure: { size: "Standard_D2s_v5" } } },
      { id: "new", type: "network.subnet", name: "snet-new", provider: "azure", properties: {}, canvas: { x: 0, y: 0 } },
    ] as Diagram["resources"]
    dev.edges = []
    const c = changeList(prod, dev)
    expect(c.added.map((x) => x.name)).toEqual(["snet-new"])
    expect(c.removed.map((x) => x.name)).toEqual(["disk"])
    expect(c.changed.map((x) => x.name)).toEqual(["vm-1"])
    expect(c.lines).toEqual({ added: 0, removed: 1 })
    expect(c.region).toEqual({ from: "canadacentral", to: "canadaeast" })
    expect(noChanges(changeList(prod, devCopyOf(prod)))).toBe(true)
    // Same resource with its keys in another order: no change.
    const shuffled = devCopyOf(prod)
    shuffled.resources = prod.resources.map((r) => Object.fromEntries(Object.entries(r).reverse()) as unknown as Diagram["resources"][number])
    expect(noChanges(changeList(prod, shuffled))).toBe(true)
  })

  it("promotes the design and keeps what production is", () => {
    const dev = devCopyOf(prod)
    dev.metadata.region = "canadaeast"
    dev.metadata.target = { scope: "dev-sub" }
    dev.resources = dev.resources.slice(0, 2)
    const p = promoted(prod, dev)
    expect(p.metadata).toMatchObject({ id: "prod-1", name: "hpc", environment: "production", target: { scope: "prod-sub" }, region: "canadaeast" })
    expect(p.metadata.promotes_to).toBeUndefined()
    expect(p.resources.map((r) => r.id)).toEqual(["rg", "vm"])
    dev.resources[0].name = "changed later"
    expect(p.resources[0].name).toBe("rg") // a copy, not shared
  })

  it("refuses the wrong production file", () => {
    const dev = devCopyOf(prod)
    expect(promoteProblem(prod, dev)).toBe("")
    expect(promoteProblem({ ...prod, metadata: { ...prod.metadata, id: "other", name: "web" } }, dev)).toMatch(/"web", not the production diagram/)
    expect(promoteProblem(prod, prod)).toMatch(/isn't a dev copy/)
  })

  it("writes promotes_to after environment, id before name", () => {
    const text = toText(devCopyOf(prod))
    const meta = Object.keys(JSON.parse(text).metadata)
    expect(meta.indexOf("promotes_to")).toBeGreaterThan(meta.indexOf("region"))
    expect(meta.indexOf("promotes_to")).toBeLessThan(meta.indexOf("created_at"))
    expect(Object.keys(JSON.parse(text).metadata.promotes_to)).toEqual(["id", "name"])
  })
})
