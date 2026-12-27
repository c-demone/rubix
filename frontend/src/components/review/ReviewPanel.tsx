import type { Finding, Severity } from "../../lib/api"
import { explainMessage } from "../../lib/assistant"
import { applyFix } from "../../lib/fix"
import { pillarName, reviewMarkdown } from "../../lib/reviewReport"
import { slug } from "../../lib/diagramFile"
import { useAssistant } from "../../state/assistant"
import { useDiagram } from "../../state/diagram"
import { useEngine } from "../../state/engine"
import { useReview } from "../../state/review"
import { useSettings } from "../../state/settings"
import "./review.css"

const plural = (n: number, w: string) => `${n} ${w}${n === 1 ? "" : "s"}`

const SECTIONS: { sev: Severity; title: string }[] = [
  { sev: "error", title: "Errors" },
  { sev: "warning", title: "Warnings" },
  { sev: "info", title: "Information" },
]

/**
 * Review (a tab of the right-hand panel): every finding, grouped by
 * severity and Well-Architected pillar. Click a finding to zoom to its box;
 * Fix applies the suggested change as one undoable edit.
 */
export function ReviewPanel() {
  const { findings, counts, notice, focusOn } = useReview()
  const { diagram, select, edit, openInspector } = useDiagram()
  const toggleAssistant = useSettings((s) => s.toggleAssistant)
  const hasModel = useSettings((s) => s.llm.provider !== "none")
  const demo = useEngine((s) => !!s.status?.demo)
  const assistantReady = hasModel || demo
  const sendToAssistant = useAssistant((s) => s.send)
  const assistantBusy = useAssistant((s) => s.busy)

  if (!diagram) return null
  const name = (id?: string) => (id ? diagram.resources.find((r) => r.id === id)?.name ?? id : undefined)

  const show = (f: Finding) => {
    if (!f.resource) return
    select(f.resource)
    focusOn(f.resource)
  }
  const openInInspector = (f: Finding) => {
    if (!f.resource) return
    select(f.resource)
    openInspector()
    focusOn(f.resource)
  }
  const fix = (f: Finding) => f.fix && edit(f.fix.label, (d) => applyFix(d, f.fix!))
  // Opens the Assistant with the finding; without a model set up, the panel offers setup.
  const explain = (f: Finding) => {
    toggleAssistant(true)
    if (assistantReady) void sendToAssistant(explainMessage(f, name(f.resource)))
  }

  const exportReport = () => {
    const md = reviewMarkdown(diagram, findings ?? [])
    const a = document.createElement("a")
    a.href = URL.createObjectURL(new Blob([md], { type: "text/markdown" }))
    a.download = `${slug(diagram.metadata.name)}-review.md`
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }

  return (
    <aside className="rx-insp rx-review" aria-label="Review">
      <header>
        <span className="dim">{findings === null ? "waiting for rubixd" : `${plural(counts.error, "error")} · ${plural(counts.warning, "warning")} · ${counts.info} info`}</span>
        <span className="sp" />
        <button className="rx-btn small" onClick={exportReport} disabled={findings === null} title="Save this review as Markdown">Export</button>
      </header>
      <div className="rx-insp__body">
        {notice && <p className="rx-review__notice" role="alert">{notice}</p>}
        {findings === null && <p className="dim">Review runs in rubixd. Start it (make demo) to check this diagram.</p>}
        {findings?.length === 0 && (
          <div className="rx-review__clean"><span className="rx-pill ok"><i />No problems found</span>
            <p className="dim">Every check passes. Review runs again after each change.</p></div>
        )}
        {SECTIONS.map(({ sev, title }) => {
          const list = (findings ?? []).filter((f) => f.severity === sev)
          if (!list.length) return null
          const pillars = [...new Set(list.map((f) => pillarName(f.pillar)))]
          return (
            <section key={sev} className={`rx-review__sev ${sev}`}>
              <h3>{title} <span>{list.length}</span></h3>
              {pillars.map((p) => (
                <div key={p}>
                  {pillars.length > 1 && <h4>{p}</h4>}
                  <ul>
                    {list.filter((f) => pillarName(f.pillar) === p).map((f, i) => (
                      <li key={`${f.rule}:${f.resource}:${f.edge}:${f.field}:${i}`}>
                        <button className="rx-review__item" onClick={() => show(f)} disabled={!f.resource}
                          title={f.resource ? "Show on the canvas" : undefined}>
                          <i className={`dot ${sev}`} aria-hidden />
                          <span className="msg">
                            {f.resource && !f.message.startsWith(name(f.resource) ?? "") && <b>{name(f.resource)}</b>}
                            {f.message}
                          </span>
                        </button>
                        {f.hint && <p className="hint">{f.hint}</p>}
                        {f.path && f.path.length > 0 && (
                          <ol className="rx-review__path" aria-label="Network path">
                            {f.path.map((h, j) => <li key={j}><b>{h.name}</b>{h.note && <small>{h.note}</small>}</li>)}
                          </ol>
                        )}
                        <div className="meta">
                          <code>{f.rule}</code><span>{f.source}</span>
                          <span className="sp" />
                          <button className="link" onClick={() => explain(f)} disabled={assistantBusy} title="Ask the Assistant what this means for your design and how to fix it">Explain</button>
                          {f.resource && <button className="link" onClick={() => openInInspector(f)}>Edit</button>}
                          {f.fix && <button className="rx-btn small" onClick={() => fix(f)} title={f.fix.label}>Fix</button>}
                        </div>
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </section>
          )
        })}
      </div>
    </aside>
  )
}
