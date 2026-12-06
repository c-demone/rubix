import type { EditorSchema } from "../../lib/api"
import { grants } from "../../lib/grants"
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
  const roles = diagram.resources.filter((x) => x.type === "identity.role_definition" && x.container_id === rg.id)
  const all = grants(diagram)
  return (<>
    <h3>Custom roles</h3>
    {roles.length === 0 && <p className="dim">When no built-in role fits, define one here with just the permissions a job needs.</p>}
    <ul className="rx-roles">
      {roles.map((x) => {
        const p = x.properties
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
 * Top of a custom role's inspector: the way back to its resource group, and
 * Delete (it has no box to right-click).
 */
export function CustomRoleBar({ role, rg }: { role: Resource; rg?: Resource }) {
  const { select, remove } = useDiagram()
  return (
    <div className="rx-rolebar">
      {rg && <button className="rx-btn" onClick={() => select(rg.id)}>← {rg.name}</button>}
      <span className="sp" />
      <button className="rx-btn danger" onClick={() => { remove(role.id); if (rg) select(rg.id) }}
        title="Deletes the role and every grant of it">Delete role</button>
    </div>
  )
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
