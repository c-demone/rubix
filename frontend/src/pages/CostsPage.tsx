import { useState } from "react"
import { useMoney } from "../lib/money"
import "./costs.css"

/*
 * Cost dashboard. The figures below are SAMPLE DATA so the layout and motion can
 * be reviewed; they get replaced by the cost backend (plan estimates, then actual
 * spend from Azure Cost Management) in a later change. Amounts are in USD and
 * shown in the currency chosen in Settings.
 */

type Money = (usd: number) => string

const kpis = (m: Money) => [
  { label: "Monthly estimate", value: m(1344), note: `+${m(560)} since last deploy`, tone: "warn", pct: 90, bar: "azure" },
  { label: "Month to date", value: m(946), note: "Actual spend", tone: "dim", pct: 63, bar: "teal" },
  { label: "Next month forecast", value: m(1310), note: "From the last 14 days", tone: "dim", pct: 87, bar: "violet", accent: true },
  { label: "Budget used", value: "63%", note: `${m(946)} of ${m(1500)}`, tone: "ok", pct: 63, bar: "mint" },
]

const MONTHS: [string, number][] = [["Jul", 610], ["Aug", 742], ["Sep", 818], ["Oct", 904], ["Nov", 946], ["Dec", 1310]]

const SERVICES: [string, number, string][] = [["Compute", 1279, "azure"], ["File shares", 41, "teal"], ["Object storage", 24, "violet"], ["Networking", 0, "mint"]]

const TOP: [string, string, number, string, string][] = [
  ["compute-01", "HB120rs_v3", 560, "VM", "#0078d4"],
  ["compute-02", "HB120rs_v3", 560, "VM", "#0078d4"],
  ["slurm-controller", "B4ms", 121, "VM", "#0078d4"],
  ["home", "Premium NFS", 41, "NFS", "#00a5a8"],
  ["login-node", "B2s", 38, "VM", "#0078d4"],
  ["scratch", "Blob Hot LRS", 24, "BLOB", "#7c4dff"],
]

/** Daily spend intensity 0..1 per resource; compute idles at weekends. */
const HEAT = (["compute-01", "compute-02", "slurm-controller", "login-node", "home", "scratch"] as const).map((name, r) => ({
  name,
  cells: Array.from({ length: 14 }, (_, d) => {
    const full = r < 2
    const weekend = (d + 2) % 7 >= 5
    const base = full ? (weekend ? 0.28 : 0.82) : [0.5, 0.17, 0.2, 0.12][r - 2]
    return Math.min(0.95, 0.06 + base + ((r * 7 + d * 13) % 9) / 60)
  }),
}))

const TABS = ["Estimate", "Actual spend", "By tenant"]
const TOTAL = 1344
const delay = (s: number) => ({ animationDelay: `${s.toFixed(2)}s` })

