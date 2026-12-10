import { cancelRun, getBackend, startRun, watchRun, type Connection } from "./api"
import type { Action } from "./events"
import { useDeploy } from "../state/deploy"
import { useDiagram } from "../state/diagram"
import { useConnections } from "../state/connections"

let stop: () => void = () => {}
let runId: string | undefined

/**
 * Starts a real run on the backend and streams its events into the dock.
 * The diagram is pinned to the chosen connection's tenant/scope here, so the
 * backend can refuse to deploy if the signed-in identity does not match.
 */
export async function runAction(action: Action, conn: Connection, confirm?: string, expect?: string[]) {
  const d = useDiagram.getState().snapshot()
  if (!d) return
  d.metadata.target = { connection: conn.id, tenant: conn.tenant, scope: conn.scope }

  stop()
  useDeploy.getState().begin(action)
  try {
    const b = await getBackend()
    const { id } = await startRun(b, {
      diagram: d, connection: conn.id, action, confirm, expect,
      ssh_public_key: useConnections.getState().sshKeys[conn.id] || undefined,
    })
    runId = id
    stop = watchRun(b, id, (e) => useDeploy.getState().apply(e))
  } catch (err) {
    useDeploy.getState().apply({ seq: 0, time: new Date().toISOString(), kind: "end", status: "failed", message: String(err instanceof Error ? err.message : err) })
  }
}

export async function cancelCurrent() {
  if (!runId) return
  try { await cancelRun(await getBackend(), runId) } catch { /* the run may already be over */ }
}
