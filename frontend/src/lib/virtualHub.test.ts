import { expect, it } from "vitest"
import type { Diagram, Resource } from "../types/ir"
import type { FieldSpec } from "./api"
import { routeEdges, subtitle } from "./irConvert"
import { hubSubnets } from "./ops"
import { isVirtualHub, resolveSpec, showsFor } from "./steps"

const hub = (kind: string, p: Resource["properties"]["azure"] = {}): Resource => ({ id: "hub", type: "network.existing_vnet", name: "hub", provider: "azure", canvas: { x: 0, y: 0 },
  properties: { azure: { existing_id: `/subscriptions/x/resourceGroups/rg/providers/Microsoft.Network/${kind}/h`, ...p } } })
const field = (path: string): FieldSpec => ({ path: `properties.azure.${path}`, label: path, kind: "text" }) as FieldSpec

it("shows a Virtual WAN hub's own fields and words", () => {
  const vwan = hub("virtualHubs"), vnet = hub("virtualNetworks")
  expect([isVirtualHub(vwan), isVirtualHub(vnet)]).toEqual([true, false])
  expect([showsFor(field("hub_secured"), vwan), showsFor(field("hub_secured"), vnet)]).toEqual([true, false])
  expect([showsFor(field("hub_firewall_ip"), vwan), showsFor(field("hub_firewall_ip"), vnet)]).toEqual([false, true])
  // One left from the other kind shows, so it can be cleared.
  expect(showsFor(field("hub_firewall_ip"), hub("virtualHubs", { hub_firewall_ip: "10.0.1.4" }))).toBe(true)
  expect(resolveSpec(field("hub_peering"), vwan).label).toBe("Connection")
  expect(resolveSpec(field("hub_peering"), vnet).label).toBe("hub_peering")
  expect(subtitle(vwan)).toBe("Virtual WAN · pending")
})

it("a secured one routes subnets by itself, except behind a NAT gateway", () => {
  const box = (id: string, type: Resource["type"], container_id?: string): Resource => ({ id, type, name: id, provider: "azure", properties: {}, canvas: { x: 0, y: 0 }, container_id })
  const d: Diagram = { version: "1.0.0", metadata: { id: "d", name: "d", provider: "azure", region: "", created_at: "", updated_at: "" },
    resources: [hub("virtualHubs", { hub_secured: true }), box("vnet", "network.vpc"), box("a", "network.subnet", "vnet"), box("b", "network.subnet", "vnet"), box("nat", "network.nat_gateway")],
    edges: [{ id: "p", source: "vnet", target: "hub", relationship: "peered_with" }, { id: "n", source: "b", target: "nat", relationship: "egress_via" }] }
  expect(hubSubnets(d, "hub").map((s) => [s.subnet.id, s.through])).toEqual([["a", true], ["b", false]])
  expect(routeEdges(d).map((e) => [e.source, e.target])).toEqual([["a", "hub"]])
})
