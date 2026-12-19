import { create } from "zustand"

/** Whether File › Write Design Doc… (or the Assistant's button) has the dialog open. */
export const useDesignDoc = create<{ open: boolean; setOpen: (open: boolean) => void }>((set) => ({ open: false, setOpen: (open) => set({ open }) }))
