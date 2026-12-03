import { useReview } from "../../state/review"
import "./review.css"
import type { Severity } from "../../lib/api"

const order: Severity[] = ["error", "warning"]

/** A small marker on a box with errors or warnings; info findings don't mark. */
export function ReviewMark({ id }: { id: string }) {
  const sev = useReview((s) => {
    let worst: Severity | undefined
    for (const f of s.findings ?? []) {
      if (f.resource !== id || !order.includes(f.severity)) continue
      if (!worst || order.indexOf(f.severity) < order.indexOf(worst)) worst = f.severity
    }
    return worst
  })
  if (!sev) return null
  const n = useReview.getState().findings?.filter((f) => f.resource === id && f.severity === sev).length ?? 0
  return (
    <span className={`rx-mark ${sev}`} role="img"
      aria-label={`${n} ${sev === "error" ? "error" : "warning"}${n === 1 ? "" : "s"}`}
      title={`${n} ${sev}${n === 1 ? "" : "s"}: open Review to see ${n === 1 ? "it" : "them"}`}>
      {sev === "error" ? "!" : "▲"}
    </span>
  )
}
