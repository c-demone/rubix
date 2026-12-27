import { useCallback, useEffect, useMemo, useRef, type KeyboardEvent as ReactKeyboardEvent, type ReactNode } from "react"
import { useAssistant } from "../../state/assistant"
import { useDiagram, useSelectedResource } from "../../state/diagram"
import { useReview } from "../../state/review"
import { frontTab, TAB_ORDER, useRightPanel, type RightTab } from "../../state/rightPanel"
import { useSettings } from "../../state/settings"
import { AssistantPanel } from "../assistant/AssistantPanel"
import { RubixThinking } from "../brand/RubixThinking"
import { Inspector } from "../inspector/Inspector"
import { ReviewPanel } from "../review/ReviewPanel"
import "../panels.css"
import "./rightPanel.css"

const LABEL: Record<RightTab, string> = { inspector: "Inspector", review: "Review", assistant: "Assistant" }

/** Which tabs are open. The inspector needs a selected box; Review needs a diagram. */
function useOpenTabs(): Record<RightTab, boolean> {
  const selected = !!useSelectedResource()
  const inspector = useDiagram((s) => s.inspectorOpen && !!s.diagram) && selected
  const hasDiagram = useDiagram((s) => !!s.diagram)
  const review = useReview((s) => s.open) && hasDiagram
  const assistant = useSettings((s) => s.assistantOpen)
  return useMemo(() => ({ inspector, review, assistant }), [inspector, review, assistant])
}

/**
 * The one panel right of the canvas: Inspector, Review and Assistant as tabs.
 * Opening one brings it to the front and leaves the others open behind it.
 * Those stay mounted, so they keep their scroll position and half-typed text.
 */
export function RightPanel({ onOpenAssistantSettings }: { onOpenAssistantSettings: () => void }) {
  const open = useOpenTabs()
  const { recent, bring } = useRightPanel()
  const front = frontTab(recent, open)
  const thinking = useAssistant((s) => s.busy)
  const counts = useReview((s) => s.counts)
  const bar = useRef<HTMLDivElement>(null)

  const close = useCallback((tab: RightTab) => {
    if (tab === "inspector") useDiagram.getState().closeInspector()
    else if (tab === "review") useReview.getState().setOpen(false)
    else useSettings.getState().toggleAssistant(false)
  }, [])

  // Escape leaves a field first, then closes the tab in front. The Assistant stays: a
  // stray Escape shouldn't put a chat away.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || !front || document.querySelector("[aria-modal='true']")) return
      const t = e.target as HTMLElement
      if (t.matches("input,textarea,select")) { if (t.closest(".rx-right")) t.blur(); return }
      if (front !== "assistant") close(front)
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [front, close])

  if (!front) return null
  const tabs = TAB_ORDER.filter((t) => open[t])

  const onTabKey = (e: ReactKeyboardEvent, tab: RightTab) => {
    const i = tabs.indexOf(tab)
    const next = e.key === "ArrowRight" ? tabs[(i + 1) % tabs.length] : e.key === "ArrowLeft" ? tabs[(i + tabs.length - 1) % tabs.length]
      : e.key === "Home" ? tabs[0] : e.key === "End" ? tabs[tabs.length - 1] : undefined
    if (next) {
      e.preventDefault()
      bring(next)
      bar.current?.querySelector<HTMLElement>(`#rx-tab-${next}`)?.focus()
    } else if (e.key === "Delete" || e.key === "Backspace") {
      // Handled here, or the canvas would delete the selected box.
      e.preventDefault()
      e.stopPropagation()
      close(tab)
    }
  }
  const mark: Record<RightTab, ReactNode> = {
    inspector: null,
    review: counts.error ? <b className="n err" aria-label={`${counts.error} errors`}>{counts.error}</b>
      : counts.warning ? <b className="n warn" aria-label={`${counts.warning} warnings`}>{counts.warning}</b> : null,
    assistant: thinking ? <span className="busy" role="img" aria-label="thinking"><RubixThinking size={16} /></span> : null,
  }
  const body: Record<RightTab, ReactNode> = {
    inspector: <Inspector />,
    review: <ReviewPanel />,
    assistant: <AssistantPanel onOpenSettings={onOpenAssistantSettings} />,
  }

  return (
    <div className="rx-right">
      <div className="rx-right__tabs" role="tablist" aria-label="Side panel" ref={bar}>
        {tabs.map((t) => (
          <span key={t} role="presentation" className={"rx-right__tab" + (t === front ? " on" : "")}
            onAuxClick={(e) => { if (e.button === 1) close(t) }}>
            <button role="tab" id={`rx-tab-${t}`} aria-selected={t === front} aria-controls={`rx-panel-${t}`} tabIndex={t === front ? 0 : -1}
              onClick={() => bring(t)} onKeyDown={(e) => onTabKey(e, t)}>{LABEL[t]}{mark[t]}</button>
            <button className="x" onClick={() => close(t)} aria-label={`Close ${LABEL[t]}`} title={`Close ${LABEL[t]}`}>✕</button>
          </span>
        ))}
      </div>
      <div className="rx-right__body">
        {tabs.map((t) => (
          <div key={t} role="tabpanel" id={`rx-panel-${t}`} aria-labelledby={`rx-tab-${t}`} className="rx-right__page" inert={t !== front}>{body[t]}</div>
        ))}
      </div>
    </div>
  )
}
