import { useEffect } from "react"
import { getBackend, getPreflight } from "../lib/api"
import { useSelectedConnection } from "./connections"
import { useDiagram } from "./diagram"
import { useReview } from "./review"

/**
 * Keeps Review's preflight findings (VM sizes and vCPU quota in the selected
 * connection's subscription) up to date. It asks less often than Review does:
 * a while after the last edit, and when the connection changes. rubixd caches
 * Azure's answers, so most checks don't reach Azure at all.
 */
export function usePreflight() {
  const diagram = useDiagram((s) => s.diagram)
  const connection = useSelectedConnection()?.id ?? ""
  useEffect(() => {
    const set = useReview.getState().setPreflight
    if (!diagram || !connection) return set([])
    let live = true
    const t = setTimeout(async () => {
      try {
        const { findings } = await getPreflight(await getBackend(), diagram, connection)
        if (live) set(findings)
      } catch {
        if (live) set([])
      }
    }, 1500)
    return () => { live = false; clearTimeout(t) }
  }, [diagram, connection])
}
