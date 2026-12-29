import type { FieldSpec } from "../../lib/api"
import { getAt, setAt } from "../../lib/paths"
import { addReferenced, descendants, firewallName, isFirewall } from "../../lib/ops"
import { resolveSpec, showsFor, snapDependents } from "../../lib/steps"
import { useDiagram, useSelectedResource } from "../../state/diagram"
import { issuesFor, useSchema } from "../../state/schema"
import { KIND_BY_TYPE } from "../canvas/iconKinds"
import { ResourceIcon } from "../canvas/ResourceIcon"
import { AccessEditor } from "./AccessEditor"
import { CustomRoleGrants, CustomRoles, EntraPrincipals, IdentityUsers, ManagedIdentities, NetworkAttachments, OffCanvasBar } from "./CustomRoles"
import { AttachEditor, AttachedTo } from "./AttachEditor"
import { EntraLoginEditor } from "./EntraLoginEditor"
import { IdentityEditor } from "./IdentityEditor"
import { OFF_CANVAS } from "../../lib/offCanvas"
import { GROUP, resourceGroupOf } from "../../lib/grants"
import { GroupField } from "./GroupField"
import { FieldControl } from "./FieldControl"
import { HubDns } from "./HubDns"
import { HubFirewall } from "./HubFirewall"
import { HubSide } from "./HubSide"
import { BastionSection } from "./BastionSection"
import { PrivateLinkSection } from "./PrivateLinkSection"
import "./inspector.css"

/** Messages for one field: "" holds its own, "[0].to_port" etc. hold sub-fields. */
function fieldErrors(all: Map<string, string[]>, path: string): Map<string, string[]> {
  const m = new Map<string, string[]>()
  for (const [k, v] of all) {
    if (k === path) m.set("", v)
    else if (k.startsWith(path + "[") || k.startsWith(path + ".")) m.set(k.slice(path.length), v)
  }
  return m
}

/**
 * Inspector: the form for the selected box, built from GET /schema. Every
 * change is one undoable edit (typing in a field merges into one step), and
 * POST /validate runs after each change so problems show next to the field.
 */
