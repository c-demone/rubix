import type { EditorSchema, Role } from "./api"
import type { Diagram, Edge, EntraKind, Resource, ResourceType } from "../types/ir"

/**
 * Role assignments, as in backend/ir/access.go (keep the two in step).
 *
 * A grant is who (a principal) gets which role on what (the scope). It's a
 * has_role edge from the principal to the scope with the role in its
 * properties: a built-in role by name ({role}), a custom role by its
 * resource id ({role_definition}). "reads from" connections grant too: a VM or scale set reading a
 * storage account or SMB share gets the matching data role, given to its
 * system-assigned identity, or else to each managed identity it uses. Those
 * are derived, never stored.
 */

export interface Grant {
  principal: string
  scope: string
  /** The role's name, built-in or custom. */
  role: string
  /** The custom role's resource id; unset for a built-in role. */
  roleDef?: string
  /** The has_role edge that holds it; unset for a derived grant. */
  edge?: string
  /** The reads_from or writes_to edge a derived grant comes from. */
  from?: string
}

export const IDENTITY_USERS: ResourceType[] = ["compute.virtual_machine", "compute.scale_set", "storage.object"]
export const ENTRA: ResourceType = "identity.entra_principal"
export const PRINCIPAL_TYPES: ResourceType[] = ["identity.managed_identity", ENTRA, ...IDENTITY_USERS]
/** Principals that hold roles as themselves, with no identity to switch on. */
const ALWAYS_PRINCIPAL: ResourceType[] = ["identity.managed_identity", ENTRA]
export const alwaysPrincipal = (r: Resource) => ALWAYS_PRINCIPAL.includes(r.type)

export const edgeRole = (e: Edge): string => (typeof e.properties?.role === "string" ? e.properties.role : "")
export const edgeRoleDef = (e: Edge): string => (typeof e.properties?.role_definition === "string" ? e.properties.role_definition : "")

export const GROUP: ResourceType = "management.resource_group"

/** Whether a type deploys into a resource group it can choose (ir.HasGroup): a subnet is always in its network's. */
export const hasGroup = (t: ResourceType) => t !== GROUP && t !== "network.subnet" && t !== "network.existing_vnet" && t !== ENTRA

/** The resource group a resource deploys into (itself for a resource group), as ir.GroupIn. "" when it has none. */
export function resourceGroupOf(d: Diagram, id: string): string {
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  for (let r = byId.get(id), n = 0; r && n < 64; r = r.container_id ? byId.get(r.container_id) : undefined, n++) {
    if (r.type === GROUP) return r.id
    if (r.resource_group && r.type !== "network.subnet") return r.resource_group
  }
  return ""
}

/** Custom roles that can be granted on a scope: subscription-wide ones, and ones defined in its resource group. */
export const customRolesFor = (d: Diagram, scope: string): Resource[] =>
  d.resources.filter((r) => r.type === "identity.role_definition" &&
    (r.properties.role_assignable_at === "subscription" || (!!resourceGroupOf(d, r.id) && resourceGroupOf(d, scope) === resourceGroupOf(d, r.id))))

/** The value a role picker uses: a built-in role's name, or "custom:<id>". */
export const roleValue = (g: Pick<Grant, "role" | "roleDef">) => (g.roleDef ? `custom:${g.roleDef}` : g.role)
const roleProps = (value: string): Record<string, unknown> =>
  value.startsWith("custom:") ? { role_definition: value.slice(7) } : { role: value }
export const hasSystemIdentity = (r: Resource) => r.properties.identity_type === "system_assigned"

/** The role "reads from" grants on a target; "" when it's reached over the network (NFS, Lustre). */
export function readRole(target: Resource): string {
  if (target.type === "storage.object") return "Storage Blob Data Reader"
  if (target.type === "storage.fileshare" && target.properties.file_share_protocol !== "NFS") return "Storage File Data SMB Share Reader"
  if (target.type === "security.key_vault") return "Key Vault Secrets User"
  return ""
}

