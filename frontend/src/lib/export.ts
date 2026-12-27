import type { Edge, Node } from "@xyflow/react"
import { useIcons } from "../state/icons"
import { useSettings } from "../state/settings"
import { CATEGORY_LABEL, GLYPH, KIND_CATEGORY, type Category, type IconKind } from "../components/canvas/iconKinds"

/**
 * Exports the canvas as it's laid out: SVG and PNG pictures (light or dark,
 * optional legend) and a draw.io file (containers as groups, so Visio can
 * open it through draw.io). Everything is drawn from the diagram's own
 * layout, not by screenshotting the screen, so it looks the same on every
 * computer and nothing on screen (selection, Review marks) leaks in.
 */

export type ExportTheme = "light" | "dark"
export interface ExportOptions {
  theme: ExportTheme; legend: boolean; colours: boolean
  /** Draw each box's icon, as the canvas does (default on). */
  icons?: boolean
  /** The Azure pack's SVGs by kind, when that icon set is on; missing kinds use the built-in glyph. */
  pack?: Partial<Record<IconKind, string>>
}

interface NodeData { kind: IconKind; name: string; subtitle?: string; group?: { name: string; tone: number }; tone?: number }
type AnyNode = Node<Record<string, unknown>>

/** A box in canvas coordinates (absolute: parents' offsets added). */
export interface Box { id: string; x: number; y: number; w: number; h: number; kind: IconKind; name: string; subtitle: string; container: boolean; endpoint: boolean; depth: number; parent?: string
  /** Its resource group, where the canvas shows a badge for it. */
  group?: { name: string; tone: number }
  /** A resource group in its own view: the group's colour. */
  tone?: number }

/** The groups' colours, as in nodes.css (.rx-tone-n). */
const TONE: Record<ExportTheme, string[]> = {
  dark: ["#7fb2ff", "#ffb066", "#d9a0ff", "#7fe0a8", "#ff9bb0", "#e6d36a"],
  light: ["#1c5fc4", "#a65300", "#8431b8", "#0b7a43", "#b8264a", "#7a6500"],
}

const LEAF = { w: 150, h: 58 }
const ICON = { w: 28, h: 28 }

const COLOURS: Record<ExportTheme, Record<Category, string>> = {
  dark: { networking: "#00bcd4", compute: "#50a8ff", storage: "#69f0ae", data: "#7c4dff", security: "#ffd54f", management: "#8796a8" },
  light: { networking: "#0097a7", compute: "#0078d4", storage: "#0a8f4e", data: "#5b35d5", security: "#a77b00", management: "#56657a" },
}
const THEME = {
  dark: { bg: "#0a111e", card: "#141c2a", line: "#2a3648", text: "#e8f0f8", sub: "#93a3b8", edge: "#8796a8" },
  light: { bg: "#ffffff", card: "#ffffff", line: "#c9d3df", text: "#111827", sub: "#56657a", edge: "#6b7a8f" },
}

const esc = (s: string) => s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!)

/** Absolute boxes from the canvas's nodes, parents first. */
export function layout(nodes: AnyNode[]): Box[] {
  const byId = new Map(nodes.map((n) => [n.id, n]))
  const abs = (n: AnyNode, seen = new Set<string>()): { x: number; y: number; depth: number } => {
    const p = n.parentId ? byId.get(n.parentId) : undefined
    if (!p || seen.has(p.id)) return { x: n.position.x, y: n.position.y, depth: 0 }
    seen.add(n.id)
    const a = abs(p, seen)
    return { x: a.x + n.position.x, y: a.y + n.position.y, depth: a.depth + 1 }
  }
  const out = nodes.map((n): Box => {
    const d = n.data as unknown as NodeData
    const container = n.type === "container"
    const endpoint = n.type === "endpoint"
    const style = (n.style ?? {}) as { width?: number; height?: number }
    const w = Number(n.measured?.width ?? n.width ?? style.width ?? (endpoint ? ICON.w : LEAF.w))
    const h = Number(n.measured?.height ?? n.height ?? style.height ?? (endpoint ? ICON.h : LEAF.h))
    const a = abs(n)
    return { id: n.id, x: a.x, y: a.y, w, h, kind: d.kind, name: d.name, subtitle: d.subtitle ?? "", container, endpoint, depth: a.depth, parent: n.parentId, group: d.group, tone: d.tone }
  })
  return out.sort((a, b) => a.depth - b.depth || Number(b.container) - Number(a.container))
}

function bounds(boxes: Box[]) {
  const pad = 28
  const minX = Math.min(...boxes.map((b) => b.x)), minY = Math.min(...boxes.map((b) => b.y))
  const maxX = Math.max(...boxes.map((b) => b.x + b.w)), maxY = Math.max(...boxes.map((b) => b.y + b.h))
  return { x: minX - pad, y: minY - pad - 12, w: maxX - minX + 2 * pad, h: maxY - minY + 2 * pad + 12 }
}

