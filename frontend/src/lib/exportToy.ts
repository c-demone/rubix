import { CATEGORY_LABEL, KIND_CATEGORY } from "../components/canvas/iconKinds"
import type { Diagram } from "../types/ir"
import { mapSvg, TOY_COLOUR, toySvg, type Label } from "./toy"

/**
 * The toy or the map as a picture file of its own, for slides. Every colour is
 * written on its shape, not in a stylesheet, because PowerPoint and Keynote
 * don't read CSS variables.
 */
export interface ToyOptions { view: "toy" | "map"; theme: "light" | "dark"; transparent: boolean; names: boolean; legend: boolean }

/** The plates and lines per theme, as in templates.css (a test keeps the two the same). */
export const TOY_THEME = {
  dark: { net: "#105a6a", "net-side": "#0a3640", "net-edge": "#4aabbe", sub: "#16889b", "sub-side": "#0d525d", "sub-edge": "#51c9db", line: "#9fd0ff", shade: ".22" },
  light: { net: "#a9dbe6", "net-side": "#6fb0bf", "net-edge": "#5aa5b6", sub: "#74cbdb", "sub-side": "#4798a7", "sub-edge": "#3b8d9d", line: "#1c5fae", shade: ".16" },
} as const
const PAGE = {
  dark: { bg: "#0a111e", text: "#e8f0f8", dim: "#93a3b8", plate: "#e8f8fb" },
  light: { bg: "#ffffff", text: "#111827", dim: "#56657a", plate: "#0b3b46" },
} as const

const esc = (s: string) => s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!)
const fit = (s: string, room: number, perChar: number) => {
  const n = Math.max(3, Math.floor(room / perChar))
  return s.length <= n ? s : s.slice(0, n - 1) + "…"
}

/** Swaps the app's classes for the colours themselves. */
function paint(body: string, t: (typeof TOY_THEME)["dark" | "light"]): string {
  const of = (kind: string) => (kind === "vnet" ? "net" : "sub") as "net" | "sub"
  return body
    .replace(/<g class="toy-(vnet|subnet)">(.*?)<\/g>/g, (_, kind: string, inner: string) => `<g>${inner
      .replace(/class="toy-side"/g, `fill="${t[`${of(kind)}-side`]}"`)
      .replace(/class="toy-top"/g, `fill="${t[of(kind)]}" stroke="${t[`${of(kind)}-edge`]}" stroke-width="2"`)}</g>`)
    .replace(/class="toy-area toy-(vnet|subnet)"/g, (_, kind: string) => {
      const c = t[`${of(kind)}-edge`]
      return `fill="${c}" fill-opacity=".1" stroke="${c}" stroke-width="2" stroke-dasharray="7 5"`
    })
    .replace(/class="toy-shadow"/g, `fill="#000" fill-opacity="${t.shade}"`)
    .replace(/class="toy-line"/g, `fill="none" stroke="${t.line}" stroke-width="3.5" stroke-dasharray="2 8" stroke-linecap="round" stroke-linejoin="round" stroke-opacity=".85"`)
    .replace(/class="toy-link"/g, `fill="none" stroke="${t.line}" stroke-width="2.5" stroke-opacity=".8"`)
}

/** The picture as an SVG document that fits a 1200 by 800 slide. Undefined when the diagram has nothing to draw. */
export function toyDocument(d: Diagram, o: ToyOptions): string | undefined {
  const pic = o.view === "toy" ? toySvg(d, o.names) : mapSvg(d, o.names)
  if (!pic) return undefined
  const page = PAGE[o.theme], [x0, y0, x1, y1] = pic.crop
  const name = (l: Label) => {
    if (l.along) {
      const size = l.kind === "vnet" ? 13 : 11
      // The toy's network names stand on the page; a subnet's stands on its network. The map's plates are nearly see-through.
      const fill = o.view === "toy" && l.kind === "subnet" ? page.plate : page.text
      return `<text transform="matrix(${l.along})" font-size="${size}" font-weight="600" fill="${fill}">${esc(fit(l.text, l.room, size * 0.56))}</text>`
    }
    const text = fit(l.text, l.room - 8, 5.7), w = text.length * 5.7 + 10
    return `<rect x="${(l.x - w / 2).toFixed(1)}" y="${(l.y - 9.5).toFixed(1)}" width="${w.toFixed(1)}" height="14" rx="4.5" fill="${page.bg}" fill-opacity=".82"/>`
      + `<text x="${l.x.toFixed(1)}" y="${(l.y + 1).toFixed(1)}" text-anchor="middle" font-size="10" font-weight="500" fill="${page.text}">${esc(text)}</text>`
  }
  const names = o.names ? pic.labels.filter((l) => l.text).map(name).join("") : ""

  const used = o.legend ? [...new Set(pic.kinds.map((k) => KIND_CATEGORY[k]))] : []
  let lx = x0, ly = y1 + 30
  const legend = used.map((c) => {
    const w = CATEGORY_LABEL[c].length * 6.8 + 34
    if (lx > x0 && lx + w > x1) { lx = x0; ly += 22 }
    const item = `<rect x="${lx.toFixed(1)}" y="${ly - 10}" width="11" height="11" rx="3" fill="${TOY_COLOUR[c]}"/><text x="${(lx + 17).toFixed(1)}" y="${ly}" font-size="12" fill="${page.dim}">${esc(CATEGORY_LABEL[c])}</text>`
    lx += w
    return item
  }).join("")

  const pad = 26, x = Math.floor(x0 - pad), y = Math.floor(y0 - pad)
  const w = Math.ceil(x1 + pad - x), h = Math.ceil((used.length ? ly + 4 : y1) + pad - y), k = Math.min(1200 / w, 800 / h)
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${x} ${y} ${w} ${h}" width="${Math.round(w * k)}" height="${Math.round(h * k)}" font-family="Inter, -apple-system, 'Segoe UI', system-ui, sans-serif">`
    + (o.transparent ? "" : `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${page.bg}"/>`)
    + paint(pic.body, TOY_THEME[o.theme]) + names + legend + "</svg>"
}
