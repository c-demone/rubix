import { describe, expect, it } from "vitest"
import { LINE_KIND, lineLabel, portLabel } from "./lines"
import { toFlow } from "./irConvert"
import type { Diagram, Resource, ResourceType } from "../types/ir"

const res = (id: string, type: ResourceType, properties: Resource["properties"] = {}): Resource => ({
  id, type, name: id, provider: "azure", properties, canvas: { x: 0, y: 0, width: 200, height: 100 },
})

describe("line labels", () => {
  const vm = res("vm", "compute.virtual_machine")
  it("are the port a connection carries", () => {
    expect(portLabel("routes_to", res("lb", "network.load_balancer", { protocol: "Tcp", port: 443 }), vm)).toBe("tcp/443")
    expect(portLabel("routes_to", res("lb", "network.load_balancer"), vm)).toBe("tcp/80")
    expect(portLabel("reads_from", vm, res("st", "storage.object"))).toBe("443")
    expect(portLabel("reads_from", vm, res("smb", "storage.fileshare", { file_share_protocol: "SMB" }))).toBe("445")
    expect(portLabel("reads_from", vm, res("nfs", "storage.fileshare", { file_share_protocol: "NFS" }))).toBe("2049")
    expect(portLabel("reads_from", vm, res("amlfs", "storage.lustre"))).toBe("988, 1019–1023")
  })

  it("are empty for lines that aren't traffic", () => {
    expect(portLabel("protected_by", vm, res("nsg", "network.security_group"))).toBe("")
    expect(portLabel("mounts", vm, res("disk", "storage.block"))).toBe("")
    expect(portLabel("peered_with", res("a", "network.vpc"), res("b", "network.vpc"))).toBe("")
  })

  it("follow the setting", () => {
    expect(lineLabel("ports", "443", "reads from")).toBe("443")
    expect(lineLabel("relationship", "443", "reads from")).toBe("reads from")
    expect(lineLabel("off", "443", "reads from")).toBe("")
  })

  it("are drawn with a kind, a port and a name to show on hover", () => {
    const d: Diagram = {
      version: "1.0.0",
      metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
      resources: [vm, res("st", "storage.object"), res("nsg", "network.security_group")],
      edges: [
        { id: "r", source: "vm", target: "st", relationship: "reads_from" },
        { id: "p", source: "vm", target: "nsg", relationship: "protected_by" },
      ],
    }
    const [read, prot] = toFlow(d).edges
    expect(read).toMatchObject({ type: "rx", label: "443", className: "rx-edge--traffic", data: { port: "443", title: "vm reads from st (443)" } })
    expect(prot).toMatchObject({ label: "", className: "rx-edge--security", data: { title: "vm protected by nsg" } })
    expect(Object.values(LINE_KIND)).not.toContain(undefined)
  })
})
