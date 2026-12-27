import { useEffect, useState } from "react"
import type { Connection } from "../lib/api"
import { AddConnectionDialog } from "../components/connections/AddConnectionDialog"
import { SshKeyField } from "../components/connections/SshKeyField"
import { STATUS_LABEL, useConnections, useDiagramConnection, type ConnStatus } from "../state/connections"
import "./connections.css"

const delay = (s: number) => ({ animationDelay: `${s.toFixed(2)}s` })
const clock = (t: number) => new Date(t).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })

function StatusPill({ s }: { s?: ConnStatus }) {
  const { text, tone } = STATUS_LABEL[s?.state ?? "unknown"]
  return <span className={`rx-pill ${tone}`} role="status"><i />{text}</span>
}

function ConnectionCard({ c, index }: { c: Connection; index: number }) {
  const { methods, status, sshKeys, signIn, test, remove, setSshKey, setProduction } = useConnections()
  const [prodError, setProdError] = useState<string>()
  const diagramConn = useDiagramConnection()
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleteError, setDeleteError] = useState<string>()
  const s = status[c.id]
  const m = methods.find((x) => x.provider === c.provider && x.name === c.method)
  const busy = s?.state === "checking" || s?.state === "signing-in"
  const inUse = diagramConn?.id === c.id
  const isDemo = c.method === "demo"

  async function doDelete() {
    try { await remove(c.id) } catch (e) { setDeleteError(e instanceof Error ? e.message : String(e)) }
  }

  return (
    <article className={"glass rx-card rx-conn rx-rise" + (inUse ? " in-use" : "")} style={delay(0.06 + index * 0.05)}>
      <header>
        <div>
          <h2>{c.name}</h2>
          <small>{m?.label ?? c.method} · {c.provider}{s?.checkedAt ? ` · checked ${clock(s.checkedAt)}` : ""}</small>
        </div>
        <StatusPill s={s} />
      </header>

      <dl className="rx-conn__facts">
        <dt>Tenant</dt><dd>{c.tenant || "—"}</dd>
        <dt>Default subscription</dt><dd>{c.scope || "—"}</dd>
        <dt>Production</dt><dd>
          <label className="rx-conn__prod" title="Every diagram deployed with this connection is treated as production: no Destroy, delete locks, data can't be deleted by a deploy">
            <input type="checkbox" checked={!!c.production} disabled={isDemo}
              onChange={(e) => { setProdError(undefined); setProduction(c.id, e.target.checked).catch((err) => setProdError(err instanceof Error ? err.message : String(err))) }} />
            {c.production ? <b>Every diagram it deploys is production</b> : <span className="dim">No: each diagram decides</span>}
          </label>
          {prodError && <span className="rx-err">{prodError}</span>}
        </dd>
        <dt>Acts as</dt><dd>{s?.identity?.principal ?? <span className="dim">{s?.state === "sign_in_required" ? "not signed in" : "run Test to see"}</span>}</dd>
      </dl>
      {s?.state === "ready" && <p className="dim">Everything this method needs is stored. Azure confirms the identity when a run starts.</p>}
      {s?.error && <p className={s.state === "sign_in_required" ? "rx-warn" : "rx-err"}>{s.error}</p>}
      {s?.state === "signing-in" && <p className="dim">Finish signing in in your browser. This page updates when you're done.</p>}

      <div className="rx-conn__actions">
        {inUse && <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-text)" }} title="Signs in for the open diagram">Used by this diagram</span>}
        <span className="sp" />
        {m?.interactive && (
          <button className="rx-btn plan" disabled={busy} onClick={() => signIn(c.id)}>
            {s?.state === "signed_in" ? "Sign in again" : "Sign in"}
          </button>
        )}
        <button className="rx-btn" disabled={busy} onClick={() => test(c.id)}>{s?.state === "checking" ? "Testing…" : "Test"}</button>
        {!confirmDelete
          ? <button className="rx-btn destroy" disabled={busy} onClick={() => setConfirmDelete(true)}>Delete</button>
          : (
            <span className="rx-conn__confirm">
              <span>Delete, and remove its keychain entries?</span>
              <button className="rx-btn destroy" onClick={doDelete}>Delete</button>
              <button className="rx-btn" onClick={() => setConfirmDelete(false)}>Keep</button>
            </span>
          )}
      </div>
      {deleteError && <p className="rx-err">{deleteError}</p>}

      {isDemo && <p className="dim">Demo runs use a built-in throwaway SSH key. Nothing is created, so you don't need one.</p>}
      {!isDemo && (
        <details className="rx-conn__ssh">
          <summary>SSH key {sshKeys[c.id] ? <span className="rx-ok">set</span> : <span className="rx-warn">not set</span>}</summary>
          <SshKeyField key={c.id} value={sshKeys[c.id] ?? ""} onChange={(k) => setSshKey(c.id, k)} />
        </details>
      )}
    </article>
  )
}

/**
 * Connections: where Plan, Deploy and Destroy run. Lists saved connections with
 * a live status, signs in, tests and deletes them, and holds each one's SSH key.
 */
export function ConnectionsPage() {
  const { load, list, status, refresh, test } = useConnections()
  const [adding, setAdding] = useState(false)

  useEffect(() => { if (load === "idle") void refresh() }, [load, refresh])

  // Check each connection once when the page opens; all checks are read-only.
  useEffect(() => {
    for (const c of list) if (!status[c.id]) void test(c.id)
  }, [list, status, test])

  return (
    <div className="rx-page">
      <div className="rx-page__head rx-rise">
        <div>
          <h1>Connections</h1>
          <p>Where Plan, Deploy and Destroy run. Secrets stay in your OS keychain; diagrams never hold credentials.</p>
        </div>
        <span className="sp" />
        <button className="rx-btn apply" disabled={load !== "ready"} onClick={() => setAdding(true)}>Add connection</button>
      </div>

      {load === "offline" && (
        <div className="glass rx-card rx-empty rx-rise" style={delay(0.08)}>
          <b>Backend offline</b>
          <p>Connections are kept by rubixd. Start it (<code>make demo</code> or <code>make dev</code>), then <button className="rx-link" onClick={() => refresh()}>try again</button>.</p>
        </div>
      )}
      {load === "ready" && list.length === 0 && (
        <div className="glass rx-card rx-empty rx-rise" style={delay(0.08)}>
          <b>No connections yet</b>
          <p>Add one to plan and deploy against your own subscription. Sign in with Azure is recommended: nothing secret is stored and MFA applies.</p>
        </div>
      )}

      <div className="rx-conn__grid">
        {list.map((c, i) => <ConnectionCard key={c.id} c={c} index={i} />)}
      </div>

      {adding && <AddConnectionDialog onClose={() => setAdding(false)} />}
    </div>
  )
}
