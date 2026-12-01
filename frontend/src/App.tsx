import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { Background, BackgroundVariant, Controls, ReactFlow, ReactFlowProvider, useReactFlow } from "@xyflow/react"
import { ContextMenu, type MenuAt } from "./components/canvas/ContextMenu"
import { nodeTypes } from "./components/canvas/nodeTypes"
import { AssistantPanel } from "./components/assistant/AssistantPanel"
import { ConfirmDestroy } from "./components/deploy/ConfirmDestroy"
import { DeployDock } from "./components/deploy/DeployDock"
import { DockBar } from "./components/deploy/DockBar"
import { DockResizeHandle } from "./components/deploy/DockResizeHandle"
import { SettingsDialog } from "./components/settings/SettingsDialog"
import { TemplatePicker } from "./components/templates/TemplatePicker"
import { Inspector } from "./components/inspector/Inspector"
import { ComingSoon } from "./components/shell/ComingSoon"
import { NavRail, type PageId } from "./components/shell/NavRail"
import { ThemeToggle } from "./components/shell/ThemeToggle"
import { CostsPage } from "./pages/CostsPage"
import { ConnectionPicker } from "./components/connections/ConnectionPicker"
import { ConnectionsPage } from "./pages/ConnectionsPage"
import { getBackend, getStatus, type TemplateInfo } from "./lib/api"
import { useMoney } from "./lib/money"
import type { Action } from "./lib/events"
import { cancelCurrent, runAction } from "./lib/runner"
import { useEditKeys } from "./lib/useEditKeys"
import { playMockRun } from "./dev/mockRun"
import { useDeploy } from "./state/deploy"
import { useDiagram, useUndoLabels } from "./state/diagram"
import { useConnections, useSelectedConnection } from "./state/connections"
import { useSchema } from "./state/schema"
import { useSettings } from "./state/settings"

/** Shortcut prefix for tooltips: ⌘ on macOS, Ctrl+ elsewhere. */
const MOD = /darwin|mac/i.test(window.rubix?.platform ?? navigator.platform) ? "⌘" : "Ctrl+"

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
  const { nodes, edges, diagram, load, onNodesChange, undo, redo, select } = useDiagram()
  const undoLabels = useUndoLabels()
  const { assistantOpen, toggleAssistant, theme } = useSettings()
  const money = useMoney()
  const [page, setPage] = useState<PageId>("design")

  useEffect(() => { document.documentElement.dataset.theme = theme }, [theme])

  const [backend, setBackend] = useState<"checking" | "up" | "down">("checking")
  /** Template estimate in USD; shown in the currency from Settings. */
  const [costUsd, setCostUsd] = useState<number>()
  const [picker, setPicker] = useState(true)
  const [settings, setSettings] = useState(false)
  const [confirm, setConfirm] = useState(false)

  useEffect(() => {
    getBackend()
      .then(async (b) => {
        await getStatus(b)
        void useSchema.getState().load()
        // Loads connections and gives each one an SSH key (from ~/.ssh) if it has none.
        await useConnections.getState().refresh()
        setBackend("up")
        // Show the real status of the selected connection in the top bar right away.
        const sel = useConnections.getState().selected
        if (sel) void useConnections.getState().test(sel)
      })
      .catch(() => setBackend("down"))
  }, [])

  const conn = useSelectedConnection()
  // Re-check the diagram after every change; the inspector shows the results.
  useEffect(() => { if (diagram && backend === "up") useSchema.getState().validate(diagram) }, [diagram, backend])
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
  const [menu, setMenu] = useState<MenuAt | null>(null)
  const closeMenu = useCallback(() => setMenu(null), [])
  /** Keyboard route to the menu: open it at the selected box. */
  const menuFor = useCallback((id: string) => {
    const el = document.querySelector(`.react-flow__node[data-id="${CSS.escape(id)}"]`)
    const r = el?.getBoundingClientRect()
    if (r) setMenu({ id, x: r.left + 24, y: r.top + 24 })
  }, [])
  useEditKeys(page === "design" && !picker && !settings && !confirm && !menu, menuFor)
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
          {page === "connections" ? <span className="rx-crumbs"><b>Connections</b></span> : (
            <>
              <span className="rx-crumbs">{page === "costs" ? "Costs" : "Diagrams"} <span aria-hidden>›</span> <b>{diagram?.metadata.name ?? "no diagram"}</b></span>
              <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-text)" }}>{diagram?.metadata.provider ?? "azure"}</span>
            </>
          )}
          <span className="sp" />
          {backend === "down" && <span className="rx-status warn" title="Start rubixd (make demo). Runs are scripted previews until then."><i />backend offline · preview mode</span>}
          {backend === "up" && <ConnectionPicker onManage={() => navigate("connections")} />}
          {page === "design" && (
            <>
              <span className="rx-undo">
                <button className="rx-iconbtn" disabled={!undoLabels.undo} onClick={undo}
                  aria-label={undoLabels.undo ? `Undo ${undoLabels.undo}` : "Undo"} title={undoLabels.undo ? `Undo ${undoLabels.undo} (${MOD}Z)` : "Nothing to undo"}>
                  <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M9 14L4 9l5-5M4 9h10a6 6 0 0 1 0 12h-3" /></svg>
                </button>
                <button className="rx-iconbtn" disabled={!undoLabels.redo} onClick={redo}
                  aria-label={undoLabels.redo ? `Redo ${undoLabels.redo}` : "Redo"} title={undoLabels.redo ? `Redo ${undoLabels.redo} (${MOD}⇧Z)` : "Nothing to redo"}>
                  <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M15 14l5-5-5-5M20 9H10a6 6 0 0 0 0 12h3" /></svg>
                </button>
              </span>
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
                      fitView fitViewOptions={{ padding: 0.16 }} nodesConnectable={false} proOptions={{ hideAttribution: true }}
                      onNodeDoubleClick={(_, n) => select(n.id)} deleteKeyCode={null}
                      onNodeContextMenu={(e, n) => { e.preventDefault(); select(n.id); setMenu({ id: n.id, x: e.clientX, y: e.clientY }) }}
                      onPaneContextMenu={(e) => e.preventDefault()} onMoveStart={closeMenu}>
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
              <Inspector />
              {assistantOpen && <AssistantPanel onOpenSettings={() => setSettings(true)} />}
            </div>
          )}
          {page === "costs" && <CostsPage diagramName={diagram?.metadata.name} />}
          {page === "deployments" && (
            <ComingSoon title="Deployments" text="Every plan, apply and destroy as a board (planned, applying, live, failed), with logs and the Terraform diff for each run." />
          )}
          {page === "connections" && <ConnectionsPage />}
        </div>
      </div>

      {menu && <ContextMenu at={menu} onClose={closeMenu} />}
      {picker && <TemplatePicker onPick={pick} onClose={diagram ? () => setPicker(false) : undefined} />}
      {settings && <SettingsDialog onClose={() => setSettings(false)} onOpenConnections={() => { setSettings(false); setPage("connections") }} />}
      {confirm && conn?.scope && (
        <ConfirmDestroy expected={conn.scope} onCancel={() => setConfirm(false)} onConfirm={() => { setConfirm(false); run("destroy", conn.scope) }} />
      )}
    </div>
  )
}
