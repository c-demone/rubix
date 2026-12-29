import { GLYPH, KIND_BY_TYPE, KIND_CATEGORY, type Category, type IconKind } from "../components/canvas/iconKinds"
import type { Diagram, Resource } from "../types/ir"

/**
 * Draws any diagram as a small picture: a toy model (`toySvg`) or a flat map
 * (`mapSvg`). Both lay the resources out themselves, so they work for diagrams
 * without a saved layout. The markup holds only numbers and the constants in
 * this file, never text from the diagram, so an imported template can't put
 * anything into the page. Names go in `labels`, for the export to escape and
 * draw. Plates and lines take their colours from templates.css.
 */
export interface Picture {
  viewBox: string
  body: string
  labels: Label[]
  /** What's drawn, for a legend. */
  kinds: IconKind[]
  /** The tightest box around the drawing: left, top, right, bottom. */
  crop: [number, number, number, number]
}
/** Where a resource's name goes: under a piece, or beside a plate's front edge (`along`: an SVG matrix). */
export interface Label { text: string; kind: IconKind; x: number; y: number; room: number; along?: string }

export const TOY_COLOUR: Record<Category, string> = {
  networking: "#00a9c4", compute: "#3f9cf5", storage: "#3fcf8e", data: "#8b63ff", security: "#f2b91f", management: "#8b9bb0",
}
const INK = "#0d1420"
const PLATES: Partial<Record<IconKind, number>> = { vnet: 0.16, subnet: 0.12 }
/** Shown as badges on the canvas, so left out here. */
const BADGES = new Set<IconKind>(["rg", "nsg", "rt", "dns"])
const IDENTITY = new Set<IconKind>(["id", "role", "entra"])
const HIDDEN_LINES = new Set(["has_role", "uses_identity"])

const HEIGHT: Partial<Record<IconKind, number>> = {
  vm: 0.62, disk: 0.3, storage: 0.55, fileshare: 0.34, lustre: 0.34, lb: 0.3, nat: 0.3, afw: 0.8, bas: 0.55, keyvault: 0.6, sql: 0.5,
}

/** Mixes a hex colour with black (amount < 0) or white (amount > 0). */
function shade(hex: string, amount: number): string {
  const to = amount < 0 ? 8 : 255, a = Math.abs(amount)
  return "#" + [1, 3, 5].map((i) => Math.round(parseInt(hex.slice(i, i + 2), 16) * (1 - a) + to * a).toString(16).padStart(2, "0")).join("")
}

// ---- layout ------------------------------------------------------------------

interface Box { kind?: IconKind; id?: string; name?: string; firewall?: boolean; w: number; h: number; items: { x: number; y: number; box: Box }[] }
const GAP = 0.42
/** The space after a plate and after a piece; both grow when names need room. */
interface Space { plate: number; piece: number }
const CLOSE: Space = { plate: GAP, piece: GAP }

const kindOf = (r: Resource): IconKind | undefined => (Object.hasOwn(KIND_BY_TYPE, r.type) ? KIND_BY_TYPE[r.type] : undefined)
const isPlate = (b: Box) => !!b.kind && b.kind in PLATES