/** Where the line from a box's centre towards (tx, ty) leaves the box. */
function edgePoint(b: Box, tx: number, ty: number): [number, number] {
  const cx = b.x + b.w / 2, cy = b.y + b.h / 2
  const dx = tx - cx, dy = ty - cy
  if (!dx && !dy) return [cx, cy]
  const s = Math.min(Math.abs(dx) ? b.w / 2 / Math.abs(dx) : Infinity, Math.abs(dy) ? b.h / 2 / Math.abs(dy) : Infinity)
  return [cx + dx * s, cy + dy * s]
}

/** Fits text into a width, ending it with an ellipsis (about 6.6 px a character at 12 px). */
function fit(text: string, width: number, perChar = 6.6): string {
  const n = Math.max(1, Math.floor(width / perChar))
  return text.length <= n ? text : text.slice(0, Math.max(1, n - 1)) + "…"
}

/** A box's icon at (x, y), size px: the pack's SVG as an image, or the glyph on a tinted tile, as on the canvas. */
function icon(kind: IconKind, x: number, y: number, size: number, colour: string, o: ExportOptions): string {
  const svg = o.pack?.[kind]
  if (svg) {
    const inset = 3
    return `<image x="${x + inset}" y="${y + inset}" width="${size - 2 * inset}" height="${size - 2 * inset}" href="data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}" preserveAspectRatio="xMidYMid meet"/>`
  }
  const g = size * 0.62, k = g / 24
  return `<rect x="${x + 0.5}" y="${y + 0.5}" width="${size - 1}" height="${size - 1}" rx="6" fill="${colour}" fill-opacity=".18" stroke="${colour}" stroke-opacity=".55"/>` +
    `<g transform="translate(${x + (size - g) / 2} ${y + (size - g) / 2}) scale(${k})" fill="none" stroke="${colour}" stroke-width="${1.7}" stroke-linecap="round" stroke-linejoin="round">${GLYPH[kind] ?? ""}</g>`
}

const labelOf = (e: Edge) => (typeof e.label === "string" ? e.label : "")

