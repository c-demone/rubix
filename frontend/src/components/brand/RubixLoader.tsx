import * as React from "react"
import { CUBE, RING, TONE, TRIS, WELL, d } from "./markGeometry"
import "./rubix-loader.css"

/**
 * The animated Rubix mark: the ring's triangles fly in clockwise, the cube
 * builds itself in the well, then the colours flow round the ring with a
 * light sweeping ahead of them. Used while a big diagram opens, and full screen
 * (?showcase=loader) for the video outro.
 */
export interface RubixLoaderProps {
  size?: number
  /** How long the build-up takes: "full" (≈2.2 s), "quick" (≈0.9 s) or "none". */
  intro?: "full" | "quick" | "none"
  /** Line under the mark, e.g. "Opening hub.rbx". */
  label?: React.ReactNode
  /** The "rubix" wordmark under the mark (for the outro). */
  wordmark?: boolean
}

const N = RING.length
const FLOW_S = 4
const SWEEP_S = 2
/** When each piece of the cube arrives, in intro seconds (scaled by --rl-k). */
const ARRIVE: Record<string, number> = {
  "outer-left": 0.9, "outer-right": 0.98, "outer-top": 1.06,
  "notch-floor": 1.3, "notch-left": 1.36, "notch-right": 1.42,
  "inner-top": 1.6, "inner-right": 1.66, "inner-left": 1.66,
}
const K = { full: 1, quick: 0.4, none: 0 }

/** Colours step clockwise round the ring (same keyframes as RubixMark's "flow"). */
const FLOW_KEYS = "@keyframes rl-flow{" +
  Array.from({ length: N + 1 }, (_, k) => `${(100 * k / N).toFixed(2)}%{color:${RING[((-k % N) + N) % N]}}`).join("") + "}"

const centroid = (t: number[][]) => [(t[0][0] + t[1][0] + t[2][0]) / 3, (t[0][1] + t[1][1] + t[2][1]) / 3]

export function RubixLoader({ size = 160, intro = "full", label, wordmark = false }: RubixLoaderProps) {
  const k = K[intro]
  const tri = (cls: string) => TRIS.map((t, i) => {
    const [cx, cy] = centroid(t)
    return (
      <path key={i} className={cls} d={d(t)}
        style={{
          "--i": i,
          transformOrigin: `${cx}px ${cy}px`,
          color: RING[i],
          // Flow phase is set so triangle i starts on its own logo colour.
          "--flow": `${-(((N - i) % N) / N) * FLOW_S}s`,
          "--sweep": `${(i / N) * SWEEP_S}s`,
        } as React.CSSProperties} />
    )
  })

  return (
    <div className="rl" style={{ "--rl-k": k, "--rl-size": `${size}px` } as React.CSSProperties} role="status" aria-label={typeof label === "string" ? label : "Loading"}>
      <svg viewBox="-20 -20 240 240" width={size * 1.2} height={size * 1.2} aria-hidden="true">
        <style>{FLOW_KEYS}</style>
        <defs>
          <filter id="rl-blur" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="9" /></filter>
        </defs>
        <g className="rl-glow" filter="url(#rl-blur)" fill="currentColor">{tri("rl-t")}</g>
        <g className="rl-ring" fill="currentColor" stroke="currentColor" strokeWidth=".4" strokeLinejoin="round">{tri("rl-t")}</g>
        <g className="rl-sweep" fill="#fff">{tri("rl-s")}</g>
        <path className="rl-well" d={d(WELL)} fill="#000" />
        <g className="rl-cube" strokeWidth=".3" strokeLinejoin="round">
          {CUBE.map(([nm, ax, pts]) => (
            <path key={nm} className={`rl-c rl-${nm}`} d={d(pts)} fill={TONE[ax]} stroke={TONE[ax]}
              style={{ "--at": ARRIVE[nm] } as React.CSSProperties} />
          ))}
        </g>
      </svg>
      {wordmark && <div className="rl-word">rubix</div>}
      {label && <div className="rl-label">{label}</div>}
    </div>
  )
}
