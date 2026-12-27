import { create } from "zustand"

/** What can show in the panel to the right of the canvas, as tabs. */
export type RightTab = "inspector" | "review" | "assistant"

/** The order tabs are drawn in; it doesn't change as they come and go. */
export const TAB_ORDER: RightTab[] = ["inspector", "review", "assistant"]

interface RightPanelState {
  /** Most recently shown first. Holds closed tabs too: which are open lives in each one's own store. */
  recent: RightTab[]
  /** Puts a tab in front (it still has to be open to show). */
  bring: (tab: RightTab) => void
}

export const useRightPanel = create<RightPanelState>()((set) => ({
  recent: TAB_ORDER,
  bring: (tab) => set((s) => (s.recent[0] === tab ? s : { recent: [tab, ...s.recent.filter((t) => t !== tab)] })),
}))

/** The tab in front: the open one shown last. Closing it uncovers the one before. */
export function frontTab(recent: RightTab[], open: Record<RightTab, boolean>): RightTab | undefined {
  return recent.find((t) => open[t])
}
