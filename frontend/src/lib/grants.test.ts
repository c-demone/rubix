import { describe, expect, it } from "vitest"
import type { EditorSchema } from "./api"
import { accessLook, accessParticipants, customRolesFor, entraByObjectId, LOGIN_ROLES, setEntraLogin, signInGrants, entraIn, grant, grants, grantsOf, grantToEntra, grantToNewEntra, isObjectId, roleValue, rolesFor, setRole } from "./grants"
import { grantEdges, identityNote, toFlow } from "./irConvert"
import { addResource, connectOptions, remove } from "./ops"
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

  it("grants Key Vault Secrets User to readers of a vault", () => {
    const d = diagram()
    d.resources.push(res("kv", "security.key_vault"))
    d.edges.push({ id: "r4", source: "vm", target: "kv", relationship: "reads_from" })
    expect(grants(d).find((g) => g.scope === "kv")).toEqual({ principal: "id", scope: "kv", role: "Key Vault Secrets User", from: "r4" })
  })

  it("prefers the reader's own identity, and grants nothing without one", () => {
    const d = diagram()
    d.resources[1].properties.azure = { identity_type: "system_assigned" }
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
    // id isn't drawn: its grants start from vm, which runs as it.
    expect(lines.map((l) => [l.source, l.target, l.label, l.hidden, l.data?.via])).toEqual([
      ["vm", "st", "Reader, Blob Data Reader", true, ["id"]],
      ["vm", "smb", "File Data SMB Share Reader", true, ["id"]],
    ])
    // A scope left of its principal: drawn from the scope, the arrow at its start.
    const flipped = grantEdges(d, (id) => (id === "st" ? 0 : 500)).find((l) => l.id === "grant:vm>st")!
    expect([flipped.source, flipped.target, !!flipped.markerStart, flipped.markerEnd]).toEqual(["st", "vm", true, undefined])
    // A role on a group has a line only where the group is a box: the resource group view.
    expect(grantEdges(d, undefined, new Set(["vm", "rg"])).map((l) => l.id)).toEqual(["grant:vm>rg"])
    expect(accessParticipants([], d)).toEqual(new Set(["id", "vm"]))
    // has_role edges are drawn only as grant lines.
    expect(toFlow(d).edges.filter((e) => !e.data?.grant).map((e) => e.id)).not.toContain("g1")
  })
})

describe("custom roles", () => {
  const withRole = (assignable?: "subscription") => {
    const d = diagram()
    d.resources.push({ ...res("role", "identity.role_definition", { azure: { role_actions: ["Microsoft.Compute/virtualMachines/read"], ...(assignable ? { role_assignable_at: assignable } : {}) } }), name: "Job runner", container_id: "rg" })
    d.resources.push(res("rg2", "management.resource_group"), { ...res("st2", "storage.object"), container_id: "rg2" })
    for (const r of d.resources) if (!r.container_id && r.type !== "management.resource_group") r.container_id = "rg"
    return d
  }

  it("are offered inside their resource group, or anywhere when subscription-wide", () => {
    expect(customRolesFor(withRole(), "st").map((r) => r.id)).toEqual(["role"])
    expect(customRolesFor(withRole(), "st2")).toEqual([])
    expect(customRolesFor(withRole("subscription"), "st2").map((r) => r.id)).toEqual(["role"])
  })

  it("are granted by id and listed by name", () => {
    let d = grant(withRole(), "id", "vm", "custom:role")
    const e = d.edges.at(-1)!
    expect(e.properties).toEqual({ role_definition: "role" })
    expect(grantsOf(grants(d), "vm")).toEqual([{ principal: "id", scope: "vm", role: "Job runner", roleDef: "role", edge: e.id }])
    expect(roleValue(grants(d).find((g) => g.roleDef)!)).toBe("custom:role")
    d = setRole(d, e.id, "Reader")
    expect(d.edges.at(-1)!.properties).toEqual({ role: "Reader" })
  })

  it("aren't boxes, and take their grants with them when deleted", () => {
    const s: EditorSchema = { ...schema, types: [{ type: "identity.role_definition", label: "Custom role", category: "Identity", name_prefix: "Custom role",
      off_canvas: true, parents: ["management.resource_group"], defaults: {}, fields: [] }] }
    const before = withRole()
    const { diagram: d, id } = addResource(before, s, "identity.role_definition", "rg")
    const added = d.resources.find((r) => r.id === id)!
    expect([added.name, added.id]).toEqual(["Custom role 1", "custom-role-1"])
    // A security group isn't a box either, but its name is an Azure name: no spaces.
    const nsg = addResource(diagram(), { ...s, types: [{ ...s.types[0], type: "network.security_group", name_prefix: "nsg" }] }, "network.security_group", "rg")
    expect(nsg.diagram.resources.find((r) => r.id === nsg.id)!.name).toBe("nsg-1")
    expect(d.resources.find((r) => r.id === "rg")!.canvas).toEqual(before.resources.find((r) => r.id === "rg")!.canvas) // no growth
    expect(toFlow(d).nodes.map((n) => n.id)).not.toContain(id)
    const granted = grant(d, "id", "vm", "custom:role")
    expect(remove(granted, "role").edges.some((x) => x.properties?.role_definition === "role")).toBe(false)
  })
})

