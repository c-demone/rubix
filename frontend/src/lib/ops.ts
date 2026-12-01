import type { EditorSchema } from "./api"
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

/** Connections the schema allows from id, minus ones that already exist. Structural ones are done by Move to. */
export function connectOptions(d: Diagram, id: string, schema: EditorSchema): ConnectOption[] {
  const src = d.resources.find((r) => r.id === id)
  if (!src) return []
  const out: ConnectOption[] = []
  for (const rule of schema.relationships) {
    if (rule.structural || (rule.sources?.length && !rule.sources.includes(src.type))) continue
    for (const t of d.resources) {
      if (t.id === id || !rule.targets.includes(t.type)) continue
      if (d.edges.some((e) => e.source === id && e.target === t.id && e.relationship === rule.relationship)) continue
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
