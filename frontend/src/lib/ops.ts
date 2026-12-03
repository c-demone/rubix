import type { EditorSchema, RelationshipRule } from "./api"
import { LEAF_H, LEAF_W } from "./layout"
import type { Diagram, Edge, Relationship, Resource } from "../types/ir"

/**
 * Diagram edits behind the right-click menu and shortcuts. Each takes a
 * diagram and returns a new one, so the store can wrap any of them in one
 * undoable edit() and tests can check them without React.
 */

const STRUCTURAL: Relationship[] = ["belongs_to", "deployed_in"]
const PAD = 24 // space between a container's edge and its children
const HEAD = 56 // container title bar

const byId = (d: Diagram) => new Map(d.resources.map((r) => [r.id, r]))

/** Every resource inside id, at any depth. */
export function descendants(d: Diagram, id: string): string[] {
  const out: string[] = []
  const walk = (pid: string) => {
    for (const r of d.resources) if (r.container_id === pid) { out.push(r.id); walk(r.id) }
  }
  walk(id)
  return out
}

/** "compute-4" → "compute-5"; "web" → "web-2"; storage accounts get no hyphen ("st" → "st2"). */
export function nextName(taken: Set<string>, base: string, hyphen = true): string {
  const m = base.match(/^(.*?)(-?)(\d+)$/)
  const stem = m ? m[1] : base
  const sep = m ? m[2] : hyphen ? "-" : ""
  let n = m ? Number(m[3]) + 1 : 2
  while (taken.has(`${stem}${sep}${n}`)) n++
  return `${stem}${sep}${n}`
}

/**
 * Makes containers big enough for their children, up the chain. When a box
 * grows, neighbours below or to the right of it in the same container move
 * by the same amount, so containers never end up on top of each other.
 */
function fit(d: Diagram, id: string | undefined): Diagram {
  let res = d.resources
  while (id) {
    const box = res.find((r) => r.id === id)
    if (!box) break
    const kids = res.filter((r) => r.container_id === id)
    const oldW = box.canvas.width ?? 0
    const oldH = box.canvas.height ?? 0
    const w = Math.max(oldW, ...kids.map((k) => k.canvas.x + (k.canvas.width ?? LEAF_W) + PAD))
    const h = Math.max(oldH, ...kids.map((k) => k.canvas.y + (k.canvas.height ?? LEAF_H) + PAD))
    if (w === oldW && h === oldH) break
    const { x, y } = box.canvas
    const dw = w - oldW
    const dh = h - oldH
    res = res.map((r) => {
      if (r.id === id) return { ...r, canvas: { ...r.canvas, width: w, height: h } }
      if (r.container_id !== box.container_id) return r
      const below = dh > 0 && r.canvas.y >= y + oldH
      const right = dw > 0 && r.canvas.x >= x + oldW && r.canvas.y < y + h
      return below || right ? { ...r, canvas: { ...r.canvas, x: r.canvas.x + (right ? dw : 0), y: r.canvas.y + (below ? dh : 0) } } : r
    })
    id = box.container_id
  }
  return { ...d, resources: res }
}

/** A free spot in a container: left edge, below everything already in it. */
function freeSpot(d: Diagram, parentId: string, skip?: string): { x: number; y: number } {
  const siblings = d.resources.filter((x) => x.container_id === parentId && x.id !== skip)
  return { x: PAD, y: Math.max(HEAD, ...siblings.map((s) => s.canvas.y + (s.canvas.height ?? LEAF_H) + PAD)) }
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
  copy.canvas = src.container_id ? { ...src.canvas, ...freeSpot(d, src.container_id) } : { ...src.canvas, y: src.canvas.y + LEAF_H + PAD }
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
    resources: d.resources.filter((r) => !gone.has(r.id)),
    edges: d.edges.filter((e) => !gone.has(e.source) && !gone.has(e.target)),
  }
}

export interface ConnectOption { target: string; relationship: Relationship; label: string }

/** Whether a connection of this kind already joins a to b (or b to a, for a symmetric one like peering). */
function linked(d: Diagram, a: string, b: string, rule: RelationshipRule): boolean {
  return d.edges.some((e) => e.relationship === rule.relationship &&
    ((e.source === a && e.target === b) || (!!rule.symmetric && e.source === b && e.target === a)))
}

