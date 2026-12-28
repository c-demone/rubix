import { useEffect, useRef, useState } from "react"
import { getBackend, getSubscriptions, type SubscriptionList } from "../../lib/api"
import { pickConnection, targetLabel } from "../../lib/target"
import { STATUS_LABEL, useConnections, useDiagramConnection } from "../../state/connections"
import { useDiagram } from "../../state/diagram"
import { useEngine } from "../../state/engine"
import { useTargetPicker } from "../../state/target"
import "../../pages/connections.css"

/**
 * Top bar: where the open diagram deploys (its subscription) and the
 * connection that signs in for it. The diagram owns its target, so each one
 * can go to a different subscription or tenant. Click to change it.
 */
export function TargetPicker({ onManage }: { onManage: () => void }) {
  const list = useConnections((s) => s.list)
  const status = useConnections((s) => s.status)
  const target = useDiagram((s) => s.diagram?.metadata.target)
  const hasDiagram = useDiagram((s) => !!s.diagram)
  const ownEnv = useDiagram((s) => s.diagram?.metadata.environment)
  const conn = useDiagramConnection()
  const { open, reason, show, hide } = useTargetPicker()
  const root = useRef<HTMLSpanElement>(null)

  useEffect(() => {
    if (!open) return
    const close = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !root.current?.contains(e.target as Node)) hide()
    }
    window.addEventListener("pointerdown", close)
    window.addEventListener("keydown", close)
    return () => { window.removeEventListener("pointerdown", close); window.removeEventListener("keydown", close) }
  }, [open, hide])

  const prod = ownEnv === "production" || !!conn?.production
  if (!list.length) {
    return (
      <span className="rx-connpick">
        <button className="rx-status warn" onClick={onManage} title="Add a connection to plan and deploy for real">
          <i />no connection · add one
        </button>
        {window.rubix?.setDemo && <button className="rx-linkbtn rx-trydemo" onClick={() => window.rubix!.setDemo!(true)}
          title="Restart Rubix in demo mode: sign-in and deploys are simulated, and nothing is created">or try a demo</button>}
      </span>
    )
  }
  const s = conn ? status[conn.id] : undefined
  const { text, tone } = STATUS_LABEL[s?.state ?? "unknown"]
  let label: string, cls: string, title: string
  if (!target?.scope) {
    label = "Choose where this deploys"; cls = "warn"; title = "This diagram doesn't say which subscription it deploys to yet"
  } else if (!conn) {
    label = `${targetLabel(target)} · no connection`; cls = "err"; title = `No connection signs in to tenant ${target.tenant ?? "?"}: add one, or choose another subscription`
  } else {
    label = targetLabel(target); cls = tone === "ok" ? "" : tone
    title = `${target.scope} via ${conn.name}: ${text}${s?.identity?.principal ? ` as ${s.identity.principal}` : ""}`
  }

  return (
    <span className="rx-connpick rx-target" ref={root}>
      <button className={`rx-status ${cls}${prod ? " prod" : ""}`} disabled={!hasDiagram} onClick={() => (open ? hide() : show())}
        aria-haspopup="dialog" aria-expanded={open} title={title}>
        <i />{prod && <b className="rx-target__prod">Prod</b>}<span className="rx-target__label">{label}</span>{conn && target?.scope && <small>via {conn.name}</small>}
      </button>
      <button className="rx-iconbtn" onClick={onManage} aria-label="Manage connections" title="Manage connections">
        <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M9 15l6-6M10 6l1-1a4 4 0 0 1 6 6l-1 1M14 18l-1 1a4 4 0 0 1-6-6l1-1" /></svg>
      </button>
      {open && <TargetForm reason={reason} onDone={hide} onManage={() => { hide(); onManage() }} />}
    </span>
  )
}