/** The role "writes to" grants on a target (reading included), or "" when it's reached over the network only. */
export function writeRole(target: Resource): string {
  if (target.type === "storage.object") return "Storage Blob Data Contributor"
  if (target.type === "storage.fileshare" && target.properties.file_share_protocol !== "NFS") return "Storage File Data SMB Share Contributor"
  if (target.type === "security.key_vault") return "Key Vault Secrets Officer"
  return ""
}

/** Who a "reads from" grant goes to: the reader's own identity, else the managed identities it uses. */
export function readPrincipals(d: Diagram, reader: Resource): string[] {
  if (hasSystemIdentity(reader)) return [reader.id]
  return d.edges.filter((e) => e.source === reader.id && e.relationship === "uses_identity").map((e) => e.target)
}

/**
 * Every grant in the diagram: has_role edges, then the ones "writes to" and
 * "reads from" imply (not repeated). Reading and writing the same target
 * grants only the writing role, which includes reading. Mirrors ir.Grants.
 */
export function grants(d: Diagram): Grant[] {
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  const out: Grant[] = []
  const seen = new Set<string>()
  const add = (g: Grant) => {
    const k = `${g.principal}|${g.scope}|${g.role}`
    if (!seen.has(k)) { seen.add(k); out.push(g) }
  }
  for (const e of d.edges) {
    if (e.relationship !== "has_role") continue
    const def = edgeRoleDef(e)
    add(def
      ? { principal: e.source, scope: e.target, role: byId.get(def)?.name ?? def, roleDef: def, edge: e.id }
      : { principal: e.source, scope: e.target, role: edgeRole(e), edge: e.id })
  }
  const writes = new Set(d.edges.filter((e) => e.relationship === "writes_to").map((e) => `${e.source}|${e.target}`))
  for (const rel of ["writes_to", "reads_from"] as const) {
    for (const e of d.edges) {
      const client = byId.get(e.source)
      const target = byId.get(e.target)
      if (e.relationship !== rel || !client || !target) continue
      if (rel === "reads_from" && writes.has(`${e.source}|${e.target}`)) continue // the writing role covers it
      const role = rel === "writes_to" ? writeRole(target) : readRole(target)
      if (!role) continue
      for (const p of readPrincipals(d, client)) add({ principal: p, scope: target.id, role, from: e.id })
    }
  }
  return out
}

/**
 * The boxes at either end of the grant lines the canvas draws: who holds a
 * role, and what it's on. Taken from the drawn lines, not the grants, because
 * a managed identity is a badge: its grants are drawn from the boxes that use it.
 * A role on a whole resource group has no line there (the group isn't a box),
 * so who holds one is added from the grants.
 */
export function accessParticipants(grantLines: { source: string; target: string }[], d?: Diagram | null): Set<string> {
  const ids = new Set<string>()
  if (d) {
    const isGroup = new Set(d.resources.filter((r) => r.type === GROUP).map((r) => r.id))
    for (const g of grants(d)) {
      if (!isGroup.has(g.scope)) continue
      ids.add(g.principal)
      for (const e of d.edges) if (e.relationship === "uses_identity" && e.target === g.principal) ids.add(e.source)
    }
  }
  for (const l of grantLines) { ids.add(l.source); ids.add(l.target) }
  return ids
}

/**
 * How a box looks in the access view: as usual if it holds or grants access,
 * a faint outline if it's a container (VNet, subnet) kept for
 * context, otherwise faded.
 */
export function accessLook(id: string, container: boolean, participants: Set<string>): "" | "rx-access-frame" | "rx-access-dim" {
  if (participants.has(id)) return ""
  return container ? "rx-access-frame" : "rx-access-dim"
}

/** Grants with id at either end. */
export const grantsOf = (all: Grant[], id: string) => all.filter((g) => g.principal === id || g.scope === id)

/** Roles that can be granted on a type, data roles first (the catalog's order). */
export const rolesFor = (schema: EditorSchema | null, type: ResourceType): Role[] =>
  (schema?.roles ?? []).filter((r) => r.scopes.includes(type))

