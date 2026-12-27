/** Space kept between the box and the canvas's edge, in pixels. */
const MARGIN = 24

/**
 * How far to slide the canvas sideways so a box isn't hidden, in pixels; 0
 * when it can stay where it is. left and right are the box's edges on screen,
 * measured from the canvas's left edge.
 */
export function nudge(left: number, right: number, width: number): number {
  if (right - left > width - 2 * MARGIN) {
    // Wider than the canvas: leave it if any of it shows, else bring its start in.
    return left > width - MARGIN || right < MARGIN ? MARGIN - left : 0
  }
  if (right > width - MARGIN) return width - MARGIN - right
  if (left < MARGIN) return MARGIN - left
  return 0
}
