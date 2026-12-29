import type { EditorSchema } from "../../lib/api"
import { hubSubnets, routeThroughHub } from "../../lib/ops"
import { isVirtualHub } from "../../lib/steps"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

/** For a hub with a firewall: which subnets send their internet traffic through it, and one button to send them all. */
export function HubFirewall({ diagram, hub, schema }: { diagram: Diagram; hub: Resource; schema: EditorSchema | null }) {
  const edit = useDiagram((s) => s.edit)
  const subnets = hubSubnets(diagram, hub.id)
  if (!subnets.length) return null
  const ip = hub.properties.azure?.hub_firewall_ip
  if (isVirtualHub(hub)) {
    const nat = [...new Set(subnets.filter((s) => s.nat).map((s) => s.nat!.name))]
    return (
      <>
        <h3>Traffic through its firewall</h3>
        {!hub.properties.azure?.hub_secured ? <p className="dim">If the hub's firewall takes its networks' internet traffic, tick “Its firewall takes internet traffic” above.</p> : <>
          <ul className="rx-insp__links">
            {subnets.map(({ subnet, through }) => <li key={subnet.id}><span><b>{subnet.name}</b> {through ? "goes through it" : "goes out its own way"}</span></li>)}
          </ul>
          <p className="dim">The hub gives your network the route: no route table needed.{nat.length > 0 && ` Remove ${nat.join(", ")} so there's one way out.`}</p>
        </>}
      </>
    )
  }
  const left = subnets.filter((s) => !s.through)
  // Azure sends traffic by the route, so a NAT gateway on the same subnet no longer sees any.
  const nats = [...new Set(subnets.filter((s) => s.through && s.nat).map((s) => s.nat!.name))]
  return (
    <>
      <h3>Traffic through its firewall</h3>
      {!ip ? <p className="dim">Fill in the firewall's private IP above to send your subnets' internet traffic through it.</p> : <>
        <ul className="rx-insp__links">
          {subnets.map(({ subnet, through }) => <li key={subnet.id}><span><b>{subnet.name}</b> {through ? "goes through it" : "goes out its own way"}</span></li>)}
        </ul>
        {left.length > 0 && schema && (
          <button className="rx-btn" onClick={() => edit(`Send traffic through ${hub.name}'s firewall`, (d) => routeThroughHub(d, schema, hub.id))}>
            Send all traffic through the hub firewall
          </button>
        )}
        {nats.length > 0 && <p className="dim">{nats.join(", ")} {nats.length === 1 ? "isn't" : "aren't"} used by these subnets any more: the route to the firewall wins. Remove {nats.length === 1 ? "it" : "them"} if nothing else needs {nats.length === 1 ? "it" : "them"}.</p>}
      </>}
    </>
  )
}
