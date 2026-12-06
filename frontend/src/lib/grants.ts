import type { EditorSchema, Role } from "./api"
import type { Diagram, Edge, Resource, ResourceType } from "../types/ir"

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
  /** The reads_from edge a derived grant comes from. */
  from?: string
}

export const IDENTITY_USERS: ResourceType[] = ["compute.virtual_machine", "compute.scale_set", "storage.object"]
export const PRINCIPAL_TYPES: ResourceType[] = ["identity.managed_identity", ...IDENTITY_USERS]

export const edgeRole = (e: Edge): string => (typeof e.properties?.role === "string" ? e.properties.role : "")
export const edgeRoleDef = (e: Edge): string => (typeof e.properties?.role_definition === "string" ? e.properties.role_definition : "")

/** The resource group a resource sits in (itself for a resource group). */
export function resourceGroupOf(d: Diagram, id: string): string {
  const byId = new Map(d.resources.map((r) => [r.id, r]))
  for (let r = byId.get(id), n = 0; r && n < 64; r = r.container_id ? byId.get(r.container_id) : undefined, n++) {
    if (r.type === "management.resource_group") return r.id
  }
  return ""
}

/** Custom roles that can be granted on a scope: subscription-wide ones, and ones defined in its resource group. */
export const customRolesFor = (d: Diagram, scope: string): Resource[] =>
  d.resources.filter((r) => r.type === "identity.role_definition" &&
    (r.properties.role_assignable_at === "subscription" || (!!r.container_id && resourceGroupOf(d, scope) === r.container_id)))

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

/** Who a "reads from" grant goes to: the reader's own identity, else the managed identities it uses. */
export function readPrincipals(d: Diagram, reader: Resource): string[] {
  if (hasSystemIdentity(reader)) return [reader.id]
  return d.edges.filter((e) => e.source === reader.id && e.relationship === "uses_identity").map((e) => e.target)
}

/** Every grant in the diagram: has_role edges, then the ones "reads from" implies (not repeated). */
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
  for (const e of d.edges) {
    const reader = byId.get(e.source)
    const target = byId.get(e.target)
    if (e.relationship !== "reads_from" || !reader || !target) continue
    const role = readRole(target)
    if (!role) continue
    for (const p of readPrincipals(d, reader)) add({ principal: p, scope: target.id, role, from: e.id })
  }
  return out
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
