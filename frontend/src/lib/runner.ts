import { cancelRun, getBackend, startRun, watchRun, type Connection } from "./api"
import type { Action } from "./events"
import { useDeploy } from "../state/deploy"
import { useDiagram } from "../state/diagram"
import { useConnections } from "../state/connections"
import { useSettings } from "../state/settings"

let stop: () => void = () => {}
let runId: string | undefined

/**
 * Starts a real run on the backend and streams its events into the dock.
 * The diagram's own target says where it deploys; conn only signs in. The
 * backend refuses if that identity can't reach the target's subscription.
 */
export async function runAction(action: Action, conn: Connection, confirm?: string, expect?: string[], release?: string[], accept?: string[]) {
  const d = useDiagram.getState().snapshot()
  if (!d) return

  stop()
  useDeploy.getState().begin(action)
  try {
    const b = await getBackend()
    const { id } = await startRun(b, {
      diagram: d, connection: conn.id, action, confirm, expect, release, accept,
      keep_versions: useSettings.getState().keepVersions,
      shared_state_for_production: useSettings.getState().prodSharedState || undefined,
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
