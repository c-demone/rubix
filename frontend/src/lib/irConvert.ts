import { MarkerType, type Edge, type EdgeMarker, type Node } from "@xyflow/react"
import type { ResourceData } from "../components/canvas/nodes"
import { KIND_BY_TYPE } from "../components/canvas/iconKinds"
import type { Diagram, Resource } from "../types/ir"
import { grants } from "./grants"
import { groupBadge } from "./groups"
import { LINE_KIND, portLabel } from "./lines"
import { onCanvas } from "./offCanvas"
import { hubSubnets } from "./ops"
import { isVirtualHub } from "./steps"
import { isContainer, isIcon, layout } from "./layout"

/** Relationships that the canvas shows by nesting, not by drawing a line. */
const STRUCTURAL = new Set(["belongs_to", "deployed_in"])
/** Role assignments: drawn by grantEdges, shown or hidden by the Grants switch. */
const GRANT = "has_role"
/** Relationships that mean the same both ways: arrowheads on both ends. */
const SYMMETRIC = new Set(["peered_with"])

const arrow: EdgeMarker = { type: MarkerType.ArrowClosed, width: 14, height: 14 }

/**
 * The Private badge's tooltip on a storage account or key vault with private
 * endpoints ("Private only · pe-st-blob: blob in snet-pe"), and the endpoint
 * a click opens. Undefined when it has none.
 */
export function privateNote(d: Diagram, r: Resource): { note: string; open: string } | undefined {
  const byId = new Map(d.resources.map((x) => [x.id, x]))
  const pes = d.edges.filter((e) => e.target === r.id && e.relationship === "private_link_to").map((e) => byId.get(e.source)).filter((x): x is Resource => !!x)
  if (!pes.length) return undefined
  const off = r.properties.azure?.storage_network === "private" || r.properties.azure?.kv_network === "private"
  const lines = pes.map((pe) => `${pe.name}: ${pe.properties.azure?.pe_subresource ?? "?"} in ${byId.get(pe.container_id ?? "")?.name ?? "?"}`)
  return { note: [off ? "Private only (public access off)" : "Private endpoints (public access still on)", ...lines].join("\n"), open: pes[0].id }
}

/** An endpoint icon's tooltip: what it reaches, where, and its DNS zone. */
function endpointNote(d: Diagram, r: Resource): string {
  const byId = new Map(d.resources.map((x) => [x.id, x]))
  const out = (rel: string) => byId.get(d.edges.find((e) => e.source === r.id && e.relationship === rel)?.target ?? "")
  const target = out("private_link_to")?.name ?? (r.properties.azure?.pe_target_id?.split("/").pop() || "no target")
  const zone = out("registers_in")?.name
  const group = groupBadge(d, r)?.name
  return `${r.name}\n${r.properties.azure?.pe_subresource ?? "?"} of ${target}${zone ? `\nDNS: ${zone}` : ""}${group ? `\nResource group: ${group}` : ""}`
}

/**
 * Lines the canvas draws but the user doesn't: role grants, one line per
 * principal and scope, labelled with the roles. Hidden until the Grants
 * switch (or the selection) shows them.
 */
export function grantEdges(d: Diagram, xOf?: (id: string) => number, boxes?: Set<string>): Edge[] {
  const drawn = boxes ?? new Set(d.resources.filter(onCanvas).map((r) => r.id))
  const name = (id: string) => d.resources.find((r) => r.id === id)?.name ?? id
  // A managed identity isn't drawn: its grants start from the boxes that run as it.
  const from = (principal: string): { id: string; via?: string }[] =>
    drawn.has(principal) ? [{ id: principal }]
      : d.edges.filter((e) => e.relationship === "uses_identity" && e.target === principal && drawn.has(e.source)).map((e) => ({ id: e.source, via: principal }))
  const lines = new Map<string, { source: string; target: string; roles: string[]; via: Set<string> }>()
  for (const g of grants(d)) {
    if (!drawn.has(g.scope)) continue
    for (const s of from(g.principal)) {
      const k = `${s.id}>${g.scope}`
      const line = lines.get(k) ?? { source: s.id, target: g.scope, roles: [], via: new Set<string>() }
      if (!line.roles.includes(shortRole(g.role))) line.roles.push(shortRole(g.role))
      if (s.via) line.via.add(name(s.via))
      lines.set(k, line)
    }
  }
  // Boxes connect out on the right and in on the left, so a line whose
  // scope is left of its principal is drawn from the scope, with the arrow
  // at its start: it still points at the scope, without looping round.
  return [...lines.entries()].map(([k, l]) => {
    const flip = !!xOf && xOf(l.target) < xOf(l.source)
    const head = { ...arrow, color: "var(--grant)" }
    return {
      id: `grant:${k}`, source: flip ? l.target : l.source, target: flip ? l.source : l.target, label: l.roles.join(", "),
      ...(flip ? { markerStart: head } : { markerEnd: head }), selectable: false, deletable: false, focusable: false,
      className: "rx-edge--grant", hidden: true, type: "rx",
      data: {
        grant: true, fixedLabel: true, principal: l.source, scope: l.target, via: [...l.via],
        title: `${l.roles.join(", ")}${l.via.size ? ` (via ${[...l.via].join(", ")})` : ""}`,
      },
    }
  })
}

