import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { ReactFlowProvider, useReactFlow } from "@xyflow/react"
import { Canvas, FIT } from "./components/canvas/Canvas"
import { ContextMenu, type MenuAt } from "./components/canvas/ContextMenu"
import { Toolbox } from "./components/toolbox/Toolbox"
import { DeploymentsPage } from "./pages/DeploymentsPage"
import { ConfirmDestroy } from "./components/deploy/ConfirmDestroy"
import { ConfirmDeletes } from "./components/deploy/ConfirmDeletes"
import { RiskDialog } from "./components/deploy/RiskDialog"
import { DeployDock } from "./components/deploy/DeployDock"
import { DockBar } from "./components/deploy/DockBar"
import { DockResizeHandle } from "./components/deploy/DockResizeHandle"
import { SettingsDialog, type SettingsTab } from "./components/settings/SettingsDialog"
import { EngineNotice } from "./components/settings/EngineNotice"
import { TemplatePicker } from "./components/templates/TemplatePicker"
import { startAgents } from "./state/agents"
import { pruneOldChats, useAssistant } from "./state/assistant"
import { ExportDialog } from "./components/files/ExportDialog"
import { DesignDocDialog } from "./components/files/DesignDocDialog"
import { UpdateBanner } from "./components/UpdateBanner"
import { FileToast, RecoveryDialog, SaveTemplateDialog, UnsavedDialog } from "./components/files/FileDialogs"
import { getStore, hasNativeMenu } from "./lib/store"
import { FileMenu } from "./components/files/FileMenu"
import { OpeningOverlay } from "./components/files/OpeningOverlay"
import { useDocument } from "./state/document"
import { menuAction } from "./lib/menuActions"
import { ViewMenu } from "./components/canvas/ViewMenu"
import { ReviewBadge } from "./components/review/ReviewBadge"
import { CostBadge } from "./components/cost/CostBadge"
import { useCost } from "./state/cost"
import { formatAmount } from "./lib/money"
import { RightPanel } from "./components/shell/RightPanel"
import { usePreflight } from "./state/preflight"
import { useReview } from "./state/review"
import { NavRail, type PageId } from "./components/shell/NavRail"
import { ThemeToggle } from "./components/shell/ThemeToggle"
import { CostsPage } from "./pages/CostsPage"
import { TargetPicker } from "./components/connections/TargetPicker"
import { EnvironmentBadge } from "./components/connections/EnvironmentBadge"
import { DevCopyBar } from "./components/files/PromoteDialog"
import { environmentOf } from "./lib/target"
import { budgetFindings, budgetStatus } from "./lib/budget"
import { stateFindings } from "./lib/stateFindings"
import { useTargetPicker } from "./state/target"
import { ConnectionsPage } from "./pages/ConnectionsPage"
import { getBackend, getStatus, type Finding } from "./lib/api"
import { findingKey, stopping } from "./lib/risk"
import { useMoney } from "./lib/money"
import type { Action } from "./lib/events"
import { cancelCurrent, runAction } from "./lib/runner"
import { useEditKeys } from "./lib/useEditKeys"
import { playMockRun } from "./dev/mockRun"
import { useDeploy } from "./state/deploy"
import { useDiagram, useUndoLabels } from "./state/diagram"
import { useConnections, useDiagramConnection } from "./state/connections"
import { useSchema } from "./state/schema"
import { useToolbox } from "./state/toolbox"
import { useSettings } from "./state/settings"
import { Modal } from "./components/shell/Modal"
import { nudge } from "./lib/nudge"

/** Shortcut prefix for tooltips: ⌘ on macOS, Ctrl+ elsewhere. */
const MOD = /darwin|mac/i.test(window.rubix?.platform ?? navigator.platform) ? "⌘" : "Ctrl+"

/** Zooms to a box when the Review panel asks for it. */
function FocusOnRequest() {
  const { fitView } = useReactFlow()
  const focus = useReview((s) => s.focus)
  useEffect(() => {
    if (focus) void fitView({ nodes: [{ id: focus.id }], padding: "22%", maxZoom: 1.2, duration: 400 })
  }, [focus, fitView])
  return null
}

