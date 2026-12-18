import { useEffect, useState } from "react"
import type { EngineKind } from "../../lib/api"
import { useEngine } from "../../state/engine"

const ENGINES: { id: EngineKind; label: string; note: string }[] = [
  { id: "tofu", label: "OpenTofu (default)", note: "Open source (MPL 2.0), run by the Linux Foundation. Rubix's engine." },
  { id: "terraform", label: "Terraform", note: "Selectable while you move to OpenTofu; support will be removed later." },
]

/** Settings › Engine: which engine runs Plan, Deploy and Destroy, where it is, and its version check. */
export function EngineTab() {
  const { status, error, busy, load, save } = useEngine()
  useEffect(() => { void load() }, [load])

  const engine = status?.engine ?? "tofu"
  return (
    <>
      <h3>Engine</h3>
      {ENGINES.map((e) => (
        <label key={e.id} className="rx-radio">
          <input type="radio" name="engine" checked={engine === e.id} disabled={busy} onChange={() => void save({ engine: e.id, path: "" })} />
          <span><b>{e.label}</b><small>{e.note}</small></span>
        </label>
      ))}

      <PathField key={`${engine}:${status?.path ?? ""}`} label={status?.label ?? "OpenTofu"} saved={status?.path ?? ""}
        onSave={(path) => void save({ engine, path })} />

      <h3>Check</h3>
      {error && <p className="rx-warn">{error}</p>}
      {status && (status.ok
        ? <p>✓ {status.version} <span className="dim">at {status.bin}</span></p>
        : <p className="rx-warn">{status.message}</p>)}
      {status?.demo && <p className="dim">Demo mode replays runs itself and needs no engine.</p>}
      <p className="dim">Rubix needs {status?.label ?? "OpenTofu"} {status?.min.replace(/\.0$/, "") ?? "1.11"} or later, checked at start and before every run. Both engines read the same diagrams and state.</p>
      <button className="rx-btn" disabled={busy} onClick={() => void load()}>Check again</button>
    </>
  )
}

/** The binary's path, saved when the field loses focus. Remounted (by key) when the saved value changes. */
function PathField({ label, saved, onSave }: { label: string; saved: string; onSave: (path: string) => void }) {
  const [path, setPath] = useState(saved)
  return (
    <label className="rx-field">Path to the {label} binary
      <input value={path} onChange={(e) => setPath(e.target.value)} placeholder="Found on PATH or in a usual install folder"
        onBlur={() => { if (path.trim() !== saved) onSave(path.trim()) }} />
    </label>
  )
}