function layout(d: Diagram, space: Space): Box {
  const all = d.resources.map((r) => ({ r, kind: kindOf(r) })).filter((x): x is { r: Resource; kind: IconKind } => !!x.kind && !BADGES.has(x.kind))
  const things = all.filter((x) => !(x.kind in PLATES))
  // Identities are lines and badges on the canvas; show them only when there's nothing else to show.
  const only = things.length > 0 && things.every((x) => IDENTITY.has(x.kind))
  const shown = all.filter((x) => only || !IDENTITY.has(x.kind))
  const ids = new Set(shown.map((x) => x.r.id))
  const inside = new Map<string | undefined, typeof shown>()
  for (const x of shown) {
    const p = x.r.container_id && ids.has(x.r.container_id) ? x.r.container_id : undefined
    inside.set(p, [...(inside.get(p) ?? []), x])
  }

  const place = (x?: (typeof shown)[number]): Box => {
    if (x && !(x.kind in PLATES)) {
      const s = x.kind === "pe" ? 0.62 : 1
      return { kind: x.kind, id: x.r.id, name: x.r.name, w: s, h: s, items: [], firewall: x.kind === "xvnet" && !!(x.r.properties?.azure?.hub_firewall_ip || x.r.properties?.azure?.hub_secured) }
    }
    const kids = (inside.get(x?.r.id) ?? []).map(place)
    const box = { kind: x?.kind, id: x?.r.id, name: x?.r.name }
    if (!kids.length) return { ...box, ...(x?.kind === "subnet" ? { w: 1.9, h: 1.5 } : { w: 2.2, h: 1.6 }), items: [] }

    const plates = kids.filter(isPlate).sort((a, b) => b.w * b.h - a.w * a.h)
    const leaves = kids.filter((k) => !isPlate(k))
    const pad = x ? GAP : 0
    const items: Box["items"] = []
    let w = 0, y = pad, last = GAP
    const row = (boxes: Box[], rowHeight: number) => {
      let at = pad
      const gap = isPlate(boxes[0]) ? space.plate : space.piece
      for (const b of boxes) { items.push({ x: at, y, box: b }); at += b.w + gap }
      w = Math.max(w, at - gap + pad)
      y += rowHeight + gap
      last = gap
    }
    const across = plates.length < 2 ? 1 : plates.length <= 4 ? 2 : Math.ceil(Math.sqrt(plates.length))
    for (let i = 0; i < plates.length; i += across) {
      const r = plates.slice(i, i + across)
      row(r, Math.max(...r.map((b) => b.h)))
    }
    const cols = plates.length ? Math.max(1, Math.floor((w - 2 * pad + space.piece) / (1 + space.piece))) : Math.ceil(Math.sqrt(leaves.length))
    for (let i = 0; i < leaves.length; i += cols) row(leaves.slice(i, i + cols), 1)
    return { ...box, w, h: y - last + pad, items }
  }
  return place()
}

const lines = (d: Diagram, at: Map<string, unknown>) =>
  d.edges.filter((e) => !HIDDEN_LINES.has(e.relationship) && at.has(e.source) && at.has(e.target))

// ---- toy model ---------------------------------------------------------------

const S = 60, CX = Math.cos(Math.PI / 6) * S, CY = S / 2
type P = [number, number]
/** A point on the table (x, y) at height z, seen from the corner. */
const at = (x: number, y: number, z = 0): P => [(x - y) * CX, (x + y) * CY - z * S]
const pts = (p: P[]) => "M" + p.map((q) => `${q[0].toFixed(1)} ${q[1].toFixed(1)}`).join("L")
const face = (p: P[], fill: string) => `<path d="${pts(p)}Z" fill="${fill}"/>`
const stroke = (p: P[], colour: string, width: number) => `<path d="${pts(p)}" stroke="${colour}" stroke-width="${width}" stroke-linecap="round" fill="none"/>`

function rounded(x: number, y: number, w: number, h: number, z: number, r = 0.18): P[] {
  const corners = [[x + w - r, y + r, -90], [x + w - r, y + h - r, 0], [x + r, y + h - r, 90], [x + r, y + r, 180]]
  return corners.flatMap(([cx, cy, from]) => [0, 1, 2, 3, 4].map((k) => {
    const a = ((from + k * 22.5) * Math.PI) / 180
    return at(cx + r * Math.cos(a), cy + r * Math.sin(a), z)
  }))
}

/** The resource's glyph, lying on a top face. */
function lid(kind: IconKind, x: number, y: number, z: number, size: number): string {
  const k = size / 24, [ox, oy] = at(x, y, z)
  const m = [CX * k, CY * k, -CX * k, CY * k, ox, oy].map((n) => n.toFixed(4)).join(" ")
  return `<g transform="matrix(${m})" fill="none" stroke="${INK}" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">${GLYPH[kind]}</g>`
}

