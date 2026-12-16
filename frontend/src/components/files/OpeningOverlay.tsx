import { useEffect, useState } from "react"
import { RubixLoader } from "../brand/RubixLoader"
import { useDocument } from "../../state/document"

/** The Rubix loader over the canvas while a big diagram opens; fades out when it's ready. */
export function OpeningOverlay() {
  const opening = useDocument((s) => s.opening)
  const [shown, setShown] = useState<string | null>(null)

  if (opening && opening !== shown) setShown(opening) // keep the name through the fade-out
  useEffect(() => {
    if (opening) return
    const t = setTimeout(() => setShown(null), 300) // matches .rl-overlay.out
    return () => clearTimeout(t)
  }, [opening])

  if (!shown) return null
  return (
    <div className={`rl-overlay${opening ? "" : " out"}`}>
      <RubixLoader size={120} intro="quick" label={`Opening ${shown}`} />
    </div>
  )
}
