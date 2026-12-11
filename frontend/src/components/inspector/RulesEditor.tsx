import type { SecurityRule } from "../../types/ir"
import { humanize } from "../../lib/messages"

interface Props {
  /** Inbound rules match a source range, outbound ones a destination. */
  dir: "in" | "out"
  value: SecurityRule[]
  onChange: (rules: SecurityRule[], group?: boolean) => void
  /** Validation messages keyed by "[i].field". */
  errors: Map<string, string[]>
}

const blank = (n: number): SecurityRule => ({ name: `rule-${n}`, protocol: "tcp", from_port: 22, to_port: 22, cidr: "10.0.0.0/8", action: "allow" })

/** Port range as typed: "22" or "8000-8100"; "*" or empty means any. */
const showPorts = (r: SecurityRule) =>
  !r.from_port && !r.to_port ? "*" : !r.from_port || r.from_port === r.to_port ? String(r.to_port) : `${r.from_port}-${r.to_port}`

function parsePorts(s: string): { from_port: number; to_port: number } {
  const t = s.trim()
  if (t === "" || t === "*") return { from_port: 0, to_port: 0 }
  const [a, b] = t.split("-").map((x) => Number(x.trim()))
  return b === undefined ? { from_port: a, to_port: a } : { from_port: a, to_port: b }
}

/**
 * NSG rules, one small card each: name and allow/deny on top; protocol,
 * ports, address range and an optional priority (blank = in order, from 100)
 * below.
 */
export function RulesEditor({ dir, value, onChange, errors }: Props) {
  const set = (i: number, patch: Partial<SecurityRule>, group = true) =>
    onChange(value.map((r, j) => (j === i ? { ...r, ...patch } : r)), group)
  const err = (i: number, ...fields: string[]) => fields.some((f) => errors.has(`[${i}].${f}`))

  return (
    <div className="rx-rules">
      {value.map((r, i) => {
        const msgs = [...errors.entries()].filter(([k]) => k.startsWith(`[${i}].`)).flatMap(([, m]) => m)
        return (
          <div key={i} className={"rx-rules__rule" + (msgs.length ? " bad" : "")}>
            <div className="rx-rules__top">
              <input value={r.name ?? ""} aria-label="Rule name" placeholder="name" onChange={(e) => set(i, { name: e.target.value })} />
              <select value={r.action ?? "allow"} aria-label="Action" onChange={(e) => set(i, { action: e.target.value }, false)}
                className={r.action === "deny" ? "deny" : "allow"}>
                <option value="allow">Allow</option><option value="deny">Deny</option>
              </select>
              <button type="button" className="rx-x" aria-label={`Remove rule ${r.name || i + 1}`}
                onClick={() => onChange(value.filter((_, j) => j !== i))}>✕</button>
            </div>
            <div className="rx-rules__bottom">
              <label><span>Protocol</span>
                <select value={r.protocol} aria-invalid={err(i, "protocol")} onChange={(e) => set(i, { protocol: e.target.value }, false)}>
                  <option value="tcp">TCP</option><option value="udp">UDP</option><option value="*">Any</option>
                </select>
              </label>
              <label><span>Ports</span>
                <input className="mono" value={showPorts(r)} aria-invalid={err(i, "from_port", "to_port")} placeholder="22"
                  title="One port (22), a range (8000-8100) or * for any" onChange={(e) => set(i, parsePorts(e.target.value))} />
              </label>
              <label><span>{dir === "in" ? "From" : "To"}</span>
                <input className="mono" value={r.cidr} aria-invalid={err(i, "cidr")} placeholder="10.0.0.0/8 or a service tag" title="An address range, an IP, * or a service tag: Internet, VirtualNetwork, AzureLoadBalancer, GatewayManager, AzureCloud"
                  onChange={(e) => set(i, { cidr: e.target.value.trim() })} />
              </label>
              <label><span>Priority</span>
                <input type="number" value={r.priority ?? ""} placeholder="auto" min={100} max={4096}
                  onChange={(e) => set(i, { priority: e.target.value === "" ? undefined : Number(e.target.value) })} />
              </label>
            </div>
            {r.cidr === "0.0.0.0/0" && r.action !== "deny" && dir === "in" && <small className="rx-warn">Open to the whole internet.</small>}
            {msgs.map((m) => <small key={m} className="rx-err">{humanize(m)}</small>)}
          </div>
        )
      })}
      <button type="button" className="rx-btn rx-rules__add" onClick={() => onChange([...value, blank(value.length + 1)])}>+ Add rule</button>
    </div>
  )
}