function block(x: number, y: number, z: number, w: number, d: number, h: number, c: string): string {
  const t = z + h
  return face([at(x, y + d, z), at(x + w, y + d, z), at(x + w, y + d, t), at(x, y + d, t)], shade(c, -0.22))
    + face([at(x + w, y, z), at(x + w, y + d, z), at(x + w, y + d, t), at(x + w, y, t)], shade(c, -0.45))
    + face([at(x, y, t), at(x + w, y, t), at(x + w, y + d, t), at(x, y + d, t)], shade(c, 0.18))
}

function drum(x: number, y: number, z: number, w: number, h: number, c: string): string {
  const [cx, cy] = at(x + w / 2, y + w / 2, z), rx = (w / 2) * S * 1.2247, ry = rx * 0.577, top = cy - h * S
  const n = (v: number) => v.toFixed(1)
  return `<path d="M${n(cx - rx)} ${n(top)}V${n(cy)}A${n(rx)} ${n(ry)} 0 0 0 ${n(cx + rx)} ${n(cy)}V${n(top)}Z" fill="${shade(c, -0.3)}"/>`
    + `<ellipse cx="${n(cx)}" cy="${n(top)}" rx="${n(rx)}" ry="${n(ry)}" fill="${shade(c, 0.18)}"/>`
}

function firewall(x: number, y: number, z: number, w: number, h: number): string {
  const front = y + w * 0.75, mortar = "#7d2b12"
  let o = block(x, y + w * 0.25, z, w, w * 0.5, h, "#f0693c")
  for (let row = 1; row < 4; row++) {
    o += stroke([at(x, front, z + (h * row) / 4), at(x + w, front, z + (h * row) / 4)], mortar, 2)
    for (let j = 1; j < 4; j++) {
      const u = (j - (row % 2 ? 0.5 : 0)) / 3
      if (u < 1) o += stroke([at(x + w * u, front, z + (h * (row - 1)) / 4), at(x + w * u, front, z + (h * row) / 4)], mortar, 2)
    }
  }
  return o
}

/** Bastion: the gatehouse. */
function house(x: number, y: number, z: number, w: number, h: number, c: string): string {
  const wall = z + h * 0.7, ridge = z + h * 1.45, f = y + w
  const r1 = at(x + w / 2, f, ridge), r2 = at(x + w / 2, y, ridge)
  return block(x, y, z, w, w, h * 0.7, c)
    + face([at(x, y, wall), r2, r1, at(x, f, wall)], shade(c, 0.35))
    + face([at(x, f, wall), at(x + w, f, wall), r1], shade(c, -0.15))
    + face([at(x + w, f, wall), at(x + w, y, wall), r2, r1], shade(c, -0.35))
    + face([at(x + w * 0.36, f, z), at(x + w * 0.64, f, z), at(x + w * 0.64, f, z + 0.26), at(x + w * 0.36, f, z + 0.26)], INK)
}

/** A glyph standing on a front face, the one towards the lower left. */
function sign(kind: IconKind, x: number, y: number, z: number, size: number): string {
  const k = size / 24, [ox, oy] = at(x, y, z)
  const m = [CX * k, CY * k, 0, S * k, ox, oy].map((n) => n.toFixed(4)).join(" ")
  return `<g transform="matrix(${m})" fill="none" stroke="${INK}" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round">${GLYPH[kind]}</g>`
}

/** A scale set: the same server three times, one behind the other from the lower left to the upper right. */
function servers(x: number, y: number, z: number, w: number, c: string): string {
  const deep = w * 0.2, h = 0.74
  return [0, 1, 2].map((i) => block(x, y + i * w * 0.42, z, w, deep, h, shade(c, i * 0.05))).join("")
    + sign("vm", x + w * 0.17, y + w * 0.84 + deep, z + h - 0.06, w * 0.66)
}

