import { describe, expect, it } from "vitest"
import type { EditorSchema } from "./api"
import { flattenGroups } from "./groups"
import { addBastion, addPrivateEndpoint, addReferenced, addResource, connect, connectOptions, descendants, dropMove, routeAllOptions, routeAllTo, routeThroughHub, hubSubnets, hubZones, hubDnsServersUnused, withHubDns, dropTarget, duplicate, fitToContents, linkBetween, moveOptions, moveTo, nextCidr, nextName, remove, reservedProblem } from "./ops"
import type { Diagram, Resource, ResourceType } from "../types/ir"

const res = (id: string, type: ResourceType, container_id?: string, extra: Partial<Resource> = {}): Resource => ({
  id, type, name: id, provider: "azure", properties: {}, canvas: { x: 24, y: 56 }, ...(container_id ? { container_id } : {}), ...extra,
})

/** vnet > (snet-a > vm-1, snet-b), beside an nsg, a disk and a storage account, all in rg. */
function diagram(): Diagram {
  return flattenGroups({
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
  })
}

const vm: ResourceType = "compute.virtual_machine"
const schema: EditorSchema = {
  version: "1.0.0",
  ssh_key_from_connection: "X",
  types: [
    { type: vm, label: "VM", category: "Compute", fields: [], parents: ["network.subnet"], name_prefix: "vm", defaults: { os: "ubuntu-22.04", azure: { size: "small" } } },
    { type: "network.subnet", label: "Subnet", category: "Networking", container: true, fields: [], parents: ["network.vpc"], name_prefix: "snet", defaults: {} },
    { type: "network.vpc", label: "VNet", category: "Networking", container: true, fields: [], name_prefix: "vnet", defaults: {} },
    { type: "storage.object", label: "Storage", category: "Storage", fields: [], name_prefix: "st", defaults: {} },
  ],
  relationships: [
    { relationship: "deployed_in", label: "deployed in", targets: ["network.subnet"], structural: true },
    { relationship: "protected_by", label: "protected by", sources: [vm, "network.subnet"], targets: ["network.security_group"] },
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
    const d = connect(diagram(), "vm-1", "disk", "mounts")
    expect(d.edges.at(-1)).toMatchObject({ source: "vm-1", target: "disk", relationship: "mounts" })
    expect(connectOptions(d, "vm-1", schema).map((o) => o.target)).toEqual(["st"])
  })

  it("offers connections from either end", () => {
    // Storage starts nothing, but the VM can read from it.
    expect(connectOptions(diagram(), "st", schema).map((o) => `${o.source} ${o.relationship} ${o.target}`)).toEqual(["vm-1 reads_from st"])
    // An NSG starts nothing either: its menu offers the subnets (vm-1 is already protected).
    const nsg = connectOptions(diagram(), "nsg", schema).filter((o) => o.relationship === "protected_by")
    expect(nsg.map((o) => `${o.source}>${o.target}`).sort()).toEqual(["snet-a>nsg", "snet-b>nsg"])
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
    const s: EditorSchema = { ...schema, types: schema.types.map((t) => (t.type === "network.vpc" ? { ...t, parents: ["network.vpc"] } : t)) }
    expect(moveOptions(diagram(), "vnet", s)).toEqual([])
  })

  it("finds the connection two boxes allow, in either drag direction", () => {
    expect(linkBetween(diagram(), schema, "vm-1", "disk")).toEqual({ source: "vm-1", target: "disk", relationship: "mounts" })
    // Dragged from the storage account to the VM: still "VM reads from storage".
    expect(linkBetween(diagram(), schema, "st", "vm-1")).toEqual({ source: "vm-1", target: "st", relationship: "reads_from" })
    expect(linkBetween(diagram(), schema, "vm-1", "nsg")).toBeNull() // already connected
    expect(linkBetween(diagram(), schema, "disk", "st")).toBeNull() // nothing allowed
    expect(linkBetween(diagram(), schema, "vm-1", "snet-b")).toBeNull() // structural: use Move to
  })

  it("treats a peering as one connection in either direction", () => {
    const s: EditorSchema = { ...schema, relationships: [...schema.relationships,
      { relationship: "peered_with", label: "peered with", sources: ["network.vpc"], targets: ["network.vpc"], symmetric: true }] }
    const d = diagram()
    d.resources.push(res("vnet2", "network.vpc", "rg"))
    expect(connectOptions(d, "vnet", s).map((o) => `${o.relationship}:${o.target}`)).toEqual(["peered_with:vnet2"])
    expect(linkBetween(d, s, "vnet2", "vnet")).toEqual({ source: "vnet2", target: "vnet", relationship: "peered_with" })
    const peered = connect(d, "vnet2", "vnet", "peered_with")
    expect(connectOptions(peered, "vnet", s)).toEqual([]) // vnet2 → vnet already peers them
    expect(linkBetween(peered, s, "vnet", "vnet2")).toBeNull()
  })

  it("picks address ranges that don't overlap", () => {
    const d = diagram()
    d.resources.find((r) => r.id === "vnet")!.properties.cidr_block = "10.0.0.0/16"
    d.resources.find((r) => r.id === "snet-a")!.properties.cidr_block = "10.0.0.0/24"
    d.resources.find((r) => r.id === "snet-b")!.properties.cidr_block = "10.0.2.0/24"
    expect(nextCidr(d, "network.subnet", "vnet")).toBe("10.0.1.0/24")
    expect(nextCidr(d, "network.vpc")).toBe("10.1.0.0/16")
    d.resources.find((r) => r.id === "vnet")!.properties.cidr_block = "192.168.5.0/26"
    expect(nextCidr(d, "network.subnet", "vnet")).toBe("192.168.5.0/26") // smaller than a /24: use it whole
    expect(nextCidr(d, "network.subnet", "nope")).toBeUndefined()
  })

  it("finds the innermost container a new box may be dropped in", () => {
    // snet-a spans absolute x 48..348, y 112..312 (rg 0,0 + vnet 24,56 + snet 24,56).
    expect(dropTarget(diagram(), schema, vm, { x: 100, y: 150 })).toBe("snet-a")
    expect(dropTarget(diagram(), schema, vm, { x: 10, y: 10 })).toBeUndefined() // outside any subnet
    expect(dropTarget(diagram(), schema, "storage.object", { x: 100, y: 150 })).toBeUndefined() // storage doesn't go in a network
  })

  it("adds a resource from defaults, with a structural edge and a free name", () => {
    const { diagram: d, id } = addResource(diagram(), schema, vm, "snet-a")
    expect(id).toBe("vm-2") // vm-1 exists
    const r = d.resources.find((x) => x.id === id)!
    expect(r).toMatchObject({ name: "vm-2", container_id: "snet-a", properties: { os: "ubuntu-22.04", azure: { size: "small" } } })
    expect(d.edges.at(-1)).toMatchObject({ source: id, target: "snet-a", relationship: "deployed_in" })

    const s1 = addResource(diagram(), schema, "storage.object", "rg")
    expect(s1.id).toBe("st1")
    expect(s1.diagram.resources.at(-1)).toMatchObject({ resource_group: "rg" })

    // Dropped at a point: centred there. Dropped on vm-1 (snet-a at 48,112; vm-1 at +24,+56): free spot below it.
    const at = addResource(diagram(), schema, vm, "snet-a", { x: 48 + 200, y: 112 + 250 })
    expect(at.diagram.resources.find((x) => x.id === at.id)!.canvas).toMatchObject({ x: 90, y: 208 })
    const onTop = addResource(diagram(), schema, vm, "snet-a", { x: 48 + 24 + 100, y: 112 + 56 + 40 })
    expect(onTop.diagram.resources.find((x) => x.id === onTop.id)!.canvas).toMatchObject({ x: 24, y: 164 })

    const base = diagram()
    base.resources.find((r) => r.id === "vnet")!.properties.cidr_block = "10.0.0.0/16"
    const sn = addResource(base, schema, "network.subnet", "vnet")
    expect(sn.diagram.resources.find((x) => x.id === sn.id)).toMatchObject({ properties: { cidr_block: "10.0.0.0/24" }, canvas: { width: 300, height: 180 } })
  })
})

