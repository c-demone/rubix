import { create } from "zustand"
import { estimateCost, getBackend, type CostEstimate } from "../lib/api"
import type { Diagram } from "../types/ir"

interface CostState {
  /** The latest estimate for the current diagram; null until rubixd answers. */
  estimate: CostEstimate | null
  loading: boolean
  /** Asks rubixd for an estimate; debounced, late answers dropped. */
  update: (d: Diagram, currency: string) => void
}

let timer: ReturnType<typeof setTimeout> | undefined
let seq = 0

export const useCost = create<CostState>()((set) => ({
  estimate: null,
  loading: false,
  update: (d, currency) => {
    clearTimeout(timer)
    const mine = ++seq
    set({ loading: true })
    // Prices change rarely and each call may reach Azure: wait for a pause in editing.
    timer = setTimeout(async () => {
      try {
        const estimate = await estimateCost(await getBackend(), d, currency)
        if (mine === seq) set({ estimate, loading: false })
      } catch {
        if (mine === seq) set({ estimate: null, loading: false })
      }
    }, 700)
  },
}))