/** The picker's form: a connection, then one of the subscriptions it can reach. */
function TargetForm({ reason, onDone, onManage }: { reason?: string; onDone: () => void; onManage: () => void }) {
  const list = useConnections((s) => s.list)
  const chosen = useConnections((s) => s.selected)
  const select = useConnections((s) => s.select)
  const target = useDiagram((s) => s.diagram?.metadata.target)
  const [connId, setConnId] = useState(() => pickConnection(list, target, chosen)?.id ?? list[0]?.id ?? "")
  const conn = list.find((c) => c.id === connId)
  const demo = useEngine((s) => !!s.status?.demo)
  // The subscription list, for the connection it was fetched for; while
  // that isn't connId it's loading.
  const [got, setGot] = useState<{ for: string; list?: SubscriptionList; error?: string }>({ for: "" })
  const subs: SubscriptionList | "loading" | "error" = got.for !== connId ? "loading" : got.list ?? "error"
  const error = got.error ?? ""
  const [picked, setPicked] = useState<{ for: string; scope: string }>({ for: "", scope: "" })

  useEffect(() => {
    if (!connId) return
    let live = true
    void (async () => {
      try {
        const l = await getSubscriptions(await getBackend(), connId)
        if (live) setGot({ for: connId, list: l })
      } catch (e) {
        if (live) setGot({ for: connId, error: e instanceof Error ? e.message : String(e) })
      }
    })()
    return () => { live = false }
  }, [connId])

  // Keep the diagram's subscription when it's in this tenant, else the connection's default.
  const sameTenant = !!target?.scope && (!target.tenant || target.tenant.toLowerCase() === conn?.tenant?.toLowerCase())
  const fallback = typeof subs === "object" ? (sameTenant ? target!.scope! : subs.subscriptions.find((x) => x.default)?.id || subs.subscriptions[0]?.id || "") : ""
  const scope = picked.for === connId ? picked.scope : fallback
  const setScope = (v: string) => setPicked({ for: connId, scope: v })

  const known = typeof subs === "object" ? subs.subscriptions : []
  const typed = typeof subs === "object" && subs.source === "connection" // can't list: let people type an ID
  const save = () => {
    if (!conn || !scope) return
    const name = known.find((x) => x.id === scope)?.name
    useDiagram.getState().edit("Set where it deploys", (d) => ({
      ...d,
      metadata: { ...d.metadata, target: { connection: conn.id, tenant: conn.tenant, scope, scope_name: name && name !== scope ? name : undefined } },
    }))
    select(conn.id)
    onDone()
  }

  return (
    <div className="rx-target__pop" role="dialog" aria-label="Where this diagram deploys">
      {reason && <p className="rx-target__why">{reason}</p>}
      <label>Connection
        <select value={connId} onChange={(e) => setConnId(e.target.value)}>
          {list.map((c) => <option key={c.id} value={c.id}>{c.name}{c.production ? " · production" : ""}{c.tenant ? ` · tenant ${c.tenant.slice(0, 8)}…` : ""}</option>)}
        </select>
      </label>
      <label>Subscription
        {subs === "loading" ? <span className="dim">Loading…</span>
          : subs === "error" ? <span className="rx-target__err">{error || "Couldn't list subscriptions"}</span>
          : typed ? <input value={scope} onChange={(e) => setScope(e.target.value.trim())} spellCheck={false} placeholder="Subscription ID" />
          : (
            <select value={scope} onChange={(e) => setScope(e.target.value)}>
              {!known.some((x) => x.id === scope) && scope && <option value={scope}>{scope} (not listed)</option>}
              {known.map((x) => <option key={x.id} value={x.id}>{x.name}{x.default ? " (default)" : ""}</option>)}
            </select>
          )}
      </label>
      {demo && <p className="dim">Demo mode: deploys are simulated, and nothing is created.</p>}
      {typeof subs === "object" && subs.note && <p className="dim">{subs.note}</p>}
      <div className="rx-target__actions">
        <button className="rx-linkbtn" onClick={onManage}>Manage connections</button>
        <span className="sp" />
        <button className="rx-btn" onClick={onDone}>Cancel</button>
        <button className="rx-btn apply" disabled={!conn || !scope} onClick={save}>Save</button>
      </div>
    </div>
  )
}