describe("route all traffic", () => {
  const base = (routes?: object[]): Diagram => ({
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("rt", "network.route_table", undefined, { properties: routes ? { routes } as Resource["properties"] : {} }),
      res("afw-a", "network.firewall"),
      res("afw-b", "network.firewall"),
    ],
    edges: [],
  })

  it("adds a default route to the firewall", () => {
    expect(routeAllOptions(base(), "rt").map((r) => r.id)).toEqual(["afw-a", "afw-b"])
    const d = routeAllTo(base(), "rt", "afw-a")
    expect(d.resources[0].properties.routes).toEqual([
      { name: "default", address_prefix: "0.0.0.0/0", next_hop_type: "VirtualAppliance", next_hop_firewall: "afw-a", next_hop_ip: undefined },
    ])
    expect(routeAllOptions(d, "rt").map((r) => r.id)).toEqual(["afw-b"])
    expect(routeAllOptions(d, "afw-a")).toEqual([])
  })

  it("repoints an existing default route and keeps the others", () => {
    const d = routeAllTo(base([
      { name: "spoke", address_prefix: "10.2.0.0/16", next_hop_type: "VnetLocal" },
      { name: "out", address_prefix: "0.0.0.0/0", next_hop_type: "VirtualAppliance", next_hop_ip: "10.0.0.4" },
    ]), "rt", "afw-b")
    const routes = d.resources[0].properties.routes!
    expect(routes).toHaveLength(2)
    expect(routes[1]).toMatchObject({ name: "out", next_hop_firewall: "afw-b", next_hop_ip: undefined })
  })
})

