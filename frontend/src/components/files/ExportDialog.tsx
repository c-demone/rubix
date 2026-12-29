import { useMemo, useState } from "react"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import { useExport } from "../../state/export"
import { useSettings } from "../../state/settings"
import { download, exportPack, exportName, toDrawio, toPNG, toSVG, type ExportTheme } from "../../lib/export"
import { toyDocument } from "../../lib/exportToy"
import { Modal } from "../shell/Modal"

type Format = "png" | "svg" | "drawio"
type View = "canvas" | "toy" | "map"

export function ExportDialog() {
  const open = useExport((s) => s.open)
  // Mounted fresh on every open, so it starts from the current theme.
  return open ? <ExportForm /> : null
}

function ExportForm() {
  const setOpen = useExport((s) => s.setOpen)
  const appTheme = useSettings((s) => s.theme)
  const colours = useSettings((s) => s.categoryColours)
  const name = useDocument((s) => s.name)
  const diagram = useDiagram((s) => s.diagram)
  const [view, setView] = useState<View>("canvas")
  const [names, setNames] = useState(true)
  const [transparent, setTransparent] = useState(false)
  const [format, setFormat] = useState<Format>("png")
  const [theme, setTheme] = useState<ExportTheme>(appTheme === "light" ? "light" : "dark")
  const [legend, setLegend] = useState(false)
  const [icons, setIcons] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const close = () => setOpen(false)
  const toy = useMemo(() => (view !== "canvas" && diagram ? toyDocument(diagram, { view, theme, transparent, names, legend }) : undefined), [view, diagram, theme, transparent, names, legend])

  async function go() {
    const { nodes, edges } = useDiagram.getState()
    setBusy(true)
    setError("")
    try {
      if (format === "drawio") download(toDrawio(nodes, edges, name, colours), exportName(name, "drawio"), "application/xml")
      else {
        const svg = toy ?? toSVG(nodes, edges, { theme, legend, colours, icons, pack: icons ? await exportPack() : undefined })
        const file = view === "canvas" ? name : `${name} ${view}`
        if (format === "svg") download(svg, exportName(file, "svg"), "image/svg+xml")
        else download(await toPNG(svg), exportName(file, "png"))
      }
      close()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setBusy(false)
    }
  }

  const picture = format !== "drawio"
  const pick = (v: View) => {
    setView(v)
    if (v !== "canvas" && format === "drawio") setFormat("png")
  }
  return (
    <Modal aria-label="Export picture" onClose={close}>
      <div className={`rx-modal__card rx-filedlg${view === "canvas" ? "" : " rx-export"}`}>
        <header><h2>Export</h2><button type="button" className="rx-x" onClick={close} aria-label="Close">✕</button></header>
        <div className="rx-export__options">
        <fieldset className="rx-field">
          <legend>Picture</legend>
          {([["canvas", "Diagram, as it's laid out"], ["toy", "Toy model, for a presentation"], ["map", "Map, the toy from above"]] as const).map(([v, label]) => (
            <label key={v} className="rx-radio"><input type="radio" name="view" checked={view === v} onChange={() => pick(v)} /> {label}</label>
          ))}
        </fieldset>
        <fieldset className="rx-field">
          <legend>Format</legend>
          {([["png", "PNG picture (for slides and docs)"], ["svg", "SVG picture (sharp at any size)"], ["drawio", "draw.io file (to keep editing in draw.io or Visio)"]] as const).filter(([v]) => view === "canvas" || v !== "drawio").map(([v, label]) => (
            <label key={v} className="rx-radio"><input type="radio" name="fmt" checked={format === v} onChange={() => setFormat(v)} /> {label}</label>
          ))}
        </fieldset>
        {picture && (
          <fieldset className="rx-field">
            <legend>Look</legend>
            <label className="rx-radio"><input type="radio" name="theme" checked={theme === "light"} onChange={() => setTheme("light")} /> Light</label>
            <label className="rx-radio"><input type="radio" name="theme" checked={theme === "dark"} onChange={() => setTheme("dark")} /> Dark</label>
            {view === "canvas"
              ? <label className="rx-radio"><input type="checkbox" checked={icons} onChange={(e) => setIcons(e.target.checked)} /> Include the icons</label>
              : <>
                <label className="rx-radio"><input type="checkbox" checked={names} onChange={(e) => setNames(e.target.checked)} /> Include the names</label>
                <label className="rx-radio"><input type="checkbox" checked={transparent} onChange={(e) => setTransparent(e.target.checked)} /> No background (sits on your slide's own colour)</label>
              </>}
            <label className="rx-radio"><input type="checkbox" checked={legend && (colours || view !== "canvas")} disabled={!colours && view === "canvas"} onChange={(e) => setLegend(e.target.checked)} /> Include the colour legend</label>
          </fieldset>
        )}
        </div>
        {view !== "canvas" && <div className="rx-export__stage">{toy
          ? <img className={`rx-export__preview${transparent ? " is-clear" : ""}`} src={`data:image/svg+xml;charset=utf-8,${encodeURIComponent(toy)}`} alt={`Preview of the ${view}`} />
          : <p className="dim">There's nothing to draw yet. Add a network, a server or some storage first.</p>}</div>}
        {error && <p className="rx-error" role="alert">Couldn't export: {error}</p>}
        <footer>
          <span className="sp" />
          <button type="button" className="rx-btn" onClick={close}>Cancel</button>
          <button type="button" className="rx-btn apply" disabled={busy || (view !== "canvas" && !toy)} onClick={go}>{busy ? "Exporting…" : "Export"}</button>
        </footer>
      </div>
    </Modal>
  )
}
