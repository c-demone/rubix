import { useEffect, useRef } from "react"
import { Terminal } from "@xterm/xterm"
import { FitAddon } from "@xterm/addon-fit"
import "@xterm/xterm/css/xterm.css"
import { getBackend, streamTerminal, terminalInput, terminalResize } from "../../lib/api"
import { useTerminal } from "../../state/terminal"

/**
 * The dock's Terminal tab: a shell on a deployed VM through Azure Bastion
 * (right-click a VM › Open terminal). Closing the tab's session closes the
 * SSH session and the tunnel.
 */
export function TerminalTab() {
  const { session, opening, error, ended, close } = useTerminal()
  const host = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!session || !host.current) return
    const term = new Terminal({ fontSize: 13, cursorBlink: true, fontFamily: "ui-monospace, SFMono-Regular, Menlo, monospace",
      theme: { background: "#0b1220" } })
    const fit = new FitAddon()
    term.loadAddon(fit)
    term.open(host.current)
    let stop = () => {}
    let live = true
    void getBackend().then((b) => {
      if (!live) return
      stop = streamTerminal(b, session.id, (bytes) => term.write(bytes), () => useTerminal.getState().markEnded())
      term.onData((d) => { void terminalInput(b, session.id, d).catch(() => {}) })
      const resize = () => {
        try { fit.fit() } catch { return }
        void terminalResize(b, session.id, term.cols, term.rows).catch(() => {})
      }
      resize()
      const ro = new ResizeObserver(resize)
      if (host.current) ro.observe(host.current)
      const prev = stop
      stop = () => { prev(); ro.disconnect() }
    })
    term.focus()
    return () => { live = false; stop(); term.dispose() }
  }, [session])

  if (opening) return <div className="rx-log dim">Opening a Bastion tunnel and signing in over SSH… (the first time can take a minute while the Azure CLI adds its Bastion extension)</div>
  if (error) return <div className="rx-log"><p className="err">{error}</p><button className="rx-btn" onClick={close}>Dismiss</button></div>
  if (!session) return <div className="rx-log dim">No terminal open. Right-click a deployed Linux VM › <b>Open terminal</b>: it connects through the diagram's Azure Bastion (Standard or Premium, Native client on), with no public IP needed.</div>
  return (
    <div className="rx-term">
      <div className="rx-term__bar">
        <span><b>{session.user}@{session.vm}</b> <span className="dim">via {session.bastion}{session.host_key ? ` · host key ${session.host_key}` : ""}{ended ? " · session ended" : ""}</span></span>
        <button className="rx-btn" onClick={close}>{ended ? "Close" : "Disconnect"}</button>
      </div>
      <div className="rx-term__screen" ref={host} />
    </div>
  )
}