describe("a hub's firewall", () => {
  const base = (): Diagram => ({
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("rg", "management.resource_group"),
      res("vnet", "network.vpc", undefined, { resource_group: "rg" }),
      res("snet-a", "network.subnet", "vnet"),
      res("snet-b", "network.subnet", "vnet"),
      res("AzureBastionSubnet", "network.subnet", "vnet"),
      res("rt", "network.route_table", undefined, { resource_group: "rg", properties: { routes: [{ name: "x", address_prefix: "10.9.0.0/16", next_hop_type: "None" }] } }),
      res("hub", "network.existing_vnet", undefined, { properties: { cidr_block: "10.0.0.0/16", azure: { hub_firewall_ip: "10.0.1.4" } } }),
    ],
    edges: [
      { id: "p", source: "vnet", target: "hub", relationship: "peered_with" },
      { id: "r", source: "snet-b", target: "rt", relationship: "routed_by" },
    ],
  })
  const routing = { ...schema, types: [...schema.types, { type: "network.route_table", label: "Route table", category: "", fields: [], name_prefix: "rt", defaults: {}, off_canvas: true }] } as unknown as EditorSchema

  it("is offered to route tables only once its address is known", () => {
    expect(routeAllOptions(base(), "rt").map((r) => r.id)).toEqual(["hub"])
    const d = base()
    delete d.resources.find((r) => r.id === "hub")!.properties.azure?.hub_firewall_ip
    expect(routeAllOptions(d, "rt")).toEqual([])
  })

  it("routes every subnet in one go, keeping the tables they have", () => {
    expect(hubSubnets(base(), "hub").map((s) => [s.subnet.id, s.through])).toEqual([["snet-a", false], ["snet-b", false]])
    const d = routeThroughHub(base(), routing, "hub")
    expect(hubSubnets(d, "hub").every((s) => s.through)).toBe(true)
    expect(d.resources.find((r) => r.id === "rt")!.properties.routes!.map((x) => x.address_prefix)).toEqual(["0.0.0.0/0", "10.9.0.0/16"])
    const made = d.resources.find((r) => r.name === "rt-to-hub")!
    expect(made).toMatchObject({ resource_group: "rg", properties: { routes: [{ next_hop_firewall: "hub" }] } })
    expect(d.edges.filter((e) => e.relationship === "routed_by").map((e) => e.source)).toEqual(["snet-b", "snet-a"])
    expect(routeThroughHub(d, routing, "hub")).toBe(d) // nothing left to do
  })
})

