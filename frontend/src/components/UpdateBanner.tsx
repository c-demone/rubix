import { useEffect } from "react"
import { useSettings } from "../state/settings"
import { useUpdates } from "../state/updates"
import "./updateBanner.css"

/**
 * Listens to the desktop app's updater and shows one small notice when a new
 * version is ready to install (Windows, AppImage) or out to download (macOS,
 * .deb). "Later" hides it until the next version.
 */
export function UpdateBanner() {
  const auto = useSettings((s) => s.autoUpdate)
  const { status, later, set, putOff } = useUpdates()
  const u = window.rubix?.updates

  useEffect(() => {
    if (!u) return
    void u.status().then(set)
    return u.onStatus(set)
  }, [u, set])
  useEffect(() => { void u?.configure(auto) }, [u, auto])

  if (!u || !status?.version || status.version === later) return null
  if (status.state !== "ready" && status.state !== "available") return null
  const ready = status.state === "ready"
  return (
    <div className="rx-update" role="status">
      <span>{ready ? <>Rubix <b>{status.version}</b> is ready.</> : <>Rubix <b>{status.version}</b> is out.</>}</span>
      <button className="rx-btn apply" onClick={() => void (ready ? u.install() : u.open())}>{ready ? "Restart to update" : "Download"}</button>
      <button className="rx-link" onClick={() => putOff(status.version)}>Later</button>
    </div>
  )
}
