import type { EditorSchema } from "../../lib/api"
import { resourceGroupOf } from "../../lib/grants"
import { addResource, connect, firewallName, routeAllOptions, routeAllTo } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Relationship, Resource, ResourceType } from "../../types/ir"

const SLOTS: { rel: Relationship; type: ResourceType; label: string; on: ResourceType[]; hint: string }[] = [
  { rel: "protected_by", type: "network.security_group", label: "Network security group", on: ["network.subnet", "compute.virtual_machine", "compute.scale_set"],
    hint: "Filters traffic in and out. On a VM it applies to its network card, on top of its subnet's." },
  { rel: "routed_by", type: "network.route_table", label: "Route table", on: ["network.subnet"],
    hint: "Sends this subnet's traffic where its routes say, such as all outbound through a firewall." },
]

/**
 * A subnet's NSG and route table, and a VM's network-card NSG. They aren't
 * boxes on the canvas (the subnet or VM shows a badge), so they're attached,
 * swapped, shared or made here.
 */
export function AttachEditor({ diagram, resource: r, schema }: { diagram: Diagram; resource: Resource; schema: EditorSchema | null }) {
  const { edit, select } = useDiagram()
  const slots = SLOTS.filter((s) => s.on.includes(r.type))
  if (!slots.length) return null

  const pick = (rel: Relationship, type: ResourceType, label: string, value: string) => {
    const current = diagram.edges.find((e) => e.source === r.id && e.relationship === rel)
    edit(`Set ${r.name}'s ${label.toLowerCase()}`, (d) => {
      let next: Diagram = { ...d, edges: d.edges.filter((e) => e !== current && !(e.source === r.id && e.relationship === rel)) }
      if (value === "new" && schema) {
        const made = addResource(next, schema, type, resourceGroupOf(next, r.id) || undefined)
        next = connect(made.diagram, r.id, made.id, rel)
      } else if (value) {
        next = connect(next, r.id, value, rel)
      }
      return next
    })
  }

  return (<>
    {slots.map((s) => {
      const current = diagram.edges.find((e) => e.source === r.id && e.relationship === s.rel)?.target ?? ""
      const choices = diagram.resources.filter((x) => x.type === s.type)
      return (
        <div key={s.rel} className="rx-attachf">
          <label htmlFor={`rx-attach-${s.rel}`}>{s.label}</label>
          <div className="rx-attachf__row">
            <select id={`rx-attach-${s.rel}`} value={current} onChange={(e) => pick(s.rel, s.type, s.label, e.target.value)}>
              <option value="">None</option>
              {choices.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}
              <option value="new">New {s.label.toLowerCase()}</option>
            </select>
            {current && <button className="rx-btn" onClick={() => select(current)}>Edit</button>}
          </div>
          <small className="dim">{s.hint}</small>
        </div>
      )
    })}
  </>)
}

/** What an NSG or route table is attached to. */
export function AttachedTo({ diagram, resource: r }: { diagram: Diagram; resource: Resource }) {
  const { select, removeEdge, edit } = useDiagram()
  if (r.type !== "network.security_group" && r.type !== "network.route_table") return null
  const firewalls = routeAllOptions(diagram, r.id)
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const rel = r.type === "network.security_group" ? "protected_by" : "routed_by"
  const on = diagram.edges.filter((e) => e.target === r.id && e.relationship === rel)
  return (<>
    <h3>Attached to</h3>
    {on.length === 0
      ? <p className="dim">Nothing, so it has no effect. Attach it from a subnet's inspector{rel === "protected_by" ? " (or a VM's)" : ""}.</p>
      : <ul className="rx-access">{on.map((e) => (
        <li key={e.id}><div className="rx-access__row">
          <b><button className="rx-link" onClick={() => select(e.source)}>{name(e.source)}</button></b><span />
          <button className="rx-x" aria-label={`Detach from ${name(e.source)}`} onClick={() => removeEdge(e.id)}>✕</button>
        </div></li>
      ))}</ul>}
    {firewalls.length > 0 && (
      <select className="rx-identity__use" aria-label="Send all traffic through a firewall" value=""
        onChange={(e) => { const fw = firewalls.find((x) => x.id === e.target.value); if (fw) edit(`Route ${r.name} through ${fw.name}`, (d) => routeAllTo(d, r.id, fw.id)) }}>
        <option value="">Send all traffic (0.0.0.0/0) to…</option>
        {firewalls.map((x) => <option key={x.id} value={x.id}>{firewallName(x)}</option>)}
      </select>
    )}
  </>)
}
