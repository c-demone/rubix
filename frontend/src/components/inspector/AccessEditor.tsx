import { useState } from "react"
import type { EditorSchema, Issue } from "../../lib/api"
import { alwaysPrincipal, customRolesFor, ENTRA, grant, grants, grantsOf, grantToEntra, hasSystemIdentity, isObjectId, PRINCIPAL_TYPES, roleValue, rolesFor, setRole, type Grant } from "../../lib/grants"
import { useDiagram } from "../../state/diagram"
import { EntraSearch } from "./EntraSearch"
import type { Diagram, EntraKind, Resource } from "../../types/ir"

/**
 * Role grants in the inspector, from both ends: **Access** on what can be
 * granted a role on (who can reach this, and how), and **Roles** on a
 * principal (what it can reach). Grants that "reads from" or "writes to" imply are shown
 * locked: they change with the connection.
 */
export function AccessEditor({ diagram, resource: r, schema, issues }: {
  diagram: Diagram; resource: Resource; schema: EditorSchema | null; issues: Issue[]
}) {
  const { edit, removeEdge, select } = useDiagram()
  const all = grantsOf(grants(diagram), r.id)
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const roles = schema?.roles ?? []
  const isScope = rolesFor(schema, r.type).length > 0
  const access = all.filter((g) => g.scope === r.id)
  const held = all.filter((g) => g.principal === r.id)
  // Roles it has through the managed identities it uses (read-only here: they belong to the identity).
  const used = diagram.edges.filter((e) => e.source === r.id && e.relationship === "uses_identity").map((e) => e.target)
  const through = grants(diagram).filter((g) => used.includes(g.principal))
  // A managed identity always lists its roles; anything else once it has an identity or roles.
  const isPrincipal = alwaysPrincipal(r) ||
    (PRINCIPAL_TYPES.includes(r.type) && (hasSystemIdentity(r) || held.length > 0 || through.length > 0))

  const via = (g: Grant) =>
    diagram.edges.find((e) => e.id === g.from)?.relationship === "writes_to" ? "writes to" : "reads from"
  const row = (g: Grant, otherId: string) => {
    const other = name(otherId)
    const msgs = g.edge ? issues.filter((i) => i.edge === g.edge).map((i) => i.message) : []
    const scopeType = diagram.resources.find((x) => x.id === g.scope)?.type
    const value = roleValue(g)
    const custom = customRolesFor(diagram, g.scope)
    return (
      <li key={`${g.principal}|${g.scope}|${g.role}`} className={msgs.length ? "bad" : ""}>
        <div className="rx-access__row">
          <b title={other}><button className="rx-link" onClick={() => select(otherId)}>{other}</button></b>
          {g.edge ? (
            <select aria-label={`Role for ${other}`} value={value}
              onChange={(e) => edit(`Change ${name(g.principal)}'s role on ${name(g.scope)}`, (d) => setRole(d, g.edge!, e.target.value))}>
              {!roles.some((x) => x.name === value) && !custom.some((x) => `custom:${x.id}` === value) && <option value={value}>{g.role || "Pick a role"}</option>}
              {scopeType && <RoleOptions schema={schema} type={scopeType} custom={custom} />}
            </select>
          ) : (
            <span className="rx-access__derived" title={`Granted because of a ${via(g)} connection; remove that connection to remove it`}>
              {g.role} <em>from {via(g)}</em>
            </span>
          )}
          {g.edge
            ? <button className="rx-x" aria-label={`Remove ${g.role} for ${other}`} onClick={() => removeEdge(g.edge!)}>✕</button>
            : <svg className="rx-access__lock" viewBox="0 0 24 24" aria-hidden><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>}
        </div>
        {msgs.map((m) => <small key={m} className="rx-err">{m}</small>)}
      </li>
    )
  }

  return (<>
    {isScope && (<>
      <h3>Access <small>{access.length || ""}</small></h3>
      {access.length === 0 && <p className="dim">No one has a role here yet.</p>}
      <ul className="rx-access">{access.map((g) => row(g, g.principal))}</ul>
      <AddGrant diagram={diagram} schema={schema} fixed={r} side="scope"
        onAdd={(other, role) => edit(`Grant ${role} on ${r.name} to ${name(other)}`, (d) => grant(d, other, r.id, role))}
        onAddEntra={(p, role) => edit(`Grant ${role} on ${r.name} to ${p.name}`, (d) => grantToEntra(d, p, r.id, role))} />
    </>)}
    {isPrincipal && (<>
      <h3>Roles <small>{held.length || ""}</small></h3>
      {held.length === 0 && through.length === 0 && <p className="dim">{r.type === "identity.managed_identity"
        ? "No roles yet: on its own an identity can't reach anything."
        : r.type === ENTRA ? "No roles in this diagram yet." : "No roles yet."}</p>}
      <ul className="rx-access">{held.map((g) => row(g, g.scope))}</ul>
      {hasSystemIdentity(r) || alwaysPrincipal(r) || held.length > 0
        ? <AddGrant diagram={diagram} schema={schema} fixed={r} side="principal"
            onAdd={(other, role) => edit(`Grant ${role} on ${name(other)} to ${r.name}`, (d) => grant(d, r.id, other, role))} />
        : <p className="dim">To give {r.name} roles of its own, tick <b>Its own identity</b> above.</p>}
      {through.length > 0 && (<>
        <p className="dim rx-access__via">Through the identities it uses:</p>
        <ul className="rx-access">
          {through.map((g) => (
            <li key={`${g.principal}|${g.scope}|${g.role}`} className="via">
              <div className="rx-access__row">
                <b title={name(g.scope)}>{name(g.scope)}</b>
                <span className="rx-access__derived">{g.role} <em>via {name(g.principal)}</em></span>
                <span />
              </div>
            </li>
          ))}
        </ul>
      </>)}
    </>)}
  </>)
}

