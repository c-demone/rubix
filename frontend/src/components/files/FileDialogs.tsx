import { useEffect, useRef, useState, type FormEvent } from "react"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import "../panels.css"
import "./files.css"

/** "Save changes to X?" — shown before New, Open or a template replaces unsaved work. */
export function UnsavedDialog() {
  const asking = useDocument((s) => s.asking)
  const save = useRef<HTMLButtonElement>(null)
  useEffect(() => { save.current?.focus() }, [asking])
  if (!asking) return null
  return (
    <div className="rx-modal" role="alertdialog" aria-modal="true" aria-labelledby="rx-unsaved-t"
      onKeyDown={(e) => e.key === "Escape" && asking.resolve("cancel")}>
      <div className="rx-modal__card rx-filedlg">
        <h2 id="rx-unsaved-t">Save changes to “{asking.name}”?</h2>
        <p className="dim">Your changes will be lost if you don't save them.</p>
        <footer>
          <button className="rx-btn" onClick={() => asking.resolve("discard")}>Don't Save</button>
          <span className="sp" />
          <button className="rx-btn" onClick={() => asking.resolve("cancel")}>Cancel</button>
          <button ref={save} className="rx-btn apply" onClick={() => asking.resolve("save")}>Save…</button>
        </footer>
      </div>
    </div>
  )
}

const ago = (iso: string) => {
  const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000)
  if (s < 60) return "moments ago"
  if (s < 90) return "a minute ago"
  if (s < 3600) return `${Math.round(s / 60)} minutes ago`
  if (s < 86400) return `${Math.round(s / 3600)} hours ago`
  return new Date(iso).toLocaleString()
}

/** Shown at startup when unsaved work from last time was found. */
export function RecoveryDialog() {
  const { recovery, restore, discardRecovery } = useDocument()
  if (!recovery) return null
  return (
    <div className="rx-modal" role="alertdialog" aria-modal="true" aria-labelledby="rx-rec-t">
      <div className="rx-modal__card rx-filedlg">
        <h2 id="rx-rec-t">Restore unsaved changes?</h2>
        <p>Rubix closed before <b>{recovery.name}</b> was saved. A copy of your work from {ago(recovery.savedAt)} was kept.</p>
        <footer>
          <button className="rx-btn" onClick={() => void discardRecovery()}>Discard</button>
          <span className="sp" />
          <button className="rx-btn apply" autoFocus onClick={restore}>Restore</button>
        </footer>
      </div>
    </div>
  )
}

/** File › Save as Template…: name, description, tags. */
export function SaveTemplateDialog() {
  const open = useDocument((s) => s.saveTemplateOpen)
  // Mounted fresh on every open, so the fields start from the current diagram.
  return open ? <SaveTemplateForm /> : null
}

function SaveTemplateForm() {
  const { setSaveTemplate, saveAsTemplate, name: docName } = useDocument()
  const count = useDiagram((s) => s.diagram?.resources.length ?? 0)
  const [name, setName] = useState(docName === "Untitled" ? "" : docName)
  const [description, setDescription] = useState("")
  const [tags, setTags] = useState("")
  const [busy, setBusy] = useState(false)

  const close = () => setSaveTemplate(false)
  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!name.trim()) return
    setBusy(true)
    const ok = await saveAsTemplate({ name: name.trim(), description: description.trim(), tags: tags.split(/[,\s]+/).filter(Boolean) })
    if (!ok) setBusy(false)
  }
  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Save as template" onKeyDown={(e) => e.key === "Escape" && close()}>
      <form className="rx-modal__card rx-filedlg" onSubmit={submit}>
        <header><h2>Save as template</h2><button type="button" className="rx-x" onClick={close} aria-label="Close">✕</button></header>
        <p className="dim">Saves this diagram ({count} resources) to <b>My templates</b>, so you can start new diagrams from it.</p>
        <label className="rx-field">Name
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. Team HPC baseline" autoFocus maxLength={80} />
        </label>
        <label className="rx-field">Description
          <textarea rows={3} value={description} onChange={(e) => setDescription(e.target.value)} placeholder="What it's for, and what to change before deploying" maxLength={400} />
        </label>
        <label className="rx-field">Tags
          <input value={tags} onChange={(e) => setTags(e.target.value)} placeholder="hpc, slurm" />
        </label>
        <footer>
          <span className="sp" />
          <button type="button" className="rx-btn" onClick={close}>Cancel</button>
          <button type="submit" className="rx-btn apply" disabled={!name.trim() || busy}>{busy ? "Saving…" : "Save template"}</button>
        </footer>
      </form>
    </div>
  )
}

/** File errors (a file that isn't a diagram, a refused write…). */
export function FileToast() {
  const { error, info, clearError } = useDocument()
  const text = error ?? info
  useEffect(() => {
    if (!text) return
    const t = setTimeout(clearError, 8000)
    return () => clearTimeout(t)
  }, [text, clearError])
  if (!text) return null
  return (
    <div className="rx-toast" role={error ? "alert" : "status"}>
      <span>{text}</span>
      <button className="rx-x" onClick={clearError} aria-label="Dismiss">✕</button>
    </div>
  )
}
