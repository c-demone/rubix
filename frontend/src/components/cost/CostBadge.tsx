import { useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { formatAmount, useMoney } from "../../lib/money"
import { useCost } from "../../state/cost"
import { useDiagram } from "../../state/diagram"
import { useReview } from "../../state/review"
import "./cost.css"

const KIND: Record<string, string> = { usage: "billed by use", free: "free", missing: "no price" }

/**
 * Monthly cost in the top bar, live from Azure's retail price list. Click it
 * for the breakdown. Until rubixd has answered, a template's rough estimate
 * (fallbackUsd) is shown instead.
 */
export function CostBadge({ fallbackUsd }: { fallbackUsd?: number }) {
  const { estimate, loading } = useCost()
  const money = useMoney()
  const select = useDiagram((s) => s.select)
  const focusOn = useReview((s) => s.focusOn)
  const [at, setAt] = useState<{ x: number; y: number } | null>(null)
  const btn = useRef<HTMLButtonElement>(null)
  const panel = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!at) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !btn.current?.contains(e.target as Node) && !panel.current?.contains(e.target as Node)) setAt(null)
    }
    window.addEventListener("pointerdown", close, true)
    window.addEventListener("keydown", close, true)
    return () => { window.removeEventListener("pointerdown", close, true); window.removeEventListener("keydown", close, true) }
  }, [at])

  if (!estimate) {
    if (fallbackUsd === undefined) return null
    return <span className="rx-cost" title="Rough estimate for this template">{money(fallbackUsd)}<small>/mo est.</small></span>
  }
  const priced = estimate.lines.some((l) => l.kind === "priced")
  const nothingToPrice = !priced && !estimate.missing
  // Nothing could be priced (offline, no cache): say so rather than show $0.
  const total = priced || nothingToPrice ? formatAmount(estimate.monthly, estimate.currency) : "—"
  const open = () => {
    const r = btn.current?.getBoundingClientRect()
    setAt(at || !r ? null : { x: Math.max(12, r.right - 380), y: r.bottom + 8 })
  }
  const asOf = estimate.as_of ? new Date(estimate.as_of).toLocaleDateString("en-CA", { month: "short", day: "numeric" }) : undefined
  const flag = estimate.offline ? "some prices unavailable" : estimate.missing ? `${estimate.missing} not priced` : estimate.stale ? "cached prices" : ""
  const label = total === "—" ? "Cost estimate unavailable: Azure's price list can't be reached. Show details."
    : `Estimated ${total} a month${flag ? `, ${flag}` : ""}. Show the breakdown.`

  return (
    <>
      <button ref={btn} className={"rx-cost rx-cost-btn" + (loading ? " loading" : "") + (flag ? " flagged" : "")}
        onClick={open} aria-expanded={!!at} aria-label={label} title={label}>
        {total}<small>/mo est.{flag ? " *" : ""}</small>
      </button>
      {at && createPortal(
        <div ref={panel} className="rx-costpanel glass" role="dialog" aria-label="Cost breakdown" style={{ left: at.x, top: at.y }}>
          <header>
            <b>{total}</b><span>per month, estimated</span>
          </header>
          <ul>
            {estimate.lines.filter((l) => l.kind !== "free").sort((a, b) => b.monthly - a.monthly).map((l) => (
              <li key={l.resource} className={l.kind}>
                <button onClick={() => { select(l.resource); focusOn(l.resource) }} title="Show on the canvas">
                  <span className="name">{l.name}<small>{l.detail}{l.note ? `${l.detail ? " · " : ""}${l.note}` : ""}</small></span>
                  <span className="amt">{l.kind === "priced" ? formatAmount(l.monthly, estimate.currency) : KIND[l.kind]}</span>
                </button>
              </li>
            ))}
          </ul>
          <footer>
            Azure list prices{asOf ? ` from ${asOf}` : ""}, {estimate.currency}, 730 hours a month. No discounts, reservations or tax;
            usage-based charges (data stored, data processed) aren't included.
            {estimate.stale && " Azure couldn't be reached, so some prices are from an older copy."}
            {estimate.offline && " Azure's price list couldn't be reached, so some resources aren't priced."}
          </footer>
        </div>,
        document.body,
      )}
    </>
  )
}
