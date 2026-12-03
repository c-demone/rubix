import { useState } from "react"
import type { FirewallRule } from "../../types/ir"
import { humanize } from "../../lib/messages"

interface Props {
  value: FirewallRule[]
  onChange: (rules: FirewallRule[], group?: boolean) => void
  /** Validation messages keyed by "[i].field". */
  errors: Map<string, string[]>
}

type Kind = FirewallRule["kind"]

const KINDS: { value: Kind; label: string }[] = [
  { value: "network", label: "Network" },
  { value: "application", label: "Application" },
  { value: "dnat", label: "DNAT" },
]

const PROTOCOLS: Record<Kind, { value: string; label: string }[]> = {
  network: [{ value: "tcp", label: "TCP" }, { value: "udp", label: "UDP" }, { value: "icmp", label: "ICMP" }, { value: "any", label: "Any" }],
  application: [{ value: "https", label: "HTTPS" }, { value: "http", label: "HTTP" }],
  dnat: [{ value: "tcp", label: "TCP" }, { value: "udp", label: "UDP" }],
}

/** A new rule of a kind, with the fields that kind uses and sensible defaults. */
function fresh(kind: Kind, name: string, source = "10.0.0.0/8"): FirewallRule {
  switch (kind) {
    case "application":
      return { name, kind, protocol: "https", source, fqdns: [] }
    case "dnat":
      return { name, kind, protocol: "tcp", source: "", ports: "", translated_address: "", translated_port: undefined }
    default:
      return { name, kind, protocol: "tcp", source, destination: "*", ports: "443" }
  }
}

/** Domain names as comma-separated text; keeps the user's typing while focused. */
function FqdnInput({ value, onChange, invalid }: { value: string[]; onChange: (v: string[]) => void; invalid: boolean }) {
  const [draft, setDraft] = useState<string | null>(null)
  return (
    <input className="mono" value={draft ?? value.join(", ")} aria-invalid={invalid} placeholder="*.ubuntu.com, packages.microsoft.com"
      spellCheck={false} onFocus={() => setDraft(value.join(", "))} onBlur={() => setDraft(null)}
      onChange={(e) => {
        setDraft(e.target.value)
        onChange(e.target.value.split(/[,\s]+/).map((x) => x.trim()).filter(Boolean))
      }} />
  )
}

/**
 * Azure Firewall rules, one card each, in the same style as NSG rules. The
 * kind decides the fields: network rules allow addresses and ports,
 * application rules allow domain names over HTTP(S), DNAT rules forward a
 * public port to a private address. The firewall blocks anything no rule
 * allows, so there is no allow/deny switch.
 */
export function FirewallRulesEditor({ value, onChange, errors }: Props) {
  const set = (i: number, patch: Partial<FirewallRule>, group = true) =>
    onChange(value.map((r, j) => (j === i ? { ...r, ...patch } : r)), group)
  const err = (i: number, field: string) => errors.has(`[${i}].${field}`)
  const text = (i: number, field: keyof FirewallRule, label: string, placeholder: string, title?: string) => (
    <label><span>{label}</span>
      <input className="mono" value={(value[i][field] as string | undefined) ?? ""} aria-invalid={err(i, field)} placeholder={placeholder} title={title}
        onChange={(e) => set(i, { [field]: e.target.value.trim() })} />
    </label>
  )

  return (
    <div className="rx-rules">
      {value.map((r, i) => {
        const msgs = [...errors.entries()].filter(([k]) => k.startsWith(`[${i}].`)).flatMap(([, m]) => m)
        return (
          <div key={i} className={"rx-rules__rule" + (msgs.length ? " bad" : "")}>
            <div className="rx-rules__top rx-fwrules__top">
              <input value={r.name} aria-label="Rule name" placeholder="name" aria-invalid={err(i, "name")}
                onChange={(e) => set(i, { name: e.target.value })} />
              <select value={r.kind} aria-label="Rule kind" onChange={(e) => onChange(value.map((x, j) =>
                j === i ? fresh(e.target.value as Kind, x.name, x.source || undefined) : x))}>
                {KINDS.map((k) => <option key={k.value} value={k.value}>{k.label}</option>)}
              </select>
              <button type="button" className="rx-x" aria-label={`Remove rule ${r.name || i + 1}`}
                onClick={() => onChange(value.filter((_, j) => j !== i))}>✕</button>
            </div>
            <div className="rx-fwrules__bottom">
              <label><span>Protocol</span>
                <select value={r.protocol} aria-invalid={err(i, "protocol")} onChange={(e) => set(i, { protocol: e.target.value }, false)}>
                  {PROTOCOLS[r.kind].map((p) => <option key={p.value} value={p.value}>{p.label}</option>)}
                </select>
              </label>
              {text(i, "source", "From", r.kind === "dnat" ? "203.0.113.0/24" : "10.0.0.0/8", "An address range, or * for any")}
              {r.kind === "network" && <>
                {text(i, "destination", "To", "*", "An address range, or * for any")}
                {r.protocol !== "icmp" && text(i, "ports", "Ports", "443", "One port (443), a range (8000-8100) or * for any")}
              </>}
              {r.kind === "application" && (
                <label className="wide"><span>Domain names</span>
                  <FqdnInput value={r.fqdns ?? []} invalid={err(i, "fqdns")} onChange={(fqdns) => set(i, { fqdns })} />
                </label>
              )}
              {r.kind === "dnat" && <>
                {text(i, "ports", "Public port", "2222")}
                {text(i, "translated_address", "To address", "10.0.1.10", "A VM's fixed private IP")}
                <label><span>To port</span>
                  <input type="number" min={1} max={65535} value={r.translated_port ?? ""} aria-invalid={err(i, "translated_port")} placeholder="22"
                    onChange={(e) => set(i, { translated_port: e.target.value === "" ? undefined : Number(e.target.value) })} />
                </label>
              </>}
            </div>
            {(r.source === "*" || r.source === "0.0.0.0/0") && r.kind === "dnat" && <small className="rx-warn">Open to the whole internet.</small>}
            {msgs.map((m) => <small key={m} className="rx-err">{humanize(m)}</small>)}
          </div>
        )
      })}
      <button type="button" className="rx-btn rx-rules__add" onClick={() => onChange([...value, fresh("network", `rule-${value.length + 1}`)])}>+ Add rule</button>
    </div>
  )
}
