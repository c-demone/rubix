import { hubDnsServersUnused, hubZones, withHubDns } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

/** For a hub: which of the design's private DNS zones are the organisation's shared ones, and one button to use them. */
export function HubDns({ diagram, hub }: { diagram: Diagram; hub: Resource }) {
  const edit = useDiagram((s) => s.edit)
  const zones = hubZones(diagram, hub.id)
  const p = hub.properties.azure ?? {}
  const servers = hubDnsServersUnused(diagram, hub.id)
  if (!zones.length && !servers) return null
  const own = zones.filter((z) => !z.shared)
  return (
    <>
      <h3>Private DNS</h3>
      {zones.length > 0 && <ul className="rx-insp__links">
        {zones.map(({ zone, shared }) => <li key={zone.id}><span><b>{zone.name}</b> {shared ? "the hub's shared zone" : "made by Rubix"}</span></li>)}
      </ul>}
      {own.length > 0 && !p.hub_dns_zones && (
        <p className="dim">Most organisations keep one set of these zones in the hub. If yours does, fill in Shared private DNS zones under Advanced.</p>
      )}
      {((own.length > 0 && p.hub_dns_zones) || servers) && (
        <button className="rx-btn" onClick={() => edit(`Use ${hub.name}'s DNS`, (d) => withHubDns(d, hub.id))}>Use the hub's DNS</button>
      )}
    </>
  )
}