describe("a hub's shared DNS", () => {
  const base = (hub: Resource["properties"]): Diagram => ({
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("rg", "management.resource_group"),
      res("vnet", "network.vpc", undefined, { resource_group: "rg" }),
      res("snet", "network.subnet", "vnet"),
      res("st", "storage.object", undefined, { resource_group: "rg" }),
      res("hub", "network.existing_vnet", undefined, { properties: hub }),
    ],
    edges: [{ id: "p", source: "vnet", target: "hub", relationship: "peered_with" }],
  })
  const dnsSchema = { ...schema, types: [...schema.types,
    { type: "network.private_endpoint", label: "", category: "", fields: [], name_prefix: "pe", defaults: {}, parents: ["network.subnet"] },
    { type: "network.private_dns_zone", label: "", category: "", fields: [], name_prefix: "privatelink", defaults: {}, off_canvas: true }] } as unknown as EditorSchema
  const zones = "/subscriptions/x/resourceGroups/rg-dns"

  it("switches zones Rubix made to the hub's, and the network to its DNS servers", () => {
    const own = addPrivateEndpoint(base({}), dnsSchema, "st", "snet", "blob").diagram
    expect(hubZones(own, "hub").map((z) => z.shared)).toEqual([false])
    expect(own.edges.some((e) => e.relationship === "linked_to")).toBe(true)
    const filled = { ...own, resources: own.resources.map((r) => (r.id === "hub" ? { ...r, properties: { azure: { hub_dns_zones: zones, hub_dns_servers: ["10.0.2.4"] } } } : r)) }
    expect(hubDnsServersUnused(filled, "hub")).toBe(true)
    const d = withHubDns(filled, "hub")
    expect(hubZones(d, "hub").map((z) => z.shared)).toEqual([true])
    expect(d.edges.some((e) => e.relationship === "linked_to")).toBe(false)
    expect(d.resources.find((r) => r.id === "vnet")!.properties.dns_servers).toEqual(["10.0.2.4"])
    expect(hubDnsServersUnused(d, "hub")).toBe(false)
  })

  it("a new endpoint behind the hub uses its zone from the start", () => {
    const d = addPrivateEndpoint(base({ azure: { hub_dns_zones: zones } }), dnsSchema, "st", "snet", "blob").diagram
    expect(hubZones(d, "hub").map((z) => [z.zone.name, z.shared])).toEqual([["privatelink.blob.core.windows.net", true]])
    expect(d.edges.some((e) => e.relationship === "linked_to")).toBe(false)
  })
})

describe("container growth", () => {
  it("pushes a neighbour it would cover, and whatever that lands on", () => {
    const d = diagram()
    // Beside the VNet, low enough that the grown VNet would cover it; the disk sits right under it.
    // (the storage account: NSGs are badges, not boxes, so they don't take part)
    d.resources.find((r) => r.id === "st")!.canvas = { x: 740, y: 300 }
    d.resources.find((r) => r.id === "disk")!.canvas = { x: 740, y: 400 }
    d.resources.find((r) => r.id === "vnet")!.canvas.width = 700
    // Grow snet-b to the right edge so the VNet must widen.
    const snetB = d.resources.find((r) => r.id === "snet-b")!
    d.resources.push(res("vm-2", "compute.virtual_machine", "snet-b", { canvas: { x: 380, y: 56 } }))
    snetB.canvas.width = 300
    const { diagram: out } = duplicate(d, "vm-2")
    const box = (id: string) => {
      const r = out.resources.find((x) => x.id === id)!
      return { x: r.canvas.x, y: r.canvas.y, w: r.canvas.width ?? 180, h: r.canvas.height ?? 84 }
    }
    const inRg = out.resources.filter((r) => r.container_id === "rg").map((r) => box(r.id))
    for (let i = 0; i < inRg.length; i++)
      for (let j = i + 1; j < inRg.length; j++) {
        const [a, b] = [inRg[i], inRg[j]]
        const overlap = a.x < b.x + b.w && b.x < a.x + a.w && a.y < b.y + b.h && b.y < a.y + a.h
        expect(overlap, `${JSON.stringify(a)} vs ${JSON.stringify(b)}`).toBe(false)
      }
    // The RG grew to hold everything.
    const rg = box("rg")
    for (const b of inRg) expect(b.x + b.w).toBeLessThanOrEqual(rg.w)
  })
})

