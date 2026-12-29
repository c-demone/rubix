import { withAzure } from "./clouds"
import type { EditorSchema, RelationshipRule } from "./api"
import { ICON, ICON_GAP, isIcon, LEAF_H, LEAF_W, sizeOf } from "./layout"
import { GROUP, hasGroup, resourceGroupOf } from "./grants"
import { defaultGroup, setGroup } from "./groups"
import { OFF_CANVAS } from "./offCanvas"
import { setAt } from "./paths"
import type { AzureProperties, Diagram, Edge, Relationship, Resource } from "../types/ir"

/**
 * Diagram edits behind the right-click menu and shortcuts. Each takes a
 * diagram and returns a new one, so the store can wrap any of them in one
 * undoable edit() and tests can check them without React.
 */

const STRUCTURAL: Relationship[] = ["belongs_to", "deployed_in"]
const PAD = 24 // space between a container's edge and its children
const HEAD = 56 // container title bar

const byId = (d: Diagram) => new Map(d.resources.map((r) => [r.id, r]))

/** Every resource inside id, at any depth. For a resource group, everything deployed in it and what those hold. */
export function descendants(d: Diagram, id: string): string[] {
  const out: string[] = []
  if (d.resources.find((r) => r.id === id)?.type === GROUP) {
    const all = new Set<string>()
    for (const r of d.resources) {
      if (r.id !== id && resourceGroupOf(d, r.id) === id) for (const x of [r.id, ...descendants(d, r.id)]) all.add(x)
    }
    return [...all]
  }
  const walk = (pid: string) => {
    for (const r of d.resources) if (r.container_id === pid) { out.push(r.id); walk(r.id) }
  }
  walk(id)
  return out
}

/** "compute-4" → "compute-5"; "web" → "web-2"; storage accounts get no hyphen ("st" → "st2"). */
/** "Custom role 1" → "custom-role-1", for ids. */
const slug = (s: string) => s.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") || "res"

export function nextName(taken: Set<string>, base: string, hyphen = true): string {
  const m = base.match(/^(.*?)(-?)(\d+)$/)
  const stem = m ? m[1] : base
  const sep = m ? m[2] : hyphen ? "-" : ""
  let n = m ? Number(m[3]) + 1 : 2
  while (taken.has(`${stem}${sep}${n}`)) n++
  return `${stem}${sep}${n}`
}

type Box = { x: number; y: number; w: number; h: number }
const boxOf = (r: Resource): Box => ({ x: r.canvas.x, y: r.canvas.y, ...sizeOf(r) })
/** Whether two boxes overlap or sit closer than PAD apart. */
const crowds = (a: Box, b: Box) => a.x < b.x + b.w + PAD && b.x < a.x + a.w + PAD && a.y < b.y + b.h + PAD && b.y < a.y + a.h + PAD

/**
 * Moves siblings out of the way of id, which just grew or arrived. A sibling
 * in the way goes right or down, whichever is the shorter move, and anything
 * it then lands on moves too, so nothing ends up overlapping or crowded.
 */
function clearAround(res: Resource[], id: string): Resource[] {
  const at = new Map(res.map((r) => [r.id, r]))
  const parent = at.get(id)?.container_id
  const siblings = res.filter((r) => r.container_id === parent && !OFF_CANVAS.has(r.type)).map((r) => r.id)
  const queue = [id]
  for (let guard = 0; queue.length && guard < 1000; guard++) {
    const aid = queue.shift()!
    const a = boxOf(at.get(aid)!)
    for (const sid of siblings) {
      if (sid === aid || sid === id) continue // the box that grew stays put
      const s = at.get(sid)!
      const b = boxOf(s)
      if (!crowds(a, b)) continue
      const dx = a.x + a.w + PAD - b.x
      const dy = a.y + a.h + PAD - b.y
      const moved = { ...s, canvas: { ...s.canvas, ...(dx <= dy ? { x: s.canvas.x + dx } : { y: s.canvas.y + dy }) } }
      at.set(sid, moved)
      queue.push(sid)
    }
  }
  return res.map((r) => at.get(r.id)!)
}

/**
 * Makes containers big enough for their children, up the chain. A container
 * that grows pushes any neighbour it would now cover (or crowd) out of the
 * way, and its own container grows to fit them in turn.
 */
function fit(d: Diagram, id: string | undefined): Diagram {
  let res = d.resources
  while (id) {
    const box = res.find((r) => r.id === id)
    if (!box) break
    const kids = res.filter((r) => r.container_id === id && !OFF_CANVAS.has(r.type))
    const oldW = box.canvas.width ?? 0
    const oldH = box.canvas.height ?? 0
    const w = Math.max(oldW, ...kids.map((k) => k.canvas.x + sizeOf(k).w + PAD))
    const h = Math.max(oldH, ...kids.map((k) => k.canvas.y + sizeOf(k).h + PAD))
    if (w === oldW && h === oldH) break
    res = res.map((r) => (r.id === id ? { ...r, canvas: { ...r.canvas, width: w, height: h } } : r))
    res = clearAround(res, id)
    id = box.container_id
  }
  return { ...d, resources: res }
}