/** Connections the schema allows from id, minus ones that already exist. Structural ones are done by Move to. */
export function connectOptions(d: Diagram, id: string, schema: EditorSchema): ConnectOption[] {
  const src = d.resources.find((r) => r.id === id)
  if (!src) return []
  const out: ConnectOption[] = []
  for (const rule of schema.relationships) {
    if (rule.structural || (rule.sources?.length && !rule.sources.includes(src.type))) continue
    for (const t of d.resources) {
      if (t.id === id || !rule.targets.includes(t.type)) continue
      if (linked(d, id, t.id, rule)) continue
      out.push({ target: t.id, relationship: rule.relationship, label: rule.label })
    }
  }
  return out
}

/** Adds a connection. */
export function connect(d: Diagram, source: string, target: string, relationship: Relationship): Diagram {
  const id = nextName(new Set(d.edges.map((e) => e.id)), `e-${source}-${relationship}`)
  return { ...d, edges: [...d.edges, { id, source, target, relationship }] }
}

/** Containers id may move into: allowed parent types, not its current parent, not inside itself. */
export function moveOptions(d: Diagram, id: string, schema: EditorSchema): Resource[] {
  const r = d.resources.find((x) => x.id === id)
  const parents = schema.types.find((t) => t.type === r?.type)?.parents ?? []
  if (!r || !parents.length) return []
  const inside = new Set(descendants(d, id))
  return d.resources.filter((c) => parents.includes(c.type) && c.id !== r.container_id && c.id !== id && !inside.has(c.id))
}

/**
 * Moves a box into another container: sets container_id, swaps the
 * structural edge (the compiler reads edges first), places it below its new
 * siblings and grows the container (and moves its neighbours) to fit.
 */
export function moveTo(d: Diagram, id: string, parentId: string): Diagram {
  const all = byId(d)
  const r = all.get(id)
  const parent = all.get(parentId)
  if (!r || !parent) return d
  const moved: Resource = { ...r, container_id: parentId, canvas: { ...r.canvas, ...freeSpot(d, parentId, id) } }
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
      if (rule.structural || !rule.targets.includes(tgt.type)) continue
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
  "management.resource_group": { width: 640, height: 420 },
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
 * edge is added and the container grows to fit. Returns the new id.
 */
export function addResource(d: Diagram, schema: EditorSchema, type: Resource["type"], parentId?: string, at?: { x: number; y: number }): { diagram: Diagram; id: string } {
  const info = schema.types.find((t) => t.type === type)
  const prefix = info?.name_prefix ?? "res"
  const ids = new Set(d.resources.map((r) => r.id))
  const names = new Set(d.resources.map((r) => r.name))
  const hyphen = type !== "storage.object"
  const first = hyphen ? `${prefix}-1` : `${prefix}1`
  const name = names.has(first) ? nextName(names, first, hyphen) : first
  const id = ids.has(name) ? nextName(ids, name) : name

  const properties = structuredClone(info?.defaults ?? {})
  const cidr = nextCidr(d, type, parentId)
  if (cidr) properties.cidr_block = cidr

  const parent = parentId ? d.resources.find((r) => r.id === parentId) : undefined
  let pos: { x: number; y: number }
  const size = NEW_BOX[type] ?? { width: LEAF_W, height: LEAF_H }
  if (parent && at) {
    const p = absolute(d, parent.id)
    pos = { x: Math.max(PAD / 2, Math.round(at.x - p.x - size.width / 2)), y: Math.max(HEAD, Math.round(at.y - p.y - size.height / 2)) }
    // Dropped on top of something already there: use the free spot instead.
    const hit = d.resources.some((s) => s.container_id === parent.id &&
      pos.x < s.canvas.x + (s.canvas.width ?? LEAF_W) && s.canvas.x < pos.x + size.width &&
      pos.y < s.canvas.y + (s.canvas.height ?? LEAF_H) && s.canvas.y < pos.y + size.height)
    if (hit) pos = freeSpot(d, parent.id)
  } else if (parent) {
    pos = freeSpot(d, parent.id)
  } else {
    const bottom = Math.max(0, ...d.resources.filter((r) => !r.container_id).map((r) => r.canvas.y + (r.canvas.height ?? LEAF_H) + 40))
    pos = at ? { x: Math.round(at.x), y: Math.round(at.y) } : { x: 0, y: bottom }
  }

  const r: Resource = {
    id, type, name, provider: d.metadata.provider, properties,
    canvas: { ...pos, ...NEW_BOX[type] },
    ...(parent ? { container_id: parent.id } : {}),
  }
  let next: Diagram = { ...d, resources: [...d.resources, r] }
  if (parent) next = { ...next, edges: [...next.edges, structuralEdge(r, parent, new Set(next.edges.map((e) => e.id)))] }
  return { diagram: fit(next, parent?.id), id }
}
