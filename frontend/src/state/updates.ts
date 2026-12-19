import { create } from "zustand"
import type { UpdateStatus } from "../lib/updates"

/** The desktop app's update status, and which version's notice was put off. */
export const useUpdates = create<{ status: UpdateStatus | null; later: string | null; set: (s: UpdateStatus) => void; putOff: (v?: string) => void }>((set) => ({
  status: null,
  later: null,
  set: (status) => set({ status }),
  putOff: (v) => set({ later: v ?? null }),
}))