/** A free spot in a container: left edge, below everything already in it. */
function freeSpot(d: Diagram, parentId: string, skip?: string, type?: Resource["type"]): { x: number; y: number } {
  const siblings = d.resources.filter((x) => x.container_id === parentId && x.id !== skip && !OFF_CANVAS.has(x.type))
  // An endpoint icon joins the row of icons already there.
  const icons = siblings.filter((x) => isIcon(x.type))
  if (type && isIcon(type) && icons.length) {
    const last = icons.reduce((a, b) => (b.canvas.y > a.canvas.y || (b.canvas.y === a.canvas.y && b.canvas.x > a.canvas.x) ? b : a))
    return { x: last.canvas.x + ICON + ICON_GAP, y: last.canvas.y }
  }
  return { x: PAD, y: Math.max(HEAD, ...siblings.map((s) => s.canvas.y + sizeOf(s).h + PAD)) }
}

/** The closest place at or below `at` for a box outside any network, clear of the others there. */
function topSpot(d: Diagram, at: { x: number; y: number }, size: { width: number; height: number }): { x: number; y: number } {
  const others = d.resources.filter((r) => !r.container_id && !OFF_CANVAS.has(r.type)).map(boxOf)
  const box = { x: Math.round(at.x), y: Math.round(at.y), w: size.width, h: size.height }
  for (let hit = others.find((o) => crowds(box, o)), n = 0; hit && n < 1000; hit = others.find((o) => crowds(box, o)), n++) box.y = hit.y + hit.h + PAD
  return { x: box.x, y: box.y }
}

/** The edge that ties r to its container: deployed_in for a subnet, belongs_to otherwise. */
function structuralEdge(r: Resource, parent: Resource, taken: Set<string>): Edge {
  const relationship: Relationship = parent.type === "network.subnet" ? "deployed_in" : "belongs_to"
  const id = nextName(taken, `e-${r.id}-${relationship}`)
  return { id, source: r.id, target: parent.id, relationship }
}

/**
 * Copies a box (not a container) into free space in the same container,
 * with its own outgoing connections (NSG, disks, storage) copied too.
 * Returns the new diagram and the copy's id.
 */
export function duplicate(d: Diagram, id: string): { diagram: Diagram; id: string } {
  const src = d.resources.find((r) => r.id === id)
  if (!src) return { diagram: d, id }
  const ids = new Set(d.resources.map((r) => r.id))
  const names = new Set(d.resources.map((r) => r.name))
  const copy: Resource = structuredClone(src)
  copy.id = nextName(ids, src.id)
  copy.name = nextName(names, src.name, src.type !== "storage.object")
  copy.canvas = src.container_id ? { ...src.canvas, ...freeSpot(d, src.container_id, undefined, src.type) } : { ...src.canvas, ...topSpot(d, { x: src.canvas.x, y: src.canvas.y + LEAF_H + PAD }, { width: LEAF_W, height: LEAF_H }) }
  const edgeIds = new Set(d.edges.map((e) => e.id))
  const edges = d.edges.filter((e) => e.source === id).map((e) => {
    const nid = nextName(edgeIds, `${e.id}-copy`)
    edgeIds.add(nid)
    return { ...structuredClone(e), id: nid, source: copy.id }
  })
  return { diagram: fit({ ...d, resources: [...d.resources, copy], edges: [...d.edges, ...edges] }, copy.container_id), id: copy.id }
}

/** Deletes a box, everything inside it and every connection touching them. */
export function remove(d: Diagram, id: string): Diagram {
  const gone = new Set([id, ...descendants(d, id)])
  return {
    ...d,
    // A VM whose password vault is deleted goes back to having none.
    resources: d.resources.filter((r) => !gone.has(r.id)).map((r) =>
      r.properties?.credential_vault && gone.has(r.properties.credential_vault) ? setAt(r, "properties.credential_vault", "") : r),
    // A deleted custom role takes its grants with it.
    edges: d.edges.filter((e) => !gone.has(e.source) && !gone.has(e.target) && !gone.has(String(e.properties?.role_definition ?? ""))),
  }
}

/**
 * A connection the context menu offers. `other` is the box at the far end;
 * source/target say which way the edge points (an NSG's menu offers
 * "subnet protected by NSG", with the subnet as source).
 */
export interface ConnectOption { other: string; source: string; target: string; relationship: Relationship; label: string }

/** Whether a connection of this kind already joins a to b (or b to a, for a symmetric one like peering). */
function linked(d: Diagram, a: string, b: string, rule: RelationshipRule): boolean {
  return d.edges.some((e) => e.relationship === rule.relationship &&
    ((e.source === a && e.target === b) || (!!rule.symmetric && e.source === b && e.target === a)))
}

/**
 * Connections the schema allows with id, in either direction, minus ones that
 * already exist. Structural ones are done by Move to. Connections id starts
 * come first; ones that end at it ("snet-a protected by" this NSG) follow.
 */
export function connectOptions(d: Diagram, id: string, schema: EditorSchema): ConnectOption[] {
  const me = d.resources.find((r) => r.id === id)
  if (!me) return []
  const out: ConnectOption[] = []
  const seen = new Set<string>()
  const offer = (source: Resource, target: Resource, rule: RelationshipRule, other: string) => {
    const key = `${rule.relationship}:${[source.id, target.id].sort().join("|")}`
    if (seen.has(key) || linked(d, source.id, target.id, rule) || (rule.symmetric && linked(d, target.id, source.id, rule))) return
    seen.add(key)
    out.push({ other, source: source.id, target: target.id, relationship: rule.relationship, label: rule.label })
  }
  for (const rule of schema.relationships) {
    if (rule.structural || rule.grant) continue
    const from = (r: Resource) => !rule.sources?.length || rule.sources.includes(r.type)
    for (const o of d.resources.filter((x) => !OFF_CANVAS.has(x.type))) { // only boxes: a line needs two ends on the canvas
      if (o.id === id) continue
      if (from(me) && rule.targets.includes(o.type)) offer(me, o, rule, o.id)
    }
  }
  for (const rule of schema.relationships) {
    if (rule.structural || rule.grant || !rule.targets.includes(me.type)) continue
    for (const o of d.resources.filter((x) => !OFF_CANVAS.has(x.type))) {
      if (o.id === id || (rule.sources?.length && !rule.sources.includes(o.type))) continue
      offer(o, me, rule, o.id)
    }
  }
  return out
}

