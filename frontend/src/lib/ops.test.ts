import { describe, expect, it } from "vitest"
import type { EditorSchema } from "./api"
import { connect, connectOptions, descendants, duplicate, moveOptions, moveTo, nextName, remove } from "./ops"
import type { Diagram, Resource, ResourceType } from "../types/ir"

const res = (id: string, type: ResourceType, container_id?: string, extra: Partial<Resource> = {}): Resource => ({
  id, type, name: id, provider: "azure", properties: {}, canvas: { x: 24, y: 56 }, ...(container_id ? { container_id } : {}), ...extra,
})

/** rg > vnet > (snet-a > vm-1, snet-b), plus nsg, disk and a storage account in rg. */
function diagram(): Diagram {
  return {
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("rg", "management.resource_group", undefined, { canvas: { x: 0, y: 0, width: 900, height: 700 } }),
      res("vnet", "network.vpc", "rg", { canvas: { x: 24, y: 56, width: 700, height: 500 } }),
      res("snet-a", "network.subnet", "vnet", { canvas: { x: 24, y: 56, width: 300, height: 200 } }),
      res("snet-b", "network.subnet", "vnet", { canvas: { x: 360, y: 56, width: 300, height: 120 } }),
      res("vm-1", "compute.virtual_machine", "snet-a"),
      res("nsg", "network.security_group", "rg", { canvas: { x: 24, y: 600 } }),
      res("disk", "storage.block", "rg", { canvas: { x: 300, y: 600 } }),
      res("st", "storage.object", "rg", { canvas: { x: 600, y: 600 } }),
    ],
    edges: [
      { id: "e1", source: "vnet", target: "rg", relationship: "belongs_to" },
      { id: "e2", source: "snet-a", target: "vnet", relationship: "belongs_to" },
      { id: "e3", source: "snet-b", target: "vnet", relationship: "belongs_to" },
      { id: "e4", source: "vm-1", target: "snet-a", relationship: "deployed_in" },
      { id: "e5", source: "vm-1", target: "nsg", relationship: "protected_by" },
    ],
  }
}

const vm: ResourceType = "compute.virtual_machine"
const schema: EditorSchema = {
  version: "1.0.0",
  ssh_key_from_connection: "X",
  types: [
    { type: vm, label: "VM", category: "Compute", fields: [], parents: ["network.subnet"] },
    { type: "network.subnet", label: "Subnet", category: "Networking", container: true, fields: [], parents: ["network.vpc"] },
    { type: "storage.object", label: "Storage", category: "Storage", fields: [], parents: ["management.resource_group"] },
  ],
  relationships: [
    { relationship: "deployed_in", label: "deployed in", targets: ["network.subnet"], structural: true },
    { relationship: "protected_by", label: "protected by", sources: [vm], targets: ["network.security_group"] },
    { relationship: "mounts", label: "mounts", sources: [vm], targets: ["storage.block"] },
    { relationship: "reads_from", label: "reads from", sources: [vm], targets: ["storage.object", "storage.fileshare"] },
  ],
}

describe("ops", () => {
  it("names copies sensibly", () => {
    expect(nextName(new Set(["compute-4"]), "compute-4")).toBe("compute-5")
    expect(nextName(new Set(["compute-4", "compute-5"]), "compute-4")).toBe("compute-6")
    expect(nextName(new Set(["web"]), "web")).toBe("web-2")
    expect(nextName(new Set(["stdata"]), "stdata", false)).toBe("stdata2")
  })

  it("duplicates a box with its outgoing connections", () => {
    const { diagram: d, id } = duplicate(diagram(), "vm-1")
    expect(id).toBe("vm-2")
    const copy = d.resources.find((r) => r.id === id)!
    // Below vm-1 (y 56 + 84 + 24), not on top of it.
    expect(copy).toMatchObject({ name: "vm-2", container_id: "snet-a", canvas: { x: 24, y: 164 } })
    const out = d.edges.filter((e) => e.source === id).map((e) => e.relationship).sort()
    expect(out).toEqual(["deployed_in", "protected_by"])
    expect(new Set(d.edges.map((e) => e.id)).size).toBe(d.edges.length)
  })

  it("deletes a container with everything inside and their connections", () => {
    expect(descendants(diagram(), "vnet").sort()).toEqual(["snet-a", "snet-b", "vm-1"])
    const d = remove(diagram(), "vnet")
    expect(d.resources.map((r) => r.id).sort()).toEqual(["disk", "nsg", "rg", "st"])
    expect(d.edges).toEqual([])
  })

  it("offers only valid, new connections", () => {
    const opts = connectOptions(diagram(), "vm-1", schema).map((o) => `${o.relationship}:${o.target}`).sort()
    expect(opts).toEqual(["mounts:disk", "reads_from:st"]) // nsg already connected; structural excluded
    expect(connectOptions(diagram(), "st", schema)).toEqual([]) // storage starts nothing
    const d = connect(diagram(), "vm-1", "disk", "mounts")
    expect(d.edges.at(-1)).toMatchObject({ source: "vm-1", target: "disk", relationship: "mounts" })
    expect(connectOptions(d, "vm-1", schema).map((o) => o.target)).toEqual(["st"])
  })

  it("moves a VM to another subnet and swaps its structural edge", () => {
    expect(moveOptions(diagram(), "vm-1", schema).map((r) => r.id)).toEqual(["snet-b"])
    const d = moveTo(diagram(), "vm-1", "snet-b")
    const moved = d.resources.find((r) => r.id === "vm-1")!
    expect(moved.container_id).toBe("snet-b")
    const structural = d.edges.filter((e) => e.source === "vm-1" && e.relationship === "deployed_in")
    expect(structural).toHaveLength(1)
    expect(structural[0].target).toBe("snet-b")
    expect(d.edges.some((e) => e.id === "e5")).toBe(true) // NSG kept
    // snet-b grew to fit the VM.
    const snetB = d.resources.find((r) => r.id === "snet-b")!
    expect(snetB.canvas.height!).toBeGreaterThanOrEqual(moved.canvas.y + 84 + 24)
  })

  it("moves neighbours out of the way when a container grows", () => {
    // snet-b (y 56, height 120) sits beside snet-a; add a box under snet-a's
    // content so snet-a grows past nsg-level siblings in vnet.
    const base = diagram()
    base.resources.push(res("snet-c", "network.subnet", "vnet", { canvas: { x: 24, y: 280, width: 300, height: 120 } }))
    const { diagram: d } = duplicate(base, "vm-1") // snet-a: 56+84+24 -> copy at y 164, needs height 272
    const a = d.resources.find((r) => r.id === "snet-a")!
    const c = d.resources.find((r) => r.id === "snet-c")!
    expect(a.canvas.height).toBe(272)
    expect(c.canvas.y).toBeGreaterThanOrEqual(a.canvas.y + a.canvas.height!) // pushed below, no overlap
    expect(d.resources.find((r) => r.id === "snet-b")!.canvas.y).toBe(56) // beside, untouched
  })

  it("never offers moving a container into itself", () => {
    const s: EditorSchema = { ...schema, types: [...schema.types, { type: "network.vpc", label: "VNet", category: "Networking", container: true, fields: [], parents: ["network.vpc"] }] }
    expect(moveOptions(diagram(), "vnet", s)).toEqual([])
  })
})
