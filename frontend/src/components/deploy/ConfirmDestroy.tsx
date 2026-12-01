import { useState } from "react"
import "../panels.css"

interface Props {
  /** What the user must type: the subscription, account or project the diagram targets. */
  expected: string
  onConfirm: () => void
  onCancel: () => void
}

/** Destroy is irreversible, so the user types the target scope to proceed. */
export function ConfirmDestroy({ expected, onConfirm, onCancel }: Props) {
  const [v, setV] = useState("")
  return (
    <div className="rx-modal" role="alertdialog" aria-modal="true" aria-label="Confirm destroy">
      <div className="rx-modal__card rx-confirm">
        <header><h2>Destroy everything in this diagram?</h2></header>
        <p>This deletes the deployed resources. To confirm, type the target:</p>
        <p><b style={{ color: "var(--text-bright)" }}>{expected}</b></p>
        <input autoFocus value={v} onChange={(e) => setV(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter" && v === expected) onConfirm() }} />
        <footer>
          <button className="rx-btn" onClick={onCancel}>Cancel</button>
          <button className="rx-btn destroy" disabled={v !== expected} onClick={onConfirm}>Destroy</button>
        </footer>
      </div>
    </div>
  )
}