/** Adds a connection. */
export function connect(d: Diagram, source: string, target: string, relationship: Relationship): Diagram {
  const id = nextName(new Set(d.edges.map((e) => e.id)), `e-${source}-${relationship}`)
  return { ...d, edges: [...d.edges, { id, source, target, relationship }] }
}

/**
 * What a route can name as its firewall: an Azure Firewall in the diagram, or
 * an existing network (the hub) whose firewall address is filled in.
 */
export const isFirewall = (r: Resource) => r.type === "network.firewall" || (r.type === "network.existing_vnet" && !!r.properties.azure?.hub_firewall_ip)

/** How a firewall is named in menus. */
export const firewallName = (r: Resource) => (r.type === "network.firewall" ? r.name : `${r.name}'s firewall`)

/**
 * Firewalls a route table could send all its traffic (0.0.0.0/0) to: every
 * firewall except the one its default route already uses.
 */
export function routeAllOptions(d: Diagram, id: string): Resource[] {
  const rt = d.resources.find((r) => r.id === id)
  if (rt?.type !== "network.route_table") return []
  const current = (rt.properties.routes ?? []).find((x) => x.address_prefix === "0.0.0.0/0")?.next_hop_firewall
  return d.resources.filter((r) => isFirewall(r) && r.id !== current)
}

/** Points a route table's 0.0.0.0/0 route at a firewall, adding the route if there isn't one. */
export function routeAllTo(d: Diagram, id: string, firewall: string): Diagram {
  return {
    ...d,
    resources: d.resources.map((r) => {
      if (r.id !== id) return r
      const routes = [...(r.properties.routes ?? [])]
      const i = routes.findIndex((x) => x.address_prefix === "0.0.0.0/0")
      const hop = { next_hop_type: "VirtualAppliance" as const, next_hop_firewall: firewall, next_hop_ip: undefined }
      if (i >= 0) routes[i] = { ...routes[i], ...hop }
      else routes.unshift({ name: "default", address_prefix: "0.0.0.0/0", ...hop })
      return { ...r, properties: { ...r.properties, routes } }
    }),
  }
}

/** A subnet in a network peered with a hub, and whether its internet traffic goes through the hub's firewall. */
export interface HubSubnet { subnet: Resource; through: boolean; nat?: Resource }

/** The subnets that could send their traffic through a hub's firewall. Azure's own (firewall, Bastion) can't. */
export function hubSubnets(d: Diagram, hub: string): HubSubnet[] {
  const all = byId(d)
  const peers = peersOf(d, hub)
  const target = (id: string, rel: Relationship) => all.get(d.edges.find((e) => e.source === id && e.relationship === rel)?.target ?? "")
  return d.resources.filter((r) => r.type === "network.subnet" && peers.has(r.container_id ?? "") && !RESERVED[r.name]).map((subnet) => {
    const route = (target(subnet.id, "routed_by")?.properties.routes ?? []).find((x) => x.address_prefix === "0.0.0.0/0")
    const ip = all.get(hub)?.properties.azure?.hub_firewall_ip
    // A secured Virtual WAN hub gives its networks the route itself, unless theirs says otherwise.
    if (all.get(hub)?.properties.azure?.hub_secured) {
      const nat = target(subnet.id, "egress_via")
      return { subnet, through: !route && !nat, nat }
    }
    return { subnet, through: route?.next_hop_firewall === hub || (!!ip && route?.next_hop_ip === ip), nat: target(subnet.id, "egress_via") }
  })
}

/**
 * Sends the internet traffic of every subnet in the hub's peers through its
 * firewall: subnets with a route table get the route in it, the rest share one
 * new route table per resource group.
 */
export function routeThroughHub(d: Diagram, schema: EditorSchema, hub: string): Diagram {
  let out = d
  const made = new Map<string, string>() // resource group -> its new route table
  for (const { subnet, through } of hubSubnets(d, hub)) {
    if (through) continue
    const own = out.edges.find((e) => e.source === subnet.id && e.relationship === "routed_by")?.target
    const group = resourceGroupOf(out, subnet.id)
    let table = own ?? made.get(group)
    if (!table) {
      const rt = addResource(out, schema, "network.route_table", group || undefined)
      const taken = new Set(d.resources.map((r) => r.name))
      const base = "rt-to-hub"
      const name = taken.has(base) || made.size ? nextName(new Set([...taken, ...out.resources.map((r) => r.name)]), base) : base
      out = { ...rt.diagram, resources: rt.diagram.resources.map((r) => (r.id === rt.id ? { ...r, name } : r)) }
      table = rt.id
      made.set(group, table)
    }
    if (!own) out = connect(out, subnet.id, table, "routed_by")
    out = routeAllTo(out, table, hub)
  }
  return out
}

