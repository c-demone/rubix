import { useEffect, useState } from "react"
import { BudgetSection } from "../components/cost/CostBadge"
import { CATEGORY_COLOR, CATEGORY_LABEL } from "../components/canvas/iconKinds"
import { ResourceIcon } from "../components/canvas/ResourceIcon"
import { getBackend, getSpend, type SpendReport } from "../lib/api"
import { shareOfBudget } from "../lib/budget"
import { costByCategory, costRows, type CostRow } from "../lib/costRows"
import { formatAmount } from "../lib/money"
import { useDiagramConnection } from "../state/connections"
import { useCost } from "../state/cost"
import { useDeploy } from "../state/deploy"
import { useDiagram } from "../state/diagram"
import { useReview } from "../state/review"
import "./costs.css"

const EST: Record<string, string> = { usage: "by use", missing: "no price", free: "free" }
/** A billing day (UTC) as people write it: Dec 26. */
const dayName = (iso: string) => new Date(`${iso}T12:00:00Z`).toLocaleDateString("en-CA", { month: "short", day: "numeric", timeZone: "UTC" })

async function askSpend(connection: string | undefined, refresh: boolean): Promise<SpendReport | undefined> {
  const diagram = useDiagram.getState().diagram
  if (!diagram) return undefined
  try {
    return await getSpend(await getBackend(), diagram, connection ?? "", refresh)
  } catch (e) {
    return { status: "unavailable", message: e instanceof Error ? e.message : String(e), this_month: 0, last_month: 0, fetched: "" }
  }
}

/** What Azure billed for the diagram, asked when the page opens and after a run. */
function useSpend(diagramId: string | undefined, connection: string | undefined) {
  const [got, setGot] = useState<{ key: string; report?: SpendReport }>()
  const [refreshing, setRefreshing] = useState(false)
  const ended = useDeploy((s) => s.ended)
  const key = `${diagramId} ${connection}`
  useEffect(() => {
    let live = true
    void (async () => {
      const report = await askSpend(connection, false)
      if (live) setGot({ key, report })
    })()
    return () => { live = false }
  }, [key, connection, ended])
  const refresh = async () => {
    setRefreshing(true)
    const report = await askSpend(connection, true)
    setGot((now) => (now?.key === key ? { key, report } : now)) // unless another diagram was opened meanwhile
    setRefreshing(false)
  }
  const report = got?.key === key ? got.report : undefined
  return { report, busy: refreshing || !report, refresh: () => void refresh() }
}

/** The last 30 days, a bar a day. */
function Daily({ spend, currency }: { spend: SpendReport; currency: string }) {
  const days = spend.daily ?? []
  const max = Math.max(...days.map((d) => d.amount), 0)
  const top = days.find((d) => d.amount === max)
  if (!top || max <= 0) return <p className="dim">Nothing billed in the last 30 days.</p>
  return (
    <>
      <div className="rx-days" role="img" aria-label={`Daily spend from ${dayName(days[0].date)} to ${dayName(days[days.length - 1].date)}; the most was ${formatAmount(max, currency, true)} on ${dayName(top.date)}`}>
        {days.map((d) => (
          <span key={d.date} title={`${dayName(d.date)}: ${formatAmount(d.amount, currency, true)}${d.date === spend.through ? " so far" : ""}`}>
            <i className={d.date === spend.through ? "partial" : ""} style={{ height: `${Math.max(0, (d.amount / max) * 100)}%` }} />
          </span>
        ))}
      </div>
      <div className="rx-days__axis"><span>{dayName(days[0].date)}</span><span>Most: {formatAmount(max, currency, true)} on {dayName(top.date)}</span><span>{dayName(days[days.length - 1].date)}</span></div>
    </>
  )
}

/**
 * What the open diagram should cost, and what it has: the estimate from
 * Azure's price list beside actual spend from Azure Cost Management.
 */
