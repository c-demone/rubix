import { useEffect, useState } from "react"
import { getBackend, listTemplates, type TemplateInfo } from "../../lib/api"
import { useMoney } from "../../lib/money"
import { getStore, type UserTemplate } from "../../lib/store"
import { useDocument } from "../../state/document"
import "../panels.css"
import "../files/files.css"

/** One of the user's own templates: open as a copy, rename, export or delete. */
function MyTemplate({ t }: { t: UserTemplate }) {
  const { openUserTemplate, refreshLists } = useDocument()
  const [renaming, setRenaming] = useState(false)
  const [name, setName] = useState(t.name)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [error, setError] = useState<string>()
  const act = (fn: () => Promise<unknown>) => fn().then(refreshLists).catch((e) => setError(String(e.message ?? e)))

  return (
    <div className="rx-tpl__item rx-mytpl" role="group" aria-label={t.name}
      onClick={(e) => { if (!(e.target as HTMLElement).closest("button,input,form")) void openUserTemplate(t) }}>
      {renaming ? (
        <form onSubmit={(e) => { e.preventDefault(); setRenaming(false); if (name.trim() && name !== t.name) act(() => getStore().updateTemplate(t.id, { ...t, name: name.trim() })) }}>
          <input value={name} autoFocus aria-label="Template name" onChange={(e) => setName(e.target.value)}
            onBlur={() => setRenaming(false)} onKeyDown={(e) => e.key === "Escape" && (setName(t.name), setRenaming(false))} />
        </form>
      ) : (
        <button className="rx-mytpl__open" onClick={() => void openUserTemplate(t)} aria-label={`New diagram from ${t.name}`}><b>{t.name}</b></button>
      )}
      <span>{t.description || <i className="dim">No description</i>}</span>
      <small>{t.resources} resources · saved {new Date(t.createdAt).toLocaleDateString()}</small>
      {t.tags.length > 0 && <em>{t.tags.map((g) => `#${g}`).join(" ")}</em>}
      {error && <small className="rx-err">{error}</small>}
      <span className="rx-mytpl__actions">
        {confirmDelete ? (
          <>
            <button className="rx-btn destroy" onClick={() => act(() => getStore().deleteTemplate(t.id))}>Delete</button>
            <button className="rx-btn" onClick={() => setConfirmDelete(false)}>Keep</button>
          </>
        ) : (
          <>
            <button className="rx-btn" onClick={() => setRenaming(true)}>Rename</button>
            <button className="rx-btn" onClick={() => act(() => getStore().exportTemplate(t.id))}>Export…</button>
            <button className="rx-btn destroy" onClick={() => setConfirmDelete(true)} aria-label={`Delete ${t.name}`}>✕</button>
          </>
        )}
      </span>
    </div>
  )
}

/**
 * Where a diagram starts: Blank, Open…, recent files, your own templates and
 * the built-in ones. Opened at launch and by File › New from Template….
 */
export function TemplatePicker({ canClose }: { canClose: boolean }) {
  const [items, setItems] = useState<TemplateInfo[]>()
  const [error, setError] = useState<string>()
  const money = useMoney()
  const { recent, templates, setPicker, newBlank, open, openRecent, openTemplate, refreshLists } = useDocument()

  useEffect(() => {
    getBackend().then(listTemplates).then(setItems).catch((e) => setError(String(e.message ?? e)))
  }, [])

  const close = canClose ? () => setPicker(false) : undefined

  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Start a diagram" onKeyDown={(e) => e.key === "Escape" && close?.()}>
      <div className="rx-modal__card rx-tpl">
        <header>
          <h2>Start a diagram</h2>
          {close && <button className="rx-x" onClick={close} aria-label="Close">✕</button>}
        </header>

        <div className="rx-tpl__start">
          <button className="rx-btn" onClick={() => void newBlank()}>Blank diagram</button>
          <button className="rx-btn" onClick={() => void open()}>Open…</button>
        </div>

        {recent.length > 0 && (
          <>
            <h3>Recent</h3>
            <div className="rx-recent">
              {recent.slice(0, 5).map((r) => (
                <button key={r.ref} onClick={() => void openRecent(r.ref)}>
                  {r.name}{r.where && <small>{r.where}</small>}
                </button>
              ))}
            </div>
          </>
        )}

        <h3>My templates<span className="sp" />
          <button className="rx-link" onClick={() => getStore().importTemplate().then(refreshLists).catch((e) => setError(String(e.message ?? e)))}>Import…</button>
        </h3>
        {templates.length === 0
          ? <p className="dim">None yet. Use File › Save as Template… to keep a diagram as a starting point.</p>
          : <div className="rx-tpl__grid">{templates.map((t) => <MyTemplate key={t.id} t={t} />)}</div>}

        <h3>Built-in</h3>
        {error && <p className="rx-err">{error.startsWith("Could not") ? error : `Could not reach the Rubix backend: ${error}`}</p>}
        {!items && !error && <p className="dim">Loading…</p>}
        <div className="rx-tpl__grid">
          {items?.map((t) => (
            <button key={t.id} className="rx-tpl__item" onClick={() => void openTemplate(t.diagram, t.name, t.approx_monthly_usd || undefined)}>
              <b>{t.name}</b>
              <span>{t.description}</span>
              <small>
                {t.diagram.resources.length} resources · {t.approx_monthly_usd ? `~${money(t.approx_monthly_usd)}/mo` : "free"}
                {t.needs.length > 0 && <> · you fill in: {t.needs.join(", ")}</>}
              </small>
              <em>{t.tags.map((g) => `#${g}`).join(" ")}</em>
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}