/** The networks peered with a hub. */
const peersOf = (d: Diagram, hub: string) => new Set(d.edges.filter((e) => e.relationship === "peered_with" && (e.source === hub || e.target === hub)).map((e) => (e.source === hub ? e.target : e.source)))

/** The private DNS zones that endpoints in the hub's peers register in, and whether each is the hub's own. */
export function hubZones(d: Diagram, hub: string): { zone: Resource; shared: boolean }[] {
  const all = byId(d)
  const peers = peersOf(d, hub)
  const used = new Set(d.edges.filter((e) => e.relationship === "registers_in" && peers.has(all.get(all.get(e.source)?.container_id ?? "")?.container_id ?? "")).map((e) => e.target))
  return d.resources.filter((r) => used.has(r.id)).map((zone) => ({ zone, shared: zone.properties.azure?.zone_hub === hub }))
}

/** Whether the hub's DNS servers are filled in but a peered network doesn't use them yet. */
export const hubDnsServersUnused = (d: Diagram, hub: string): boolean => {
  const want = d.resources.find((r) => r.id === hub)?.properties.azure?.hub_dns_servers ?? []
  const peers = peersOf(d, hub)
  return want.length > 0 && d.resources.some((r) => r.type === "network.vpc" && peers.has(r.id) && (r.properties.dns_servers ?? []).join() !== want.join())
}

/**
 * Moves the peered networks to the organisation's DNS: their endpoints
 * register in the hub's shared zones instead of zones Rubix makes (whose links
 * go: the owner links theirs), and they use its DNS servers when it has any.
 */
export function withHubDns(d: Diagram, hub: string): Diagram {
  const h = d.resources.find((r) => r.id === hub)
  const zones = new Set(h?.properties.azure?.hub_dns_zones ? hubZones(d, hub).map((z) => z.zone.id) : [])
  const servers = h?.properties.azure?.hub_dns_servers ?? []
  const peers = peersOf(d, hub)
  return {
    ...d,
    edges: d.edges.filter((e) => !(e.relationship === "linked_to" && zones.has(e.source))),
    resources: d.resources.map((r) => zones.has(r.id) ? withAzure(r, { zone_hub: hub })
      : r.type === "network.vpc" && peers.has(r.id) && servers.length ? { ...r, properties: { ...r.properties, dns_servers: servers } } : r),
  }
}

/** Containers id may move into: allowed parent types, not its current parent, not inside itself. */
export function moveOptions(d: Diagram, id: string, schema: EditorSchema): Resource[] {
  const r = d.resources.find((x) => x.id === id)
  const parents = schema.types.find((t) => t.type === r?.type)?.parents ?? []
  if (!r || !parents.length) return []
  const inside = new Set(descendants(d, id))
  return d.resources.filter((c) => parents.includes(c.type) && c.id !== r.container_id && c.id !== id && !inside.has(c.id) && !reservedProblem(r, c))
}

// ---- subnets Azure reserves -------------------------------------------------------

/** Subnets Azure keeps for one service, and the type that may sit in each. */
const RESERVED: Record<string, Resource["type"]> = {
  AzureFirewallSubnet: "network.firewall",
  AzureFirewallManagementSubnet: "network.firewall",
  AzureBastionSubnet: "network.bastion",
}
const SERVICE: Partial<Record<Resource["type"], string>> = { "network.firewall": "Azure Firewall", "network.bastion": "Azure Bastion" }
const HOME: Partial<Record<Resource["type"], string>> = { "network.firewall": "AzureFirewallSubnet", "network.bastion": "AzureBastionSubnet" }

/**
 * Why r can't go in parent although the schema allows the parent's type:
 * Azure's reserved subnets hold only their own service, which goes nowhere
 * else (Bastion's Developer SKU sits in the virtual network). Null when fine.
 */
export function reservedProblem(r: Pick<Resource, "type" | "properties">, parent: Resource): string | null {
  const home = HOME[r.type]
  if (parent.type === "network.subnet") {
    const owner = RESERVED[parent.name]
    if (owner && owner !== r.type) return `${parent.name} is only for ${SERVICE[owner]}.`
    if (home && parent.name !== home) return `${SERVICE[r.type]} goes in a subnet named ${home}, not ${parent.name}.`
  }
  if (r.type === "network.bastion" && parent.type === "network.vpc" && r.properties.azure?.bastion_sku !== "developer") {
    return `Only the Developer SKU of Azure Bastion sits in the virtual network directly; others go in ${home}.`
  }
  return null
}

/**
 * Adds Azure Bastion where it belongs for a drop on `parentId`: into an
 * AzureBastionSubnet, else into the virtual network the drop landed in (or
 * whose subnet it landed on), making AzureBastionSubnet there first, on the
 * first free /26, unless it already exists. One edit, so one undo.
 */
