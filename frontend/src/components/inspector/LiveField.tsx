import type { FieldSpec, LiveOption, OptionsList } from "../../lib/api"
import { liveProblem } from "../../lib/liveOptions"
import { formatAmount } from "../../lib/money"
import { useLiveOptions } from "../../state/options"
import { useSettings } from "../../state/settings"

const SOURCE: Record<OptionsList["source"], string> = {
  "azure": "From your subscription",
  "price-list": "Sold in this region, from Azure's price list",
  "built-in": "Rubix's built-in list",
}

function ago(iso?: string): string {
  if (!iso) return ""
  const h = (Date.now() - new Date(iso).getTime()) / 3.6e6
  if (!(h >= 0)) return ""
  return h < 1 ? " · updated just now" : h < 48 ? ` · updated ${Math.round(h)} h ago` : ` · updated ${Math.round(h / 24)} days ago`
}

/** Where the list came from, and why it isn't live when it isn't. */
export function LiveCaption({ list }: { list?: OptionsList }) {
  if (!list) return null
  return (
    <small className="dim rx-live">
      {SOURCE[list.source]}{list.region ? ` (${list.region})` : ""}{ago(list.updated)}{list.stale ? " · couldn't refresh" : ""}
      {list.note && <> · {list.note}</>}
    </small>
  )
}

function optionText(o: LiveOption, cur: string): string {
  let t = o.label
  if (o.hourly) t += ` · ${formatAmount(o.hourly, cur as "CAD" | "USD", true)}/h`
  if (o.disabled) t += ` — ${o.reason ?? "not available"}`
  return t
}

/**
 * The choices of a field Azure can supply (VM sizes, disk types, regions):
 * a searchable text box for sizes and regions, a list for disk types.
 */
export function LiveField({ spec, id, value, region, invalid, onChange }: {
  spec: FieldSpec; id: string; value: string; region: string; invalid: boolean
  onChange: (value: unknown, group?: boolean) => void
}) {
  const list = useLiveOptions(spec.live, region)
  const cur = useSettings((s) => s.currency)
  const problem = liveProblem(list, value)

  if (spec.kind === "enum") {
    const opts: LiveOption[] = list?.options ?? (spec.options ?? []).map((o) => ({ value: o.value, label: o.label }))
    const unknown = value && !opts.some((o) => o.value === value)
    return (
      <>
        <select id={id} value={value} aria-invalid={invalid || !!problem} onChange={(e) => onChange(e.target.value)}>
          {(!spec.required || !value) && <option value="">{spec.required ? "Choose…" : "Default"}</option>}
          {unknown && <option value={value}>{value}</option>}
          {opts.map((o) => <option key={o.value} value={o.value} disabled={o.disabled && o.value !== value}>{optionText(o, cur)}</option>)}
        </select>
        {problem && <span className="rx-warn-inline">{problem}</span>}
        <LiveCaption list={list} />
      </>
    )
  }
  return (
    <>
      <input id={id} className="mono" list={`${id}-list`} value={value} placeholder={spec.placeholder} spellCheck={false}
        aria-invalid={invalid || !!problem} onChange={(e) => onChange(e.target.value, true)} />
      <datalist id={`${id}-list`}>
        {list?.options.map((o) => <option key={o.value} value={o.value}>{optionText(o, cur)}</option>)}
      </datalist>
      {problem && <span className="rx-warn-inline">{problem}</span>}
      <LiveCaption list={list} />
    </>
  )
}
