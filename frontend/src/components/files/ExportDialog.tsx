import { useState } from "react"
import { useDiagram } from "../../state/diagram"
import { useDocument } from "../../state/document"
import { useExport } from "../../state/export"
import { useSettings } from "../../state/settings"
import { download, exportPack, exportName, toDrawio, toPNG, toSVG, type ExportTheme } from "../../lib/export"

type Format = "png" | "svg" | "drawio"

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
  const [format, setFormat] = useState<Format>("png")
  const [theme, setTheme] = useState<ExportTheme>(appTheme === "light" ? "light" : "dark")
  const [legend, setLegend] = useState(false)
  const [icons, setIcons] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const close = () => setOpen(false)

  async function go() {
    const { nodes, edges } = useDiagram.getState()
    setBusy(true)
    setError("")
    try {
      if (format === "drawio") download(toDrawio(nodes, edges, name, colours), exportName(name, "drawio"), "application/xml")
      else {
        const svg = toSVG(nodes, edges, { theme, legend, colours, icons, pack: icons ? await exportPack() : undefined })
        if (format === "svg") download(svg, exportName(name, "svg"), "image/svg+xml")
        else download(await toPNG(svg), exportName(name, "png"))
      }
      close()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setBusy(false)
    }
  }

  const picture = format !== "drawio"
  return (
    <div className="rx-modal" role="dialog" aria-modal="true" aria-label="Export picture" onKeyDown={(e) => e.key === "Escape" && close()}>
      <div className="rx-modal__card rx-filedlg">
        <header><h2>Export</h2><button type="button" className="rx-x" onClick={close} aria-label="Close">✕</button></header>
        <p className="dim">Draws the whole diagram as it's laid out. Selection and Review marks aren't included.</p>
        <fieldset className="rx-field">
          <legend>Format</legend>
          {([["png", "PNG picture (for slides and docs)"], ["svg", "SVG picture (sharp at any size)"], ["drawio", "draw.io file (to keep editing in draw.io or Visio)"]] as const).map(([v, label]) => (
            <label key={v} className="rx-radio"><input type="radio" name="fmt" checked={format === v} onChange={() => setFormat(v)} /> {label}</label>
          ))}
        </fieldset>
        {picture && (
          <fieldset className="rx-field">
            <legend>Look</legend>
            <label className="rx-radio"><input type="radio" name="theme" checked={theme === "light"} onChange={() => setTheme("light")} /> Light</label>
            <label className="rx-radio"><input type="radio" name="theme" checked={theme === "dark"} onChange={() => setTheme("dark")} /> Dark</label>
            <label className="rx-radio"><input type="checkbox" checked={icons} onChange={(e) => setIcons(e.target.checked)} /> Include the icons</label>
            <label className="rx-radio"><input type="checkbox" checked={legend && colours} disabled={!colours} onChange={(e) => setLegend(e.target.checked)} /> Include the colour legend</label>
          </fieldset>
        )}
        {error && <p className="rx-error" role="alert">Couldn't export: {error}</p>}
        <footer>
          <span className="sp" />
          <button type="button" className="rx-btn" onClick={close}>Cancel</button>
          <button type="button" className="rx-btn apply" disabled={busy} onClick={go}>{busy ? "Exporting…" : "Export"}</button>
        </footer>
      </div>
    </div>
  )
}