export function addBastion(d: Diagram, schema: EditorSchema, parentId?: string, at?: { x: number; y: number }): { diagram: Diagram; id: string } {
  const all = byId(d)
  const parent = parentId ? all.get(parentId) : undefined
  if (!parent || (parent.type === "network.subnet" && parent.name === RESERVED_BASTION)) return addResource(d, schema, "network.bastion", parentId, at)
  const vnet = parent.type === "network.vpc" ? parent : parent.container_id ? all.get(parent.container_id) : undefined
  if (!vnet || vnet.type !== "network.vpc") return addResource(d, schema, "network.bastion", parentId, at)
  const existing = d.resources.find((r) => r.type === "network.subnet" && r.container_id === vnet.id && r.name === RESERVED_BASTION)
  if (existing) return addResource(d, schema, "network.bastion", existing.id)
  const made = addResource(d, schema, "network.subnet", vnet.id)
  const space = parseCidr(vnet.properties.cidr_block)
  const used = d.resources.filter((r) => r.type === "network.subnet" && r.container_id === vnet.id)
    .map((r) => parseCidr(r.properties.cidr_block)).filter((x): x is Range => !!x)
  const cidr = space ? firstFree(space, 26, used) : undefined
  const named: Diagram = { ...made.diagram, resources: made.diagram.resources.map((r) => r.id !== made.id ? r
    : { ...r, name: RESERVED_BASTION, properties: { ...r.properties, ...(cidr ? { cidr_block: cidr } : {}) } }) }
  return addResource(named, schema, "network.bastion", made.id)
}
const RESERVED_BASTION = "AzureBastionSubnet"

/**
 * Moves a box into another container: sets container_id, swaps the
 * structural edge (the compiler reads edges first), places it below its new
 * siblings and grows the container (and moves its neighbours) to fit.
 */
export function moveTo(d: Diagram, id: string, parentId: string, at?: { x: number; y: number }): Diagram {
  const all = byId(d)
  const r = all.get(id)
  const parent = all.get(parentId)
  if (!r || !parent) return d
  if (parent.type === GROUP) return setGroup(d, id, parentId)
  const moved: Resource = { ...r, container_id: parentId, canvas: { ...r.canvas, ...(at ?? freeSpot(d, parentId, id)) } }
  const edges = d.edges.filter((e) => !(e.source === id && STRUCTURAL.includes(e.relationship)))
  const edge = structuralEdge(moved, parent, new Set(edges.map((e) => e.id)))
  return fit({ ...d, resources: d.resources.map((x) => (x.id === id ? moved : x)), edges: [...edges, edge] }, parentId)
}

// ---- connecting by drag -------------------------------------------------------

export interface Link { source: string; target: string; relationship: Relationship }

/**
 * The connection the schema allows between two boxes, in whichever direction
 * is valid (dragging from an NSG to a VM still makes "VM protected by NSG").
 * Null when none is allowed or it already exists.
 */
export function linkBetween(d: Diagram, schema: EditorSchema, a: string, b: string): Link | null {
  if (a === b) return null
  const all = byId(d)
  const ra = all.get(a)
  const rb = all.get(b)
  if (!ra || !rb) return null
  for (const [src, tgt] of [[ra, rb], [rb, ra]]) {
    for (const rule of schema.relationships) {
      if (rule.structural || rule.grant || !rule.targets.includes(tgt.type)) continue
      if (rule.sources?.length && !rule.sources.includes(src.type)) continue
      if (linked(d, src.id, tgt.id, rule)) return null
      return { source: src.id, target: tgt.id, relationship: rule.relationship }
    }
  }
  return null
}

// ---- address ranges -------------------------------------------------------------

type Range = [number, number]

function parseCidr(c?: string): Range | null {
  const m = c?.trim().match(/^(\d+)\.(\d+)\.(\d+)\.(\d+)\/(\d+)$/)
  if (!m) return null
  const ip = ((+m[1] << 24) >>> 0) + (+m[2] << 16) + (+m[3] << 8) + +m[4]
  const size = 2 ** (32 - +m[5])
  const start = ip - (ip % size)
  return [start, start + size - 1]
}

const toCidr = (start: number, bits: number) =>
  `${start >>> 24}.${(start >> 16) & 255}.${(start >> 8) & 255}.${start & 255}/${bits}`

const overlaps = (a: Range, b: Range) => a[0] <= b[1] && b[0] <= a[1]

/** First free block of `bits` inside `within`, avoiding `used`. */
function firstFree(within: Range, bits: number, used: Range[]): string | undefined {
  const size = 2 ** (32 - bits)
  for (let s = within[0]; s + size - 1 <= within[1]; s += size) {
    const r: Range = [s, s + size - 1]
    if (!used.some((u) => overlaps(u, r))) return toCidr(s, bits)
  }
}

/**
 * An address range for a new VNet (the first free 10.x.0.0/16) or subnet (the
 * first free /24 inside its VNet), so new boxes start valid and never overlap.
 */
export function nextCidr(d: Diagram, type: Resource["type"], parentId?: string): string | undefined {
  const cidrs = (rs: Resource[]) => rs.flatMap((r) => {
    const own = [r.properties.cidr_block, ...((r.properties.additional_cidrs as string[] | undefined) ?? [])]
    return own.map(parseCidr).filter((x): x is Range => !!x)
  })
  if (type === "network.vpc") {
    return firstFree(parseCidr("10.0.0.0/8")!, 16, cidrs(d.resources.filter((r) => r.type === "network.vpc")))
  }
  if (type === "network.subnet") {
    const vnet = d.resources.find((r) => r.id === parentId)
    const space = parseCidr(vnet?.properties.cidr_block)
    if (!space) return undefined
    // A /24, or the whole VNet when it is smaller than that.
    const bits = Math.max(24, 32 - Math.log2(space[1] - space[0] + 1))
    return firstFree(space, bits, cidrs(d.resources.filter((r) => r.type === "network.subnet" && r.container_id === parentId)))
  }
}

// ---- adding from the toolbox ------------------------------------------------------

