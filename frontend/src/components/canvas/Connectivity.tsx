import { useEffect, useMemo, type FormEvent } from "react"
import { useInternalNodes, ViewportPortal } from "@xyflow/react"
import { useDiagram } from "../../state/diagram"
import { endsFor, INTERNET, canStart, useConnectivity } from "../../state/connectivity"
import "./connectivity.css"

/**
 * Check connectivity: a small panel at the canvas's top-left asks the
 * network model whether traffic gets from one box to another, and the path
 * is drawn over the canvas (green when it gets through, red to where it stops).
 * Answered from the design alone; nothing is deployed or asked of Azure.
 */
export function ConnectivityPanel() {
  const { open, query, result, busy, error, set, swap, run, close } = useConnectivity()
  const diagram = useDiagram((s) => s.diagram)

  // A changed design changes the answer: ask again (the panel stays open while you edit).
  useEffect(() => { if (open) void useConnectivity.getState().run() }, [open, diagram])

  useEffect(() => {
    if (!open) return
    const esc = (e: KeyboardEvent) => e.key === "Escape" && close()
    window.addEventListener("keydown", esc)
    return () => window.removeEventListener("keydown", esc)
  }, [open, close])

  if (!open || !diagram) return null
  const all = diagram.resources
  const sources = [...all.filter(canStart).map((r) => ({ id: r.id, name: r.name })), { id: INTERNET, name: "The internet" }]
  const targets = endsFor(diagram, query.source)
  const submit = (e: FormEvent) => { e.preventDefault(); void run() }

  return (
    <form className="rx-reach" onSubmit={submit} aria-label="Check connectivity">
      <header><b>Check connectivity</b><button type="button" className="rx-x" onClick={close} aria-label="Close">✕</button></header>
      <div className="rx-reach__row">
        <select aria-label="From" value={query.source} onChange={(e) => set({ source: e.target.value })}>
          {sources.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
        </select>
        <button type="button" className="rx-btn ghost" onClick={swap} title="Swap ends" aria-label="Swap ends"
          disabled={query.target !== INTERNET && !all.some((r) => r.id === query.target && canStart(r))}>⇄</button>
        <select aria-label="To" value={query.target} onChange={(e) => set({ target: e.target.value })}>
          {targets.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
        </select>
      </div>
      <div className="rx-reach__row">
        <select aria-label="Protocol" value={query.protocol} onChange={(e) => set({ protocol: e.target.value as typeof query.protocol })}>
          <option value="tcp">TCP</option><option value="udp">UDP</option><option value="icmp">ICMP (ping)</option><option value="*">Any</option>
        </select>
        <input aria-label="Port" type="number" min={0} max={65535} value={query.port} disabled={query.protocol === "icmp"}
          onChange={(e) => set({ port: Math.max(0, Math.min(65535, Number(e.target.value) || 0)) })} />
        <button type="submit" className="rx-btn apply" disabled={busy}>{busy ? "Checking…" : "Check"}</button>
      </div>
      {error && <p className="rx-reach__error" role="alert">Couldn't check: {error}</p>}
      {result && (
        <div className={`rx-reach__result ${verdict(result)}`} role="status">
          <p><b>{result.allowed ? "Gets through" : result.leaves_to ? result.reason.includes("firewall in") || !result.reason.includes("Virtual WAN") ? "Up to the hub's firewall" : "Up to the hub" : "Blocked"}</b> · {result.reason}</p>
          {result.rule && <p className="dim">Decided by {result.rule}</p>}
          {result.firewall && <p className="dim">Through {result.firewall}{result.dnat ? ` (DNAT rule ${result.dnat})` : ""}</p>}
          {result.path.length > 0 && (
            <ol>{result.path.map((s, i) => <li key={i}><span>{s.name}</span>{s.note && <small>{s.note}</small>}</li>)}</ol>
          )}
        </div>
      )}
      <p className="rx-reach__foot dim">From the design alone: nothing deployed is checked.</p>
    </form>
  )
}

/** "hub": handed to a firewall in someone else's network, which decides. */
const verdict = (r: { allowed: boolean; leaves_to?: string }) => (r.allowed ? "ok" : r.leaves_to ? "hub" : "no")

/** Draws the checked path over the canvas: outlined boxes joined by numbered lines. */
export function ConnectivityPath() {
  const result = useConnectivity((s) => (s.open ? s.result : null))
  const ids = useMemo(() => result?.path.map((p) => p.id) ?? [], [result])
  // Steps that aren't boxes (the internet) are left out; the line joins the rest in order.
  const boxes = useInternalNodes(ids).map((n) => ({ x: n.internals.positionAbsolute.x, y: n.internals.positionAbsolute.y, w: n.measured.width ?? 0, h: n.measured.height ?? 0 }))
  if (!result || boxes.length === 0) return null
  const pts = boxes.map((b) => ({ x: b.x + b.w / 2, y: b.y + b.h / 2 }))
  const cls = verdict(result)
  return (
    <ViewportPortal>
      <svg className={`rx-connpath ${cls}`} style={{ position: "absolute", left: 0, top: 0, overflow: "visible", pointerEvents: "none" }} width={1} height={1} aria-hidden>
        {boxes.map((b, i) => <rect key={`b${i}`} x={b.x - 4} y={b.y - 4} width={b.w + 8} height={b.h + 8} rx={14} className="box" />)}
        {pts.slice(1).map((p, i) => {
          const a = pts[i]
          return <line key={`l${i}`} x1={a.x} y1={a.y} x2={p.x} y2={p.y} className="line" />
        })}
        {pts.map((p, i) => (
          <g key={`n${i}`} transform={`translate(${p.x} ${p.y})`}><circle r={10} className="dot" /><text textAnchor="middle" dy={4}>{i + 1}</text></g>
        ))}
      </svg>
    </ViewportPortal>
  )
}
