import { create } from "zustand"

/** Whether the top bar's target picker is open, and why (shown at its top). */
export const useTargetPicker = create<{ open: boolean; reason?: string; show: (reason?: string) => void; hide: () => void }>()((set) => ({
  open: false,
  show: (reason) => set({ open: true, reason }),
  hide: () => set({ open: false, reason: undefined }),
}))