/** Starting sizes for new containers. */
const NEW_BOX: Partial<Record<Resource["type"], { width: number; height: number }>> = {
  "network.vpc": { width: 520, height: 300 },
  "network.subnet": { width: 300, height: 180 },
}

/** Absolute canvas position of a box (its own x/y plus every container's). */
export function absolute(d: Diagram, id: string): { x: number; y: number } {
  const all = byId(d)
  let x = 0, y = 0
  for (let r = all.get(id); r; r = r.container_id ? all.get(r.container_id) : undefined) {
    x += r.canvas.x
    y += r.canvas.y
  }
  return { x, y }
}

/**
 * The innermost container under a point (absolute canvas coordinates) that a
 * new box of `type` may go in; undefined when there is none.
 */
export function dropTarget(d: Diagram, schema: EditorSchema, type: Resource["type"], at: { x: number; y: number }): string | undefined {
  const parents = schema.types.find((t) => t.type === type)?.parents ?? []
  let best: { id: string; depth: number } | undefined
  for (const r of d.resources) {
    if (!parents.includes(r.type) || !r.canvas.width || !r.canvas.height) continue
    const p = absolute(d, r.id)
    if (at.x < p.x || at.y < p.y || at.x > p.x + r.canvas.width || at.y > p.y + r.canvas.height) continue
    let depth = 0
    for (let c = r.container_id; c; c = d.resources.find((x) => x.id === c)?.container_id) depth++
    if (!best || depth > best.depth) best = { id: r.id, depth }
  }
  return best?.id
}

/**
 * Adds a new resource of `type` from the schema's defaults. In a container,
 * it goes at `at` (absolute) when given, else in free space; the structural
 * edge is added and the container grows to fit. Outside a network it needs a
 * resource group: the one passed as `parentId`, else the diagram's usual one,
 * else a new one made with it. Returns the new id.
 */
export function addResource(d0: Diagram, schema: EditorSchema, type: Resource["type"], parentId0?: string, at?: { x: number; y: number }): { diagram: Diagram; id: string } {
  let d = d0
  let parentId = parentId0
  let group = ""
  if (parentId && d.resources.find((r) => r.id === parentId)?.type === GROUP) { group = parentId; parentId = undefined }
  if (!parentId && !group && hasGroup(type)) {
    group = defaultGroup(d)
    if (!group) { const made = addResource(d, schema, GROUP); d = made.diagram; group = made.id }
  }
  const grouped = group && hasGroup(type) ? { resource_group: group } : {}
  const info = schema.types.find((t) => t.type === type)
  const prefix = info?.name_prefix ?? "res"
  const ids = new Set(d.resources.map((r) => r.id))
  const names = new Set(d.resources.map((r) => r.name))
  const hyphen = type !== "storage.object"
  const offCanvas = OFF_CANVAS.has(type)
  // "Custom role 1" is a display name. Everything else becomes an Azure name, where a space isn't allowed.
  const first = type === "identity.role_definition" ? `${prefix} 1` : hyphen ? `${prefix}-1` : `${prefix}1`
  const name = names.has(first) ? nextName(names, first, hyphen) : first
  const id = ids.has(name) ? nextName(ids, name) : name

  const properties = structuredClone(info?.defaults ?? {})
  const cidr = nextCidr(d, type, parentId)
  if (cidr) properties.cidr_block = cidr

  const parent = parentId ? d.resources.find((r) => r.id === parentId) : undefined
  if (offCanvas) {
    // Not a box: no position, and the container doesn't grow for it.
    const base = slug(name)
    const r: Resource = { id: ids.has(base) ? nextName(ids, base) : base, type, name, provider: d.metadata.provider, properties, canvas: { x: 0, y: 0 }, ...grouped,
      ...(parent ? { container_id: parent.id } : {}) }
    let next: Diagram = { ...d, resources: [...d.resources, r] }
    if (parent) next = { ...next, edges: [...next.edges, structuralEdge(r, parent, new Set(next.edges.map((e) => e.id)))] }
    return { diagram: next, id: r.id }
  }
  let pos: { x: number; y: number }
  const size = NEW_BOX[type] ?? (isIcon(type) ? { width: ICON, height: ICON } : { width: LEAF_W, height: LEAF_H })
  if (parent && at) {
    const p = absolute(d, parent.id)
    pos = { x: Math.max(PAD / 2, Math.round(at.x - p.x - size.width / 2)), y: Math.max(HEAD, Math.round(at.y - p.y - size.height / 2)) }
    // Dropped on top of something already there: use the free spot instead.
    const hit = d.resources.some((s) => s.container_id === parent.id &&
      pos.x < s.canvas.x + sizeOf(s).w && s.canvas.x < pos.x + size.width &&
      pos.y < s.canvas.y + sizeOf(s).h && s.canvas.y < pos.y + size.height)
    if (hit) pos = freeSpot(d, parent.id)
  } else if (parent) {
    pos = freeSpot(d, parent.id, undefined, type)
  } else {
    // Dropped: centred on the pointer. Added by click: below everything, in line with the leftmost box;
    // a hub goes above, where architecture diagrams have it.
    const top = d.resources.filter((r) => !r.container_id && !OFF_CANVAS.has(r.type))
    pos = topSpot(d, at ? { x: at.x - size.width / 2, y: at.y - size.height / 2 }
      : top.length && type === "network.existing_vnet" ? { x: Math.min(...top.map((r) => r.canvas.x)), y: Math.min(...top.map((r) => r.canvas.y)) - size.height - 90 }
      : top.length ? { x: Math.min(...top.map((r) => r.canvas.x)), y: Math.max(...top.map((r) => r.canvas.y + sizeOf(r).h + 40)) } : { x: 0, y: 0 }, size)
  }

  const r: Resource = {
    id, type, name, provider: d.metadata.provider, properties,
    ...(info?.override_defaults ? { provider_override: structuredClone(info.override_defaults) } : {}),
    canvas: { ...pos, ...NEW_BOX[type] }, ...grouped,
    ...(parent ? { container_id: parent.id } : {}),
  }
  let next: Diagram = { ...d, resources: [...d.resources, r] }
  if (parent) next = { ...next, edges: [...next.edges, structuralEdge(r, parent, new Set(next.edges.map((e) => e.id)))] }
  return { diagram: fit(next, parent?.id), id }
}

