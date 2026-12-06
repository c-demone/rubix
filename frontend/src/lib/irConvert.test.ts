import { MarkerType } from "@xyflow/react"
import { describe, expect, it } from "vitest"
import { routeEdges, toFlow } from "./irConvert"
import type { Diagram, Resource, ResourceType } from "../types/ir"

const res = (id: string, type: ResourceType, properties: Resource["properties"] = {}): Resource => ({
  id, type, name: id, provider: "azure", properties, canvas: { x: 0, y: 0, width: 200, height: 100 },
})

function diagram(): Diagram {
  return {
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("vnet-a", "network.vpc"),
      res("vnet-b", "network.vpc"),
      res("afw", "network.firewall"),
      res("rt", "network.route_table", {
        routes: [
          { name: "default", address_prefix: "0.0.0.0/0", next_hop_type: "VirtualAppliance", next_hop_firewall: "afw" },
          { name: "spoke", address_prefix: "10.2.0.0/16", next_hop_type: "VirtualAppliance", next_hop_firewall: "afw" },
          { name: "nva", address_prefix: "10.9.0.0/16", next_hop_type: "VirtualAppliance", next_hop_ip: "10.0.0.4" },
          { name: "gone", address_prefix: "10.8.0.0/16", next_hop_type: "VirtualAppliance", next_hop_firewall: "afw-deleted" },
        ],
      }),
    ],
    edges: [
      { id: "p", source: "vnet-a", target: "vnet-b", relationship: "peered_with" },
      { id: "s", source: "rt", target: "vnet-a", relationship: "routes_to" },
    ],
  }
}

describe("toFlow edges", () => {
  it("puts arrowheads on connections, both ends for peering", () => {
    const { edges } = toFlow(diagram())
    const peer = edges.find((e) => e.id === "p")!
    expect(peer.markerEnd).toMatchObject({ type: MarkerType.ArrowClosed })
    expect(peer.markerStart).toMatchObject({ type: MarkerType.ArrowClosed })
    const one = edges.find((e) => e.id === "s")!
    expect(one.markerEnd).toBeTruthy()
    expect(one.markerStart).toBeUndefined()
  })

  it("draws one line from a route table to each firewall its routes use", () => {
    const lines = routeEdges(diagram())
    expect(lines).toHaveLength(1)
    expect(lines[0]).toMatchObject({ source: "rt", target: "afw", label: "routes 0.0.0.0/0, 10.2.0.0/16", deletable: false, selectable: false })
    expect(toFlow(diagram()).edges.map((e) => e.id)).toContain("route:rt:afw")
  })
})