/** A flat circle on a top face. */
const disc = (cx: number, cy: number, z: number, r: number, paint: string) => {
  const [px, py] = at(cx, cy, z), rx = r * S * 1.2247
  return `<ellipse cx="${px.toFixed(1)}" cy="${py.toFixed(1)}" rx="${rx.toFixed(1)}" ry="${(rx * 0.577).toFixed(1)}" ${paint}/>`
}

/** A managed disk: a hard drive with its lid off, the platter and the arm that reads it. */
function drive(x: number, y: number, z: number, w: number, h: number, c: string): string {
  const cx = x + w * 0.44, cy = y + w * 0.44, t = z + h, ring = `fill="none" stroke="${shade(c, -0.25)}" stroke-width="1.5"`
  return block(x, y, z, w, w, h, c)
    + disc(cx, cy, t, w * 0.36, `fill="${shade(c, -0.45)}"`) + disc(cx, cy, t + 0.05, w * 0.35, `fill="${shade(c, 0.75)}"`)
    + disc(cx, cy, t + 0.05, w * 0.27, ring) + disc(cx, cy, t + 0.05, w * 0.19, ring) + disc(cx, cy, t + 0.05, w * 0.08, `fill="${INK}"`)
    + stroke([at(x + w * 0.86, y + w * 0.86, t + 0.07), at(cx + w * 0.17, cy + w * 0.12, t + 0.07)], INK, 4.5)
    + disc(x + w * 0.86, y + w * 0.86, t + 0.07, w * 0.07, `fill="${INK}"`)
}

/** An existing network: a hexagonal plinth, greyer than the rest because it belongs to someone else, with its firewall when it has one. */
function hub(x: number, y: number, z: number, w: number, c: string, wall: boolean): string {
  const h = 0.26, grey = "#5f8794"
  const rim = (r: number, up: number) => [0, 1, 2, 3, 4, 5].map((i): P => {
    const a = ((i * 60 + 15) * Math.PI) / 180
    return at(x + w / 2 + r * Math.cos(a), y + w / 2 + r * Math.sin(a), z + up)
  })
  const low = rim(w * 0.62, 0), top = rim(w * 0.62, h), inner = rim(w * 0.52, h)
  // The sides that face the viewer: the ones whose lower edge is nearest.
  const sides = [0, 1, 2, 3, 4, 5].filter((i) => (low[i][1] + low[(i + 1) % 6][1]) / 2 > at(x + w / 2, y + w / 2, z)[1])
    .map((i) => { const j = (i + 1) % 6; return face([low[i], low[j], top[j], top[i]], shade(grey, low[i][0] + low[j][0] > 2 * at(x + w / 2, y + w / 2)[0] ? -0.5 : -0.3)) }).join("")
  return sides + face(top, shade(grey, 0.12))
    + `<path d="${pts(inner)}Z" fill="none" stroke="${shade(c, 0.35)}" stroke-width="2.5" stroke-dasharray="6 5" stroke-linejoin="round"/>`
    + (wall ? firewall(x + w * 0.16, y + w * 0.1, z + h, w * 0.68, 0.5) : lid("xvnet", x + w * 0.2, y + w * 0.2, z + h, w * 0.6))
}

