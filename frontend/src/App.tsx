import { useEffect, useMemo, useRef, useState } from "react"
import { Background, BackgroundVariant, Controls, ReactFlow, ReactFlowProvider, useReactFlow } from "@xyflow/react"
import { nodeTypes } from "./components/canvas/nodeTypes"
import { AssistantPanel } from "./components/assistant/AssistantPanel"
import { ConfirmDestroy } from "./components/deploy/ConfirmDestroy"
import { DeployDock } from "./components/deploy/DeployDock"
import { DockBar } from "./components/deploy/DockBar"
import { DockResizeHandle } from "./components/deploy/DockResizeHandle"
import { SettingsDialog } from "./components/settings/SettingsDialog"
import { TemplatePicker } from "./components/templates/TemplatePicker"
import { RubixMark } from "./components/brand/RubixMark"
import { getBackend, getStatus, listConnections, type Connection, type TemplateInfo } from "./lib/api"
import type { Action } from "./lib/events"
import { cancelCurrent, runAction } from "./lib/runner"
import { playMockRun } from "./dev/mockRun"
import { useDeploy } from "./state/deploy"
import { useDiagram } from "./state/diagram"
import { useSettings } from "./state/settings"

/** Re-fits the diagram whenever the layout around the canvas changes. */
function FitOnResize({ layoutKey }: { layoutKey: string }) {
  const { fitView } = useReactFlow()
  useEffect(() => {
    const t = setTimeout(() => fitView({ padding: 0.1, duration: 300 }), 60)
    return () => clearTimeout(t)
  }, [layoutKey, fitView])
  return null
}

export default function App() {
  const stopMock = useRef<() => void>(() => {})
  const { open, active, minimized, height } = useDeploy()
  const { nodes, edges, diagram, load, onNodesChange } = useDiagram()
  const { assistantOpen, toggleAssistant } = useSettings()

  const [backend, setBackend] = useState<"checking" | "up" | "down">("checking")
  const [conns, setConns] = useState<Connection[]>([])
  const [connId, setConnId] = useState("")
  const [cost, setCost] = useState("")
  const [picker, setPicker] = useState(true)
  const [settings, setSettings] = useState(false)
  const [confirm, setConfirm] = useState(false)

  useEffect(() => {
    getBackend()
      .then(async (b) => {
        await getStatus(b)
        const cs = await listConnections(b)
        setConns(cs)
        setConnId((id) => id || cs[0]?.id || "")
        setBackend("up")
      })
      .catch(() => setBackend("down"))
  }, [])

  const conn = conns.find((c) => c.id === connId)
  const addrs = useMemo(() => (diagram?.resources ?? []).map((r) => ({ id: r.id, addr: `${r.type}.${r.id}` })), [diagram])

  function pick(t: TemplateInfo) {
    load(t.diagram)
    setCost(t.approx_cost)
    setPicker(false)
    useDeploy.getState().reset()
    useDeploy.getState().toggle(false)
  }

  function run(a: Action, confirmText?: string) {
    stopMock.current()
    if (backend === "up" && conn) void runAction(a, conn, confirmText)
    else stopMock.current = playMockRun(a, addrs) // no backend: scripted preview
  }
  const cancel = () => {
    stopMock.current()
    void cancelCurrent()
    useDeploy.setState({ active: false, ended: true, error: "cancelled" })
  }

  const canRun = !!diagram && !active && (backend === "down" || !!conn)
  const layoutKey = !open ? "none" : minimized ? "bar" : String(height)

  return (
    <div className="rx-app">
      <header className="rx-top">
        <div className="rx-brand"><RubixMark size={26} />RUBIX</div>
        <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-light)" }}>{diagram?.metadata.provider ?? "azure"}</span>
        <b style={{ color: "var(--text-bright)" }}>{diagram?.metadata.name ?? "no diagram"}</b>
        <button className="rx-ghost" onClick={() => setPicker(true)}>Templates</button>
        <span className="sp" />
        {backend === "down" && <span className="rx-offline" title="Start rubixd (make demo). Runs are scripted previews until then.">backend offline · preview mode</span>}
        {backend === "up" && (
          conns.length ? (
            <select value={connId} onChange={(e) => setConnId(e.target.value)} aria-label="Connection">
              {conns.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          ) : <span className="rx-offline">no connection yet</span>
        )}
        {cost && <><span style={{ color: "var(--text-dim)" }}>est.</span><span className="rx-cost">{cost}</span></>}
        <button className="rx-btn plan" disabled={!canRun} onClick={() => run("plan")}>Plan</button>
        <button className="rx-btn apply" disabled={!canRun} onClick={() => run("apply")}>Apply</button>
        <button className="rx-btn destroy" disabled={!canRun} onClick={() => (backend === "up" ? setConfirm(true) : run("destroy"))}>Destroy</button>
        <button className="rx-ghost" onClick={() => toggleAssistant()} aria-pressed={assistantOpen}>Ask</button>
        <button className="rx-ghost" onClick={() => setSettings(true)} aria-label="Settings">⚙</button>
      </header>

      <div className="rx-body">
        <div className="rx-center">
          <main className="rx-canvas">
            <ReactFlowProvider>
              <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} onNodesChange={onNodesChange} key={diagram?.metadata.id}
                fitView fitViewOptions={{ padding: 0.12 }} nodesConnectable={false} proOptions={{ hideAttribution: true }}>
                <Background variant={BackgroundVariant.Dots} gap={22} size={1} color="var(--border)" />
                <Controls showInteractive={false} />
                <FitOnResize layoutKey={layoutKey} />
              </ReactFlow>
            </ReactFlowProvider>
          </main>
          {open && (minimized ? (
            <DockBar />
          ) : (
            <div className="rx-dockslot" style={{ height }}>
              <DockResizeHandle />
              <DeployDock target={conn ? { tenant: conn.tenant, scope: conn.scope } : undefined} estimatedMonthly={cost || undefined} onCancel={cancel} />
            </div>
          ))}
        </div>
        {assistantOpen && <AssistantPanel onOpenSettings={() => setSettings(true)} />}
      </div>

      {picker && <TemplatePicker onPick={pick} onClose={diagram ? () => setPicker(false) : undefined} />}
      {settings && <SettingsDialog onClose={() => setSettings(false)} />}
      {confirm && conn?.scope && (
        <ConfirmDestroy expected={conn.scope} onCancel={() => setConfirm(false)} onConfirm={() => { setConfirm(false); run("destroy", conn.scope) }} />
      )}
    </div>
  )
}
