import { useEffect, useRef, useState, type KeyboardEvent } from "react"
import { getBackend, listTemplates, type TemplateInfo } from "../../lib/api"
import { fromText } from "../../lib/diagramFile"
import { useMoney } from "../../lib/money"
import { getStore, type UserTemplate } from "../../lib/store"
import { useDocument } from "../../state/document"
import type { Diagram } from "../../types/ir"
import { DiagramPicture, type PictureView } from "./DiagramPicture"
import { TemplateIcon } from "./TemplateIcon"
import "../panels.css"
import "../files/files.css"
import "./templates.css"

type Pick = { mine: true; key: string; t: UserTemplate } | { mine: false; key: string; t: TemplateInfo }
const builtIn = (t: TemplateInfo): Pick => ({ mine: false, key: `built-in:${t.id}`, t })
const mine = (t: UserTemplate): Pick => ({ mine: true, key: `mine:${t.id}`, t })
const text = (e: unknown) => (e instanceof Error ? e.message : String(e))

/** The diagram inside one of the user's own templates, read when it's picked. */
function useOwnDiagram(t: UserTemplate | undefined) {
  const [got, setGot] = useState<{ id: string; diagram?: Diagram; error?: string }>()
  const id = t?.id, name = t?.name ?? ""
  useEffect(() => {
    if (!id) return
    let live = true
    getStore().readTemplate(id).then((s) => live && setGot({ id, diagram: fromText(s, name) })).catch((e) => live && setGot({ id, error: text(e) }))
    return () => { live = false }
  }, [id, name])
  return got?.id === id ? got : undefined
}

/** Rename, export or delete one of the user's own templates. */
function OwnActions({ t, onError }: { t: UserTemplate; onError: (e: string) => void }) {
  const refreshLists = useDocument((s) => s.refreshLists)
  const [name, setName] = useState<string>()
  const [confirming, setConfirming] = useState(false)
  const act = (fn: () => Promise<unknown>) => fn().then(refreshLists).catch((e) => onError(text(e)))

  if (name !== undefined) return (
    <form className="rx-start__own" onSubmit={(e) => {
      e.preventDefault()
      const next = name.trim()
      setName(undefined)
      if (next && next !== t.name) void act(() => getStore().updateTemplate(t.id, { ...t, name: next }))
    }}>
      <input value={name} autoFocus aria-label="Template name" onChange={(e) => setName(e.target.value)}
        onKeyDown={(e) => { if (e.key === "Escape") { e.stopPropagation(); setName(undefined) } }} />
      <button className="rx-btn">Save name</button>
    </form>
  )
  if (confirming) return (
    <div className="rx-start__own">
      <span>Delete this template?</span>
      <button className="rx-btn destroy" onClick={() => void act(() => getStore().deleteTemplate(t.id))}>Delete</button>
      <button className="rx-btn" autoFocus onClick={() => setConfirming(false)}>Keep</button>
    </div>
  )
  return (
    <div className="rx-start__own">
      <button className="rx-btn" onClick={() => setName(t.name)}>Rename</button>
      <button className="rx-btn" onClick={() => void act(() => getStore().exportTemplate(t.id))}>Export…</button>
      <button className="rx-btn" onClick={() => setConfirming(true)}>Delete…</button>
    </div>
  )
}

/**
 * Where a diagram starts: Blank, Open…, recent files, and a list of templates
 * beside a picture of the one that's picked. Opened at launch and by
 * File › New from Template….
 */