/** Re-fits the diagram whenever the layout around the canvas changes. */
function FitOnResize({ layoutKey }: { layoutKey: string }) {
  const { fitView } = useReactFlow()
  useEffect(() => {
    const t = setTimeout(() => fitView({ ...FIT, duration: 300 }), 60)
    return () => clearTimeout(t)
  }, [layoutKey, fitView])
  return null
}

/**
 * When the side panel takes some of the canvas, or a box is added out of
 * sight, slides it just enough to show the selected box. The zoom and
 * everything else stay as they were.
 */
function KeepSelectedInView() {
  const { getInternalNode, getViewport, setViewport } = useReactFlow()
  useEffect(() => {
    const canvas = document.querySelector<HTMLElement>(".rx-canvas .react-flow")
    if (!canvas) return
    const slide = () => {
      const chosen = useDiagram.getState().nodes.filter((n) => n.selected)
      const node = chosen.length === 1 ? getInternalNode(chosen[0].id) : undefined
      if (!node) return
      const { x, y, zoom } = getViewport()
      const left = node.internals.positionAbsolute.x * zoom + x, top = node.internals.positionAbsolute.y * zoom + y
      const by = nudge(left, left + (node.measured.width ?? 0) * zoom, canvas.clientWidth)
      const down = nudge(top, top + (node.measured.height ?? 0) * zoom, canvas.clientHeight)
      if (by || down) void setViewport({ x: x + by, y: y + down, zoom }, { duration: 200 })
    }
    let before = canvas.clientWidth
    const watch = new ResizeObserver(() => {
      const width = canvas.clientWidth, narrower = width < before
      before = width
      if (narrower) slide()
    })
    watch.observe(canvas)
    // A box added by a click can land outside the view: wait for it to be measured, then show it.
    let timer = 0
    const stop = useDiagram.subscribe((s, was) => {
      if (s.diagram?.metadata.id !== was.diagram?.metadata.id || (s.diagram?.resources.length ?? 0) <= (was.diagram?.resources.length ?? 0)) return
      clearTimeout(timer)
      timer = window.setTimeout(slide, 120)
    })
    return () => { watch.disconnect(); stop(); clearTimeout(timer) }
  }, [getInternalNode, getViewport, setViewport])
  return null
}

