import { create } from "zustand"
import { closeTerminal, getBackend, openTerminal, type TerminalSession } from "../lib/api"
import { useDiagram } from "./diagram"
import { useDeploy } from "./deploy"

/**
 * The terminal panel's session: one shell at a time, on a deployed VM,
 * through Azure Bastion. Opening shows the dock's Terminal tab.
 */
interface TerminalState {
  session?: TerminalSession
  /** The VM box being connected to, while opening. */
  opening?: string
  error?: string
  ended: boolean
  open: (vmId: string, connection: string) => Promise<void>
  close: () => void
  markEnded: () => void
}

export const useTerminal = create<TerminalState>()((set, get) => ({
  ended: false,
  open: async (vmId, connection) => {
    const d = useDiagram.getState().snapshot()
    if (!d) return
    get().close()
    set({ opening: vmId, error: undefined, ended: false })
    useDeploy.getState().toggle(true)
    useDeploy.getState().setMinimized(false)
    try {
      const session = await openTerminal(await getBackend(), { diagram: d, connection, resource: vmId, cols: 100, rows: 30 })
      set({ session, opening: undefined })
    } catch (e) {
      set({ opening: undefined, error: e instanceof Error ? e.message : String(e) })
    }
  },
  close: () => {
    const s = get().session
    if (s) void getBackend().then((b) => closeTerminal(b, s.id)).catch(() => {})
    set({ session: undefined, opening: undefined, error: undefined, ended: false })
  },
  markEnded: () => set({ ended: true }),
}))
