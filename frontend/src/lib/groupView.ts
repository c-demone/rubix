import type { Node } from "@xyflow/react"
import { KIND_BY_TYPE } from "../components/canvas/iconKinds"
import type { ResourceData } from "../components/canvas/nodes"
import type { Diagram, Resource } from "../types/ir"
import { GROUP, resourceGroupOf } from "./grants"
import { groups, setGroup, toneOf } from "./groups"
import { boxNote, subtitle } from "./irConvert"
import { LEAF_H, LEAF_W } from "./layout"

/**
 * The resource group view: the same resources, one box per group, side by
 * side. Rubix lays it out itself, every time, so it never touches where boxes
 * sit on the network view; moving a box here only changes its group.
 */

const CARD_W = 150 // a card's width on the canvas (nodes.css)
const COL = Math.max(CARD_W + 20, LEAF_W - 40)
const ROW = LEAF_H + 6
const PAD = 26
const HEAD = 40
const GAP = 40
const PER_COLUMN = 6
const MAX_ROW = 1500

/** Networks first, then what runs in them, then storage and the rest; small helpers (NSGs, identities) last. */
const ORDER = ["network.vpc", "network.", "compute.", "storage.", "security.", "management."]
const LAST = ["network.security_group", "network.route_table", "network.private_dns_zone", "network.private_endpoint", "identity."]
const rank = (r: Resource) => {
  const last = LAST.findIndex((p) => r.type.startsWith(p))
  return last >= 0 ? 100 + last : ORDER.findIndex((p) => r.type.startsWith(p))
}

/** What a card says under its name, when that's different from the network view. */
function note(d: Diagram, r: Resource): string {
  const name = (id?: string) => d.resources.find((x) => x.id === id)?.name ?? ""
  const from = (rel: string) => d.edges.filter((e) => e.target === r.id && e.relationship === rel).map((e) => name(e.source)).filter(Boolean)
  const list = (word: string, names: string[], none: string) => (!names.length ? none : names.length > 2 ? `${word} ${names.length} places` : `${word} ${names.join(", ")}`)
  switch (r.type) {
    case "network.vpc": {
      const n = d.resources.filter((x) => x.type === "network.subnet" && x.container_id === r.id).length
      return `${n} subnet${n === 1 ? "" : "s"}`
    }
    case "network.security_group": return list("on", from("protected_by"), "not attached")
    case "network.route_table": return list("on", from("routed_by"), "not attached")
    case "identity.managed_identity": return list("used by", from("uses_identity"), "not used yet")
    case "identity.role_definition": return "custom role"
    case "network.private_dns_zone": return "private DNS zone"
    case "network.private_endpoint": return `to ${name(d.edges.find((e) => e.source === r.id && e.relationship === "private_link_to")?.target) || "another subscription"}`
    default: return subtitle(r)
  }
}

export function toGroupFlow(d: Diagram): Node<ResourceData>[] {
  const nodes: Node<ResourceData>[] = []
  const inGroup = new Map<string, Resource[]>()
  for (const r of d.resources) {
    if (r.type === GROUP || r.type === "network.subnet" || r.type === "identity.entra_principal") continue
    const g = resourceGroupOf(d, r.id)
    inGroup.set(g, [...(inGroup.get(g) ?? []), r])
  }
  const card = (r: Resource, at: { x: number; y: number }, parentId?: string): Node<ResourceData> => ({
    id: r.id, type: "resource", position: at, ...(parentId ? { parentId } : {}),
    data: { kind: KIND_BY_TYPE[r.type] ?? "rg", type: r.type, name: r.name, subtitle: note(d, r), ...boxNote(d, r), attached: undefined, group: undefined, grouped: true },
  })

  let x = 0, y = 0, rowH = 0
  const place = (w: number, h: number) => {
    if (x > 0 && x + w > MAX_ROW) { x = 0; y += rowH + GAP; rowH = 0 }
    const at = { x, y }
    x += w + GAP
    rowH = Math.max(rowH, h)
    return at
  }
  for (const g of groups(d)) {
    const kids = [...(inGroup.get(g.id) ?? [])].sort((a, b) => rank(a) - rank(b))
    const cols = Math.max(1, Math.ceil(kids.length / PER_COLUMN))
    const rows = Math.max(2, Math.ceil(kids.length / cols))
    const w = PAD * 2 + cols * COL - (COL - CARD_W)
    const h = HEAD + rows * ROW + 6
    nodes.push({ id: g.id, type: "container", position: place(w, h), style: { width: w, height: h }, draggable: false,
      data: { kind: "rg", type: GROUP, name: g.name, subtitle: kids.length ? "" : "empty", grouped: true, tone: toneOf(d, g.id) } })
    kids.forEach((r, i) => nodes.push(card(r, { x: PAD + Math.floor(i / rows) * COL, y: HEAD + (i % rows) * ROW }, g.id)))
  }
  // Not in any group: a network someone else owns.
  for (const r of inGroup.get("") ?? []) nodes.push({ ...card(r, place(CARD_W, LEAF_H)), draggable: false })
  return nodes
}

/**
 * After a drag in this view: each box dropped with its centre over another
 * group goes into it. Returns the diagram and which boxes changed.
 */
export function dropInGroup(d: Diagram, nodes: Node<ResourceData>[], moved: string[]): { diagram: Diagram; to?: string; changed: string[] } {
  const by = new Map(nodes.map((n) => [n.id, n]))
  const size = (n: Node<ResourceData>) => ({ w: n.measured?.width ?? Number(n.style?.width ?? CARD_W), h: n.measured?.height ?? Number(n.style?.height ?? 58) })
  let out = d
  let to: string | undefined
  const changed: string[] = []
  for (const id of moved) {
    const n = by.get(id), from = by.get(n?.parentId ?? "")
    if (!n || !from) continue
    const s = size(n), cx = from.position.x + n.position.x + s.w / 2, cy = from.position.y + n.position.y + s.h / 2
    const over = nodes.find((g) => {
      if (g.type !== "container") return false
      const b = size(g)
      return cx >= g.position.x && cx <= g.position.x + b.w && cy >= g.position.y && cy <= g.position.y + b.h
    })
    if (!over || over.id === from.id) continue
    out = setGroup(out, id, over.id)
    to = over.id
    changed.push(id)
  }
  return { diagram: out, to, changed }
}
