import { useEffect, useState } from "react"
import { engineBlocked, useEngine } from "../../state/engine"

/** Shown over the canvas when the engine is missing or too old: Plan and Deploy won't run until it's fixed. */
export function EngineNotice({ onOpenSettings }: { onOpenSettings: () => void }) {
  const { status, load } = useEngine()
  const [hidden, setHidden] = useState(false)
  useEffect(() => { void load() }, [load])
  if (hidden || !engineBlocked(status)) return null
  return (
    <div className="rx-engine-notice" role="alert">
      <span>{status!.message}</span>
      <button className="rx-btn" onClick={onOpenSettings}>Settings › Engine</button>
      <button className="rx-x" aria-label="Hide" onClick={() => setHidden(true)}>✕</button>
    </div>
  )
}
