import { useEffect, useRef, useState } from "react"
import { RubixThinking } from "../brand/RubixThinking"
import { blobToBase64, renderDesignDoc, toPDF, writeDesignDoc, type DesignDoc, type DocFormat } from "../../lib/designDoc"
import { download, exportName, exportPack, toPNG, toSVG } from "../../lib/export"
import { useDesignDoc } from "../../state/designDoc"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import { useEngine } from "../../state/engine"
import { useSettings } from "../../state/settings"
import "./designDoc.css"

/** File › Write Design Doc… and the Assistant's button. */
export function DesignDocDialog() {
  const open = useDesignDoc((s) => s.open)
  return open ? <DesignDocForm /> : null
}

type Stage = { kind: "ready" } | { kind: "writing" } | { kind: "done"; doc: DesignDoc; html: string; image: string } | { kind: "error"; message: string }

function DesignDocForm() {
  const setOpen = useDesignDoc((s) => s.setOpen)
  const llm = useSettings((s) => s.llm)
  const currency = useSettings((s) => s.currency)
  const colours = useSettings((s) => s.categoryColours)
  const toggleAssistant = useSettings((s) => s.toggleAssistant)
  const demo = useEngine((s) => !!s.status?.demo)
  const name = useDocument((s) => s.name)
  const [stage, setStage] = useState<Stage>({ kind: "ready" })
  const [saving, setSaving] = useState<DocFormat | null>(null)
  const abort = useRef<AbortController | null>(null)
  const ready = demo || llm.provider !== "none"
  const close = () => { abort.current?.abort(); setOpen(false) }
  useEffect(() => () => abort.current?.abort(), [])

  async function write() {
    const { diagram, nodes, edges } = useDiagram.getState()
    if (!diagram) return
    setStage({ kind: "writing" })
    abort.current = new AbortController()
    try {
      // The picture: the canvas as laid out, light, with its icons, as in File › Export.
      const image = await blobToBase64(await toPNG(toSVG(nodes, edges, { theme: "light", legend: colours, colours, icons: true, pack: await exportPack() })))
      const doc = await writeDesignDoc(diagram, { provider: llm.provider === "none" ? "local" : llm.provider, model: llm.model, baseUrl: llm.baseUrl }, currency, abort.current.signal)
      const html = await (await renderDesignDoc(doc, "html", name, image)).text()
      setStage({ kind: "done", doc, html, image })
    } catch (e) {
      if ((e as Error).name !== "AbortError") setStage({ kind: "error", message: (e as Error).message })
    }
  }

  async function save(f: DocFormat) {
    if (stage.kind !== "done") return
    setSaving(f)
    try {
      const base = exportName(name ? `${name} design` : "design", "x").slice(0, -2)
      if (f === "pdf") {
        const pdf = await toPDF(stage.html)
        if (pdf) download(pdf, `${base}.pdf`, "application/pdf")
      } else {
        download(await renderDesignDoc(stage.doc, f, base, stage.image), `${base}.${f === "md" ? "zip" : "docx"}`)
      }
    } catch (e) {
      setStage({ kind: "error", message: (e as Error).message })
    } finally {
      setSaving(null)
    }
  }

  const who = demo ? "the demo writer" : `${llm.model || llm.provider}`
  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Write the design doc" onKeyDown={(e) => e.key === "Escape" && close()}>
      <div className={`rx-modal__card rx-filedlg rx-docdlg${stage.kind === "done" ? " wide" : ""}`}>
        <header><h2>Design doc</h2><button type="button" className="rx-x" onClick={close} aria-label="Close">✕</button></header>

        {stage.kind === "ready" && (ready ? (
          <>
            <p>Writes a design document for <b>{name || "this diagram"}</b>: overview, the diagram, every resource, network flows, security posture, cost, and how to deploy and run it.</p>
            <p className="dim">Rubix works out every fact and number (Review, the network model, the price list); {who} writes the prose around them, and any sentence with a number Rubix didn't compute is left out. The design goes to your model provider, as in the chat.</p>
          </>
        ) : (
          <p>Pick a model in Settings › Assistant first: it writes the prose. <button className="rx-link" onClick={() => { setOpen(false); toggleAssistant(true) }}>Set up the assistant</button></p>
        ))}

        {stage.kind === "writing" && (
          <div className="rx-docdlg__working" role="status">
            <RubixThinking size={40} />
            <p>Writing the design doc… Rubix is gathering the facts and {who} is writing the prose.</p>
          </div>
        )}

        {stage.kind === "done" && (
          <>
            <iframe className="rx-docdlg__preview" title="Design doc preview" srcDoc={stage.html} sandbox="" />
            {!!stage.doc.dropped?.length && (
              <p className="dim" title={stage.doc.dropped.join("\n")}>Left out {stage.doc.dropped.length} {stage.doc.dropped.length === 1 ? "sentence" : "sentences"} with numbers Rubix didn't compute.</p>
            )}
          </>
        )}

        {stage.kind === "error" && <p className="rx-error" role="alert">Couldn't write the design doc: {stage.message}</p>}

        <footer>
          {stage.kind === "done" ? (
            <>
              <span className="dim">Download:</span>
              {(["docx", "pdf", "md"] as const).map((f) => (
                <button key={f} type="button" className="rx-btn" disabled={!!saving} onClick={() => save(f)}>
                  {saving === f ? "Saving…" : { md: "Markdown", docx: "Word", pdf: "PDF" }[f]}
                </button>
              ))}
              <span className="sp" />
              <button type="button" className="rx-btn" onClick={() => setStage({ kind: "ready" })}>Write again</button>
            </>
          ) : (
            <>
              <span className="sp" />
              <button type="button" className="rx-btn" onClick={close}>{stage.kind === "writing" ? "Stop" : "Cancel"}</button>
              {stage.kind !== "writing" && <button type="button" className="rx-btn apply" disabled={!ready} onClick={write}>Write it</button>}
            </>
          )}
        </footer>
      </div>
    </div>
  )
}