/**
 * Makes a new resource of `type` in id's resource group and points id's
 * `path` at it: "New key vault" in a VM's admin password vault field.
 */
export function addReferenced(d: Diagram, schema: EditorSchema, id: string, path: string, type: Resource["type"]): { diagram: Diagram; id: string } {
  const made = addResource(d, schema, type, resourceGroupOf(d, id) || undefined)
  return {
    diagram: { ...made.diagram, resources: made.diagram.resources.map((r) => (r.id === id ? setAt(r, path, made.id) : r)) },
    id: made.id,
  }
}

// ---- dragging a box into another container -------------------------------------

/**
 * After a drag: each moved box whose centre now lies in a different container
 * moves into it, where it was dropped, if its type may sit there (the same
 * check as Move to). Boxes moved along with a moved container stay in it.
 * Returns the new diagram and how many boxes changed container, or the reason
 * the drop isn't allowed, in which case the caller puts everything back.
 */
export function dropMove(d: Diagram, schema: EditorSchema, moved: string[]): { diagram: Diagram; moves: number } | { error: string } {
  const all = byId(d)
  const set = new Set(moved)
  const label = (t: Resource["type"]) => schema.types.find((x) => x.type === t)?.label ?? t
  const a = (t: Resource["type"]) => (/^[aeiou]/i.test(label(t)) ? "an " : "a ") + label(t).toLowerCase()
  let out = d
  let moves = 0
  for (const id of moved) {
    const r = all.get(id)
    if (!r) continue
    // Moved with its container: it stays where it is inside it.
    let anc = r.container_id
    let carried = false
    for (; anc; anc = all.get(anc)?.container_id) if (set.has(anc)) { carried = true; break }
    if (carried) continue
    const p = absolute(out, id)
    const cx = p.x + sizeOf(r).w / 2, cy = p.y + sizeOf(r).h / 2
    const inside = new Set([id, ...descendants(out, id)])
    let best: { r: Resource; depth: number } | undefined
    for (const c of out.resources) {
      if (inside.has(c.id) || !c.canvas.width || !c.canvas.height) continue
      const q = absolute(out, c.id)
      if (cx < q.x || cy < q.y || cx > q.x + c.canvas.width || cy > q.y + c.canvas.height) continue
      let depth = 0
      for (let x = c.container_id; x; x = all.get(x)?.container_id) depth++
      if (!best || depth > best.depth) best = { r: c, depth }
    }
    const target = best?.r
    if ((target?.id ?? undefined) === (r.container_id ?? undefined)) {
      // Still in its own container: pull it back off the left and top edges,
      // and grow the container when it was dropped near the right or bottom.
      if (r.container_id) {
        const kept = out.resources.find((x) => x.id === id)!
        const x = Math.max(PAD, kept.canvas.x), y = Math.max(HEAD, kept.canvas.y)
        if (x !== kept.canvas.x || y !== kept.canvas.y) out = { ...out, resources: out.resources.map((q) => (q.id === id ? { ...q, canvas: { ...q.canvas, x, y } } : q)) }
        out = fit(out, r.container_id)
      }
      continue
    }
    const parents = schema.types.find((t) => t.type === r.type)?.parents ?? []
    if (!target) {
      if (parents.length) return { error: `${r.name} has to sit in ${parents.map(a).join(" or ")}.` }
      continue
    }
    if (!parents.includes(target.type)) {
      return { error: parents.length ? `${label(r.type)} can't go in ${a(target.type)}: it sits in ${parents.map(a).join(" or ")}.` : `${label(r.type)} can't go inside ${a(target.type)}.` }
    }
    const reserved = reservedProblem(r, target)
    if (reserved) return { error: reserved }
    const q = absolute(out, target.id)
    out = moveTo(out, id, target.id, { x: Math.max(0, Math.round(p.x - q.x)), y: Math.max(0, Math.round(p.y - q.y)) })
    moves++
  }
  return { diagram: out, moves }
}

/**
 * Shrinks (or grows) a container to just fit what's in it: its children are
 * shifted so the first sits PAD in from the left and just under the title,
 * the container moves by the same amount so nothing moves on screen, and
 * the containers it sits in grow if they have to.
 */
