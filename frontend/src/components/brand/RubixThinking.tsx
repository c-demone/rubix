import * as React from "react"
import { RING, TRIS, d } from "./markGeometry"
import "./rubix-thinking.css"

const N = TRIS.length
const centroid = (t: number[][]) => [(t[0][0] + t[1][0] + t[2][0]) / 3, (t[0][1] + t[1][1] + t[2][1]) / 3]

/**
 * The small "thinking" mark: the logo's ring of triangles in its own
 * colours, a bright wave running round it while the whole ring turns
 * slowly. Sized for a line of text (the assistant's chat); the full
 * RubixLoader is for opening big diagrams and the video outro.
 */
export function RubixThinking({ size = 22 }: { size?: number }) {
  return (
    <svg className="rx-think" viewBox="0 0 200 200" width={size} height={size} aria-hidden>
      <g className="rx-think__ring">
        {TRIS.map((t, i) => {
          const [cx, cy] = centroid(t)
          return (
            <path key={i} d={d(t)} fill={RING[i]} className="rx-think__t"
              style={{ transformOrigin: `${cx}px ${cy}px`, animationDelay: `${(i / N) * 1.2 - 1.2}s` } as React.CSSProperties} />
          )
        })}
      </g>
    </svg>
  )
}