export function TemplatePicker({ canClose }: { canClose: boolean }) {
  const [items, setItems] = useState<TemplateInfo[]>()
  const [error, setError] = useState<string>()
  const [picked, setPicked] = useState<string>()
  const [view, setView] = useState<PictureView>("toy")
  const [more, setMore] = useState(false)
  const dialog = useRef<HTMLDivElement>(null)
  const list = useRef<HTMLElement>(null)
  const money = useMoney()
  const { recent, templates, setPicker, newBlank, open, openRecent, openTemplate, openUserTemplate, refreshLists } = useDocument()

  useEffect(() => {
    getBackend().then(listTemplates).then(setItems).catch((e) => {
      const m = text(e)
      setError(m.startsWith("Could not") ? m : `Could not reach the Rubix backend: ${m}`)
    })
  }, [])

  const groups: { name: string; picks: Pick[] }[] = []
  for (const t of items ?? []) {
    const last = groups.at(-1)
    if (last?.name === t.group) last.picks.push(builtIn(t))
    else groups.push({ name: t.group, picks: [builtIn(t)] })
  }
  const own = templates.map(mine)
  const all = [...groups.flatMap((g) => g.picks), ...own]
  const cur = all.find((p) => p.key === picked) ?? all[0]
  const ownDiagram = useOwnDiagram(cur?.mine ? cur.t : undefined)
  const diagram = cur?.mine ? ownDiagram?.diagram : cur?.t.diagram

  // Keep the keyboard here: when it opens, and when the focused button goes (deleting a template).
  const curKey = cur?.key
  useEffect(() => {
    if (!document.activeElement || document.activeElement === document.body) dialog.current?.focus()
  }, [curKey])

  const close = canClose ? () => setPicker(false) : undefined
  const use = (p: Pick) => void (p.mine ? openUserTemplate(p.t) : openTemplate(p.t.diagram, p.t.name, p.t.approx_monthly_usd || undefined))
  const price = (t: TemplateInfo) => (t.approx_monthly_usd ? `~${money(t.approx_monthly_usd)}/mo` : "Free")

  // Up and down move through the whole list; the picture follows.
  const onArrow = (e: KeyboardEvent) => {
    const step = e.key === "ArrowDown" ? 1 : e.key === "ArrowUp" ? -1 : 0
    const from = e.target as Node
    if (!step || !cur || !(from === dialog.current || list.current?.contains(from))) return
    e.preventDefault()
    const next = all[Math.min(all.length - 1, Math.max(0, all.indexOf(cur) + step))]
    setPicked(next.key)
    list.current?.querySelector<HTMLElement>(`[data-key="${CSS.escape(next.key)}"]`)?.focus()
  }

  const row = (p: Pick) => (
    <button key={p.key} data-key={p.key} className="rx-start__row" aria-current={p.key === cur?.key || undefined}
      onClick={() => setPicked(p.key)} onDoubleClick={() => use(p)}>
      <TemplateIcon id={p.mine ? undefined : p.t.id} />
      <span><b>{p.t.name}</b><small>{p.mine ? `${p.t.resources} resources` : price(p.t)}</small></span>
    </button>
  )

  const summary = cur && (cur.mine ? "" : cur.t.summary)
  const about = cur?.t.description ?? ""
  return (
    <div ref={dialog} tabIndex={-1} className="rx-modal rx-start-modal" role="dialog" aria-modal="true" aria-label="Start a diagram"
      onKeyDown={(e) => (e.key === "Escape" ? close?.() : onArrow(e))}>
      <div className="rx-modal__card rx-start">
        <div className="rx-start__head">
          <h2>Start a diagram</h2>
          <button className="rx-btn" onClick={() => void newBlank()}>Blank diagram</button>
          <button className="rx-btn" onClick={() => void open()}>Open…</button>
          {close && <button className="rx-x" onClick={close} aria-label="Close">✕</button>}
        </div>

        {recent.length > 0 && (
          <div className="rx-start__recent" role="group" aria-label="Recent files">
            <span>Recent</span>
            {recent.slice(0, 5).map((r) => <button key={r.ref} title={r.where ? `${r.name}\n${r.where}` : r.name} onClick={() => void openRecent(r.ref)}>{r.name}</button>)}
          </div>
        )}
        {error && <p className="rx-err rx-start__error" role="alert">{error}</p>}

        <div className="rx-start__body">
          <nav ref={list} className="rx-start__list" aria-label="Templates">
            {!items && !error && <p className="dim">Loading…</p>}
            {groups.map((g) => <section key={g.name}><h3>{g.name}</h3>{g.picks.map(row)}</section>)}
            <section>
              <h3>My templates<button className="rx-btn" onClick={() => getStore().importTemplate().then(refreshLists).catch((e) => setError(text(e)))}>Import…</button></h3>
              {own.length === 0 ? <p className="dim">None yet. File › Save as Template… keeps a diagram as a starting point.</p> : own.map(row)}
            </section>
          </nav>

          {cur && (
            <div className="rx-start__main">
              <div className="rx-start__stage">
                <div className="rx-start__view" role="group" aria-label="Picture">
                  <button aria-pressed={view === "toy"} onClick={() => setView("toy")}>Toy</button>
                  <button aria-pressed={view === "map"} onClick={() => setView("map")}>Map</button>
                </div>
                {diagram && <DiagramPicture key={`${cur.key} ${view}`} diagram={diagram} view={view} name={cur.t.name} />}
                {cur.mine && ownDiagram?.error && <p className="rx-err">This template could not be read: {ownDiagram.error}</p>}
              </div>
              <div className="rx-start__facts">
                <div>
                  <h2>{cur.t.name}</h2>
                  <p className="rx-start__price">
                    {cur.mine
                      ? <>{cur.t.resources} resources · saved {new Date(cur.t.createdAt).toLocaleDateString()}</>
                      : <><b>{price(cur.t)}</b> · {cur.t.diagram.resources.length} resources</>}
                  </p>
                  {summary && <p>{summary}</p>}
                  {cur.mine
                    ? about && <p className="rx-start__about">{about}</p>
                    : <>
                        {more && <p className="rx-start__about">{about}</p>}
                        <button className="rx-start__more" aria-expanded={more} onClick={() => setMore(!more)}>{more ? "Less" : "More info"}</button>
                      </>}
                </div>
                <div>
                  {!cur.mine && cur.t.needs.length > 0 && <><h3>You fill in</h3><ul>{cur.t.needs.map((n) => <li key={n}>{n}</li>)}</ul></>}
                  {cur.mine && <OwnActions key={cur.key} t={cur.t} onError={setError} />}
                  <button className="rx-start__use" onClick={() => use(cur)}>Use this template</button>
                </div>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
