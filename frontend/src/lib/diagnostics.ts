import { useDiagram } from "../state/diagram"
import { useDocument } from "../state/document"
import { getBackend, getDiagnostics } from "./api"

/** The app's own details, added to what the backend reports. */
export function clientInfo() {
  return {
    app: window.rubix ? "desktop" : "browser",
    user_agent: navigator.userAgent,
    screen: `${window.innerWidth}×${window.innerHeight} @${window.devicePixelRatio}x`,
  }
}

/** Formats the report for pasting into an issue. */
export function diagnosticsText(report: Record<string, unknown>, client: Record<string, unknown>) {
  return "```json\n" + JSON.stringify({ ...report, client }, null, 2) + "\n```\n"
}

/**
 * Help › Copy Diagnostics: puts versions, connections, recent runs and the
 * open diagram (secrets removed, IDs and emails masked) on the clipboard.
 */
export async function copyDiagnostics() {
  try {
    const report = await getDiagnostics(await getBackend(), useDiagram.getState().diagram)
    await navigator.clipboard.writeText(diagnosticsText(report, clientInfo()))
    useDocument.setState({ info: "Diagnostics copied. Paste them into your issue: secrets are removed and IDs masked.", error: null })
  } catch (e) {
    useDocument.setState({ error: `Couldn't copy diagnostics: ${e instanceof Error ? e.message : String(e)}` })
  }
}
