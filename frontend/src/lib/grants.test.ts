import { describe, expect, it } from "vitest"
import type { EditorSchema } from "./api"
import { grant, grants, grantsOf, rolesFor, setRole } from "./grants"
import { grantEdges, toFlow } from "./irConvert"
import { connectOptions } from "./ops"
import type { Diagram, Resource, ResourceType } from "../types/ir"

const res = (id: string, type: ResourceType, properties: Resource["properties"] = {}): Resource => ({
  id, type, name: id, provider: "azure", properties, canvas: { x: 0, y: 0, width: 200, height: 100 },
})

/** As backend/ir/access_test.go: vm (no identity) uses id and reads from st, an SMB share and an NFS share; id has Reader on rg. */
function diagram(): Diagram {
  return {
    version: "1.0.0",
    metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" },
    resources: [
      res("rg", "management.resource_group"),
      res("vm", "compute.virtual_machine"),
      res("id", "identity.managed_identity"),
      res("st", "storage.object"),
      res("smb", "storage.fileshare", { file_share_protocol: "SMB" }),
      res("nfs", "storage.fileshare", { file_share_protocol: "NFS" }),
    ],
    edges: [
      { id: "u", source: "vm", target: "id", relationship: "uses_identity" },
      { id: "r1", source: "vm", target: "st", relationship: "reads_from" },
      { id: "r2", source: "vm", target: "smb", relationship: "reads_from" },
      { id: "r3", source: "vm", target: "nfs", relationship: "reads_from" },
      { id: "g1", source: "id", target: "rg", relationship: "has_role", properties: { role: "Reader" } },
    ],
  }
}

const schema: EditorSchema = {
  version: "1", ssh_key_from_connection: "X", types: [],
  relationships: [
    { relationship: "uses_identity", label: "uses identity", sources: ["compute.virtual_machine"], targets: ["identity.managed_identity"] },
    { relationship: "has_role", label: "has a role on", sources: ["identity.managed_identity", "compute.virtual_machine"], targets: ["storage.object", "management.resource_group"], grant: true },
  ],
  roles: [
    { name: "Storage Blob Data Reader", kind: "data", description: "", scopes: ["management.resource_group", "storage.object"] },
    { name: "Reader", kind: "control", description: "", scopes: ["management.resource_group", "storage.object"] },
    { name: "Virtual Machine User Login", kind: "data", description: "", scopes: ["compute.virtual_machine"] },
  ],
}

describe("grants", () => {
  it("lists drawn grants, then the ones reads from implies, to the identity used", () => {
    expect(grants(diagram())).toEqual([
      { principal: "id", scope: "rg", role: "Reader", edge: "g1" },
      { principal: "id", scope: "st", role: "Storage Blob Data Reader", from: "r1" },
      { principal: "id", scope: "smb", role: "Storage File Data SMB Share Reader", from: "r2" },
    ])
  })

  it("prefers the reader's own identity, and grants nothing without one", () => {
    const d = diagram()
    d.resources[1].properties.identity_type = "system_assigned"
    expect(grants(d).filter((g) => g.from).map((g) => g.principal)).toEqual(["vm", "vm"])
    const none = diagram()
    none.edges = none.edges.filter((e) => e.relationship !== "uses_identity")
    expect(grants(none).filter((g) => g.from)).toEqual([])
  })

  it("adds, changes and finds grants", () => {
    let d = grant(diagram(), "id", "st", "Reader")
    const e = d.edges.at(-1)!
    expect(e).toMatchObject({ source: "id", target: "st", relationship: "has_role", properties: { role: "Reader" } })
    d = setRole(d, e.id, "Storage Blob Data Reader")
    // The drawn grant now repeats the derived one: listed once, as the drawn one.
    expect(grantsOf(grants(d), "st")).toEqual([{ principal: "id", scope: "st", role: "Storage Blob Data Reader", edge: e.id }])
    expect(grant(d, "id", "st", "Reader").edges.at(-1)!.id).not.toBe(e.id)
  })

  it("offers roles by what they're granted on", () => {
    expect(rolesFor(schema, "storage.object").map((r) => r.name)).toEqual(["Storage Blob Data Reader", "Reader"])
    expect(rolesFor(schema, "network.subnet")).toEqual([])
  })

  it("keeps grants out of Connect to", () => {
    const d = diagram()
    d.edges = d.edges.filter((e) => e.relationship !== "uses_identity")
    expect(connectOptions(d, "id", schema).map((o) => o.relationship)).toEqual(["uses_identity"])
  })

  it("draws one hidden line per principal and scope, labelled with its roles", () => {
    const d = grant(diagram(), "id", "st", "Reader")
    const lines = grantEdges(d)
    expect(lines.map((l) => [l.source, l.target, l.label, l.hidden])).toEqual([
      ["id", "rg", "Reader", true],
      ["id", "st", "Reader, Blob Data Reader", true],
      ["id", "smb", "File Data SMB Share Reader", true],
    ])
    // A scope left of its principal: drawn from the scope, the arrow at its start.
    const flipped = grantEdges(d, (id) => (id === "rg" ? 0 : 500)).find((l) => l.id === "grant:id>rg")!
    expect([flipped.source, flipped.target, !!flipped.markerStart, flipped.markerEnd]).toEqual(["rg", "id", true, undefined])
    // has_role edges are drawn only as grant lines.
    expect(toFlow(d).edges.filter((e) => !e.data?.grant).map((e) => e.id)).not.toContain("g1")
  })
})