/** Adds a has_role edge; role is a picker value (a built-in name or "custom:<id>"). */
export function grant(d: Diagram, principal: string, scope: string, role: string): Diagram {
  const taken = new Set(d.edges.map((e) => e.id))
  let id = `g-${principal}-${scope}`
  for (let n = 2; taken.has(id); n++) id = `g-${principal}-${scope}-${n}`
  return { ...d, edges: [...d.edges, { id, source: principal, target: scope, relationship: "has_role", properties: roleProps(role) }] }
}

/** Changes the role a has_role edge grants (a picker value). */
export function setRole(d: Diagram, edge: string, role: string): Diagram {
  return { ...d, edges: d.edges.map((e) => (e.id === edge ? { ...e, properties: roleProps(role) } : e)) }
}

/** The Entra principals with a role on anything in a resource group. */
export function entraIn(d: Diagram, rg: string): Resource[] {
  const ids = new Set(grants(d).filter((g) => resourceGroupOf(d, g.scope) === rg).map((g) => g.principal))
  return d.resources.filter((r) => r.type === ENTRA && ids.has(r.id))
}

/** A new Entra principal (not in any resource group) and its first grant, in one edit. */
export function grantToNewEntra(d: Diagram, p: { name: string; kind: EntraKind; objectId: string }, scope: string, role: string): Diagram {
  const taken = new Set(d.resources.map((r) => r.id))
  const base = "entra-" + (p.name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") || "principal")
  let id = base
  for (let n = 2; taken.has(id); n++) id = `${base}-${n}`
  const r: Resource = { id, type: ENTRA, name: p.name.trim(), provider: d.metadata.provider, canvas: { x: 0, y: 0 },
    properties: { entra_kind: p.kind, entra_object_id: p.objectId.trim().toLowerCase() } }
  return grant({ ...d, resources: [...d.resources, r] }, id, scope, role)
}

/** The Entra principal in the diagram with this object ID, if there is one. */
export function entraByObjectId(d: Diagram, objectId: string): Resource | undefined {
  const oid = objectId.trim().toLowerCase()
  return d.resources.find((r) => r.type === ENTRA && String(r.properties.entra_object_id ?? "").toLowerCase() === oid)
}

/**
 * Grants a role to an Entra user, group or app: the one already in the
 * diagram with that object ID (picked twice from the directory, or typed
 * again), or a new one.
 */
export function grantToEntra(d: Diagram, p: { name: string; kind: EntraKind; objectId: string }, scope: string, role: string): Diagram {
  const have = entraByObjectId(d, p.objectId)
  return have ? grant(d, have.id, scope, role) : grantToNewEntra(d, p, scope, role)
}

/** The roles that let people sign in to a VM with Entra ID: as a user, or as an administrator. */
export const LOGIN_ROLES = { user: "Virtual Machine User Login", admin: "Virtual Machine Administrator Login" } as const
const loginRoles: string[] = Object.values(LOGIN_ROLES)

/** Who can sign in to a VM with Entra ID: the grants of a sign-in role on it. */
export const signInGrants = (d: Diagram, vm: string): Grant[] =>
  grants(d).filter((g) => g.scope === vm && loginRoles.includes(g.role))

/**
 * Turns Entra sign-in on or off. On also turns on the VM's own identity,
 * which Azure needs; off leaves the identity alone (other things may use it).
 */
export function setEntraLogin(d: Diagram, vm: string, on: boolean): Diagram {
  return { ...d, resources: d.resources.map((r) => {
    if (r.id !== vm) return r
    const properties = { ...r.properties }
    if (on) {
      properties.entra_login = true
      properties.identity_type = "system_assigned"
    } else delete properties.entra_login
    return { ...r, properties }
  }) }
}

/** Whether s looks like an Entra object ID (a GUID). */
export const isObjectId = (s: string) => /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(s.trim())
