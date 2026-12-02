import { create } from "zustand"
import type { ResourceType } from "../types/ir"

interface ToolboxState {
  open: boolean
  /** Type being dragged from the toolbox, so valid containers can light up. */
  dragging: ResourceType | null
  /** Short message near the canvas, e.g. "A virtual machine goes inside a subnet". */
  hint: string | null
  setOpen: (open: boolean) => void
  toggle: () => void
  setDragging: (t: ResourceType | null) => void
  say: (hint: string | null) => void
}

let hintTimer: ReturnType<typeof setTimeout> | undefined

export const useToolbox = create<ToolboxState>()((set) => ({
  open: false,
  dragging: null,
  hint: null,
  setOpen: (open) => set({ open }),
  toggle: () => set((s) => ({ open: !s.open })),
  setDragging: (dragging) => set({ dragging }),
  say: (hint) => {
    clearTimeout(hintTimer)
    set({ hint })
    if (hint) hintTimer = setTimeout(() => set({ hint: null }), 3500)
  },
}))
