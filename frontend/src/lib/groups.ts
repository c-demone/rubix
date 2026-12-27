import type { Diagram, Resource } from "../types/ir"
import { GROUP, hasGroup, resourceGroupOf } from "./grants"
import { isContainer, layout } from "./layout"
import { onCanvas } from "./offCanvas"

/**
 * Resource groups. A group isn't a box on the network: it's a setting on
 * every resource (`resource_group`), and a box in a network that has none
 * follows the network. Reading it is grants.ts's resourceGroupOf, as in
 * backend/ir/access.go; this file changes it, and opens older files.
 */

export const groups = (d: Diagram): Resource[] => d.resources.filter((r) => r.type === GROUP)

/** The group a box has if it doesn't name one: its container's. "" outside a network. */
export const inheritedGroup = (d: Diagram, r: Resource): string => (r.container_id ? resourceGroupOf(d, r.container_id) : "")

function without(r: Resource, key: "resource_group" | "container_id"): Resource {
  const out = { ...r }
  delete out[key]
  return out
}

/** Puts a resource in a group; "" (or the group it would have anyway) means follow its network. */
export function setGroup(d: Diagram, id: string, group: string): Diagram {
  return { ...d, resources: d.resources.map((r) => {
    if (r.id !== id || !hasGroup(r.type)) return r
    if (group && !(r.container_id && group === inheritedGroup(d, r))) return { ...r, resource_group: group }
    return r.container_id ? without(r, "resource_group") : r
  }) }
}

/** Which colour (0-5) a group's badge and box take: by its place in the diagram, so it's stable. */
export const TONES = 6
export const toneOf = (d: Diagram, group: string): number => groups(d).findIndex((g) => g.id === group) % TONES

export interface GroupBadge { id: string; name: string; tone: number }

/** The badge a box wears on the network view: its group, when the box around it doesn't already say so. */
export function groupBadge(d: Diagram, r: Resource): GroupBadge | undefined {
  if (!hasGroup(r.type)) return undefined
  const id = resourceGroupOf(d, r.id)
  if (!id || id === inheritedGroup(d, r)) return undefined
  return { id, name: d.resources.find((g) => g.id === id)?.name ?? id, tone: toneOf(d, id) }
}

/**
 * The group a new box outside a network goes in: the one most of the diagram
 * is in (the first of equals), or "" when there are no groups yet.
 */
export function defaultGroup(d: Diagram): string {
  const all = groups(d)
  const n = new Map(all.map((g) => [g.id, 0]))
  for (const r of d.resources) {
    const g = r.type === GROUP ? "" : resourceGroupOf(d, r.id)
    if (n.has(g)) n.set(g, n.get(g)! + 1)
  }
  return all.reduce<Resource | undefined>((a, b) => (!a || n.get(b.id)! > n.get(a.id)! ? b : a), undefined)?.id ?? ""
}

/** Whether the canvas positions can be trusted: every container has a size. */
const laidOut = (d: Diagram) => d.resources.filter((r) => r.type === GROUP || isContainer(r.type)).every((r) => r.canvas.width && r.canvas.height)

/**
 * Turns a diagram that nests boxes in resource groups (every file from before
 * v0.9, and what an assistant may still write) into the form above. Boxes
 * stay where they were on screen, and it deploys exactly the same
 * (ir.FlattenGroups is the backend's half; its tests prove that). A diagram
 * already in this form comes back as it is.
 */
export function flattenGroups(d: Diagram): Diagram {
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  const isGroup = (id?: string) => !!id && byId.get(id)?.type === GROUP
  const inBox = d.resources.some((r) => isGroup(r.container_id))
  const said = new Map(d.edges.filter((e) => e.relationship === "belongs_to" && isGroup(e.target)).map((e) => [e.source, e.target]))
  if (!inBox && !said.size) return d

  const trust = laidOut(d)
  const out: Diagram = {
    ...d,
    edges: d.edges.filter((e) => !(e.relationship === "belongs_to" && isGroup(e.target))),
    resources: d.resources.map((r) => {
      if (r.type === GROUP) return { ...r, canvas: { x: 0, y: 0 } }
      const box = isGroup(r.container_id) ? byId.get(r.container_id!) : undefined
      const group = said.get(r.id) ?? box?.id
      const next = box ? without(r, "container_id") : r
      const at = box && trust && onCanvas(r) ? { ...r.canvas, x: r.canvas.x + box.canvas.x, y: r.canvas.y + box.canvas.y } : r.canvas
      return { ...next, canvas: at, ...(group && !r.resource_group && hasGroup(r.type) ? { resource_group: group } : {}) }
    }),
  }
  // A box whose group is its network's follows the network: no need to say so.
  out.resources = out.resources.map((r) => (r.resource_group && r.container_id && r.resource_group === inheritedGroup(out, r) ? without(r, "resource_group") : r))
  if (trust) return out
  // Positions meant nothing without sizes: give every box a real one now.
  const drawn = { ...out, resources: out.resources.filter(onCanvas) }
  const auto = layout(drawn)
  return { ...out, resources: out.resources.map((r) => {
    const b = auto[r.id]
    return b ? { ...r, canvas: { x: b.x, y: b.y, ...(isContainer(r.type) ? { width: b.w, height: b.h } : {}) } } : r
  }) }
}
