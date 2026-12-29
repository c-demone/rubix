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
      { ...res("snet", "network.subnet"), container_id: "vnet-a" },
      res("vm", "compute.virtual_machine"),
      res("disk", "storage.block"),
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
      { id: "s", source: "snet", target: "rt", relationship: "routed_by" },
      { id: "m", source: "vm", target: "disk", relationship: "mounts" },
    ],
  }
}

describe("toFlow edges", () => {
  it("puts arrowheads on connections, both ends for peering", () => {
    const { edges } = toFlow(diagram())
    const peer = edges.find((e) => e.id === "p")!
    expect(peer.markerEnd).toMatchObject({ type: MarkerType.ArrowClosed })
    expect(peer.markerStart).toMatchObject({ type: MarkerType.ArrowClosed })
    const one = edges.find((e) => e.id === "m")!
    expect(one.markerEnd).toBeTruthy()
    expect(one.markerStart).toBeUndefined()
  })

  it("draws a line from each subnet using a route table to each firewall its routes use", () => {
    const lines = routeEdges(diagram())
    expect(lines).toHaveLength(1)
    expect(lines[0]).toMatchObject({ source: "snet", target: "afw", label: "0.0.0.0/0, 10.2.0.0/16", hidden: true, deletable: false, selectable: false,
      data: { selectedOnly: true, title: "snet sends 0.0.0.0/0, 10.2.0.0/16 to afw (rt)" } })
    expect(toFlow(diagram()).edges.map((e) => e.id)).toContain("route:snet:afw")
  })

  it("shows NSGs and route tables as badges on what they're attached to", () => {
    const d = diagram()
    d.resources.push(res("nsg", "network.security_group"))
    d.edges.push({ id: "n", source: "snet", target: "nsg", relationship: "protected_by" }, { id: "n2", source: "vm", target: "nsg", relationship: "protected_by" })
    const { nodes, edges } = toFlow(d)
    expect(nodes.map((n) => n.id)).not.toContain("rt")
    expect(nodes.map((n) => n.id)).not.toContain("nsg")
    expect(nodes.find((n) => n.id === "snet")!.data.attached).toEqual([{ id: "rt", kind: "rt", name: "rt" }, { id: "nsg", kind: "nsg", name: "nsg" }])
    expect(nodes.find((n) => n.id === "vm")!.data.attached).toEqual([{ id: "nsg", kind: "nsg", name: "nsg" }])
    expect(nodes.find((n) => n.id === "disk")!.data.attached).toBeUndefined()
    expect(edges.some((e) => e.id === "n" || e.id === "s")).toBe(false)
  })
})

describe("private endpoints on the canvas", () => {
  const d = (): Diagram => ({
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("vnet", "network.vpc"),
      { ...res("snet-pe", "network.subnet"), container_id: "vnet" },
      res("st", "storage.object", { azure: { storage_network: "private" } }),
      { ...res("pe-st-blob", "network.private_endpoint", { azure: { pe_subresource: "blob" } }), container_id: "snet-pe" },
      res("privatelink.blob.core.windows.net", "network.private_dns_zone"),
    ],
    edges: [
      { id: "pl", source: "pe-st-blob", target: "st", relationship: "private_link_to" },
      { id: "dns", source: "pe-st-blob", target: "privatelink.blob.core.windows.net", relationship: "registers_in" },
      { id: "lk", source: "privatelink.blob.core.windows.net", target: "vnet", relationship: "linked_to" },
    ],
  })

  it("draws the endpoint as an icon, badges the service and hides the line until selected", () => {
    const { nodes, edges } = toFlow(d())
    const pe = nodes.find((n) => n.id === "pe-st-blob")!
    expect(pe.type).toBe("endpoint")
    expect(pe.data.subtitle).toContain("blob of st")
    expect(pe.data.subtitle).toContain("DNS: privatelink.blob.core.windows.net")
    expect(nodes.find((n) => n.id === "st")!.data.private).toEqual({ note: "Private only (public access off)\npe-st-blob: blob in snet-pe", open: "pe-st-blob" })
    expect(nodes.some((n) => n.id === "privatelink.blob.core.windows.net")).toBe(false)
    const line = edges.find((e) => e.id === "pl")!
    expect(line.data?.selectedOnly).toBe(true)
    expect(line.className).toBe("rx-edge--pe")
    expect(edges.some((e) => e.id === "dns" || e.id === "lk")).toBe(false)
  })
})
