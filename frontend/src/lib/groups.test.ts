/// <reference types="node" />
import { readdirSync, readFileSync } from "node:fs"
import { describe, expect, it } from "vitest"
import type { Diagram, Resource, ResourceType } from "../types/ir"
import type { EditorSchema } from "./api"
import { resourceGroupOf } from "./grants"
import { defaultGroup, flattenGroups, groupBadge, setGroup } from "./groups"
import { dropInGroup, toGroupFlow } from "./groupView"
import { toFlow } from "./irConvert"
import { addResource, descendants, remove } from "./ops"

const r = (id: string, type: ResourceType, extra: Partial<Resource> = {}): Resource => ({ id, type, name: id, provider: "azure", properties: {}, canvas: { x: 0, y: 0 }, ...extra })
const wrap = (resources: Resource[], edges: Diagram["edges"] = []): Diagram =>
  ({ version: "1.0.0", metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" }, resources, edges })

/** As files had it before v0.9: everything inside the group's box. */
const old = () => wrap([
  r("rg", "management.resource_group", { canvas: { x: 100, y: 50, width: 900, height: 600 } }),
  r("vnet", "network.vpc", { container_id: "rg", canvas: { x: 24, y: 56, width: 500, height: 400 } }),
  r("snet", "network.subnet", { container_id: "vnet", canvas: { x: 24, y: 56, width: 300, height: 200 } }),
  r("vm", "compute.virtual_machine", { container_id: "snet", canvas: { x: 24, y: 56 } }),
  r("vm2", "compute.virtual_machine", { container_id: "snet", canvas: { x: 24, y: 130 } }),
  r("st", "storage.object", { container_id: "rg", canvas: { x: 600, y: 56 } }),
], [
  { id: "e1", source: "vnet", target: "rg", relationship: "belongs_to" },
  { id: "e2", source: "snet", target: "vnet", relationship: "belongs_to" },
  { id: "e3", source: "vm", target: "snet", relationship: "deployed_in" },
  { id: "e4", source: "vm", target: "rg", relationship: "belongs_to" },
])
const at = (d: Diagram, id: string) => d.resources.find((x) => x.id === id)!
const twoGroups = () => { const d = flattenGroups(old()); return { ...d, resources: [...d.resources, r("app", "management.resource_group")] } }

describe("opening a diagram whose resource group is a box", () => {
  it("makes the group a setting and leaves every box where it was on screen", () => {
    const d = flattenGroups(old())
    expect(at(d, "vnet")).toMatchObject({ resource_group: "rg", canvas: { x: 124, y: 106, width: 500 } })
    expect(at(d, "st")).toMatchObject({ resource_group: "rg", canvas: { x: 700, y: 106 } })
    expect(at(d, "vnet").container_id).toBeUndefined()
    expect(at(d, "snet")).toEqual(at(old(), "snet"))
    // The VM said so itself, but its network already does.
    expect(at(d, "vm").resource_group).toBeUndefined()
    expect(d.edges.map((e) => e.id)).toEqual(["e2", "e3"])
    expect(flattenGroups(d)).toBe(d)
  })

  it("lays out one that has no saved sizes", () => {
    const d = old()
    for (const x of d.resources) x.canvas = { x: 0, y: 0 }
    const flat = flattenGroups(d)
    expect(at(flat, "vnet").canvas.width).toBeGreaterThan(300)
    expect(at(flat, "st").canvas).not.toMatchObject({ x: 0, y: 0 })
  })

  it("every template already has the new form, and every box has a group", () => {
    const dir = new URL("../../../backend/templates/", import.meta.url)
    for (const f of readdirSync(dir).filter((x) => x.endsWith(".json"))) {
      const d = (JSON.parse(readFileSync(new URL(f, dir), "utf8")) as { diagram: Diagram }).diagram
      expect(flattenGroups(d), f).toBe(d)
      for (const x of d.resources) if (x.type !== "identity.entra_principal" && x.type !== "network.existing_vnet") expect(resourceGroupOf(d, x.id), `${f} ${x.id}`).not.toBe("")
    }
  })
})

describe("a box's resource group", () => {
  it("follows its network unless it names one, and only then wears a badge in it", () => {
    let d = twoGroups()
    expect(resourceGroupOf(d, "vm")).toBe("rg")
    expect(groupBadge(d, at(d, "vm"))).toBeUndefined()
    expect(groupBadge(d, at(d, "vnet"))).toMatchObject({ id: "rg", tone: 0 }) // outside a network: always
    d = setGroup(d, "vm", "app")
    expect(resourceGroupOf(d, "vm")).toBe("app")
    expect(groupBadge(d, at(d, "vm"))).toEqual({ id: "app", name: "app", tone: 1 })
    // Its network's own group, or "", both mean follow it.
    expect(at(setGroup(d, "vm", "rg"), "vm").resource_group).toBeUndefined()
    expect(at(setGroup(d, "vm", ""), "vm").resource_group).toBeUndefined()
    // A subnet is its network's; a box outside one can't have none.
    expect(at(setGroup(d, "snet", "app"), "snet").resource_group).toBeUndefined()
    expect(resourceGroupOf(setGroup(d, "st", ""), "st")).toBe("rg")
  })

  it("isn't a box on the network view", () => {
    expect(toFlow(twoGroups()).nodes.map((n) => n.id)).toEqual(["vnet", "st", "snet", "vm", "vm2"])
  })

  it("deleting a group deletes what's in it, and what sits in its networks", () => {
    const d = setGroup(twoGroups(), "st", "app")
    expect(descendants(d, "rg").sort()).toEqual(["snet", "vm", "vm2", "vnet"])
    expect(remove(d, "rg").resources.map((x) => x.id)).toEqual(["st", "app"])
  })

  it("a new box gets the group most of the diagram is in, or a new one", () => {
    const type = (t: ResourceType, name_prefix: string, off_canvas = false) => ({ type: t, label: t, category: "", fields: [], name_prefix, defaults: {}, off_canvas })
    const schema = { version: "", types: [type("management.resource_group", "rg"), type("storage.object", "st")], relationships: [], ssh_key_from_connection: "" } as unknown as EditorSchema
    expect(defaultGroup(twoGroups())).toBe("rg")
    const one = addResource(twoGroups(), schema, "storage.object")
    expect(at(one.diagram, one.id).resource_group).toBe("rg")
    const first = addResource(wrap([]), schema, "storage.object", undefined, { x: 300, y: 200 })
    expect(first.diagram.resources.map((x) => x.name)).toEqual(["rg-1", "st1"])
    expect(at(first.diagram, first.id).resource_group).toBe("rg-1")
    // Dropped on top of another box: just below it.
    const b = addResource(first.diagram, schema, "storage.object", undefined, { x: 300, y: 200 })
    expect(at(b.diagram, b.id).canvas.y).toBeGreaterThan(at(first.diagram, first.id).canvas.y + 80)
  })
})

describe("the resource group view", () => {
  const flow = (d: Diagram) => toGroupFlow(d)
  it("has a box per group holding its resources, without subnets", () => {
    const n = flow(setGroup(twoGroups(), "vm", "app"))
    expect(n.filter((x) => x.type === "container").map((x) => x.id)).toEqual(["rg", "app"])
    expect(n.filter((x) => x.parentId === "rg").map((x) => x.id)).toEqual(["vnet", "vm2", "st"])
    expect(n.filter((x) => x.parentId === "app").map((x) => x.id)).toEqual(["vm"])
    expect(n.find((x) => x.id === "vnet")!.data.subtitle).toBe("1 subnet")
  })

  it("dropping a box on another group moves it there and nowhere else", () => {
    const d = twoGroups(), nodes = flow(d)
    const from = nodes.find((x) => x.id === "rg")!, to = nodes.find((x) => x.id === "app")!
    const drag = (id: string, x: number, y: number) => nodes.map((n) => (n.id === id ? { ...n, position: { x: x - from.position.x, y: y - from.position.y } } : n))
    const out = dropInGroup(d, drag("vm", to.position.x + 20, to.position.y + 60), ["vm"])
    expect(out).toMatchObject({ to: "app", changed: ["vm"] })
    expect(out.diagram.resources.map((x) => x.canvas)).toEqual(d.resources.map((x) => x.canvas))
    expect(at(out.diagram, "vm")).toMatchObject({ resource_group: "app", container_id: "snet" })
    // Dropped on empty canvas, or back in its own group: nothing changes.
    expect(dropInGroup(d, drag("vm", 5000, 5000), ["vm"]).to).toBeUndefined()
    expect(dropInGroup(d, nodes, ["vm"]).to).toBeUndefined()
  })
})
