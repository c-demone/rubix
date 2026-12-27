import { useEffect, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { formatAmount, useMoney } from "../../lib/money"
import { useCost } from "../../state/cost"
import { useDiagram } from "../../state/diagram"
import { useReview } from "../../state/review"
import { budgetStatus } from "../../lib/budget"
import type { Budget } from "../../types/ir"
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
  const budget = useDiagram((s) => s.diagram?.metadata.budget)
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
  const st = budgetStatus(budget, estimate)
  const label = total === "—" ? "Cost estimate unavailable: Azure's price list can't be reached. Show details."
    : `Estimated ${total} a month${flag ? `, ${flag}` : ""}. Show the breakdown.`

  return (
    <>
      <button ref={btn} className={"rx-cost rx-cost-btn" + (loading ? " loading" : "") + (flag ? " flagged" : "")}
        onClick={open} aria-expanded={!!at} aria-label={label}
        title={st ? `${label} ${st.pct}% of the monthly budget.` : label} data-budget={st?.level}>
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
          <BudgetSection budget={budget} currency={estimate.currency} pct={st?.pct} level={st?.level} />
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

/**
 * The diagram's monthly budget, in the cost breakdown. The pill turns amber
 * at 80% and red over it; with an email, Deploy creates an Azure budget with
 * alerts at 80% and 100% of actual spend.
 */
export function BudgetSection({ budget, currency, pct, level, of = "estimate at" }: { budget?: Budget; currency: Budget["currency"]; pct?: number; level?: string; of?: string }) {
  const [editing, setEditing] = useState(false)
  const [amount, setAmount] = useState("")
  const [cur, setCur] = useState<Budget["currency"]>(currency)
  const [emails, setEmails] = useState("")
  const [forecast, setForecast] = useState(false)
  const [error, setError] = useState("")
  const start = () => {
    setAmount(budget ? String(budget.monthly) : "")
    setCur(budget?.currency ?? currency)
    setEmails((budget?.emails ?? []).join(", "))
    setForecast(!!budget?.forecast)
    setError("")
    setEditing(true)
  }
  const save = () => {
    const monthly = Number(amount)
    const list = emails.split(/[,\s]+/).map((e) => e.trim()).filter(Boolean)
    if (!(monthly > 0)) return setError("Enter a monthly amount above 0.")
    const bad = list.find((e) => !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(e))
    if (bad) return setError(`${bad} isn't an email address.`)
    useDiagram.getState().edit("Set the budget", (d) => ({
      ...d, metadata: { ...d.metadata, budget: { monthly, currency: cur, emails: list.length ? list : undefined, forecast: forecast || undefined } },
    }))
    setEditing(false)
  }
  const remove = () => {
    useDiagram.getState().edit("Remove the budget", (d) => ({ ...d, metadata: { ...d.metadata, budget: undefined } }))
    setEditing(false)
  }

  if (!editing) {
    return (
      <section className="rx-budget">
        {budget ? (
          <p><b>Budget {formatAmount(budget.monthly, budget.currency)}</b> a month{pct !== undefined && <> · {of} <b className={level === "over" ? "over" : level === "near" ? "near" : ""}>{pct}%</b></>}
            <br /><small>{budget.emails?.length ? `Azure alerts at 80% and 100%${budget.forecast ? " and forecast over" : ""} to ${budget.emails.join(", ")}` : "No email: warned here only, no Azure budget"}</small></p>
        ) : <p className="dim">No monthly budget.</p>}
        <button className="rx-btn" onClick={start}>{budget ? "Edit" : "Set budget"}</button>
      </section>
    )
  }
  return (
    <section className="rx-budget editing">
      <label>Monthly budget
        <span><input type="number" min={1} value={amount} onChange={(e) => setAmount(e.target.value)} autoFocus aria-label="Monthly budget" />
          <select value={cur} onChange={(e) => setCur(e.target.value as Budget["currency"])} aria-label="Currency"><option>CAD</option><option>USD</option></select></span>
      </label>
      <label>Alert emails <small className="dim">(for the Azure budget; leave empty to warn in Rubix only)</small>
        <input value={emails} onChange={(e) => setEmails(e.target.value)} placeholder="ops@example.com, me@example.com" spellCheck={false} />
      </label>
      <label className="row"><input type="checkbox" checked={forecast} onChange={(e) => setForecast(e.target.checked)} /> Also alert when the month is forecast to go over</label>
      <small className="dim">Use your subscription's billing currency: Azure measures budgets in it.</small>
      {error && <small className="err">{error}</small>}
      <div className="row">
        {budget && <button className="rx-btn destroy" onClick={remove}>Remove</button>}
        <span className="sp" />
        <button className="rx-btn" onClick={() => setEditing(false)}>Cancel</button>
        <button className="rx-btn apply" onClick={save}>Save</button>
      </div>
    </section>
  )
}