describe("managed identities on the canvas", () => {
  it("aren't boxes; what uses one gets a badge note instead", () => {
    const d = diagram()
    const { nodes } = toFlow(d)
    expect(nodes.map((n) => n.id)).not.toContain("id")
    expect(nodes.find((n) => n.id === "vm")!.data.identity).toBe("Runs as id")
    d.resources[1].properties.azure = { identity_type: "system_assigned" }
    expect(identityNote(d, d.resources[1])).toBe("Runs as id and its own identity")
    expect(identityNote(d, d.resources[3])).toBeUndefined() // the storage account has none
    // uses_identity lines aren't drawn: one end is off the canvas.
    expect(toFlow(d).edges.some((e) => e.id === "u")).toBe(false)
  })

  it("aren't offered by Connect to", () => {
    const d = diagram()
    d.edges = d.edges.filter((e) => e.relationship !== "uses_identity")
    expect(connectOptions(d, "vm", schema).filter((o) => o.relationship === "uses_identity")).toEqual([])
  })
})

describe("Entra users, groups and apps", () => {
  const ops = { name: "HPC ops", kind: "group" as const, objectId: " 0F9C3C4E-7D1A-4C55-9B0E-2A7D6C1E8F30 " }

  it("are added with their first grant, outside any resource group", () => {
    const d = grantToNewEntra(diagram(), ops, "rg", "Reader")
    const p = d.resources.find((r) => r.type === "identity.entra_principal")!
    expect(p).toMatchObject({ id: "entra-hpc-ops", name: "HPC ops", properties: { azure: { entra_kind: "group", entra_object_id: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30" } } })
    expect(p.container_id).toBeUndefined()
    expect(grantsOf(grants(d), p.id)).toEqual([expect.objectContaining({ principal: p.id, scope: "rg", role: "Reader" })])
    // A second one with the same name gets its own id.
    expect(grantToNewEntra(d, ops, "st", "Reader").resources.filter((r) => r.type === "identity.entra_principal").map((r) => r.id))
      .toEqual(["entra-hpc-ops", "entra-hpc-ops-2"])
  })

  it("are listed in the resource group they have roles in", () => {
    const d = grantToNewEntra(diagram(), ops, "rg", "Reader")
    expect(entraIn(d, "rg").map((r) => r.id)).toEqual(["entra-hpc-ops"])
    expect(entraIn(d, "elsewhere")).toEqual([])
  })

  it("draw no grant lines: they aren't on the canvas", () => {
    const d = grantToNewEntra(diagram(), ops, "rg", "Reader")
    expect(grantEdges(d).some((e) => e.source === "entra-hpc-ops" || e.target === "entra-hpc-ops")).toBe(false)
  })

  it("take their roles with them when removed", () => {
    const d = remove(grantToNewEntra(diagram(), ops, "rg", "Reader"), "entra-hpc-ops")
    expect(grants(d).some((g) => g.principal === "entra-hpc-ops")).toBe(false)
  })

  it("are reused when the same object ID is granted again (picked twice from the directory)", () => {
    let d = grantToEntra(diagram(), ops, "rg", "Reader")
    d = grantToEntra(d, { ...ops, name: "HPC operations", objectId: ops.objectId.trim().toUpperCase() }, "st", "Storage Blob Data Reader")
    const ps = d.resources.filter((r) => r.type === "identity.entra_principal")
    expect(ps.map((r) => r.id)).toEqual(["entra-hpc-ops"])
    expect(grantsOf(grants(d), "entra-hpc-ops").map((g) => g.scope).sort()).toEqual(["rg", "st"])
    expect(entraByObjectId(d, " 0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30")?.id).toBe("entra-hpc-ops")
    expect(entraByObjectId(d, "11111111-1111-1111-1111-111111111111")).toBeUndefined()
  })

  it("need a GUID object ID", () => {
    expect(isObjectId(ops.objectId)).toBe(true)
    expect(isObjectId("hpc-ops")).toBe(false)
  })
})

describe("Entra sign-in to VMs", () => {
  it("turns on the VM's own identity with it, and leaves it on when turned off", () => {
    let d = setEntraLogin(diagram(), "vm", true)
    expect(d.resources.find((r) => r.id === "vm")!.properties).toMatchObject({ azure: { entra_login: true, identity_type: "system_assigned" } })
    d = setEntraLogin(d, "vm", false)
    const p = d.resources.find((r) => r.id === "vm")!.properties
    expect(p.azure?.entra_login).toBeUndefined()
    expect(p.azure?.identity_type).toBe("system_assigned")
  })

  it("lists who can sign in: the sign-in roles granted on the VM only", () => {
    let d = grantToNewEntra(diagram(), { name: "HPC admins", kind: "group", objectId: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30" }, "vm", LOGIN_ROLES.admin)
    d = grant(d, "entra-hpc-admins", "vm", "Reader")
    d = grant(d, "entra-hpc-admins", "rg", LOGIN_ROLES.user)
    expect(signInGrants(d, "vm").map((g) => g.role)).toEqual([LOGIN_ROLES.admin])
  })
})

describe("writes to", () => {
  it("grants the writing role, which replaces the reading one for the same target", () => {
    const d = diagram()
    const st = d.resources.find((r) => r.type === "storage.object")!
    const reader = d.edges.find((e) => e.relationship === "reads_from" && e.target === st.id)
    expect(reader).toBeDefined()
    const d2 = { ...d, edges: [...d.edges, { id: "w1", source: reader!.source, target: st.id, relationship: "writes_to" as const }] }
    const roles = grants(d2).filter((g) => g.scope === st.id).map((g) => g.role)
    expect(roles).toContain("Storage Blob Data Contributor")
    expect(roles).not.toContain("Storage Blob Data Reader")
  })
})

describe("access view", () => {
  it("keeps who holds a role and what it's on, outlines containers and fades the rest", () => {
    const ids = accessParticipants([{ source: "vm", target: "st" }])
    expect(ids.has("vm")).toBe(true)
    expect(ids.has("st")).toBe(true)
    expect(accessLook("vm", false, ids)).toBe("")
    expect(accessLook("rg", true, ids)).toBe(ids.has("rg") ? "" : "rx-access-frame")
    expect(accessLook("nobody", false, ids)).toBe("rx-access-dim")
    expect(accessLook("nobody", true, ids)).toBe("rx-access-frame")
  })
})
