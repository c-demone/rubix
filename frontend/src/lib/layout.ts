import type { Diagram } from "../types/ir"

export const LEAF_W = 220
export const LEAF_H = 84
const PAD = 24
const HEAD = 56
const GAP = 24
const MAX_ROW = 1000

const CONTAINERS = new Set(["management.resource_group", "network.vpc", "network.subnet"])
export const isContainer = (type: string) => CONTAINERS.has(type)

export interface Box { x: number; y: number; w: number; h: number }

/** Private endpoints are drawn as small icons in their subnet, packed in a row. */
export const ICON = 36
export const ICON_GAP = 10
export const isIcon = (type: string) => type === "network.private_endpoint"

/** A box's size on the canvas: its saved size, an icon's, or a leaf's. */
export function sizeOf(r: { type: string; canvas: { width?: number; height?: number } }): { w: number; h: number } {
  if (isIcon(r.type)) return { w: ICON, h: ICON }
  return { w: r.canvas.width ?? LEAF_W, h: r.canvas.height ?? LEAF_H }
}

/**
 * Automatic layout for diagrams that have no saved sizes (templates, or
 * diagrams written by the assistant). Positions are relative to the parent,
 * which is what React Flow wants. Deterministic: same diagram, same picture.
 */
export function layout(d: Diagram): Record<string, Box> {
  const ids = new Set(d.resources.map((r) => r.id))
  const parentOf = (r: Diagram["resources"][number]) => (r.container_id && ids.has(r.container_id) ? r.container_id : undefined)
  const kids = (id?: string) => d.resources.filter((r) => parentOf(r) === id)
  const out: Record<string, Box> = {}

  /** Lays out the children of `id`; returns the content size. */
  function fill(id?: string): { w: number; h: number } {
    const all = kids(id)
    const boxes = all.filter((r) => isContainer(r.type))
    const leaves = all.filter((r) => !isContainer(r.type) && !isIcon(r.type))
    const icons = all.filter((r) => isIcon(r.type))
    let x = 0, y = 0, rowH = 0, w = 0

    for (const c of boxes) {
      const inner = fill(c.id)
      const bw = Math.max(300, inner.w + PAD * 2)
      const bh = HEAD + inner.h + PAD
      if (x > 0 && x + bw > MAX_ROW) { x = 0; y += rowH + GAP; rowH = 0 }
      out[c.id] = { x, y, w: bw, h: bh }
      x += bw + GAP; rowH = Math.max(rowH, bh); w = Math.max(w, x - GAP)
    }
    if (boxes.length) y += rowH + (leaves.length ? GAP : 0)

    const cols = leaves.length <= 4 ? 2 : 3
    leaves.forEach((r, i) => {
      out[r.id] = { x: (i % cols) * (LEAF_W + GAP), y: y + Math.floor(i / cols) * (LEAF_H + GAP), w: LEAF_W, h: LEAF_H }
    })
    if (leaves.length) {
      const rows = Math.ceil(leaves.length / cols)
      w = Math.max(w, Math.min(cols, leaves.length) * (LEAF_W + GAP) - GAP)
      y += rows * (LEAF_H + GAP) - GAP
    }
    if (icons.length) {
      if (boxes.length || leaves.length) y += GAP
      const perRow = 12
      icons.forEach((r, i) => {
        out[r.id] = { x: (i % perRow) * (ICON + ICON_GAP), y: y + Math.floor(i / perRow) * (ICON + ICON_GAP), w: ICON, h: ICON }
      })
      w = Math.max(w, Math.min(perRow, icons.length) * (ICON + ICON_GAP) - ICON_GAP)
      y += Math.ceil(icons.length / perRow) * (ICON + ICON_GAP) - ICON_GAP
    }
    return { w, h: y }
  }

  // Children's coordinates start inside the container's padding.
  fill(undefined)
  for (const r of d.resources) {
    if (parentOf(r)) {
      const b = out[r.id]
      b.x += PAD
      b.y += HEAD
    }
  }
  return out
}