function piece(b: Box, x: number, y: number, z: number): string {
  const kind = b.kind!, s = b.w, c = TOY_COLOUR[KIND_CATEGORY[kind]], h = HEIGHT[kind] ?? 0.5
  const x0 = x + 0.06 * s, y0 = y + 0.06 * s, w = 0.88 * s
  if (kind === "pe") return drum(x0, y0, z, w, 0.16, c)
  const [sx, sy] = at(x + s / 2, y + s / 2, z)
  const shadow = `<ellipse class="toy-shadow" cx="${(sx + 5).toFixed(1)}" cy="${(sy + 6).toFixed(1)}" rx="66" ry="36"/>`
  switch (kind) {
    case "disk": return shadow + drive(x0, y0, z, w, h, c)
    case "storage":
      return shadow + drum(x0, y0, z, w * 0.92, h, c) + lid(kind, x0 + 0.16, y0 + 0.16, z + h, 0.5)
    case "vmss":
      return shadow + servers(x0, y0, z, w, c)
    case "afw": return shadow + firewall(x0, y0, z, w, h)
    case "xvnet": return shadow + hub(x0, y0, z, w, c, !!b.firewall)
    case "bas": return shadow + house(x0, y0, z, w, h, c)
    case "log":
      return shadow + block(x0, y0, z, w, w, 0.14, c)
        + ([[0.25, TOY_COLOUR.compute], [0.5, TOY_COLOUR.storage], [0.36, TOY_COLOUR.security]] as const).map(([bar, col], i) => block(x0 + 0.1 + i * 0.24, y0 + 0.3, z + 0.14, 0.17, 0.3, bar, col)).join("")
    case "vm": {
      const slots = [0.62, 0.3].map((u) => {
        const [lx, ly] = at(x0 + w - 0.13, y0 + w, z + h * u)
        return `<g opacity=".75">${stroke([at(x0 + 0.14, y0 + w, z + h * u), at(x0 + w - 0.3, y0 + w, z + h * u)], INK, 4.5)}</g><circle cx="${lx.toFixed(1)}" cy="${ly.toFixed(1)}" r="3" fill="#69f0ae"/>`
      })
      return shadow + block(x0, y0, z, w, w, h, c) + slots.join("") + lid(kind, x0 + 0.14, y0 + 0.14, z + h, 0.6)
    }
    default:
      return shadow + block(x0, y0, z, w, w, h, c) + lid(kind, x0 + 0.14, y0 + 0.14, z + h, 0.6)
  }
}

const extent = (p: P[]): Picture["crop"] => [Math.min(...p.map((q) => q[0])), Math.min(...p.map((q) => q[1])), Math.max(...p.map((q) => q[0])), Math.max(...p.map((q) => q[1]))]

/** The diagram as a toy model on a table, with room for names if they'll be drawn. Undefined when there's nothing to draw. */
export function toySvg(d: Diagram, named = false): Picture | undefined {
  const root = layout(d, named ? { plate: 0.85, piece: GAP } : CLOSE)
  if (!root.items.length) return undefined
  const plates: string[] = [], pieces: { depth: number; svg: string }[] = [], spot = new Map<string, [number, number, number]>(), labels: Label[] = []
  const seen: P[] = []
  let tall = 0
  const walk = (b: Box, x: number, y: number, z: number) => {
    if (b.kind && isPlate(b)) {
      const t = PLATES[b.kind]!
      const side = [0, 1, 2, 3, 4].map((i) => `<path class="toy-side" d="${pts(rounded(x, y, b.w, b.h, z + (t * i) / 5))}Z"/>`).join("")
      plates.push(`<g class="toy-${b.kind}">${side}<path class="toy-top" d="${pts(rounded(x, y, b.w, b.h, z + t))}Z"/></g>`)
      z += t
      // Beside the plate, on whatever it stands on, so the pieces inside never cover it.
      const [lx, ly] = at(x + 0.14, y + b.h + 0.25, z - t), m = [CX / S, CY / S, -CX / S, CY / S, lx, ly].map((n) => n.toFixed(3)).join(" ")
      labels.push({ text: b.name ?? "", kind: b.kind, x: 0, y: 0, room: (b.w - 0.2) * S, along: m })
      seen.push(at(x, y, z), at(x + b.w, y, z), at(x + b.w, y + b.h, z - t), at(x, y + b.h, z - t), at(x, y + b.h + 0.3, z - t))
    } else if (b.kind) {
      pieces.push({ depth: x + y, svg: piece(b, x, y, z) })
      spot.set(b.id!, [x + b.w / 2, y + b.h / 2, z])
      const [lx, ly] = at(x + b.w * 0.94, y + b.h * 0.94, z)
      labels.push({ text: b.name ?? "", kind: b.kind, x: lx, y: ly + 13, room: 118 })
      seen.push([lx - 58, ly + 22], [lx + 58, ly - 90])
      // How far this piece rises above the back corner of the table.
      tall = Math.max(tall, -at(x, y, z + 1.3)[1])
      return
    }
    for (const i of b.items) walk(i.box, x + i.x, y + i.y, z)
  }
  walk(root, 0, 0, 0)
  const links = lines(d, spot).map((e) => {
    const a = spot.get(e.source)!, b = spot.get(e.target)!
    return `<path class="toy-line" d="${pts([at(...a), at(b[0], a[1], Math.max(a[2], b[2])), at(...b)])}"/>`
  })
  pieces.sort((a, b) => a.depth - b.depth)
  const left = at(0, root.h)[0] - 16, right = at(root.w, 0)[0] + 16, top = -Math.max(tall, 0.42 * S) - 16, bottom = at(root.w, root.h)[1] + 30
  return { viewBox: [left, top, right - left, bottom - top].map(Math.round).join(" "), body: plates.join("") + links.join("") + pieces.map((p) => p.svg).join(""), labels, kinds: labels.map((l) => l.kind), crop: extent(seen) }
}

