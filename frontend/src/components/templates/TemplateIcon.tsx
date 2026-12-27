import { memo } from "react"
import { CUBE, RING, TONE, TRIS, WELL, d } from "../brand/markGeometry"
import { TEMPLATE_DRAWING } from "./templateDrawings"

/** The logo's ring with the template's drawing inside; the cube for the user's own templates. */
export const TemplateIcon = memo(function TemplateIcon({ id, size = 42 }: { id?: string; size?: number }) {
  const drawing = id && Object.hasOwn(TEMPLATE_DRAWING, id) ? TEMPLATE_DRAWING[id] : undefined
  return (
    <svg viewBox="0 0 200 200" width={size} height={size} aria-hidden>
      {TRIS.map((t, i) => <path key={i} d={d(t)} fill={RING[i]} stroke={RING[i]} strokeWidth=".7" strokeLinejoin="round" />)}
      <path d={d(WELL)} fill="#0d131d" />
      {drawing
        ? <g dangerouslySetInnerHTML={{ __html: drawing }} />
        : CUBE.map(([name, axis, points]) => <path key={name} d={d(points)} fill={TONE[axis]} stroke={TONE[axis]} strokeWidth=".3" />)}
    </svg>
  )
})
