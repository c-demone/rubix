import { useMemo } from "react"
import { mapSvg, toySvg } from "../../lib/toy"
import type { Diagram } from "../../types/ir"

export type PictureView = "toy" | "map"

/** A diagram as a toy model or a flat map. */
export function DiagramPicture({ diagram, view, name }: { diagram: Diagram; view: PictureView; name: string }) {
  const pic = useMemo(() => (view === "toy" ? toySvg(diagram) : mapSvg(diagram)), [diagram, view])
  if (!pic) return <p className="dim">Nothing to picture yet: this template has no resources.</p>
  return (
    <svg className={view === "map" ? "rx-toy is-map" : "rx-toy"} viewBox={pic.viewBox} role="img" aria-label={`${view === "toy" ? "Toy model" : "Map"} of ${name}`}
      dangerouslySetInnerHTML={{ __html: pic.body }} />
  )
}
