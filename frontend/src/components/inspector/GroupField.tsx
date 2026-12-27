import type { EditorSchema } from "../../lib/api"
import { hasGroup, resourceGroupOf } from "../../lib/grants"
import { groups, inheritedGroup, setGroup } from "../../lib/groups"
import { addResource } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

/** Which resource group a box deploys into. A box in a network follows it unless told otherwise. */
export function GroupField({ diagram, resource: r, schema }: { diagram: Diagram; resource: Resource; schema: EditorSchema | null }) {
  const { edit, select, setGroup: put } = useDiagram()
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const network = inheritedGroup(diagram, r)
  if (r.type === "network.subnet") {
    return (
      <div className="rx-attachf">
        <label>Resource group</label>
        <small className="dim">{network ? <><b>{name(network)}</b>, the same as its network. </> : ""}Azure keeps subnets in their network's group.</small>
      </div>
    )
  }
  if (!hasGroup(r.type)) return null
  const group = resourceGroupOf(diagram, r.id)
  const own = !!r.resource_group && group !== network
  const pick = (v: string) => {
    if (v !== "new") return put([r.id], v)
    if (!schema) return
    edit(`Put ${r.name} in a new resource group`, (d) => { const made = addResource(d, schema, "management.resource_group"); return setGroup(made.diagram, r.id, made.id) })
  }
  return (
    <div className="rx-attachf">
      <label htmlFor="rx-group">Resource group</label>
      <div className="rx-attachf__row">
        <select id="rx-group" value={own || !r.container_id ? group : ""} disabled={!schema} onChange={(e) => pick(e.target.value)}>
          {r.container_id ? <option value="">Same as its network{network ? ` (${name(network)})` : ""}</option> : !group && <option value="">Choose one…</option>}
          {groups(diagram).filter((g) => !r.container_id || g.id !== network).map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
          <option value="new">New resource group</option>
        </select>
        {group && <button className="rx-btn" onClick={() => select(group)}>Edit</button>}
      </div>
      {own && r.container_id && <small className="dim">Its network is in {name(network) || "no group"}. Pick “Same as its network” to follow it.</small>}
    </div>
  )
}