/**
 * The identity badge's tooltip for a VM, scale set or storage account, or
 * undefined when it has no identity: "Runs as id-web and its own identity".
 */
export function identityNote(d: Diagram, r: Resource): string | undefined {
  const own = r.properties.azure?.identity_type === "system_assigned"
  const used = d.edges.filter((e) => e.source === r.id && e.relationship === "uses_identity")
    .map((e) => d.resources.find((x) => x.id === e.target)?.name ?? e.target)
  if (!own && !used.length) return undefined
  if (!used.length) return "Has its own (system-assigned) identity"
  return `Runs as ${used.join(", ")}${own ? " and its own identity" : ""}`
}

/** "Storage Blob Data Reader" → "Blob Data Reader": the label sits on a short line. */
const shortRole = (r: string) => r.replace(/^Storage (File Data )?/, (_, f) => (f ? "File Data " : ""))

/**
 * Lines the canvas draws but the user doesn't: a route table to each Azure
 * Firewall its routes send traffic to, labelled with the destination range.
 * They follow the routes, so they can't be selected or deleted on their own.
 */
export function routeEdges(d: Diagram): Edge[] {
  const ids = new Set(d.resources.map((r) => r.id))
  const name = (id: string) => d.resources.find((x) => x.id === id)?.name ?? id
  const out: Edge[] = []
  for (const r of d.resources) {
    if (r.type !== "network.route_table") continue
    const byHop = new Map<string, string[]>()
    const hubAt = (ip?: string) => (ip ? d.resources.find((x) => x.type === "network.existing_vnet" && x.properties.azure?.hub_firewall_ip === ip)?.id : undefined)
    for (const rt of r.properties.routes ?? []) {
      const fw = rt.next_hop_firewall || hubAt(rt.next_hop_ip)
      if (!fw || !ids.has(fw)) continue
      byHop.set(fw, [...(byHop.get(fw) ?? []), rt.address_prefix || "?"])
    }
    // The route table is a badge on its subnets, so the line starts from each of them.
    const subnets = d.edges.filter((e) => e.relationship === "routed_by" && e.target === r.id).map((e) => e.source)
    for (const [fw, prefixes] of byHop) {
      for (const s of subnets) {
        out.push({
          id: `route:${s}:${fw}`, source: s, target: fw, label: prefixes.join(", "), type: "rx", hidden: true,
          data: { fixedLabel: true, selectedOnly: true, title: `${name(s)} sends ${prefixes.join(", ")} to ${name(fw)} (${r.name})` },
          markerEnd: { ...arrow, color: "var(--line-security)" }, selectable: false, deletable: false, focusable: false, className: "rx-edge--route",
        })
      }
    }
  }
  // A secured Virtual WAN hub gives its networks that route: no table to draw it from.
  for (const hub of d.resources.filter((r) => r.type === "network.existing_vnet" && r.properties.azure?.hub_secured)) {
    for (const { subnet, through } of hubSubnets(d, hub.id)) {
      if (!through) continue
      out.push({
        id: `route:${subnet.id}:${hub.id}`, source: subnet.id, target: hub.id, label: "0.0.0.0/0", type: "rx", hidden: true,
        data: { fixedLabel: true, selectedOnly: true, title: `${subnet.name} sends 0.0.0.0/0 to ${hub.name}, which gives it the route` },
        markerEnd: { ...arrow, color: "var(--line-security)" }, selectable: false, deletable: false, focusable: false, className: "rx-edge--route",
      })
    }
  }
  return out
}

