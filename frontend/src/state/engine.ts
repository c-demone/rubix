import { create } from "zustand"
import { getBackend, getEngine, putEngine, type EngineConfig, type EngineStatus } from "../lib/api"

/** The engine's check, loaded at start and refreshed from Settings › Engine. */
interface EngineState {
  status?: EngineStatus
  error?: string
  busy: boolean
  load: () => Promise<void>
  save: (c: EngineConfig) => Promise<void>
}

export const useEngine = create<EngineState>((set) => ({
  busy: false,
  load: async () => {
    set({ busy: true })
    try {
      set({ status: await getEngine(await getBackend()), error: undefined })
    } catch (e) {
      set({ error: (e as Error).message })
    } finally {
      set({ busy: false })
    }
  },
  save: async (c) => {
    set({ busy: true })
    try {
      set({ status: await putEngine(await getBackend(), c), error: undefined })
    } catch (e) {
      set({ error: (e as Error).message })
    } finally {
      set({ busy: false })
    }
  },
}))

/** Whether the start-up notice should show: the engine can't run and this isn't demo mode. */
export const engineBlocked = (s?: EngineStatus) => !!s && !s.ok && !s.demo