export function CostsPage({ diagramName }: { diagramName?: string }) {
  const [tab, setTab] = useState(0)
  const money = useMoney()
  const max = Math.max(...MONTHS.map((m) => m[1]))

  return (
    <div className="rx-page">
      <div className="rx-page__head rx-rise">
        <div>
          <h1>Costs</h1>
          <p>{diagramName ?? "All diagrams"} · <span className="rx-sample">sample data</span> until the cost backend lands</p>
        </div>
        <div className="rx-seg glass" role="tablist" style={{ ["--n" as string]: TABS.length }}>
          <span className="rx-seg__pill" aria-hidden style={{ transform: `translateX(${tab * 100}%)` }} />
          {TABS.map((t, i) => (
            <button key={t} role="tab" aria-selected={i === tab} className={i === tab ? "on" : ""} onClick={() => setTab(i)}>{t}</button>
          ))}
        </div>
      </div>

      <div className="rx-kpis">
        {kpis(money).map((k, i) => (
          <div key={k.label} className="glass rx-card rx-kpi rx-rise" style={delay(0.05 + i * 0.07)}>
            <span className="rx-kpi__label">{k.label}</span>
            <b className={k.accent ? "violet" : ""}>{k.value}</b>
            <span className={"rx-kpi__note " + k.tone}>{k.note}</span>
            <span className="rx-meter"><i className={"grow-x bar-" + k.bar} style={{ width: `${k.pct}%`, ...delay(0.1 + i * 0.07) }} /></span>
          </div>
        ))}
      </div>

      <div className="rx-row">
        <section className="glass rx-card rx-months rx-rise" style={{ flex: "3 1 460px", ...delay(0.2) }} aria-label="Monthly spend">
          <header>
            <div><h2>Monthly spend</h2><small>Actual by month; the last bar is the forecast</small></div>
            <div className="rx-legend"><span><i className="bar-azure" />Actual</span><span><i className="bar-violet" />Forecast</span></div>
          </header>
          <div className="rx-bars">
            {MONTHS.map(([m, v], i) => {
              const forecast = i === MONTHS.length - 1
              return (
                <div key={m} className="rx-bars__col">
                  <span className="rx-bars__v pop" style={delay(0.9 + i * 0.08)}>{money(v)}</span>
                  <span className={"rx-bars__bar grow-y " + (forecast ? "forecast" : "")} style={{ height: `${Math.round((v / max) * 82)}%`, ...delay(0.25 + i * 0.08) }} />
                  <span className="rx-bars__m">{m}</span>
                </div>
              )
            })}
          </div>
        </section>

        <section className="glass rx-card rx-rise" style={{ flex: "2 1 320px", ...delay(0.28) }} aria-label="Cost by service">
          <header><div><h2>By service</h2><small>Monthly estimate · {money(TOTAL)}</small></div></header>
          <div className="rx-services">
            {SERVICES.map(([name, v, c], i) => (
              <div key={name}>
                <div className="rx-services__row"><span><i className={"bar-" + c} />{name}</span><span className="mono">{money(v)} <em>{Math.round((v / TOTAL) * 100)}%</em></span></div>
                <span className="rx-meter thick"><i className={"grow-x bar-" + c} style={{ width: `${Math.max(1, (v / TOTAL) * 100)}%`, ...delay(0.35 + i * 0.1) }} /></span>
              </div>
            ))}
          </div>
          <p className="rx-tip"><b>Tip</b> · compute nodes that run all month cost the most. Scaling them to zero when the Slurm queue is empty would save most of that.</p>
        </section>
      </div>

      <div className="rx-row">
        <section className="glass rx-card rx-rise" style={{ flex: "1 1 440px", ...delay(0.36) }} aria-label="Daily spend by resource">
          <header><div><h2>Daily spend · last 14 days</h2><small>Darker is more spend</small></div></header>
          <div className="rx-heat">
            {HEAT.map((row, r) => (
              <div key={row.name} className="rx-heat__row">
                <span className="mono">{row.name}</span>
                {row.cells.map((a, d) => (
                  <i key={d} className="pop" title={`${row.name} · day ${d + 1}`} style={{ ["--a" as string]: a.toFixed(2), ...delay(0.4 + d * 0.03 + r * 0.04) }} />
                ))}
              </div>
            ))}
          </div>
        </section>

        <section className="glass rx-card rx-rise" style={{ flex: "1 1 400px", ...delay(0.44) }} aria-label="Top resources">
          <header><div><h2>Top resources</h2><small>Monthly estimate per resource</small></div></header>
          <div className="rx-tablewrap">
            <table className="rx-costtable">
              <thead><tr><th>Resource</th><th>SKU</th><th className="num">Monthly</th></tr></thead>
              <tbody>
                {TOP.map(([name, sku, v, badge, color]) => (
                  <tr key={name}>
                    <td><span className="rx-badge" style={{ background: color }}>{badge}</span>{name}</td>
                    <td className="mono dim">{sku}</td>
                    <td className="mono num ok">{money(v)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      </div>
    </div>
  )
}