export function CostsPage({ onShow }: { onShow: () => void }) {
  const diagram = useDiagram((s) => s.diagram)
  const { estimate, loading } = useCost()
  const connection = useDiagramConnection()?.id
  const { report, busy, refresh } = useSpend(diagram?.metadata.id, connection)

  if (!diagram) return <div className="rx-page rx-costs"><h1>Costs</h1><p className="dim">Open a diagram to see what it costs.</p></div>

  const spend = report?.status === "ok" ? report : undefined
  const cur = spend?.currency || estimate?.currency || "CAD"
  const billed = !!spend && (spend.this_month > 0 || spend.last_month > 0)
  const priced = !!estimate?.lines.some((l) => l.kind === "priced")
  const total = !estimate ? "—" : priced || !estimate.missing ? formatAmount(estimate.monthly, estimate.currency) : "—"
  const budget = diagram.metadata.budget
  const share = billed ? shareOfBudget(budget, spend.expected ?? spend.this_month, cur) : shareOfBudget(budget, priced ? estimate?.monthly : undefined, estimate?.currency)
  const rows = costRows(diagram, estimate, spend)
  const others = (spend?.others ?? []).filter((o) => o.this_month > 0)
  const shownOthers = others.slice(0, 5), more = others.slice(5)
  const categories = costByCategory(diagram, estimate)
  const show = (r: CostRow) => { useDiagram.getState().select(r.id); useReview.getState().focusOn(r.id); onShow() }
  const onCanvas = new Set(diagram.resources.map((r) => r.id))

  return (
    <div className="rx-page rx-costs">
      <div className="rx-page__head">
        <div>
          <h1>Costs</h1>
          <p>{diagram.metadata.name}{spend?.demo && <> · <span className="rx-costs__demo">demo: the billed figures are made up</span></>}</p>
        </div>
        {report && report.status !== "not-deployed" && <button className="rx-btn" disabled={busy} onClick={refresh}>{busy ? "Asking Azure…" : "Refresh"}</button>}
      </div>

      <div className="rx-costs__top">
        <section className="glass rx-card rx-kpi" aria-label="Estimate">
          <h2>Estimate</h2>
          <b>{total}</b>
          <p>{!estimate ? (loading ? "Working it out…" : "Not available right now") : estimate.missing ? `a month · ${estimate.missing} without a price` : "a month, at Azure's list prices"}</p>
        </section>

        {billed ? (
          <>
            <section className="glass rx-card rx-kpi" aria-label="This month so far">
              <h2>This month so far</h2>
              <b>{formatAmount(spend.this_month, cur)}</b>
              <p>{spend.through ? `billed through ${dayName(spend.through)}` : ""}{spend.last_month > 0 && ` · ${formatAmount(spend.last_month, cur)} last month`}</p>
            </section>
            <section className="glass rx-card rx-kpi" aria-label="On course for">
              <h2>On course for</h2>
              <b>{spend.expected !== undefined ? formatAmount(spend.expected, cur) : "—"}</b>
              <p>{spend.expected !== undefined ? "this month, at the last week's pace" : "nothing billed this month yet"}</p>
            </section>
          </>
        ) : (
          <section className="glass rx-card rx-kpi rx-costs__none" aria-label="Actual spend" aria-live="polite">
            <h2>Actual spend</h2>
            <p>{!report ? "Asking Azure…"
              : report.status === "not-deployed" ? "Not deployed yet. Once it is, what Azure bills shows here, usually within a day."
              : report.status === "unavailable" ? report.message
              : "Azure hasn't billed anything yet. New charges usually take up to a day to show."}</p>
          </section>
        )}

        <section className="glass rx-card rx-kpi" aria-label="Budget">
          <h2>Budget</h2>
          {share && <span className="rx-meter"><i data-level={share.level} style={{ width: `${Math.min(100, share.pct)}%` }} /></span>}
          <BudgetSection budget={budget} currency={estimate?.currency ?? "CAD"} pct={share?.pct} level={share?.level} of={billed ? "on course for" : undefined} />
        </section>
      </div>
      {spend?.message && <p className="rx-costs__note">{spend.message}</p>}

      <div className="rx-row">
        {billed && (
          <section className="glass rx-card" style={{ flex: "3 1 440px" }} aria-label="Daily spend">
            <h2>Daily spend</h2>
            <Daily spend={spend} currency={cur} />
          </section>
        )}
        {categories.length > 0 && (
          <section className="glass rx-card" style={{ flex: "2 1 300px" }} aria-label="Estimate by category">
            <h2>Estimate by category</h2>
            <ul className="rx-costs__cats">
              {categories.map((c) => (
                <li key={c.category}>
                  <span>{CATEGORY_LABEL[c.category]}</span><span className="num">{formatAmount(c.monthly, estimate!.currency)}</span>
                  <span className="rx-meter"><i style={{ width: `${Math.max(1, c.share * 100)}%`, background: CATEGORY_COLOR[c.category] }} /></span>
                </li>
              ))}
            </ul>
          </section>
        )}
      </div>

      <section className="glass rx-card" aria-label="Resources">
        <h2>Resources</h2>
        {rows.length + others.length === 0 ? <p className="dim">{estimate ? "Nothing here costs anything." : "No estimate yet."}</p> : (
          <div className="rx-tablewrap">
            <table className="rx-costtable">
              <thead><tr><th>Resource</th><th className="num">Estimate a month</th>{billed && <th className="num">This month so far</th>}</tr></thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.id}>
                    <td>
                      <span className="rx-costtable__name">
                        {r.kind && <ResourceIcon kind={r.kind} size={26} />}
                        <span>{onCanvas.has(r.id) ? <button onClick={() => show(r)} title="Show on the canvas">{r.name}</button> : r.name}{r.detail && <small>{r.detail}</small>}</span>
                      </span>
                    </td>
                    <td className="num">{!r.estimate ? "" : r.estimate.kind === "priced" ? formatAmount(r.estimate.monthly, estimate!.currency) : <span className="dim">{EST[r.estimate.kind]}</span>}</td>
                    {billed && <td className="num">{r.actual ? formatAmount(r.actual, cur, true) : <span className="dim">—</span>}</td>}
                  </tr>
                ))}
                {shownOthers.map((o, i) => (
                  <tr key={`other-${i}`}><td><span className="rx-costtable__name"><span>{o.name}<small>In the resource group, not on the diagram</small></span></span></td><td /><td className="num">{formatAmount(o.this_month, cur, true)}</td></tr>
                ))}
                {more.length > 0 && <tr><td className="dim">{more.length} more not on the diagram</td><td /><td className="num">{formatAmount(more.reduce((s, o) => s + o.this_month, 0), cur, true)}</td></tr>}
              </tbody>
            </table>
          </div>
        )}
        <p className="rx-costs__note">The estimate leaves out discounts, tax and anything billed by use. {billed && "What Azure bills includes use and your discounts, and runs up to a day behind."}</p>
      </section>
    </div>
  )
}
