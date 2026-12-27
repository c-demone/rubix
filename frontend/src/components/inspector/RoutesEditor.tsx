import type { RouteEntry } from "../../types/ir"
import { humanize } from "../../lib/messages"

interface Props {
  value: RouteEntry[]
  onChange: (routes: RouteEntry[], group?: boolean) => void
  /** Validation messages keyed by "[i].field". */
  errors: Map<string, string[]>
  /** Firewalls a route can name instead of an IP: Azure Firewalls in the diagram, and a hub's. */
  firewalls?: { id: string; name: string }[]
}

/** "AzureFirewall" is a VirtualAppliance route that names a firewall in the diagram. */
type Hop = RouteEntry["next_hop_type"] | "AzureFirewall"

const HOPS: { value: Hop; label: string }[] = [
  { value: "AzureFirewall", label: "Firewall" },
  { value: "VirtualAppliance", label: "Virtual appliance (IP)" },
  { value: "Internet", label: "Internet" },
  { value: "VnetLocal", label: "Virtual network" },
  { value: "None", label: "Drop (None)" },
]

/** The first route is usually "everything to the firewall"; later ones get a blank range to fill in. */
const blank = (n: number, firewall?: string): RouteEntry => ({
  name: `route-${n}`, address_prefix: n === 1 ? "0.0.0.0/0" : "", next_hop_type: "VirtualAppliance",
  ...(firewall ? { next_hop_firewall: firewall } : { next_hop_ip: "" }),
})

/**
 * Route table routes, one small card each: name on top; destination range,
 * next hop and (for a virtual appliance) its address below. Same layout as
 * the NSG rules editor.
 */
export function RoutesEditor({ value, onChange, errors, firewalls = [] }: Props) {
  const set = (i: number, patch: Partial<RouteEntry>, group = true) =>
    onChange(value.map((r, j) => (j === i ? { ...r, ...patch } : r)), group)
  const err = (i: number, field: string) => errors.has(`[${i}].${field}`)

  return (
    <div className="rx-rules">
      {value.map((r, i) => {
        const msgs = [...errors.entries()].filter(([k]) => k.startsWith(`[${i}].`)).flatMap(([, m]) => m)
        const hop: Hop = r.next_hop_firewall ? "AzureFirewall" : r.next_hop_type
        const appliance = hop === "VirtualAppliance"
        return (
          <div key={i} className={"rx-rules__rule" + (msgs.length ? " bad" : "")}>
            <div className="rx-routes__top">
              <input value={r.name} aria-label="Route name" placeholder="name" aria-invalid={err(i, "name")}
                onChange={(e) => set(i, { name: e.target.value })} />
              <button type="button" className="rx-x" aria-label={`Remove route ${r.name || i + 1}`}
                onClick={() => onChange(value.filter((_, j) => j !== i))}>✕</button>
            </div>
            <div className="rx-routes__bottom">
              <label><span>Destination</span>
                <input className="mono" value={r.address_prefix} aria-invalid={err(i, "address_prefix")} placeholder="0.0.0.0/0"
                  onChange={(e) => set(i, { address_prefix: e.target.value.trim() })} />
              </label>
              <label><span>Next hop</span>
                <select value={hop} aria-invalid={err(i, "next_hop_type")}
                  onChange={(e) => {
                    const t = e.target.value as Hop
                    if (t === "AzureFirewall") {
                      set(i, { next_hop_type: "VirtualAppliance", next_hop_ip: undefined, next_hop_firewall: firewalls[0]?.id ?? "" }, false)
                    } else {
                      set(i, t === "VirtualAppliance" ? { next_hop_type: t, next_hop_firewall: undefined }
                        : { next_hop_type: t, next_hop_ip: undefined, next_hop_firewall: undefined }, false)
                    }
                  }}>
                  {HOPS.filter((h) => h.value !== "AzureFirewall" || firewalls.length > 0 || hop === "AzureFirewall")
                    .map((h) => <option key={h.value} value={h.value}>{h.label}</option>)}
                </select>
              </label>
              {hop === "AzureFirewall" && (
                <label><span>Firewall</span>
                  <select value={r.next_hop_firewall} aria-invalid={err(i, "next_hop_firewall")}
                    onChange={(e) => set(i, { next_hop_firewall: e.target.value }, false)}>
                    {!firewalls.some((f) => f.id === r.next_hop_firewall) && <option value={r.next_hop_firewall}>(missing)</option>}
                    {firewalls.map((f) => <option key={f.id} value={f.id}>{f.name}</option>)}
                  </select>
                </label>
              )}
              {appliance && (
                <label><span>Appliance IP</span>
                  <input className="mono" value={r.next_hop_ip ?? ""} aria-invalid={err(i, "next_hop_ip")} placeholder="10.0.1.4"
                    title="The fixed private IP of the firewall or router VM" onChange={(e) => set(i, { next_hop_ip: e.target.value.trim() })} />
                </label>
              )}
            </div>
            {r.address_prefix === "0.0.0.0/0" && r.next_hop_type === "None" && <small className="rx-warn">No internet access for these subnets.</small>}
            {msgs.map((m) => <small key={m} className="rx-err">{humanize(m)}</small>)}
          </div>
        )
      })}
      <button type="button" className="rx-btn rx-rules__add" onClick={() => onChange([...value, blank(value.length + 1, firewalls[0]?.id)])}>+ Add route</button>
    </div>
  )
}
