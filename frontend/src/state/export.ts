import { create } from "zustand"

/** Whether File › Export… is open. */
export const useExport = create<{ open: boolean; setOpen: (open: boolean) => void }>((set) => ({ open: false, setOpen: (open) => set({ open }) }))
