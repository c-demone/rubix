import { useEffect, useState } from "react"
import { RubixLoader } from "./RubixLoader"

/**
 * Full-screen RubixLoader for recording the video outro: open the app with
 * ?showcase=loader. Options: bg (hex, default 000000), size (px, default 320),
 * wordmark=0 to hide "rubix", label=text, intro=full|quick|none.
 * Click or press R to replay the build-up. The cursor is hidden.
 */
export function LoaderShowcase() {
  const q = new URLSearchParams(window.location.search)
  const bg = `#${(q.get("bg") ?? "000000").replace(/[^0-9a-f]/gi, "").slice(0, 6) || "000000"}`
  const size = Math.min(1200, Math.max(48, Number(q.get("size")) || 320))
  const intro = (["full", "quick", "none"] as const).find((v) => v === q.get("intro")) ?? "full"
  const [run, setRun] = useState(0)

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === "r" || e.key === "R") setRun((n) => n + 1) }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [])

  return (
    <div className="rl-stage" style={{ background: bg }} onClick={() => setRun((n) => n + 1)}>
      <RubixLoader key={run} size={size} intro={intro} wordmark={q.get("wordmark") !== "0"} label={q.get("label") ?? undefined} />
    </div>
  )
}