export function fitToContents(d: Diagram, id: string): Diagram {
  const box = d.resources.find((r) => r.id === id)
  if (!box) return d
  const kids = d.resources.filter((r) => r.container_id === id && !OFF_CANVAS.has(r.type))
  const MIN_W = 160, MIN_H = 100
  if (!kids.length) return { ...d, resources: d.resources.map((r) => (r.id === id ? { ...r, canvas: { ...r.canvas, width: MIN_W, height: MIN_H } } : r)) }
  const dx = PAD - Math.min(...kids.map((k) => k.canvas.x))
  const dy = HEAD - Math.min(...kids.map((k) => k.canvas.y))
  const w = Math.max(MIN_W, ...kids.map((k) => k.canvas.x + dx + sizeOf(k).w + PAD))
  const h = Math.max(MIN_H, ...kids.map((k) => k.canvas.y + dy + sizeOf(k).h + PAD))
  const resources = d.resources.map((r) => {
    if (r.id === id) return { ...r, canvas: { ...r.canvas, x: r.canvas.x - dx, y: r.canvas.y - dy, width: w, height: h } }
    if (r.container_id === id && !OFF_CANVAS.has(r.type)) return { ...r, canvas: { ...r.canvas, x: r.canvas.x + dx, y: r.canvas.y + dy } }
    return r
  })
  return fit({ ...d, resources }, box.container_id)
}

/** The innermost container (VNet, subnet) under a point, if any. */
export function containerAt(d: Diagram, at: { x: number; y: number }): string | undefined {
  let best: { id: string; depth: number } | undefined
  for (const c of d.resources) {
    if (!c.canvas.width || !c.canvas.height) continue
    const q = absolute(d, c.id)
    if (at.x < q.x || at.y < q.y || at.x > q.x + c.canvas.width || at.y > q.y + c.canvas.height) continue
    let depth = 0
    for (let x = c.container_id; x; x = d.resources.find((r) => r.id === x)?.container_id) depth++
    if (!best || depth > best.depth) best = { id: c.id, depth }
  }
  return best?.id
}

// ---- private endpoints ---------------------------------------------------------

/** The private DNS zone each subresource resolves through (Azure public cloud). */
export const PRIVATE_DNS_ZONES: Record<string, string> = {
  blob: "privatelink.blob.core.windows.net", file: "privatelink.file.core.windows.net", dfs: "privatelink.dfs.core.windows.net",
  queue: "privatelink.queue.core.windows.net", table: "privatelink.table.core.windows.net", web: "privatelink.web.core.windows.net",
  vault: "privatelink.vaultcore.azure.net",
}

/** What each target type offers an endpoint, most used first. */
export const SUBRESOURCES: Partial<Record<Resource["type"], string[]>> = {
  "storage.object": ["blob", "file", "dfs", "queue", "table", "web"],
  "security.key_vault": ["vault"],
}

/**
 * A private endpoint from `subnetId` to `targetId`'s `sub`, named
 * pe-<target>-<sub>, registered in the matching privatelink zone (made in the
 * endpoint's resource group if the diagram has none), and that zone linked
 * to the subnet's virtual network. One edit, so one undo.
 */
export function addPrivateEndpoint(d: Diagram, schema: EditorSchema, targetId: string, subnetId: string, sub: string): { diagram: Diagram; id: string } {
  const target = byId(d).get(targetId)
  const made = addResource(d, schema, "network.private_endpoint", subnetId)
  const names = new Set(d.resources.map((r) => r.name))
  const base = `pe-${target?.name ?? targetId}-${sub}`
  const name = names.has(base) ? nextName(names, base) : base
  let out: Diagram = { ...made.diagram, resources: made.diagram.resources.map((r) => r.id !== made.id ? r
    : withAzure({ ...r, name }, { pe_subresource: sub as AzureProperties["pe_subresource"] })) }
  out = connect(out, made.id, targetId, "private_link_to")
  return { diagram: ensureZone(out, schema, made.id), id: made.id }
}

/**
 * Registers endpoint `peId` in the privatelink zone for its subresource and
 * links that zone to the endpoint's virtual network, making the zone (in the
 * endpoint's resource group) when the diagram has none. Leaves what's done.
 * In a network peered with a hub that shares its zones, a new zone is the hub's.
 */
export function ensureZone(d: Diagram, schema: EditorSchema, peId: string): Diagram {
  const all = byId(d)
  const pe = all.get(peId)
  const zoneName = PRIVATE_DNS_ZONES[pe?.properties.azure?.pe_subresource ?? ""]
  if (!pe || !zoneName) return d
  let out = d
  let zone = d.resources.find((r) => r.type === "network.private_dns_zone" && r.name === zoneName)
  if (!zone) {
    const made = addResource(out, schema, "network.private_dns_zone", resourceGroupOf(out, peId) || undefined)
    const spoke = all.get(all.get(pe.container_id ?? "")?.container_id ?? "")?.id ?? ""
    const hub = d.resources.find((r) => r.type === "network.existing_vnet" && r.properties.azure?.hub_dns_zones && peersOf(d, r.id).has(spoke))
    out = { ...made.diagram, resources: made.diagram.resources.map((r) => (r.id === made.id
      ? withAzure({ ...r, name: zoneName }, hub ? { zone_hub: hub.id } : {}) : r)) }
    zone = out.resources.find((r) => r.id === made.id)!
  }
  const has = (s: string, t: string, rel: Relationship) => out.edges.some((e) => e.source === s && e.target === t && e.relationship === rel)
  const z = zone.id
  if (!out.edges.some((e) => e.source === peId && e.relationship === "registers_in")) out = connect(out, peId, z, "registers_in")
  const vnet = all.get(all.get(pe.container_id ?? "")?.container_id ?? "")
  if (vnet?.type === "network.vpc" && !zone.properties.azure?.zone_hub && !has(z, vnet.id, "linked_to")) out = connect(out, z, vnet.id, "linked_to")
  return out
}