/** The canvas as an SVG document. */
export function toSVG(nodes: AnyNode[], edges: Edge[], o: ExportOptions): string {
  const boxes = layout(nodes)
  if (!boxes.length) return '<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>'
  const t = THEME[o.theme]
  const colour = (k: IconKind) => (o.colours ? COLOURS[o.theme][KIND_CATEGORY[k]] : t.sub)
  const used = [...new Set(boxes.map((b) => KIND_CATEGORY[b.kind]))]
  const legendH = o.legend && o.colours ? 22 + used.length * 18 : 0
  const bb = bounds(boxes)
  const H = bb.h + (legendH ? legendH + 12 : 0)
  const byId = new Map(boxes.map((b) => [b.id, b]))
  const icons = o.icons !== false
  const toneOf = (n: number) => (o.colours ? TONE[o.theme][n] : t.sub)
  /** A resource group's badge, as on the canvas. */
  const badge = (g: { name: string; tone: number }, x: number, y: number, room: number) => {
    const c = toneOf(g.tone), name = fit(g.name, room - 30), w = name.length * 6.1 + 27
    return `<rect x="${x}" y="${y}" width="${w}" height="16" rx="8" fill="${t.bg}" stroke="${c}" stroke-opacity=".7"/>`
      + `<path transform="translate(${x + 6} ${y + 3}) scale(.42)" d="M3 7l9-4 9 4v10l-9 4-9-4z" fill="none" stroke="${c}" stroke-width="2.4"/>`
      + `<text x="${x + 20}" y="${y + 11.5}" font-size="10" font-family="'JetBrains Mono', ui-monospace, Menlo, monospace" fill="${c}">${esc(name)}</text>`
  }
  const out: string[] = [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${bb.x} ${bb.y} ${bb.w} ${H}" width="${Math.round(bb.w)}" height="${Math.round(H)}" font-family="Inter, -apple-system, 'Segoe UI', system-ui, sans-serif">`,
    `<defs><marker id="ah" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,1 L9,5 L0,9 z" fill="${t.edge}"/></marker></defs>`,
    `<rect x="${bb.x}" y="${bb.y}" width="${bb.w}" height="${H}" fill="${t.bg}"/>`,
  ]
  for (const b of boxes.filter((x) => x.container)) {
    const c = b.tone === undefined ? colour(b.kind) : toneOf(b.tone)
    out.push(`<rect x="${b.x}" y="${b.y}" width="${b.w}" height="${b.h}" rx="16" fill="${c}" fill-opacity=".06" stroke="${c}" stroke-opacity=".7" stroke-width="1.5" stroke-dasharray="6 4"/>`)
    const ic = icons ? 18 : 0
    const room = b.w - 24 - 18 - ic
    const name = fit(b.name, room)
    const sub = b.subtitle && name === b.name ? fit(b.subtitle, room - (b.name.length + 2) * 6.6) : ""
    const label = name + (sub ? `  ${sub}` : "")
    const w = label.length * 6.6 + 18 + ic
    out.push(`<rect x="${b.x + 12}" y="${b.y - 10}" width="${w}" height="20" rx="10" fill="${t.bg}" stroke="${t.line}"/>`)
    if (icons) out.push(icon(b.kind, b.x + 17, b.y - 7, 14, c, o))
    out.push(`<text x="${b.x + 21 + ic}" y="${b.y + 4}" font-size="11" font-family="'JetBrains Mono', ui-monospace, Menlo, monospace" fill="${c}">${esc(name)}<tspan fill="${t.sub}">${sub ? "  " + esc(sub) : ""}</tspan></text>`)
    if (b.group && b.w - w - 32 > 70) out.push(badge(b.group, b.x + 18 + w, b.y - 8, b.w - w - 32))
  }
  for (const e of edges) {
    const a = byId.get(e.source), z = byId.get(e.target)
    if (!a || !z) continue
    const [x1, y1] = edgePoint(a, z.x + z.w / 2, z.y + z.h / 2)
    const [x2, y2] = edgePoint(z, a.x + a.w / 2, a.y + a.h / 2)
    out.push(`<line x1="${x1}" y1="${y1}" x2="${x2}" y2="${y2}" stroke="${t.edge}" stroke-width="1.4" marker-end="url(#ah)"/>`)
    const l = labelOf(e)
    if (l) {
      const mx = (x1 + x2) / 2, my = (y1 + y2) / 2, w = l.length * 6 + 12
      out.push(`<rect x="${mx - w / 2}" y="${my - 9}" width="${w}" height="16" rx="5" fill="${t.bg}"/>`,
        `<text x="${mx}" y="${my + 3}" text-anchor="middle" font-size="10" fill="${t.sub}">${esc(l)}</text>`)
    }
  }
  for (const b of boxes.filter((x) => !x.container)) {
    const c = colour(b.kind)
    if (b.endpoint) {
      if (icons) out.push(`<rect x="${b.x}" y="${b.y}" width="${b.w}" height="${b.h}" rx="7" fill="${t.card}"/>`, icon(b.kind, b.x, b.y, Math.min(b.w, b.h), c, o))
      else out.push(`<circle cx="${b.x + b.w / 2}" cy="${b.y + b.h / 2}" r="${b.w / 2}" fill="${t.card}" stroke="${c}" stroke-width="1.5"/>`)
      continue
    }
    out.push(`<rect x="${b.x}" y="${b.y}" width="${b.w}" height="${b.h}" rx="12" fill="${t.card}" stroke="${t.line}"/>`)
    if (o.colours) out.push(`<rect x="${b.x}" y="${b.y}" width="${b.w}" height="${b.h}" rx="12" fill="${c}" fill-opacity=".07"/>`,
      `<rect x="${b.x}" y="${b.y + 8}" width="3" height="${b.h - 16}" rx="1.5" fill="${c}"/>`)
    // Text stops short of the icon in the top-right corner, as on the canvas.
    const room = b.w - 12 - (icons ? 40 : 12)
    if (icons) out.push(icon(b.kind, b.x + b.w - 33, b.y + 7, 26, c, o))
    out.push(`<text x="${b.x + 12}" y="${b.y + b.h / 2 - 2}" font-size="12" font-weight="600" fill="${t.text}">${esc(fit(b.name, room, 7))}</text>`)
    if (b.subtitle) out.push(`<text x="${b.x + 12}" y="${b.y + b.h / 2 + 13}" font-size="10" fill="${t.sub}">${esc(fit(b.subtitle, room, 5.6))}</text>`)
    if (b.group) out.push(badge(b.group, b.x + 9, b.y + b.h - 8, b.w - 18))
  }
  if (legendH) {
    const x = bb.x + 28, y = bb.y + bb.h + 4
    out.push(`<text x="${x}" y="${y + 12}" font-size="10.5" font-weight="700" letter-spacing=".05em" fill="${t.sub}">COLOURS</text>`)
    used.forEach((c, i) => out.push(`<rect x="${x}" y="${y + 22 + i * 18}" width="10" height="10" rx="2" fill="${COLOURS[o.theme][c]}"/>`,
      `<text x="${x + 16}" y="${y + 31 + i * 18}" font-size="11" fill="${t.text}">${esc(CATEGORY_LABEL[c])}</text>`))
  }
  out.push("</svg>")
  return out.join("\n")
}