/** A badge on a box for something attached to it that isn't drawn (an NSG, a route table). */
export interface Attachment { id: string; kind: "nsg" | "rt"; name: string }

/** The NSG and route table attached to a subnet, or the NSG on a VM's or scale set's network card. */
export function attachments(d: Diagram, r: Resource): Attachment[] | undefined {
  if (r.type !== "network.subnet" && r.type !== "compute.virtual_machine" && r.type !== "compute.scale_set") return undefined
  const out: Attachment[] = []
  for (const e of d.edges) {
    if (e.source !== r.id || (e.relationship !== "protected_by" && e.relationship !== "routed_by")) continue
    const t = d.resources.find((x) => x.id === e.target)
    if (t) out.push({ id: t.id, kind: e.relationship === "protected_by" ? "nsg" : "rt", name: t.name })
  }
  return out.length ? out : undefined
}

/** The badges and tooltips a box carries, whichever view it's drawn in. */
export function boxNote(d: Diagram, r: Resource): Pick<ResourceData, "identity" | "identityId" | "attached" | "private" | "group" | "firewall"> {
  return { identity: identityNote(d, r), identityId: d.edges.find((e) => e.source === r.id && e.relationship === "uses_identity")?.target,
    attached: attachments(d, r), private: privateNote(d, r), group: groupBadge(d, r),
    firewall: r.type === "network.existing_vnet" ? r.properties.azure?.hub_firewall_ip || (r.properties.azure?.hub_secured ? "secured" : undefined) : undefined }
}

export function subtitle(r: Resource): string {
  const p = { ...r.properties, ...r.properties.azure } as Record<string, unknown>
  const s = (k: string) => (typeof p[k] === "string" ? (p[k] as string) : undefined)
  switch (r.type) {
    case "network.vpc":
    case "network.subnet": return s("cidr_block") ?? ""
    case "compute.virtual_machine": return s("size") ?? ""
    case "compute.scale_set": {
      const size = s("size") ?? ""
      return `${p.instances ?? 0} × ${size}${p.spot ? " · Spot" : ""}`
    }
    case "storage.block": return `${p.size_gb ?? ""} GB · ${s("disk_type") ?? ""}`
    case "storage.fileshare": return `${p.file_share_size_gb ?? ""} GB · ${s("file_share_protocol") ?? ""}`
    case "identity.managed_identity": return "user-assigned"
    case "storage.lustre": return `${p.lustre_capacity_tib ?? ""} TiB · ${s("lustre_throughput") ?? "125"} MB/s per TiB`
    case "network.existing_vnet": {
      if (isVirtualHub(r)) {
        const how = p.hub_peering === "managed_elsewhere" ? "connected elsewhere" : p.hub_peering === "both" ? "connected by Rubix" : p.hub_side_ready ? "connected" : "pending"
        return `Virtual WAN · ${how}`
      }
      const mode = s("hub_peering") ?? "spoke_only"
      const state = mode === "managed_elsewhere" ? "peered elsewhere"
        : mode === "both" ? "both sides by Rubix"
        : p.hub_side_ready ? "hub side ready" : "hub side pending"
      return `${s("cidr_block") ?? ""} · ${state}`
    }
    case "network.load_balancer": {
      const rule = `${s("protocol") ?? "tcp"}/${p.port ?? 80}`
      return p.internal ? `internal · ${s("private_ip") ?? "dynamic"} · ${rule}` : `public · ${rule}`
    }
    default: return ""
  }
}

/** Parents must come before children in React Flow's node array. */
function byDepth(d: Diagram): Resource[] {
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  const depth = (r: Resource): number => (r.container_id && byId.has(r.container_id) ? 1 + depth(byId.get(r.container_id)!) : 0)
  return [...d.resources].sort((a, b) => depth(a) - depth(b))
}

/** True when every container has a saved size and no two boxes outside a network share a spot, so saved positions can be trusted. */
const hasSavedLayout = (d: Diagram) => {
  const top = d.resources.filter((r) => !r.container_id).map((r) => `${r.canvas.x},${r.canvas.y}`)
  return new Set(top).size === top.length && d.resources.filter((r) => isContainer(r.type)).every((r) => r.canvas.width && r.canvas.height)
}