export function Inspector() {
  const r = useSelectedResource()
  const diagram = useDiagram((s) => s.diagram)
  const { edit, editResource, removeEdge } = useDiagram()
  const open = useDiagram((s) => s.inspectorOpen)
  const { byType, schema, issues, validated } = useSchema()

  if (!r || !diagram || !open) return null
  const info = byType[r.type]
  const errs = issuesFor(issues, r.id)
  // identity_type is shown by the Identity section, not a form field.
  // Fields for the other OS are hidden; problems with them still show below the form.
  const shown = info?.fields.filter((f) => showsFor(f, r)) ?? []
  const fieldPaths = new Set([...shown.map((f) => f.path), "properties.azure.identity_type"])
  // Problems that belong to no field in the form (e.g. container_id).
  const loose = [...errs.entries()].filter(([k]) => !fieldPaths.has(k) && ![...fieldPaths].some((p) => k.startsWith(p + "["))).flatMap(([, m]) => m)
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id
  const parent = r.container_id ? diagram.resources.find((x) => x.id === r.container_id) : undefined
  const links = diagram.edges.filter((e) => (e.source === r.id || e.target === r.id) && e.relationship !== "belongs_to" && e.relationship !== "deployed_in" && e.relationship !== "has_role" && e.relationship !== "uses_identity" &&
      e.relationship !== "protected_by" && e.relationship !== "routed_by")
  const relLabel = (rel: string) => schema?.relationships.find((x) => x.relationship === rel)?.label ?? rel.replace("_", " ")

  // A change also moves fields whose range depends on it (Lustre size on its tier).
  const change = (f: FieldSpec) => (value: unknown, group?: boolean) =>
    editResource(r.id, `Change ${f.label.toLowerCase()} of ${r.name || r.id}`,
      (x) => snapDependents(setAt(x, f.path, value), info?.fields ?? [], f.path), group ? `${r.id}:${f.path}` : undefined)

  // A ref field lists the diagram's resources of its type and can make a new one.
  const refProps = (f: FieldSpec) => {
    if (f.kind !== "ref" || !f.ref_type) return {}
    const type = f.ref_type
    const label = schema?.types.find((t) => t.type === type)?.label.toLowerCase() ?? "resource"
    return {
      refs: diagram.resources.filter((x) => x.type === type).map((x) => ({ id: x.id, name: x.name })),
      refLabel: label,
      onNewRef: schema ? () => edit(`Add a ${label} for ${r.name}`, (d) => addReferenced(d, schema, r.id, f.path, type).diagram) : undefined,
    }
  }
  const field = (f: FieldSpec) => (
    <FieldControl key={f.path} spec={resolveSpec(f, r)} value={getAt(r, f.path)} onChange={change(f)} errors={fieldErrors(errs, f.path)}
      sshFromConnection={schema?.ssh_key_from_connection ?? ""} region={r.region || diagram.metadata.region} spot={r.properties.spot === true}
      firewalls={diagram.resources.filter(isFirewall).map((x) => ({ id: x.id, name: firewallName(x) }))} {...refProps(f)} />
  )
  const basic = shown.filter((f) => !f.advanced)
  const advanced = shown.filter((f) => f.advanced)
  const count = [...errs.values()].reduce((n, m) => n + m.length, 0)
  // Custom roles and managed identities have no box: their inspector leads back to their resource group.
  const isRole = r.type === "identity.role_definition"
  const offCanvas = OFF_CANVAS.has(r.type)
  const isGroup = r.type === GROUP
  const group = diagram.resources.find((x) => x.id === resourceGroupOf(diagram, r.id) && x.id !== r.id)
  const held = isGroup ? descendants(diagram, r.id).length : 0

  return (
    <aside className="rx-insp" aria-label={`Inspector: ${r.name}`} data-rx-undo key={r.id}>
      <header>
        <ResourceIcon kind={KIND_BY_TYPE[r.type] ?? "rg"} size={30} />
        <div>
          <b>{r.name || <span className="dim">unnamed</span>}</b>
          <small>{info?.label ?? r.type}</small>
        </div>
        <span className="sp" />
        {validated && (count ? <span className="rx-pill err" title="Problems in this resource"><i />{count}</span>
          : <span className="rx-pill ok" title="No problems found"><i />OK</span>)}
      </header>

      <div className="rx-insp__body">
        {!info && (
          <p className="rx-warn">Editing needs rubixd running. Start it with <code>make demo</code>; until then the inspector is read-only.</p>
        )}
        {offCanvas && <OffCanvasBar resource={r} rg={group} />}
        {loose.map((m) => <p key={m} className="rx-err">{m}</p>)}

        {basic.slice(0, 1).map(field)}
        <GroupField diagram={diagram} resource={r} schema={schema} />
        {basic.slice(1).map(field)}
        {advanced.length > 0 && (
          <details className="rx-insp__adv">
            <summary>Advanced <small>{advanced.length}</small></summary>
            {advanced.map(field)}
          </details>
        )}

        {r.type === "network.existing_vnet" && (<>
          <HubFirewall diagram={diagram} hub={r} schema={schema} />
          <HubDns diagram={diagram} hub={r} />
          <h3>For the hub's owner</h3>
          <HubSide diagram={diagram} resource={r} />
        </>)}

        {r.type === "network.vpc" && schema && <BastionSection diagram={diagram} vnet={r} schema={schema} />}
        {schema && <PrivateLinkSection diagram={diagram} resource={r} schema={schema} />}
        <AttachEditor diagram={diagram} resource={r} schema={schema} />
        <AttachedTo diagram={diagram} resource={r} />
        <IdentityEditor diagram={diagram} resource={r} schema={schema} errors={errs.get("properties.azure.identity_type") ?? []} />
        <EntraLoginEditor diagram={diagram} resource={r} schema={schema} />
        {r.type === "identity.managed_identity" && <IdentityUsers diagram={diagram} identity={r} />}
        {isRole ? <CustomRoleGrants diagram={diagram} role={r} /> : <AccessEditor diagram={diagram} resource={r} schema={schema} issues={issues} />}
        {r.type === "management.resource_group" && <>
          <NetworkAttachments diagram={diagram} rg={r} />
          <ManagedIdentities diagram={diagram} rg={r} schema={schema} />
          <EntraPrincipals diagram={diagram} rg={r} />
          <CustomRoles diagram={diagram} rg={r} schema={schema} />
        </>}

        <h3>Placement</h3>
        <p className="dim">{r.type === "identity.entra_principal" ? "In your Microsoft Entra ID directory. Rubix grants it roles; it never creates or changes it." : isGroup ? (held ? `${held} resource${held === 1 ? " is" : "s are"} in this group. Azure deletes them with it.` : "Nothing is in this group yet. Pick it in a box's Resource group field, or drag a box into it in the resource group view.")
          : parent ? <>Inside <b>{parent.name}</b> ({byType[parent.type]?.label.toLowerCase() ?? parent.type})</> : offCanvas && group ? <>In <b>{group.name}</b></> : "Not inside a network"}</p>

        {!offCanvas && <><h3>Connections</h3>
        {links.length === 0 && <p className="dim">None. Drag from this box to another to connect them.</p>}
        <ul className="rx-insp__links">
          {links.map((e) => (
            <li key={e.id}>
              {e.source === r.id ? <>{relLabel(e.relationship)} <b>{name(e.target)}</b></> : <><b>{name(e.source)}</b> {relLabel(e.relationship)} this</>}
              <button className="rx-x" aria-label={`Remove connection to ${name(e.source === r.id ? e.target : e.source)}`} onClick={() => removeEdge(e.id)}>✕</button>
            </li>
          ))}
        </ul></>}
        {!validated && info && <p className="dim">Checking needs rubixd; problems will show here once it answers.</p>}
      </div>
    </aside>
  )
}
