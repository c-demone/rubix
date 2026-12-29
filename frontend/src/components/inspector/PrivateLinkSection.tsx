import { useState } from "react"
import type { EditorSchema } from "../../lib/api"
import { addPrivateEndpoint, ensureZone, PRIVATE_DNS_ZONES, SUBRESOURCES } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

const RESERVED = new Set(["AzureFirewallSubnet", "AzureFirewallManagementSubnet", "AzureBastionSubnet", "GatewaySubnet"])

/**
 * Private networking in the inspector. A storage account or key vault lists
 * its private endpoints and adds one (endpoint, privatelink zone and the
 * zone's link to the network, in one step); an endpoint shows its DNS zone
 * and fixes a missing zone or link; a virtual network lists its zones.
 */
export function PrivateLinkSection({ diagram, resource: r, schema }: { diagram: Diagram; resource: Resource; schema: EditorSchema }) {
  const edit = useDiagram((s) => s.edit)
  const select = useDiagram((s) => s.select)
  const byId = new Map(diagram.resources.map((x) => [x.id, x]))
  const subs = SUBRESOURCES[r.type]
  const subnets = diagram.resources.filter((x) => x.type === "network.subnet" && !RESERVED.has(x.name))
  const [subnet, setSubnet] = useState("")
  const [sub, setSub] = useState("")

  if (subs) {
    const endpoints = diagram.edges.filter((e) => e.target === r.id && e.relationship === "private_link_to").map((e) => byId.get(e.source)).filter((x): x is Resource => !!x)
    const pickSubnet = subnet || subnets[0]?.id || ""
    const pickSub = sub || subs[0]
    return (<>
      <h3>Private endpoints</h3>
      {endpoints.length === 0 && <p className="dim">None: reached over its public address{r.properties.azure?.kv_network || r.properties.azure?.storage_network ? " (limited by Network access above)" : ""}.</p>}
      <ul className="rx-insp__links">
        {endpoints.map((pe) => <li key={pe.id}><span>{pe.name} · {pe.properties.azure?.pe_subresource} · {byId.get(pe.container_id ?? "")?.name}</span>
          <button className="rx-btn" onClick={() => select(pe.id)}>Edit</button></li>)}
      </ul>
      {subnets.length === 0 ? <p className="dim">Add a subnet for the endpoint first.</p> : (
        <div className="rx-attachf__row">
          <select aria-label="Subnet" value={pickSubnet} onChange={(e) => setSubnet(e.target.value)}>
            {subnets.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
          </select>
          {subs.length > 1 && <select aria-label="Reaches" value={pickSub} onChange={(e) => setSub(e.target.value)}>
            {subs.map((s) => <option key={s} value={s}>{s}</option>)}
          </select>}
          <button className="rx-btn" onClick={() => edit(`Add private endpoint to ${r.name}`, (d) => addPrivateEndpoint(d, schema, r.id, pickSubnet, pickSub).diagram)}>Add</button>
        </div>)}
      <small className="dim">Adds the endpoint in that subnet, the {PRIVATE_DNS_ZONES[pickSub]} zone if needed, and links the zone to the subnet's network. Behind a hub that shares its zones, it uses the hub's.</small>
    </>)
  }

  if (r.type === "network.private_endpoint") {
    const zoneEdge = diagram.edges.find((e) => e.source === r.id && e.relationship === "registers_in")
    const zone = zoneEdge && byId.get(zoneEdge.target)
    const hub = byId.get(zone?.properties.azure?.zone_hub ?? "")
    const vnet = byId.get(byId.get(r.container_id ?? "")?.container_id ?? "")
    const linked = zone && vnet && diagram.edges.some((e) => e.source === zone.id && e.target === vnet.id && e.relationship === "linked_to")
    const fix = () => edit(`Set up DNS for ${r.name}`, (d) => ensureZone(d, schema, r.id))
    return (<>
      <h3>DNS</h3>
      {!zone && <><p className="dim">Registers in no private DNS zone.</p><button className="rx-btn" onClick={fix}>Add {PRIVATE_DNS_ZONES[r.properties.azure?.pe_subresource ?? ""] ?? "zone"}</button></>}
      {zone && hub && <p className="dim">Uses <b>{zone.name}</b>, your organisation's shared zone in {hub.name}. {hub.properties.azure?.hub_dns_by_policy ? "Their Azure Policy registers it." : "Rubix registers it there."}</p>}
      {zone && !hub && <p className="dim">Registers in <b>{zone.name}</b>{linked ? <>, linked to {vnet!.name}</> : ""}.</p>}
      {zone && !hub && !linked && vnet && <button className="rx-btn" onClick={fix}>Link zone to {vnet.name}</button>}
    </>)
  }

  if (r.type === "network.vpc") {
    const zones = diagram.edges.filter((e) => e.target === r.id && e.relationship === "linked_to").map((e) => byId.get(e.source)?.name).filter(Boolean)
    if (!zones.length) return null
    return (<><h3>Private DNS zones</h3><ul className="rx-insp__links">{zones.map((z) => <li key={z}>{z}</li>)}</ul></>)
  }
  return null
}
