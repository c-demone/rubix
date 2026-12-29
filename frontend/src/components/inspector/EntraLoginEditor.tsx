import type { EditorSchema } from "../../lib/api"
import { grant, grantToEntra, LOGIN_ROLES, setEntraLogin, signInGrants } from "../../lib/grants"
import { useDiagram } from "../../state/diagram"
import type { Diagram, Resource } from "../../types/ir"
import { AddGrant } from "./AccessEditor"

const ROLE_LABEL: Record<string, string> = { [LOGIN_ROLES.user]: "user", [LOGIN_ROLES.admin]: "administrator" }

/**
 * A VM's or scale set's Sign-in section: the **Sign in with Entra ID** switch, and who can
 * sign in (the Virtual Machine User and Administrator Login roles granted on
 * it). The grants are ordinary role assignments, so they're in Access too.
 */
export function EntraLoginEditor({ diagram, resource: r, schema }: {
  diagram: Diagram; resource: Resource; schema: EditorSchema | null
}) {
  const { edit, removeEdge, select } = useDiagram()
  if (r.type !== "compute.virtual_machine" && r.type !== "compute.scale_set") return null
  const pool = r.type === "compute.scale_set"
  const on = !!r.properties.azure?.entra_login
  const windows = (r.properties.os ?? "").startsWith("windows")
  const who = signInGrants(diagram, r.id)
  const name = (id: string) => diagram.resources.find((x) => x.id === id)?.name ?? id

  return (<>
    <h3>Sign-in</h3>
    <label className="rx-insp__check">
      <input type="checkbox" checked={on}
        onChange={(e) => edit(`${e.target.checked ? "Turn on" : "Turn off"} Entra sign-in for ${r.name}`, (d) => setEntraLogin(d, r.id, e.target.checked))} />
      <span><b>Sign in with Entra ID</b><small>
        People sign in with their own Microsoft Entra ID account{windows ? " over Remote Desktop" : " with az ssh vm"}, and
        access goes with their roles. Turns on {r.name}'s own identity, which Azure needs for it.
        {pool && " Applies to every instance. Off by default."}
      </small></span>
    </label>
    {on && (<>
      {who.length === 0
        ? <p className="dim">No one can sign in with Entra ID yet. Add a group below.</p>
        : (
          <ul className="rx-access">
            {who.map((g) => (
              <li key={g.edge ?? `${g.principal}|${g.role}`}><div className="rx-access__row">
                <b title={name(g.principal)}><button className="rx-link" onClick={() => select(g.principal)}>{name(g.principal)}</button></b>
                <span className="rx-access__derived">as {ROLE_LABEL[g.role]}</span>
                {g.edge && <button className="rx-x" aria-label={`Stop ${name(g.principal)} signing in`} onClick={() => removeEdge(g.edge!)}>✕</button>}
              </div></li>
            ))}
          </ul>
        )}
      <AddGrant diagram={diagram} schema={schema} fixed={r} side="scope" label="Who can sign in" entraOnly
        roleChoices={{ [LOGIN_ROLES.user]: "As a user", [LOGIN_ROLES.admin]: "As an administrator" }}
        onAdd={(other, role) => edit(`Let ${name(other)} sign in to ${r.name}`, (d) => grant(d, other, r.id, role))}
        onAddEntra={(p, role) => edit(`Let ${p.name} sign in to ${r.name}`, (d) => grantToEntra(d, p, r.id, role))} />
      <small className="dim rx-identity__hint">
        {windows
          ? "The generated admin password in the key vault still works, as a break-glass account."
          : pool
            ? <>Connect to an instance with <code>az ssh vm --ip &lt;its private address&gt;</code> from inside the network: Azure issues a short-lived SSH certificate.</>
            : <>Connect with <code>az ssh vm -n {r.name} -g &lt;resource group&gt;</code>: Azure issues a short-lived SSH certificate.</>}
      </small>
    </>)}
  </>)
}
