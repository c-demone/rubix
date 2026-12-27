import { useReview } from "../../state/review"
import { useRightPanel } from "../../state/rightPanel"
import "./review.css"

/**
 * The shield in the top bar: problem counts, a green check when the diagram
 * is clean. Click to show Review, or to close it when it's already in front.
 */
export function ReviewBadge() {
  const { findings, counts, open, setOpen } = useReview()
  const showing = useRightPanel((s) => s.recent[0] === "review") && open
  const ready = findings !== null
  const state = !ready ? "idle" : counts.error ? "err" : counts.warning ? "warn" : "ok"
  const label = !ready ? "Review (needs rubixd)"
    : counts.error ? `Review: ${counts.error} error${counts.error === 1 ? "" : "s"}, ${counts.warning} warning${counts.warning === 1 ? "" : "s"}`
      : counts.warning ? `Review: ${counts.warning} warning${counts.warning === 1 ? "" : "s"}`
        : "Review: no problems"
  return (
    <button className={`rx-review-badge ${state}`} onClick={() => setOpen(!showing)} aria-pressed={showing} aria-label={label} title={label}>
      <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden>
        <path d="M12 3l7 3v5c0 4.5-3 8.3-7 10-4-1.7-7-5.5-7-10V6l7-3z" />
        {state === "ok" && <path d="M8.5 12l2.5 2.5 4.5-5" />}
      </svg>
      {ready && counts.error > 0 && <b className="e">{counts.error}</b>}
      {ready && counts.warning > 0 && <b className="w">{counts.warning}</b>}
    </button>
  )
}
