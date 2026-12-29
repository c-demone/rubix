import type { EditorSchema } from "../../lib/api"
import { entraIn, grants, resourceGroupOf } from "../../lib/grants"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"

const count = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`

/**
 * A resource group's custom roles. They aren't boxes on the canvas (a
 * reference architecture doesn't draw role definitions), so they're listed
 * and added here; clicking one opens it in the inspector.
 */
export function CustomRoles({ diagram, rg, schema }: { diagram: Diagram; rg: Resource; schema: EditorSchema | null }) {
  const { select, add } = useDiagram()
  const roles = diagram.resources.filter((x) => x.type === "identity.role_definition" && resourceGroupOf(diagram, x.id) === rg.id)
  const all = grants(diagram)
  return (<>
    <h3>Custom roles</h3>
    {roles.length === 0 && <p className="dim">When no built-in role fits, define one here with just the permissions a job needs.</p>}
    <ul className="rx-roles">
      {roles.map((x) => {
        const p = x.properties.azure ?? {}
        const perms = (p.role_actions?.length ?? 0) + (p.role_data_actions?.length ?? 0)
        const used = all.filter((g) => g.roleDef === x.id).length
        return (
          <li key={x.id}>
            <button onClick={() => select(x.id)}>
              <b>{x.name}</b>
              <small>{count(perms, "permission")} · {used ? `granted ${count(used, "time")}` : "not granted yet"}
                {p.role_assignable_at === "subscription" ? " · whole subscription" : ""}</small>
            </button>
          </li>
        )
      })}
    </ul>
    {schema && (
      <button className="rx-btn rx-rules__add" onClick={() => add(schema, "identity.role_definition", rg.id)}>+ New custom role</button>
    )}
  </>)
}

/**
 * Top of the inspector for something that has no box (a custom role, a
 * managed identity): the way back to its resource group, and Delete, since
 * there's no box to right-click.
 */
export function OffCanvasBar({ resource, rg }: { resource: Resource; rg?: Resource }) {
  const { select, remove } = useDiagram()
  const what = {
    "management.resource_group": ["group", "Deletes the group and everything in it from this diagram. Undo brings it back"],
    "identity.role_definition": ["role", "Deletes the role and every grant of it"],
    "identity.managed_identity": ["identity", "Deletes the identity and its roles; what used it stops using it"],
    "identity.entra_principal": ["from diagram", "Removes it and its roles from this diagram. Nothing changes in Microsoft Entra ID"],
    "network.security_group": ["NSG", "Deletes the NSG and detaches it everywhere"],
    "network.route_table": ["route table", "Deletes the route table and detaches it everywhere"],
  }[resource.type as string] ?? ["", "Deletes it"]
  return (
    <div className="rx-rolebar">
      {rg && <button className="rx-btn" onClick={() => select(rg.id)}>← {rg.name}</button>}
      <span className="sp" />
      <button className="rx-btn danger" onClick={() => { remove(resource.id); if (rg) select(rg.id) }} title={what[1]}>
        Delete {what[0]}
      </button>
    </div>
  )
}

/**
 * A resource group's managed identities. Like custom roles they aren't boxes:
 * a badge on what uses one stands for it on the canvas.
 */
export function ManagedIdentities({ diagram, rg, schema }: { diagram: Diagram; rg: Resource; schema: EditorSchema | null }) {
  const { select, add } = useDiagram()
  const ids = diagram.resources.filter((x) => x.type === "identity.managed_identity" && resourceGroupOf(diagram, x.id) === rg.id)
  if (!ids.length) return null // made from a VM's Identity section; listed here once there are some
  const all = grants(diagram)
  return (<>
    <h3>Managed identities</h3>
    <ul className="rx-roles">
      {ids.map((x) => {
        const users = diagram.edges.filter((e) => e.relationship === "uses_identity" && e.target === x.id).length
        const roles = all.filter((g) => g.principal === x.id).length
        return (
          <li key={x.id}>
            <button onClick={() => select(x.id)}>
              <b>{x.name}</b>
              <small>{users ? `used by ${count(users, "resource")}` : "not used yet"} · {count(roles, "role")}</small>
            </button>
          </li>
        )
      })}
    </ul>
    {schema && <button className="rx-btn rx-rules__add" onClick={() => add(schema, "identity.managed_identity", rg.id)}>+ New identity</button>}
  </>)
}

/**
 * A resource group's NSGs and route tables, which aren't boxes: each opens
 * in the inspector. Shown once there are some (they're made from a subnet).
 */
export function NetworkAttachments({ diagram, rg }: { diagram: Diagram; rg: Resource }) {
  const { select } = useDiagram()
  const groups: [string, string, string][] = [["network.security_group", "Network security groups", "protected_by"], ["network.route_table", "Route tables", "routed_by"]]
  return (<>{groups.map(([type, title, rel]) => {
    const list = diagram.resources.filter((x) => x.type === type && resourceGroupOf(diagram, x.id) === rg.id)
    if (!list.length) return null
    return (
      <div key={type}>
        <h3>{title}</h3>
        <ul className="rx-roles">{list.map((x) => {
          const on = diagram.edges.filter((e) => e.target === x.id && e.relationship === rel)
            .map((e) => diagram.resources.find((y) => y.id === e.source)?.name ?? e.source)
          return (
            <li key={x.id}><button onClick={() => select(x.id)}>
              <b>{x.name}</b><small>{on.length ? `on ${on.join(", ")}` : "not attached"}</small>
            </button></li>
          )
        })}</ul>
      </div>
    )
  })}</>)
}

/** What runs as a managed identity. */
export function IdentityUsers({ diagram, identity }: { diagram: Diagram; identity: Resource }) {
  const { select, removeEdge } = useDiagram()
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const uses = diagram.edges.filter((e) => e.relationship === "uses_identity" && e.target === identity.id)
  return (<>
    <h3>Used by</h3>
    {uses.length === 0
      ? <p className="dim">Nothing yet. Pick it in a VM's, scale set's or storage account's Identity section.</p>
      : <ul className="rx-access">{uses.map((e) => (
        <li key={e.id}><div className="rx-access__row">
          <b><button className="rx-link" onClick={() => select(e.source)}>{name(e.source)}</button></b><span />
          <button className="rx-x" aria-label={`Stop ${name(e.source)} using ${identity.name}`} onClick={() => removeEdge(e.id)}>✕</button>
        </div></li>
      ))}</ul>}
  </>)
}

/** Who holds a custom role, and where. */
export function CustomRoleGrants({ diagram, role }: { diagram: Diagram; role: Resource }) {
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const held = grants(diagram).filter((g) => g.roleDef === role.id)
  return (<>
    <h3>Granted to</h3>
    {held.length === 0
      ? <p className="dim">No one yet. Grant it from the Access list of what it should apply to.</p>
      : <ul className="rx-access">{held.map((g) => (
        <li key={`${g.principal}|${g.scope}`}><div className="rx-access__row"><b>{name(g.principal)}</b><span className="rx-access__derived">on {name(g.scope)}</span><span /></div></li>
      ))}</ul>}
  </>)
}

const KIND_LABEL = { group: "group", user: "user", service_principal: "app" } as const

/**
 * Entra users, groups and apps with a role on something in a resource group.
 * They aren't Azure resources Rubix makes (they're in the directory), so
 * they're added from an Access list and listed here to find them again.
 */
export function EntraPrincipals({ diagram, rg }: { diagram: Diagram; rg: Resource }) {
  const { select } = useDiagram()
  const list = entraIn(diagram, rg.id)
  if (!list.length) return null
  const all = grants(diagram)
  return (<>
    <h3>Entra users, groups and apps</h3>
    <ul className="rx-roles">
      {list.map((x) => (
        <li key={x.id}>
          <button onClick={() => select(x.id)}>
            <b>{x.name}</b>
            <small>{KIND_LABEL[x.properties.azure?.entra_kind ?? "group"]} · {count(all.filter((g) => g.principal === x.id).length, "role")}</small>
          </button>
        </li>
      ))}
    </ul>
  </>)
}