describe("new scale sets", () => {
  it("start with the type's exact size", () => {
    const s: EditorSchema = { ...schema, types: [...schema.types,
      { type: "compute.scale_set", label: "VM scale set", category: "Compute", fields: [], parents: ["network.subnet"], name_prefix: "vmss",
        defaults: { azure: { size: "small" } }, override_defaults: { size: "Standard_D2s_v5" } }] }
    const { diagram: d, id } = addResource(diagram(), s, "compute.scale_set", "snet-b")
    expect(d.resources.find((r) => r.id === id)!.provider_override).toEqual({ size: "Standard_D2s_v5" })
    const plain = addResource(diagram(), s, vm, "snet-b")
    expect(plain.diagram.resources.find((r) => r.id === plain.id)!.provider_override).toBeUndefined()
  })
})

describe("admin password vaults", () => {
  const s: EditorSchema = { ...schema, types: [...schema.types,
    { type: "security.key_vault", label: "Key vault", category: "Security", fields: [], name_prefix: "kv", defaults: {} }] }

  it("New key vault makes one in the VM's resource group and points the VM at it", () => {
    const { diagram: d, id } = addReferenced(diagram(), s, "vm-1", "properties.credential_vault", "security.key_vault")
    const kv = d.resources.find((r) => r.id === id)!
    expect(kv.type).toBe("security.key_vault")
    expect(kv).toMatchObject({ resource_group: "rg" })
    expect(kv.container_id).toBeUndefined()
    expect(d.resources.find((r) => r.id === "vm-1")!.properties.credential_vault).toBe(id)
  })

  it("deleting the vault clears the VM's choice", () => {
    const { diagram: d, id } = addReferenced(diagram(), s, "vm-1", "properties.credential_vault", "security.key_vault")
    expect(remove(d, id).resources.find((r) => r.id === "vm-1")!.properties.credential_vault).toBeUndefined()
  })
})