// ---- flat map ----------------------------------------------------------------

const M = 56

/** The same layout from above, like a small reference architecture. */
export function mapSvg(d: Diagram, named = false): Picture | undefined {
  const space = named ? { plate: GAP, piece: 0.85 } : CLOSE, root = layout(d, space)
  if (!root.items.length) return undefined
  const plates: string[] = [], tiles: string[] = [], spot = new Map<string, P>(), labels: Label[] = []
  const walk = (b: Box, x: number, y: number) => {
    const px = Math.round(x * M), py = Math.round(y * M), w = Math.round(b.w * M), h = Math.round(b.h * M)
    if (b.kind && isPlate(b)) {
      plates.push(`<rect class="toy-area toy-${b.kind}" x="${px}" y="${py}" width="${w}" height="${h}" rx="12"/>`)
      labels.push({ text: b.name ?? "", kind: b.kind, x: px + 12, y: py + 16, room: w - 24, along: `1 0 0 1 ${px + 12} ${py + 16}` })
    }
    else if (b.kind) {
      const c = TOY_COLOUR[KIND_CATEGORY[b.kind]], r = Math.round(w * 0.24)
      spot.set(b.id!, [px + w / 2, py + h / 2])
      labels.push({ text: b.name ?? "", kind: b.kind, x: px + w / 2, y: py + w + 14, room: w + space.piece * M - 4 })
      tiles.push(`<rect x="${px}" y="${py + 4}" width="${w}" height="${w}" rx="${r}" fill="${shade(c, -0.5)}"/><rect x="${px}" y="${py}" width="${w}" height="${w}" rx="${r}" fill="${c}"/>`
        + `<g transform="translate(${(px + w * 0.22).toFixed(1)} ${(py + w * 0.22).toFixed(1)}) scale(${((w * 0.56) / 24).toFixed(3)})" fill="none" stroke="${INK}" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round">${GLYPH[b.kind]}</g>`)
      return
    }
    for (const i of b.items) walk(i.box, x + i.x, y + i.y)
  }
  walk(root, 0, 0)
  const links = lines(d, spot).map((e) => {
    const a = spot.get(e.source)!, b = spot.get(e.target)!, mid = (a[1] + b[1]) / 2
    return `<path class="toy-link" d="M${a[0]} ${a[1]}C${a[0]} ${mid} ${b[0]} ${mid} ${b[0]} ${b[1]}"/>`
  })
  return { viewBox: `-6 -6 ${Math.round(root.w * M) + 12} ${Math.round(root.h * M) + 18}`, body: plates.join("") + links.join("") + tiles.join(""), labels, kinds: labels.map((l) => l.kind), crop: [-6, -6, Math.round(root.w * M) + 6, Math.round(root.h * M) + 18] }
}
