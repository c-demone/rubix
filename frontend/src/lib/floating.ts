/**
 * Floating connections: a line leaves a box from the side that faces the
 * other end, and meets the other box on the side facing back, so lines
 * don't loop round boxes to reach a fixed handle.
 */

export type Rect = { x: number; y: number; w: number; h: number }
export type Side = "top" | "right" | "bottom" | "left"

/** Where the line from a's centre to b's centre crosses a's border, and on which side. */
export function borderPoint(a: Rect, b: Rect): { x: number; y: number; side: Side } {
  const ax = a.x + a.w / 2, ay = a.y + a.h / 2
  const bx = b.x + b.w / 2, by = b.y + b.h / 2
  const dx = bx - ax, dy = by - ay
  if (dx === 0 && dy === 0) return { x: a.x + a.w, y: ay, side: "right" }
  // Scale the centre-to-centre vector until it reaches a's border.
  const sx = dx === 0 ? Infinity : a.w / 2 / Math.abs(dx)
  const sy = dy === 0 ? Infinity : a.h / 2 / Math.abs(dy)
  if (sx <= sy) return { x: ax + dx * sx, y: ay + dy * sx, side: dx > 0 ? "right" : "left" }
  return { x: ax + dx * sy, y: ay + dy * sy, side: dy > 0 ? "bottom" : "top" }
}

/**
 * The two ends of a line between a and b. When one box sits inside the other
 * (a VM's line to its own subnet), the line goes from the inner box's top to
 * the outer box's top edge, straight up, instead of through the middle.
 */
export function floatingEnds(a: Rect, b: Rect): { s: { x: number; y: number; side: Side }; t: { x: number; y: number; side: Side } } {
  if (contains(b, a)) return { s: { x: a.x + a.w / 2, y: a.y, side: "top" }, t: { x: a.x + a.w / 2, y: b.y, side: "top" } }
  if (contains(a, b)) return { s: { x: b.x + b.w / 2, y: a.y, side: "top" }, t: { x: b.x + b.w / 2, y: b.y, side: "top" } }
  return { s: borderPoint(a, b), t: borderPoint(b, a) }
}

function contains(outer: Rect, inner: Rect): boolean {
  return inner.x >= outer.x && inner.y >= outer.y && inner.x + inner.w <= outer.x + outer.w && inner.y + inner.h <= outer.y + outer.h
}
