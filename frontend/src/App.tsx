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
import { ComingSoon } from "./components/shell/ComingSoon"
import { NavRail, type PageId } from "./components/shell/NavRail"
import { ThemeToggle } from "./components/shell/ThemeToggle"
import { CostsPage } from "./pages/CostsPage"
import { getBackend, getDefaultSshKey, getStatus, listConnections, type Connection, type TemplateInfo } from "./lib/api"
import { useMoney } from "./lib/money"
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
    const t = setTimeout(() => fitView({ padding: 0.16, duration: 300 }), 60)
    return () => clearTimeout(t)
  }, [layoutKey, fitView])
  return null
}

export default function App() {
  const stopMock = useRef<() => void>(() => {})
  const { open, active, minimized, height } = useDeploy()
  const { nodes, edges, diagram, load, onNodesChange } = useDiagram()
  const { assistantOpen, toggleAssistant, theme } = useSettings()
  const money = useMoney()
  const [page, setPage] = useState<PageId>("design")

  useEffect(() => { document.documentElement.dataset.theme = theme }, [theme])

  const [backend, setBackend] = useState<"checking" | "up" | "down">("checking")
  const [conns, setConns] = useState<Connection[]>([])
  const [connId, setConnId] = useState("")
  /** Template estimate in USD; shown in the currency from Settings. */
  const [costUsd, setCostUsd] = useState<number>()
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
        // First run: prefill the SSH key from ~/.ssh so a real deploy just works.
        if (!useSettings.getState().sshPublicKey) {
          getDefaultSshKey(b).then(({ key }) => useSettings.getState().setSshPublicKey(key)).catch(() => {})
        }
      })
      .catch(() => setBackend("down"))
  }, [])

  const conn = conns.find((c) => c.id === connId)
  const addrs = useMemo(() => (diagram?.resources ?? []).map((r) => ({ id: r.id, addr: `${r.type}.${r.id}` })), [diagram])

  function pick(t: TemplateInfo) {
    load(t.diagram)
    setCostUsd(t.approx_monthly_usd || undefined)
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

  function navigate(id: PageId) {
    if (id === "templates") return setPicker(true)
    if (id === "settings") return setSettings(true)
    if (id === "assistant") { setPage("design"); return toggleAssistant(true) }
    setPage(id)
  }
  const railActive: PageId = picker ? "templates" : settings ? "settings" : page

  return (
    <div className="rx-app">
      <NavRail active={railActive} busy={active} onSelect={navigate} />

      <div className="rx-main">
        <header className="rx-top glass">
          <span className="rx-crumbs">{page === "costs" ? "Costs" : "Diagrams"} <span aria-hidden>›</span> <b>{diagram?.metadata.name ?? "no diagram"}</b></span>
          <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-text)" }}>{diagram?.metadata.provider ?? "azure"}</span>
          <span className="sp" />
          {backend === "down" && <span className="rx-status warn" title="Start rubixd (make demo). Runs are scripted previews until then."><i />backend offline · preview mode</span>}
          {backend === "up" && (
            conns.length ? (
              <label className="rx-status"><i />
                <select value={connId} onChange={(e) => setConnId(e.target.value)} aria-label="Connection">
                  {conns.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
                </select>
              </label>
            ) : <span className="rx-status warn"><i />no connection yet</span>
          )}
          {page === "design" && (
            <>
              {costUsd !== undefined && <span className="rx-cost" title="Estimated monthly cost">{money(costUsd)}<small>/mo est.</small></span>}
              <button className="rx-btn plan" disabled={!canRun} onClick={() => run("plan")}>Plan</button>
              <button className="rx-btn apply" disabled={!canRun} onClick={() => run("apply")}>Deploy</button>
              <button className="rx-btn destroy" disabled={!canRun} onClick={() => (backend === "up" ? setConfirm(true) : run("destroy"))}>Destroy</button>
            </>
          )}
          <ThemeToggle />
        </header>

        <div className="rx-view">
          {page === "design" && (
            <div className="rx-body">
              <div className="rx-center">
                <main className="rx-canvas glass">
                  <ReactFlowProvider>
                    <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} onNodesChange={onNodesChange} key={diagram?.metadata.id}
                      fitView fitViewOptions={{ padding: 0.16 }} nodesConnectable={false} proOptions={{ hideAttribution: true }}>
                      <Background variant={BackgroundVariant.Dots} gap={22} size={1} color="var(--glass-border-hi)" />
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
                    <DeployDock target={conn ? { tenant: conn.tenant, scope: conn.scope } : undefined} estimatedMonthly={costUsd !== undefined ? money(costUsd) : undefined} onCancel={cancel} />
                  </div>
                ))}
              </div>
              {assistantOpen && <AssistantPanel onOpenSettings={() => setSettings(true)} />}
            </div>
          )}
          {page === "costs" && <CostsPage diagramName={diagram?.metadata.name} />}
          {page === "deployments" && (
            <ComingSoon title="Deployments" text="Every plan, apply and destroy as a board (planned, applying, live, failed), with logs and the Terraform diff for each run." />
          )}
          {page === "connections" && (
            <ComingSoon title="Connections" text="Sign in to Azure in the app, pick tenants and subscriptions, and choose which one each diagram deploys to. AWS and GCP plug in the same way." />
          )}
        </div>
      </div>

      {picker && <TemplatePicker onPick={pick} onClose={diagram ? () => setPicker(false) : undefined} />}
      {settings && <SettingsDialog onClose={() => setSettings(false)} />}
      {confirm && conn?.scope && (
        <ConfirmDestroy expected={conn.scope} onCancel={() => setConfirm(false)} onConfirm={() => { setConfirm(false); run("destroy", conn.scope) }} />
      )}
    </div>
  )
}