/** The icons to export with: the Azure pack's SVGs when that set is on in Settings, else none (the built-in glyphs). */
export async function exportPack(): Promise<Partial<Record<IconKind, string>> | undefined> {
  if (useSettings.getState().iconSet !== "azure") return undefined
  if (!useIcons.getState().loaded) await useIcons.getState().load()
  return useIcons.getState().svgs as Partial<Record<IconKind, string>>
}

/** The SVG rendered to PNG at scale × (2 by default, for sharp slides). */
export async function toPNG(svg: string, scale = 2): Promise<Blob> {
  const url = URL.createObjectURL(new Blob([svg], { type: "image/svg+xml" }))
  try {
    const img = new Image()
    await new Promise<void>((ok, fail) => { img.onload = () => ok(); img.onerror = () => fail(new Error("couldn't draw the picture")); img.src = url })
    const c = document.createElement("canvas")
    c.width = Math.ceil(img.width * scale)
    c.height = Math.ceil(img.height * scale)
    const g = c.getContext("2d")!
    g.scale(scale, scale)
    g.drawImage(img, 0, 0)
    return await new Promise<Blob>((ok, fail) => c.toBlob((b) => (b ? ok(b) : fail(new Error("couldn't make the PNG"))), "image/png"))
  } finally {
    URL.revokeObjectURL(url)
  }
}

/** A draw.io file: containers as groups holding their boxes, lines between them, light colours. */
export function toDrawio(nodes: AnyNode[], edges: Edge[], title: string, colours = true): string {
  const boxes = layout(nodes)
  const pal = COLOURS.light
  const ids = new Map(boxes.map((b, i) => [b.id, `n${i + 2}`]))
  const cells: string[] = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>']
  const byId = new Map(boxes.map((b) => [b.id, b]))
  for (const b of boxes) {
    const c = !colours ? "#56657a" : b.tone === undefined ? pal[KIND_CATEGORY[b.kind]] : TONE.light[b.tone]
    const p = b.parent && byId.has(b.parent) ? byId.get(b.parent)! : undefined
    const x = p ? b.x - p.x : b.x, y = p ? b.y - p.y : b.y
    const style = b.container
      ? `rounded=1;arcSize=4;dashed=1;fillColor=none;strokeColor=${c};container=1;collapsible=0;verticalAlign=top;align=left;spacingLeft=10;fontColor=${c};fontFamily=Helvetica;`
      : b.endpoint
        ? `ellipse;whiteSpace=wrap;fillColor=#ffffff;strokeColor=${c};`
        : `rounded=1;whiteSpace=wrap;fillColor=#ffffff;strokeColor=${c};strokeWidth=1.5;align=left;spacingLeft=10;fontColor=#111827;fontFamily=Helvetica;`
    const under = [b.subtitle, b.group?.name].filter(Boolean).join(" · ")
    const label = b.endpoint ? "" : under ? `${esc(b.name)}&lt;br&gt;&lt;font color=&quot;#56657a&quot; style=&quot;font-size:10px&quot;&gt;${esc(under)}&lt;/font&gt;` : esc(b.name)
    cells.push(`<mxCell id="${ids.get(b.id)}" value="${label}" style="${style}html=1;" vertex="1" parent="${p ? ids.get(p.id) : "1"}"><mxGeometry x="${Math.round(x)}" y="${Math.round(y)}" width="${Math.round(b.w)}" height="${Math.round(b.h)}" as="geometry"/></mxCell>`)
  }
  edges.forEach((e, i) => {
    const s = ids.get(e.source), t = ids.get(e.target)
    if (!s || !t) return
    cells.push(`<mxCell id="e${i}" value="${esc(labelOf(e))}" style="endArrow=block;endFill=1;strokeColor=#6b7a8f;fontColor=#56657a;fontSize=10;html=1;" edge="1" parent="1" source="${s}" target="${t}"><mxGeometry relative="1" as="geometry"/></mxCell>`)
  })
  return `<?xml version="1.0" encoding="UTF-8"?>
<mxfile host="Rubix"><diagram name="${esc(title)}"><mxGraphModel grid="1" gridSize="10" page="0"><root>
${cells.join("\n")}
</root></mxGraphModel></diagram></mxfile>
`
}

/** Saves a file through the browser (Electron shows its save dialog). */
export function download(data: Blob | string, filename: string, type = "application/octet-stream") {
  const blob = typeof data === "string" ? new Blob([data], { type }) : data
  const a = document.createElement("a")
  a.href = URL.createObjectURL(blob)
  a.download = filename
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 10_000)
}

/** A file name from the diagram's name. */
export const exportName = (name: string, ext: string) => `${(name || "diagram").replace(/[^\p{L}\p{N} ._-]+/gu, "").trim() || "diagram"}.${ext}`