export default function App() {
  const stopMock = useRef<() => void>(() => {})
  const { open, active, minimized, height } = useDeploy()
  const { diagram, undo, redo } = useDiagram()
  usePreflight()
  const { open: toolboxOpen, toggle: toggleToolbox, hint } = useToolbox()
  const undoLabels = useUndoLabels()
  const { toggleAssistant, theme } = useSettings()
  const money = useMoney()
  const [page, setPage] = useState<PageId>("design")

  useEffect(() => { document.documentElement.dataset.theme = theme }, [theme])

  const [backend, setBackend] = useState<"checking" | "up" | "down">("checking")
  const doc = useDocument()
  const picker = doc.pickerOpen
  /** Template estimate in USD; shown in the currency from Settings. */
  const costUsd = doc.costUsd
  const dirty = useDiagram((s) => s.dirty)
  const [settings, setSettingsOpen] = useState<SettingsTab | false>(false)
  const setSettings = (open: boolean, tab: SettingsTab = "general") => setSettingsOpen(open ? tab : false)
  // Destroy runs a preview first; when it has listed what would go, ask,
  // once per preview run.
  const destroyList = useDeploy((s) => (s.action === "destroy_preview" && s.ended && !s.error ? s.destroyList : undefined))
  const previewRun = useDeploy((s) => s.startedAt)
  const [answered, setAnswered] = useState<number | undefined>()
  const confirm = !!destroyList && answered !== previewRun
  const closeConfirm = () => setAnswered(previewRun)
  // A deploy that deletes or replaces stops and lists them: ask, once per run.
  const deleteList = useDeploy((s) => (s.action === "apply" && s.ended ? s.deleteList : undefined))
  const confirmDeletes = !!deleteList && answered !== previewRun

  useEffect(() => {
    getBackend()
      .then(async (b) => {
        await getStatus(b)
        void useSchema.getState().load()
        // Loads connections and gives each one an SSH key (from ~/.ssh) if it has none.
        await useConnections.getState().refresh()
        setBackend("up")
      })
      .catch(() => setBackend("down"))
  }, [])

  const conn = useDiagramConnection()
  // Show the real status of the diagram's connection in the top bar.
  const connId = conn?.id
  useEffect(() => {
    if (connId && backend === "up" && !useConnections.getState().status[connId]) void useConnections.getState().test(connId)
  }, [connId, backend])
  // Re-check the diagram after every change; the inspector shows the results.
  useEffect(() => { if (diagram && backend === "up") useSchema.getState().validate(diagram) }, [diagram, backend])
  // Re-price it too (debounced; prices come from Azure's list, cached by rubixd).
  const currency = useSettings((s) => s.currency)
  const estimate = useCost((s) => s.estimate)
  // Budget findings come from the estimate, here rather than from rubixd.
  const budget = diagram?.metadata.budget
  const metadata = useDiagram((s) => s.diagram?.metadata)
  const prodSharedState = useSettings((s) => s.prodSharedState)
  // Findings worked out in the app: the budget's, and production on local state.
  useEffect(() => { useReview.getState().setBudget([...budgetFindings(budget, estimate), ...stateFindings(metadata, prodSharedState)]) }, [budget, estimate, metadata, prodSharedState])
  // Errors in Review the person may deploy with anyway: asked about, then remembered until they start another run.
  const [risk, setRisk] = useState<{ action: "plan" | "apply"; errors: Finding[] } | null>(null)
  const accepted = useRef<string[]>([])
  const start = (a: Action) => { accepted.current = []; run(a) }
  const [overBudget, setOverBudget] = useState<string | null>(null)
  useEffect(() => { if (diagram && backend === "up") useCost.getState().update(diagram, currency) }, [diagram, backend, currency])
  const addrs = useMemo(() => (diagram?.resources ?? []).map((r) => ({ id: r.id, addr: `${r.type}.${r.id}` })), [diagram])

  // Recent files, user templates and any unsaved work from last time.
  useEffect(() => { void useDocument.getState().init() }, [])
  // Window title, the macOS "edited" dot and the close guard follow the document.
  useEffect(() => { getStore().setDocument({ name: doc.name, dirty, ref: doc.ref }) }, [doc.name, dirty, doc.ref])
  // Unsaved work is copied to the recovery file every few seconds.
  useEffect(() => {
    const t = setInterval(() => void useDocument.getState().autosave(), 5000)
    return () => clearInterval(t)
  }, [])
  // Share the open diagram with connected agents and watch for their proposals.
  useEffect(() => startAgents(), [])
  // File and Edit menu (desktop app).
  useEffect(() => {
    const off = window.rubix?.onMenu?.((a) => menuAction(a))
    window.rubix?.ready?.() // now files double-clicked in Finder/Explorer can be opened
    return off
  }, [])

  function run(a: Action, confirmText?: string, expect?: string[], release?: string[]) {
    // Errors would fail the compile anyway; show them instead of starting a run.
    if (a === "plan" || a === "apply") {
      const stop = stopping(useReview.getState().findings, accepted.current, production)
      if (stop.kind === "ask") return setRisk({ action: a, errors: stop.errors })
      if (stop.kind === "fix") {
        const n = stop.errors.length
        useReview.getState().setOpen(true, `Fix the ${n === 1 ? "error" : `${n} errors`} below before ${a === "plan" ? "Plan" : "Deploy"}. Destroy still works.`)
        return
      }
    }
    // Over budget: Deploy asks first (a confirmed rerun passes "budget-ok").
    const st = budgetStatus(diagram?.metadata.budget, estimate)
    if (a === "apply" && st?.level === "over" && confirmText !== "budget-ok" && !expect && estimate) {
      setOverBudget(`The estimate is ${formatAmount(estimate.monthly, estimate.currency)} a month, ${st.pct}% of this diagram's budget (${formatAmount(st.budget, estimate.currency)}).`)
      return
    }
    if (confirmText === "budget-ok") confirmText = undefined
    // A real run needs to know where it deploys: ask first.
    if (backend === "up" && !diagram?.metadata.target?.scope) {
      useTargetPicker.getState().show("Choose the subscription this diagram deploys to.")
      return
    }
    stopMock.current()
    if (backend === "up" && conn) void runAction(a, conn, confirmText, expect, release, accepted.current)
    else stopMock.current = playMockRun(a, addrs) // no backend: scripted preview
  }
  const cancel = () => {
    stopMock.current()
    void cancelCurrent()
    useDeploy.setState({ active: false, ended: true, error: "cancelled" })
  }

  // With rubixd up, a run needs a connection in the diagram's tenant (a
  // diagram with no target yet opens the picker instead).
  const canRun = !!diagram && !active && (backend === "down" || !!conn || !diagram.metadata.target?.scope)
  const production = environmentOf(diagram, conn).env === "production"
  const [menu, setMenu] = useState<MenuAt | null>(null)
  const closeMenu = useCallback(() => setMenu(null), [])
  /** Keyboard route to the menu: open it at the selected box. */
  const menuFor = useCallback((id: string) => {
    const el = document.querySelector(`.react-flow__node[data-id="${CSS.escape(id)}"]`)
    const r = el?.getBoundingClientRect()
    if (r) setMenu({ id, x: r.left + 24, y: r.top + 24 })
  }, [])
  useEditKeys(page === "design" && !picker && !settings && !confirm && !confirmDeletes && !menu, menuFor)
  // Refit the diagram when the space around the canvas changes: dock, toolbox.
  const layoutKey = `${!open ? "none" : minimized ? "bar" : height}:${toolboxOpen ? "tb" : ""}`
  // A new diagram starts with the Review panel closed.
  const diagramId = diagram?.metadata.id
  useEffect(() => { useReview.getState().setOpen(false) }, [diagramId])
  // The Assistant picks up this diagram's last chat, and old chats are removed as their days run out.
  useEffect(() => { if (backend === "up") void useAssistant.getState().openDiagram(diagramId) }, [diagramId, backend])
  useEffect(() => {
    if (backend !== "up") return
    const prune = () => void pruneOldChats().catch(() => {}) // tried again within the hour
    prune()
    const t = setInterval(prune, 3_600_000)
    return () => clearInterval(t)
  }, [backend])

  function navigate(id: PageId) {
    if (id === "templates") return doc.setPicker(true)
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
          {!hasNativeMenu() && <FileMenu />}
          {page === "connections" ? <span className="rx-crumbs"><b>Connections</b></span> : (
            <>
              <span className="rx-crumbs" title={diagram ? doc.name : undefined}><span className="rx-crumbs__where">{page === "costs" ? "Costs" : "Diagrams"} <span aria-hidden>›</span> </span><b>{diagram ? doc.name : "no diagram"}</b>{dirty && diagram && <i className="rx-dirty" title="Unsaved changes" aria-label="unsaved changes" />}</span>
              <span className="rx-chip" style={{ ["--c" as string]: "var(--azure-text)" }}>{diagram?.metadata.provider ?? "azure"}</span>
              <EnvironmentBadge />
              <DevCopyBar />
            </>
          )}
          <span className="sp" />
          {backend === "down" && <span className="rx-status warn" title="Start rubixd (make demo). Runs are scripted previews until then."><i />backend offline · preview mode</span>}
          {backend === "up" && <TargetPicker onManage={() => navigate("connections")} />}
          {page === "design" && (
            <>
              <button className={"rx-iconbtn rx-addbtn" + (toolboxOpen ? " on" : "")} onClick={toggleToolbox}
                aria-label="Add resource" aria-pressed={toolboxOpen} title={`Add resource (${MOD}K)`}>
                <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden><path d="M12 5v14M5 12h14" /></svg>
              </button>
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
              <ViewMenu />
              <ReviewBadge />
              <CostBadge fallbackUsd={costUsd} />
              <button className="rx-btn plan" disabled={!canRun} onClick={() => start("plan")}>Plan</button>
              <button className="rx-btn apply" disabled={!canRun} onClick={() => start("apply")}>Deploy</button>
              <button className="rx-btn destroy" disabled={!canRun || production} onClick={() => run(backend === "up" ? "destroy_preview" : "destroy")}
                title={production ? "Production can't be destroyed. Take it out of production (the environment next to its name) and deploy first." : undefined}>Destroy</button>
            </>
          )}
          <ThemeToggle />
        </header>

        <div className="rx-view">
          {page === "design" && (
            <div className="rx-body">
              <Toolbox />
              <div className="rx-center">
                <main className="rx-canvas glass">
                  {hint && <div className="rx-hint" role="status">{hint}</div>}
                  <EngineNotice onOpenSettings={() => setSettings(true, "engine")} />
                  <ReactFlowProvider>
                    <Canvas onMenu={setMenu} onCloseMenu={closeMenu}>
                      <FitOnResize layoutKey={layoutKey} />
                      <FocusOnRequest />
                      <KeepSelectedInView />
                    </Canvas>
                  </ReactFlowProvider>
                </main>
                {open && (minimized ? (
                  <DockBar />
                ) : (
                  <div className="rx-dockslot" style={{ height }}>
                    <DockResizeHandle />
                    <DeployDock target={diagram?.metadata.target} onRetry={() => start("apply")} estimatedMonthly={estimate ? formatAmount(estimate.monthly, estimate.currency) : costUsd !== undefined ? money(costUsd) : undefined} onCancel={cancel} />
                  </div>
                ))}
              </div>
              <RightPanel onOpenAssistantSettings={() => setSettings(true, "assistant")} />
            </div>
          )}
          {page === "costs" && <CostsPage onShow={() => navigate("design")} />}
          {page === "deployments" && <DeploymentsPage diagramId={diagram?.metadata.id} diagramName={diagram?.metadata.name} />}
          {page === "connections" && <ConnectionsPage />}
        </div>
      </div>

      {menu && <ContextMenu at={menu} onClose={closeMenu} />}
      {picker && <TemplatePicker canClose={!!diagram} />}
      <SaveTemplateDialog />
      <ExportDialog />
      <DesignDocDialog />
      <UpdateBanner />
      <UnsavedDialog />
      <RecoveryDialog />
      <FileToast />
      <OpeningOverlay />
      {settings && <SettingsDialog initialTab={settings} onClose={() => setSettings(false)} onOpenConnections={() => { setSettings(false); setPage("connections") }} />}
      {confirm && diagram && destroyList && (
        <ConfirmDestroy name={diagram.metadata.name} items={destroyList}
          boxName={(id) => diagram.resources.find((r) => r.id === id)?.name}
          onCancel={closeConfirm}
          onConfirm={() => { closeConfirm(); run("destroy", diagram.metadata.name, destroyList.map((i) => i.addr)) }} />
      )}
      {risk && (
        <RiskDialog action={risk.action} errors={risk.errors} onClose={() => setRisk(null)}
          onReview={() => { setRisk(null); useReview.getState().setOpen(true) }}
          onAccept={() => { accepted.current = risk.errors.map(findingKey); setRisk(null); run(risk.action) }} />
      )}
      {overBudget && (
        <Modal role="alertdialog" aria-label="Over budget" onClose={() => setOverBudget(null)}>
          <div className="rx-modal__card rx-confirm">
            <header><h2>Deploy over budget?</h2></header>
            <p>{overBudget}</p>
            <footer>
              <button className="rx-btn" autoFocus onClick={() => setOverBudget(null)}>Cancel</button>
              <button className="rx-btn apply" onClick={() => { setOverBudget(null); run("apply", "budget-ok") }}>Deploy anyway</button>
            </footer>
          </div>
        </Modal>
      )}
      {confirmDeletes && diagram && deleteList && (
        <ConfirmDeletes items={deleteList} production={production} name={diagram.metadata.name}
          boxName={(id) => diagram.resources.find((r) => r.id === id)?.name}
          onCancel={closeConfirm}
          onConfirm={(release) => { closeConfirm(); run("apply", production ? diagram.metadata.name : undefined, deleteList.map((i) => i.addr), release) }} />
      )}
    </div>
  )
}
