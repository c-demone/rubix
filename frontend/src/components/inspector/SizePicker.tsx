import { useMemo, useState } from "react"
import type { LiveOption } from "../../lib/api"
import { liveProblem } from "../../lib/liveOptions"
import { formatAmount } from "../../lib/money"
import { COMMON, FAMILIES, filterSizes, type Family } from "../../lib/vmSizes"
import { useLiveOptions } from "../../state/options"
import { useSettings } from "../../state/settings"
import { LiveCaption } from "./LiveField"

function specs(o: LiveOption | undefined): string {
  if (!o) return ""
  const p = [o.vcpus ? `${o.vcpus} vCPU` : "", o.memory_gb ? `${o.memory_gb} GB` : "", o.gpus ? `${o.gpus} GPU` : ""]
  return p.filter(Boolean).join(" · ")
}

/**
 * One VM size field: the chosen size with its specs, opening a list to pick
 * from with a search box and family filters. Rows show vCPUs, memory, GPUs
 * and the hourly price; sizes the subscription can't use are shown greyed
 * with the reason, and with Spot on only sizes Azure sells as Spot are listed.
 */
export function SizePicker({ id, value, region, spot, invalid, onChange }: {
  id: string; value: string; region: string; spot: boolean; invalid: boolean; onChange: (value: string) => void
}) {
  const list = useLiveOptions("vm_size", region)
  const cur = useSettings((s) => s.currency) as "CAD" | "USD"
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState("")
  const [family, setFamily] = useState<Family | undefined>()
  const all = useMemo(() => list?.options ?? [], [list])
  const current = all.find((o) => o.value.toLowerCase() === value.toLowerCase())
  const problem = liveProblem(list, value) || (spot && current?.no_spot ? `${value} can't run as Spot` : "")
  const rows = filterSizes(all, q, family, spot)
  const browsing = !q && !family
  const common = browsing ? COMMON.map((c) => ({ c, o: all.find((o) => o.value === c.value) })).filter((x) => x.o && (!spot || !x.o.no_spot)) : []
  const price = (o: LiveOption) => (o.hourly ? `${formatAmount(o.hourly, cur, true)}/h` : "")
  const pick = (o: LiveOption) => { if (o.disabled) return; onChange(o.value); setOpen(false); setQ(""); setFamily(undefined) }

  const row = (o: LiveOption, note?: string) => (
    <li key={(note ? "c-" : "") + o.value}>
      <button type="button" className={`rx-size__row ${o.value === value ? "is-on" : ""}`} disabled={o.disabled} onClick={() => pick(o)}
        title={o.disabled ? o.reason ?? "Not available" : undefined}>
        <b className="mono">{note ? <><span className="rx-size__note">{note}</span> · </> : null}{o.value}</b>
        <span>{specs(o)}</span>
        <span className="rx-size__price">{o.disabled ? o.reason ?? "not available" : price(o)}</span>
      </button>
    </li>
  )

  return (
    <div className="rx-size">
      <button id={id} type="button" className="rx-size__current" aria-invalid={invalid || !!problem} aria-expanded={open} onClick={() => setOpen(!open)}>
        <b className="mono">{value || "Choose a size…"}</b>
        <span>{[specs(current), current ? price(current) : ""].filter(Boolean).join(" · ")}</span>
        <span aria-hidden>▾</span>
      </button>
      {problem && <span className="rx-warn-inline">{problem}</span>}
      {open && (
        <div className="rx-size__pop" onKeyDown={(e) => { if (e.key === "Escape") { e.stopPropagation(); setOpen(false) } }}>
          <input autoFocus className="mono" placeholder="Search sizes (d4s, hb120, a100…)" value={q} spellCheck={false}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={(e) => { if (e.key === "Enter") { const first = rows.find((o) => !o.disabled); if (first) pick(first) } }} />
          <div className="rx-size__fams" role="group" aria-label="Families">
            {FAMILIES.map((f) => (
              <button key={f.id} type="button" className={family === f.id ? "is-on" : ""} aria-pressed={family === f.id}
                onClick={() => setFamily(family === f.id ? undefined : f.id)}>{f.label}</button>
            ))}
          </div>
          {spot && <small className="dim">Spot is on: only sizes Azure sells as Spot are listed.</small>}
          <ul className="rx-size__list">
            {common.map((x) => row(x.o!, x.c.note))}
            {common.length > 0 && <li className="rx-size__sep" aria-hidden />}
            {rows.map((o) => row(o))}
            {!rows.length && <li className="dim rx-size__empty">No sizes match.</li>}
          </ul>
          <LiveCaption list={list} />
        </div>
      )}
    </div>
  )
}
