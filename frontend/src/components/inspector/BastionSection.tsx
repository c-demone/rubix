import type { EditorSchema } from "../../lib/api"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

/**
 * A virtual network's Azure Bastion: the one it has (to edit), or a button
 * that adds one, with AzureBastionSubnet on a free /26, as one undoable edit.
 */
export function BastionSection({ diagram, vnet, schema }: { diagram: Diagram; vnet: Resource; schema: EditorSchema }) {
  const add = useDiagram((s) => s.add)
  const select = useDiagram((s) => s.select)
  const inVNet = (r: Resource) => r.container_id === vnet.id ||
    diagram.resources.some((s) => s.id === r.container_id && s.container_id === vnet.id)
  const bastion = diagram.resources.find((r) => r.type === "network.bastion" && inVNet(r))
  return (<>
    <h3>Azure Bastion</h3>
    {bastion
      ? <div className="rx-attachf__row"><span>{bastion.name}</span><button className="rx-btn" onClick={() => select(bastion.id)}>Edit</button></div>
      : <button className="rx-btn" onClick={() => add(schema, "network.bastion", vnet.id)}>Add Bastion</button>}
    <small className="dim">Sign in to this network's VMs over SSH or RDP with no public IP on them.</small>
  </>)
}
