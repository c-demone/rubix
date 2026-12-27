import { useEffect, useState } from "react"
import { createPortal } from "react-dom"
import { fromText } from "../../lib/diagramFile"
import { changeList, noChanges, promoteProblem, type Change, type ChangeList } from "../../lib/promote"
import type { Opened } from "../../lib/store"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import type { Diagram } from "../../types/ir"
import { Modal } from "../shell/Modal"
import "../panels.css"

/**
 * Top bar, in a dev copy: which production diagram it belongs to, and
 * Promote… to write its design into that diagram.
 */
export function DevCopyBar() {
  const to = useDiagram((s) => s.diagram?.metadata.promotes_to)
  const [open, setOpen] = useState(false)
  if (!to) return null
  return (
    <>
      <button className="rx-devcopy" onClick={() => setOpen(true)}
        title={`Dev copy of ${to.name ?? "its production diagram"}: rehearse here, then promote the design into it`}>Dev copy · Promote…</button>
      {open && createPortal(<PromoteDialog onClose={() => setOpen(false)} />, document.body)}
    </>
  )
}

type Step =
  | { at: "finding" }
  | { at: "choose"; note?: string }
  | { at: "review"; file: Opened; prod: Diagram; changes: ChangeList }
  | { at: "promoting"; file: Opened; prod: Diagram; changes: ChangeList }
  | { at: "done"; file: Opened }

/**
 * Promote: find the production file (the recent files first, else ask), show
 * what changes by resource, then write the dev copy's design into it, keeping
 * production's name, target and environment. Never deploys: the production
 * diagram is then planned and deployed as usual.
 */
function PromoteDialog({ onClose }: { onClose: () => void }) {
  const dev = useDiagram((s) => s.diagram)
  const to = dev?.metadata.promotes_to
  const doc = useDocument()
  const [step, setStep] = useState<Step>({ at: "finding" })

  const take = (file: Opened | null, notFound: string) => {
    if (!file || !dev) return setStep({ at: "choose", note: notFound })
    let prod: Diagram
    try { prod = fromText(file.text, file.name) } catch (e) { return setStep({ at: "choose", note: e instanceof Error ? e.message : String(e) }) }
    const problem = promoteProblem(prod, dev)
    if (problem) return setStep({ at: "choose", note: problem })
    setStep({ at: "review", file, prod, changes: changeList(prod, useDiagram.getState().snapshot() ?? dev) })
  }

  useEffect(() => {
    if (!to) return
    let live = true
    void useDocument.getState().findProduction(to.id).then((f) => {
      if (live) take(f, `"${to.name ?? to.id}" isn't in your recent files. Choose its file.`)
    })
    return () => { live = false }
  }, [to?.id]) // eslint-disable-line react-hooks/exhaustive-deps

  const choose = async () => {
    setStep({ at: "finding" })
    take(await doc.pickProduction(), "No file chosen.")
  }
  const promote = async () => {
    if (step.at !== "review") return
    setStep({ ...step, at: "promoting" })
    const ok = await doc.promoteInto(step.file, step.prod)
    setStep(ok ? { at: "done", file: step.file } : { ...step, at: "review" })
  }

  const name = to?.name ?? "the production diagram"
  return (
    <Modal aria-label="Promote" onClose={onClose}>
      <div className="rx-modal__card rx-confirm rx-promote">
        <header><h2>Promote into {name}</h2></header>
        {step.at === "finding" && <p className="rx-promote__busy"><i aria-hidden /> Looking for {name}…</p>}
        {step.at === "choose" && <p>{step.note}</p>}
        {(step.at === "review" || step.at === "promoting") && (
          <>
            <p>Writes this dev copy's design into <b>{step.file.name}</b>{step.file.where ? <span className="dim"> ({step.file.where})</span> : null}. Its name, target and environment stay as they are. Nothing is deployed.</p>
            {noChanges(step.changes) ? <p className="dim">Nothing to promote: the designs already match.</p> : <Changes c={step.changes} />}
          </>
        )}
        {step.at === "done" && (
          <p>Promoted into <b>{step.file.name}</b>. Open it, Plan to check, then Deploy: a change window opens if it deletes or replaces anything in production.</p>
        )}
        <footer>
          {step.at === "choose" && <button className="rx-btn" onClick={choose}>Choose file…</button>}
          {step.at === "done"
            ? <>
              <button className="rx-btn" onClick={onClose}>Stay here</button>
              <button className="rx-btn apply" onClick={() => { onClose(); void doc.openRecent(step.file.ref) }}>Open production diagram</button>
            </>
            : <>
              <button className="rx-btn" onClick={onClose} disabled={step.at === "promoting"}>Cancel</button>
              {(step.at === "review" || step.at === "promoting") && (
                <button className="rx-btn apply" disabled={step.at === "promoting" || noChanges(step.changes)} onClick={promote}>
                  {step.at === "promoting" ? "Promoting…" : "Promote"}
                </button>
              )}
            </>}
        </footer>
      </div>
    </Modal>
  )
}

function Changes({ c }: { c: ChangeList }) {
  const list = (title: string, xs: Change[], cls: string) => xs.length > 0 && (
    <section className={cls}>
      <h3>{title} <small>{xs.length}</small></h3>
      <ul>{xs.map((x) => <li key={x.id} title={x.type}>{x.name}</li>)}</ul>
    </section>
  )
  return (
    <div className="rx-destroy__list rx-promote__changes">
      {list("Added", c.added, "add")}
      {list("Changed", c.changed, "chg")}
      {list("Removed", c.removed, "rx-destroy__data")}
      {(c.lines.added > 0 || c.lines.removed > 0) && <p className="dim">Lines: {c.lines.added} added, {c.lines.removed} removed.</p>}
      {c.region && <p className="dim">Region: {c.region.from} → {c.region.to}</p>}
    </div>
  )
}