/** Roles that can be granted on a type, grouped as the catalog groups them, then the diagram's custom roles. */
function RoleOptions({ schema, type, custom }: { schema: EditorSchema | null; type: Resource["type"]; custom: Resource[] }) {
  const roles = rolesFor(schema, type)
  const group = (kind: string, label: string) => {
    const list = roles.filter((x) => x.kind === kind)
    return list.length ? (
      <optgroup label={label}>{list.map((x) => <option key={x.name} value={x.name} title={x.description}>{x.name}</option>)}</optgroup>
    ) : null
  }
  return <>
    {custom.length > 0 && (
      <optgroup label="Custom">{custom.map((x) => <option key={x.id} value={`custom:${x.id}`} title={x.properties.description}>{x.name}</option>)}</optgroup>
    )}
    {group("data", "Data access")}{group("control", "Manage")}{group("privileged", "Broad (avoid for workloads)")}
  </>
}

/**
 * "Grant access" (on a scope: pick who and a role) or "Add role" (on a
 * principal: pick where and a role). Collapsed to a button until used.
 */
export function AddGrant({ diagram, schema, fixed, side, onAdd, onAddEntra, roleChoices, label, entraOnly }: {
  diagram: Diagram; schema: EditorSchema | null; fixed: Resource; side: "scope" | "principal"
  onAdd: (other: string, role: string) => void
  /** Only these roles, labelled (value → label), instead of every role for the type. */
  roleChoices?: Record<string, string>
  /** The button's text, instead of "Grant access" / "Add role". */
  label?: string
  /** Only Entra users, groups and apps can be picked (signing in to a VM is for people). */
  entraOnly?: boolean
  /** On a scope: grant to an Entra user, group or app found in the directory or typed in (reused if already in the diagram). */
  onAddEntra?: (p: { name: string; kind: EntraKind; objectId: string }, role: string) => void
}) {
  const [open, setOpen] = useState(false)
  const [other, setOther] = useState("")
  const [role, setRoleName] = useState("")
  const [entra, setEntra] = useState<{ name: string; kind: EntraKind; objectId: string }>({ name: "", kind: "group", objectId: "" })
  const candidates = diagram.resources.filter((x) => x.id !== fixed.id && (!entraOnly || x.type === ENTRA) &&
    (side === "scope" ? PRINCIPAL_TYPES.includes(x.type) : rolesFor(schema, x.type).length > 0 && x.type !== "identity.role_definition"))
  if (!schema?.roles?.length) return null
  // On a scope there's always someone to grant to: a new Entra user, group or app.
  const canAdd = candidates.length > 0 || !!onAddEntra
  if (!open) {
    return (
      <button className="rx-btn rx-rules__add" onClick={() => setOpen(true)} disabled={!canAdd}
        title={canAdd ? undefined : "Nothing in the diagram to grant a role on"}>
        + {label ?? (side === "scope" ? "Grant access" : "Add role")}
      </button>
    )
  }
  const scopeType = side === "scope" ? fixed.type : diagram.resources.find((x) => x.id === other)?.type
  const scopeId = side === "scope" ? fixed.id : other
  const close = () => { setOpen(false); setOther(""); setRoleName(""); setEntra({ name: "", kind: "group", objectId: "" }) }
  const isNew = other === NEW_ENTRA
  const entraOk = entra.name.trim() !== "" && isObjectId(entra.objectId)
  const workloads = candidates.filter((x) => x.type !== ENTRA)
  const people = candidates.filter((x) => x.type === ENTRA)
  return (
    <div className="rx-access__add">
      <select aria-label={side === "scope" ? "Who" : "On what"} value={other} onChange={(e) => { setOther(e.target.value); if (side === "principal") setRoleName("") }}>
        <option value="">{side === "scope" ? "Who…" : "On what…"}</option>
        {side === "scope" && people.length > 0
          ? <>
            {workloads.length > 0 && <optgroup label="In the diagram">{workloads.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}</optgroup>}
            <optgroup label="Entra users, groups and apps">{people.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}</optgroup>
          </>
          : candidates.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}
        {onAddEntra && <option value={NEW_ENTRA}>New Entra user, group or app…</option>}
      </select>
      {isNew && (
        <div className="rx-access__entra">
          <EntraSearch diagram={diagram} onPick={(p) => setEntra({ name: p.name, kind: p.kind, objectId: p.id })} />
          <small className="dim rx-access__or">Or type it in:</small>
          <select aria-label="Kind" value={entra.kind} onChange={(e) => setEntra({ ...entra, kind: e.target.value as EntraKind })}>
            <option value="group">Group</option>
            <option value="user">User</option>
            <option value="service_principal">App (service principal)</option>
          </select>
          <input aria-label="Name" placeholder={entra.kind === "user" ? "Jane Doe" : entra.kind === "group" ? "HPC admins" : "ci-deploy"}
            value={entra.name} onChange={(e) => setEntra({ ...entra, name: e.target.value })} />
          <input aria-label="Object ID" className="mono" placeholder="Object ID (a GUID)" aria-invalid={entra.objectId !== "" && !isObjectId(entra.objectId)}
            value={entra.objectId} onChange={(e) => setEntra({ ...entra, objectId: e.target.value })} />
          <small className="dim">The object ID is on its Overview page in Microsoft Entra ID. Groups are better than people: membership changes without a new deployment.</small>
        </div>
      )}
      <select aria-label="Role" value={role} onChange={(e) => setRoleName(e.target.value)} disabled={!scopeType}>
        <option value="">Role…</option>
        {roleChoices
          ? Object.entries(roleChoices).map(([v, l]) => <option key={v} value={v}>{l}</option>)
          : scopeType && <RoleOptions schema={schema} type={scopeType} custom={customRolesFor(diagram, scopeId)} />}
      </select>
      <div className="rx-access__btns">
        <button className="rx-btn" disabled={!other || !role || (isNew && !entraOk)}
          onClick={() => { if (isNew) onAddEntra?.(entra, role); else onAdd(other, role); close() }}>Grant</button>
        <button className="rx-btn" onClick={close}>Cancel</button>
      </div>
    </div>
  )
}

/** The "make a new one" choice in the Who list. */
const NEW_ENTRA = "\u0000entra"
