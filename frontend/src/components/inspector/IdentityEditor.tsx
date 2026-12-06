import type { EditorSchema } from "../../lib/api"
import { IDENTITY_USERS, resourceGroupOf } from "../../lib/grants"
import { addResource, connect } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

/**
 * A VM's, scale set's or storage account's Identity section: its own
 * (system-assigned) identity, and the managed identities it runs as. Managed
 * identities aren't boxes on the canvas, so this is where they're picked,
 * made and dropped; the box shows a small badge when it has any identity.
 */
export function IdentityEditor({ diagram, resource: r, schema, errors }: {
  diagram: Diagram; resource: Resource; schema: EditorSchema | null; errors: string[]
}) {
  const { edit, editResource, removeEdge, select } = useDiagram()
  if (!IDENTITY_USERS.includes(r.type)) return null
  const own = r.properties.identity_type === "system_assigned"
  const uses = diagram.edges.filter((e) => e.source === r.id && e.relationship === "uses_identity")
  const usedIds = new Set(uses.map((e) => e.target))
  const others = diagram.resources.filter((x) => x.type === "identity.managed_identity" && !usedIds.has(x.id))
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id

  const use = (value: string) => {
    if (value === "new") {
      if (!schema) return
      const rg = resourceGroupOf(diagram, r.id) || undefined
      edit(`Give ${r.name} a managed identity`, (d) => {
        const made = addResource(d, schema, "identity.managed_identity", rg)
        return connect(made.diagram, r.id, made.id, "uses_identity")
      })
    } else if (value) {
      edit(`${r.name} uses ${name(value)}`, (d) => connect(d, r.id, value, "uses_identity"))
    }
  }

  return (<>
    <h3>Identity</h3>
    <label className="rx-insp__check">
      <input type="checkbox" checked={own}
        onChange={(e) => editResource(r.id, `${e.target.checked ? "Turn on" : "Turn off"} ${r.name}'s own identity`, (x) => {
          const properties = { ...x.properties }
          if (e.target.checked) properties.identity_type = "system_assigned"
          else delete properties.identity_type
          return { ...x, properties }
        })} />
      <span><b>Its own identity</b><small>System-assigned: created and deleted with {r.name}.</small></span>
    </label>
    {uses.length > 0 && (
      <ul className="rx-access">
        {uses.map((e) => (
          <li key={e.id}><div className="rx-access__row">
            <b><button className="rx-link" onClick={() => select(e.target)}>{name(e.target)}</button></b>
            <span className="rx-access__derived">managed identity</span>
            <button className="rx-x" aria-label={`Stop using ${name(e.target)}`} onClick={() => removeEdge(e.id)}>✕</button>
          </div></li>
        ))}
      </ul>
    )}
    <select className="rx-identity__use" aria-label="Use a managed identity" value="" onChange={(e) => use(e.target.value)}>
      <option value="">+ Use a managed identity…</option>
      {others.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}
      <option value="new">New identity</option>
    </select>
    <small className="dim rx-identity__hint">Share one managed identity across a pool so its roles survive when VMs are replaced.</small>
    {errors.map((m) => <p key={m} className="rx-err">{m}</p>)}
  </>)
}