export function toFlow(all: Diagram): { nodes: Node<ResourceData>[]; edges: Edge[] } {
  // Custom roles and the like are resources but not boxes.
  const d: Diagram = { ...all, resources: all.resources.filter(onCanvas) }
  const auto = hasSavedLayout(d) ? undefined : layout(d)
  const ids = new Set(d.resources.map((r) => r.id))

  const nodes = byDepth(d).map((r): Node<ResourceData> => {
    const box = auto?.[r.id]
    const container = isContainer(r.type)
    const parent = r.container_id && ids.has(r.container_id) ? r.container_id : undefined
    return {
      id: r.id,
      type: container ? "container" : isIcon(r.type) ? "endpoint" : "resource",
      position: box ? { x: box.x, y: box.y } : { x: r.canvas.x, y: r.canvas.y },
      // A box takes its card's size, so lines meet the card's edge. The
      // room layout leaves for one (LEAF_W x LEAF_H) is a little bigger.
      ...(container ? { style: { width: box?.w ?? r.canvas.width, height: box?.h ?? r.canvas.height } } : {}),
      // Not held inside the parent: a box can be dragged into another
      // container (the drop is checked, ops.dropMove). Containers move by
      // their header, so dragging on their body draws a selection box.
      ...(parent ? { parentId: parent } : {}),
      ...(container ? { dragHandle: ".rx-container__label" } : {}),
      data: { kind: KIND_BY_TYPE[r.type] ?? "rg", type: r.type, name: r.name, subtitle: subtitle(r), ...boxNote(all, r),
        ...(isIcon(r.type) ? { subtitle: endpointNote(all, r) } : {}) },
    }
  })

  // Drawn connections: labelled with their port (the Canvas switches to the
  // relationship or nothing per the Line labels setting), coloured by kind,
  // named on hover.
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  const edges: Edge[] = d.edges
    .filter((e) => !STRUCTURAL.has(e.relationship) && e.relationship !== GRANT && byId.has(e.source) && byId.has(e.target))
    .map((e) => {
      const src = byId.get(e.source)!, dst = byId.get(e.target)!
      const kind = LINE_KIND[e.relationship] ?? "structure"
      const head = { ...arrow, color: `var(--line-${kind})` }
      const port = portLabel(e.relationship, src, dst)
      const rel = e.relationship.replace("_", " ")
      // An endpoint's line to what it reaches shows only while either end is selected.
      if (e.relationship === "private_link_to") {
        return { id: e.id, source: e.source, target: e.target, type: "rx", label: "", className: "rx-edge--pe", selectable: false, focusable: false,
          data: { fixedLabel: true, selectedOnly: true, title: `${src.name} private endpoint for ${dst.name}` } }
      }
      return {
        id: e.id, source: e.source, target: e.target, type: "rx", label: port, className: `rx-edge--${kind}`,
        markerEnd: head, ...(SYMMETRIC.has(e.relationship) ? { markerStart: head } : {}),
        data: { port, relationship: rel, title: `${src.name} ${rel} ${dst.name}${port ? ` (${port})` : ""}` },
      }
    })
  // Absolute x of each box: positions are relative to the parent container.
  const at = new Map(nodes.map((n) => [n.id, n]))
  const xOf = (id: string): number => {
    const n = at.get(id)
    return n ? n.position.x + (n.parentId ? xOf(n.parentId) : 0) : 0
  }
  return { nodes, edges: [...edges, ...routeEdges(all), ...grantEdges(all, xOf)] }
}

/** Copies what the user did on the canvas (moves, resizes) back into the diagram. */
export function applyLayout(d: Diagram, nodes: Node<ResourceData>[]): Diagram {
  const by = new Map(nodes.map((n) => [n.id, n]))
  return {
    ...d,
    resources: d.resources.map((r) => {
      const n = by.get(r.id)
      if (!n) return r
      const canvas = { ...r.canvas, x: Math.round(n.position.x), y: Math.round(n.position.y) }
      if (isContainer(r.type)) {
        const w = n.measured?.width ?? (n.style?.width as number | undefined)
        const h = n.measured?.height ?? (n.style?.height as number | undefined)
        if (w && h) { canvas.width = Math.round(w); canvas.height = Math.round(h) }
      }
      return { ...r, canvas }
    }),
  }
}
