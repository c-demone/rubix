import { useEffect, useRef, useState } from "react"
import { downloadIconPack, getBackend, importIconPack, latestIconPack, removeIconPack } from "../../lib/api"
import { useIcons } from "../../state/icons"

/**
 * Settings › Appearance › Azure icon pack: download Microsoft's pack (after its
 * terms), import a zip for offline machines, check for an update, or remove.
 */
export function IconPackSection() {
  const { pack, termsUrl, loaded, load } = useIcons()
  const [terms, setTerms] = useState(false)
  const [busy, setBusy] = useState("")
  const [msg, setMsg] = useState("")
  const file = useRef<HTMLInputElement>(null)
  useEffect(() => { if (!loaded) void load() }, [loaded, load])

  const run = async (label: string, fn: () => Promise<string | void>) => {
    setBusy(label); setMsg("")
    try {
      const said = await fn()
      await load()
      if (said) setMsg(said)
    } catch (e) {
      setMsg(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy("")
    }
  }
  const installed = (v: string, missing: string[]) => `Installed ${v}.${missing.length ? ` No match for: ${missing.join(", ")} (they keep Rubix's glyph).` : ""}`

  return (
    <div className="rx-iconpack">
      <p className="dim">{pack ? <>Azure icon pack <b>{pack.version}</b>{pack.source === "file" ? " (imported)" : ""}.</> : "No Azure icon pack yet: Rubix draws its own glyphs."}</p>
      {terms ? (
        <div className="rx-iconpack__terms">
          <p>Microsoft's icons may be used in architecture diagrams, training material and documentation, and aren't to be modified (<a href={termsUrl} target="_blank" rel="noreferrer">terms</a>). Rubix downloads them from Microsoft to this computer and never shares them.</p>
          <button className="rx-btn" disabled={!!busy} onClick={() => { setTerms(false); void run("download", async () => { const p = await downloadIconPack(await getBackend()); return installed(p.version, p.missing) }) }}>Continue</button>
          <button className="rx-btn" onClick={() => setTerms(false)}>Cancel</button>
        </div>
      ) : (
        <div className="rx-attachf__row">
          <button className="rx-btn" disabled={!!busy} onClick={() => setTerms(true)}>{pack ? "Download again" : "Download Azure icons"}</button>
          <button className="rx-btn" disabled={!!busy} onClick={() => file.current?.click()}>Import from file…</button>
          {pack && <button className="rx-btn" disabled={!!busy} onClick={() => run("check", async () => {
            const l = await latestIconPack(await getBackend())
            return l.version === pack.version ? `${pack.version} is the latest.` : `${l.version} is available: Download again to update.`
          })}>Check for update</button>}
          {pack && <button className="rx-btn" disabled={!!busy} onClick={() => run("remove", async () => { await removeIconPack(await getBackend()) })}>Remove</button>}
        </div>
      )}
      <input ref={file} type="file" accept=".zip,application/zip" hidden onChange={(e) => {
        const f = e.target.files?.[0]
        e.target.value = ""
        if (f) void run("import", async () => { const p = await importIconPack(await getBackend(), f); return installed(p.version, p.missing) })
      }} />
      {busy && <small className="dim">{busy === "download" ? "Downloading from Microsoft…" : busy === "import" ? "Importing…" : "Working…"}</small>}
      {msg && <small className="dim" role="status">{msg}</small>}
    </div>
  )
}