describe("dropping a box into another container", () => {
  // From diagram(): rg (0,0) > vnet (24,56) > snet-a at (48,112) holding vm-1, snet-b at (384,112), 300x120.
  const at = (x: number, y: number, id = "vm-1") => {
    const d = diagram()
    return { ...d, resources: d.resources.map((r) => (r.id === id ? { ...r, canvas: { ...r.canvas, x, y } } : r)) }
  }

  it("moves a box into the subnet it's dropped on, where it was dropped", () => {
    const r = dropMove(at(352, 8), schema, ["vm-1"]) // vm-1 now at (400,120): its centre is in snet-b
    if ("error" in r) throw new Error(r.error)
    const vm = r.diagram.resources.find((x) => x.id === "vm-1")!
    expect(r.moves).toBe(1)
    expect(vm.container_id).toBe("snet-b")
    expect(vm.canvas).toMatchObject({ x: 16, y: 8 })
    expect(r.diagram.edges.find((e) => e.source === "vm-1" && e.relationship === "deployed_in")?.target).toBe("snet-b")
  })

  it("leaves a box that stays in its own container alone", () => {
    const r = dropMove(at(40, 60), schema, ["vm-1"])
    expect("error" in r ? r.error : r.moves).toBe(0)
  })

  it("refuses a container its type can't sit in, saying why", () => {
    const r = dropMove(at(52, 288), schema, ["vm-1"]) // on the VNet, below the subnets
    expect("error" in r && r.error).toMatch(/VM can't go in a vnet: it sits in a subnet/)
    const out = dropMove(at(1952, 1888), schema, ["vm-1"])
    expect("error" in out && out.error).toMatch(/vm-1 has to sit in a subnet/)
  })

  it("grows the container when a box is dropped near its edge, and pulls it off the top", () => {
    const r = dropMove(at(120, 20), schema, ["vm-1"]) // snet-a is 300x200: vm-1 now hangs off the right
    if ("error" in r) throw new Error(r.error)
    const vm = r.diagram.resources.find((x) => x.id === "vm-1")!
    const snet = r.diagram.resources.find((x) => x.id === "snet-a")!
    expect(r.moves).toBe(0)
    expect(vm.canvas).toMatchObject({ x: 120, y: 56 })
    expect(snet.canvas.width).toBe(120 + 220 + 24)
  })

  it("keeps boxes carried along with their container", () => {
    const r = dropMove(at(30, 300, "snet-a"), schema, ["snet-a", "vm-1"])
    if ("error" in r) throw new Error(r.error)
    expect(r.diagram.resources.find((x) => x.id === "vm-1")?.container_id).toBe("snet-a")
  })
})

describe("fitting a container to its contents", () => {
  it("shrink-wraps a subnet without moving its boxes on screen", () => {
    const d = diagram()
    d.resources = d.resources.map((r) => (r.id === "vm-1" ? { ...r, canvas: { x: 60, y: 90 } } : r))
    const out = fitToContents(d, "snet-a")
    const snet = out.resources.find((r) => r.id === "snet-a")!
    const vm = out.resources.find((r) => r.id === "vm-1")!
    expect(vm.canvas).toMatchObject({ x: 24, y: 56 })
    expect(snet.canvas).toMatchObject({ x: 24 + 36, y: 56 + 34, width: 24 + 220 + 24, height: 56 + 84 + 24 })
  })

  it("gives an empty container the smallest size", () => {
    const out = fitToContents(diagram(), "snet-b")
    expect(out.resources.find((r) => r.id === "snet-b")!.canvas).toMatchObject({ width: 160, height: 100 })
  })
})

describe("Azure Bastion and reserved subnets", () => {
  const bas: ResourceType = "network.bastion"
  const withBastion: EditorSchema = { ...schema, types: [...schema.types,
    { type: bas, label: "Azure Bastion", category: "Networking", fields: [], parents: ["network.subnet", "network.vpc"], name_prefix: "bas", defaults: { azure: { bastion_sku: "basic" } } }] }
  const addressed = (): Diagram => {
    const d = diagram()
    const cidr: Record<string, string> = { vnet: "10.0.0.0/16", "snet-a": "10.0.0.0/24", "snet-b": "10.0.1.0/24" }
    return { ...d, resources: d.resources.map((r) => (cidr[r.id] ? { ...r, properties: { cidr_block: cidr[r.id] } } : r)) }
  }

  it("makes AzureBastionSubnet on the first free /26 and puts Bastion in it", () => {
    const { diagram: d, id } = addBastion(addressed(), withBastion, "snet-a") // dropped on a VM subnet: goes to its VNet
    const b = d.resources.find((r) => r.id === id)!
    const sn = d.resources.find((r) => r.id === b.container_id)!
    expect(b.type).toBe(bas)
    expect(sn).toMatchObject({ name: "AzureBastionSubnet", container_id: "vnet", properties: { cidr_block: "10.0.2.0/26" } })
    expect(d.edges).toContainEqual(expect.objectContaining({ source: id, target: sn.id, relationship: "deployed_in" }))
  })

  it("reuses an existing AzureBastionSubnet", () => {
    const once = addBastion(addressed(), withBastion, "vnet").diagram
    const twice = addBastion(once, withBastion, "vnet").diagram
    expect(twice.resources.filter((r) => r.name === "AzureBastionSubnet")).toHaveLength(1)
  })

  it("keeps reserved subnets for their own service", () => {
    const d = addBastion(addressed(), withBastion, "vnet").diagram
    const sn = d.resources.find((r) => r.name === "AzureBastionSubnet")!
    const vm1 = d.resources.find((r) => r.id === "vm-1")!
    expect(reservedProblem(vm1, sn)).toBe("AzureBastionSubnet is only for Azure Bastion.")
    expect(moveOptions(d, "vm-1", withBastion).map((r) => r.id)).not.toContain(sn.id)
    const b = d.resources.find((r) => r.type === bas)!
    expect(reservedProblem(b, d.resources.find((r) => r.id === "snet-b")!)).toMatch(/goes in a subnet named AzureBastionSubnet/)
    expect(reservedProblem(b, d.resources.find((r) => r.id === "vnet")!)).toMatch(/Only the Developer SKU/)
    expect(reservedProblem({ ...b, properties: { azure: { bastion_sku: "developer" } } }, d.resources.find((r) => r.id === "vnet")!)).toBeNull()
    // Dragging the VM into Bastion's subnet snaps back with the reason.
    const p = { x: 0, y: 0 }
    for (let r = sn; r; r = d.resources.find((x) => x.id === r.container_id)!) { p.x += r.canvas.x; p.y += r.canvas.y; if (!r.container_id) break }
    const moved = { ...d, resources: d.resources.map((r) => (r.id === "vm-1" ? { ...r, container_id: undefined, canvas: { ...r.canvas, x: p.x + 10, y: p.y + 60 } } : r)) }
    expect(dropMove(moved, withBastion, ["vm-1"])).toEqual({ error: "AzureBastionSubnet is only for Azure Bastion." })
  })
})

describe("private endpoints", () => {
  const types = [...schema.types,
    { type: "network.private_endpoint" as ResourceType, label: "Private endpoint", category: "Networking", fields: [], parents: ["network.subnet" as ResourceType], name_prefix: "pe", defaults: { azure: { pe_subresource: "blob" as const } } },
    { type: "network.private_dns_zone" as ResourceType, label: "Private DNS zone", category: "Networking", fields: [], name_prefix: "privatelink", off_canvas: true, defaults: {} }]
  const s2: EditorSchema = { ...schema, types }

  it("adds the endpoint, its zone and the zone's link in one go", () => {
    const { diagram: d, id } = addPrivateEndpoint(diagram(), s2, "st", "snet-b", "file")
    const pe = d.resources.find((r) => r.id === id)!
    expect(pe).toMatchObject({ name: "pe-st-file", container_id: "snet-b", properties: { azure: { pe_subresource: "file" } } })
    const zone = d.resources.find((r) => r.type === "network.private_dns_zone")!
    expect(zone).toMatchObject({ name: "privatelink.file.core.windows.net", resource_group: "rg" })
    const rels = d.edges.map((e) => `${e.source} ${e.relationship} ${e.target}`)
    expect(rels).toEqual(expect.arrayContaining([`${id} private_link_to st`, `${id} registers_in ${zone.id}`, `${zone.id} linked_to vnet`]))
  })

  it("reuses the zone and its link for a second endpoint", () => {
    const once = addPrivateEndpoint(diagram(), s2, "st", "snet-b", "blob").diagram
    const twice = addPrivateEndpoint(once, s2, "st", "snet-a", "blob")
    expect(twice.diagram.resources.filter((r) => r.type === "network.private_dns_zone")).toHaveLength(1)
    expect(twice.diagram.edges.filter((e) => e.relationship === "linked_to")).toHaveLength(1)
    expect(twice.diagram.resources.find((r) => r.id === twice.id)!.name).toBe("pe-st-blob-2")
  })
})
