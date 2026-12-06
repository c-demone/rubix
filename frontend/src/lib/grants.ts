import type { EditorSchema, Role } from "./api"
import type { Diagram, Edge, Resource, ResourceType } from "../types/ir"

/**
 * Role assignments, as in backend/ir/access.go (keep the two in step).
 *
 * A grant is who (a principal) gets which role on what (the scope). It's a
 * has_role edge from the principal to the scope with the role's name in its
 * properties. "reads from" connections grant too: a VM or scale set reading a
 * storage account or SMB share gets the matching data role, given to its
 * system-assigned identity, or else to each managed identity it uses. Those
 * are derived, never stored.
 */

export interface Grant {
  principal: string
  scope: string
  role: string
  /** The has_role edge that holds it; unset for a derived grant. */
  edge?: string
  /** The reads_from edge a derived grant comes from. */
  from?: string
}

export const IDENTITY_USERS: ResourceType[] = ["compute.virtual_machine", "compute.scale_set", "storage.object"]
export const PRINCIPAL_TYPES: ResourceType[] = ["identity.managed_identity", ...IDENTITY_USERS]

export const edgeRole = (e: Edge): string => (typeof e.properties?.role === "string" ? e.properties.role : "")
export const hasSystemIdentity = (r: Resource) => r.properties.identity_type === "system_assigned"

/** The role "reads from" grants on a target; "" when it's reached over the network (NFS, Lustre). */
export function readRole(target: Resource): string {
  if (target.type === "storage.object") return "Storage Blob Data Reader"
  if (target.type === "storage.fileshare" && target.properties.file_share_protocol !== "NFS") return "Storage File Data SMB Share Reader"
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
  for (const e of d.edges) if (e.relationship === "has_role") add({ principal: e.source, scope: e.target, role: edgeRole(e), edge: e.id })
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

/** Adds a has_role edge. */
export function grant(d: Diagram, principal: string, scope: string, role: string): Diagram {
  const taken = new Set(d.edges.map((e) => e.id))
  let id = `g-${principal}-${scope}`
  for (let n = 2; taken.has(id); n++) id = `g-${principal}-${scope}-${n}`
  return { ...d, edges: [...d.edges, { id, source: principal, target: scope, relationship: "has_role", properties: { role } }] }
}

/** Changes the role a has_role edge grants. */
export function setRole(d: Diagram, edge: string, role: string): Diagram {
  return { ...d, edges: d.edges.map((e) => (e.id === edge ? { ...e, properties: { ...e.properties, role } } : e)) }
}
