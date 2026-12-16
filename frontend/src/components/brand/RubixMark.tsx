import * as React from "react";

import { CUBE, RING, TONE, TRIS, WELL, d } from "./markGeometry";

export interface RubixMarkProps extends React.SVGProps<SVGSVGElement> {
  size?: number;
  /** "static" | "spin" (ring rotates) | "flow" (colours travel round the ring) */
  motion?: "static" | "spin" | "flow";
  showRing?: boolean;
  showCube?: boolean;
}

export function RubixMark({ size = 96, motion = "static", showRing = true, showCube = true, ...rest }: RubixMarkProps) {
  const css = motion === "spin"
    ? "#rx-ring{transform-origin:100px 100px;animation:rx-spin 2.4s cubic-bezier(.65,0,.35,1) infinite}@keyframes rx-spin{to{transform:rotate(360deg)}}"
    : motion === "flow"
    ? ".rx-t{animation:rx-flow 4.0s linear infinite}" + (() => {
        const N = RING.length;
        const L = Array.from({ length: N + 1 }, (_, k) => RING[((-k % N) + N) % N]);
        return "@keyframes rx-flow{" + L.map((c, k) => `${(100 * k / N).toFixed(2)}%{color:${c}}`).join("") + "}";
      })()
    : "";
  const N = RING.length;
  return (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" width={size} height={size} role="img" aria-label="Rubix" {...rest}>
      {css && <style>{css + "@media (prefers-reduced-motion:reduce){#rx-ring,.rx-t{animation:none}}"}</style>}
      {showRing && (
        <g id="rx-ring" fill="currentColor" stroke="currentColor" strokeWidth=".4" strokeLinejoin="round">
          {TRIS.map((t, i) => (
            <path key={i} className="rx-t" d={d(t)}
              style={{ color: RING[i], animationDelay: motion === "flow" ? `${-(((N - i) % N) / N) * 4.0}s` : undefined }} />
          ))}
        </g>
      )}
      <path d={d(WELL)} fill="#000" />
      {showCube && (
        <g strokeWidth=".3" strokeLinejoin="round">
          {CUBE.map(([nm, ax, pts]) => <path key={nm} d={d(pts)} fill={TONE[ax]} stroke={TONE[ax]} />)}
        </g>
      )}
    </svg>
  );
}
