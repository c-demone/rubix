import { create } from "zustand"
import { stepDetail, streamChat, type ChatMessage, type ChatUsage } from "../lib/assistant"
import { useSettings } from "./settings"

/** One line of the chat: words from either side, or a tool step. */
export type ChatItem =
  | { kind: "user" | "assistant"; text: string }
  | { kind: "tool"; tool: string; failed: boolean; proposal?: string; draftProblems?: number }
  | { kind: "error"; text: string }

interface State {
  items: ChatItem[]
  busy: boolean
  /** What's typed but not sent: kept here so closing the panel doesn't lose it. */
  draft: string
  setDraft: (text: string) => void
  /** Tokens used by this conversation so far. */
  usage: ChatUsage
  send: (text: string) => Promise<void>
  stop: () => void
  clear: () => void
}

let abort: AbortController | undefined

/** The conversation is kept while the app runs, so closing the panel loses nothing. */
export const useAssistant = create<State>((set, get) => ({
  items: [],
  busy: false,
  draft: "",
  setDraft: (draft) => set({ draft }),
  usage: { input: 0, output: 0 },
  send: async (text) => {
    const q = text.trim()
    if (!q || get().busy) return
    set((s) => ({ items: [...s.items, { kind: "user", text: q }], busy: true }))
    // The model sees the words only; tool steps stay in rubixd.
    const history: ChatMessage[] = get().items.flatMap((i) =>
      i.kind === "user" || i.kind === "assistant" ? [{ role: i.kind, text: i.text }] : [])
    const { provider, model, baseUrl } = useSettings.getState().llm
    const before = get().usage
    abort = new AbortController()
    try {
      await streamChat(history, { provider: provider === "none" ? "local" : provider, model, baseUrl }, {
        text: (t) => set((s) => ({ items: [...s.items, { kind: "assistant", text: t }] })),
        tool: (tool, failed, detail) => set((s) => ({ items: [...s.items, { kind: "tool", tool, failed, ...stepDetail(detail) }] })),
        usage: (u) => set({ usage: { input: before.input + u.input, output: before.output + u.output } }),
      }, abort.signal)
    } catch (e) {
      const msg = (e as Error).name === "AbortError" ? "Stopped." : (e as Error).message
      set((s) => ({ items: [...s.items, { kind: "error", text: msg }] }))
    } finally {
      set({ busy: false })
    }
  },
  stop: () => abort?.abort(),
  clear: () => { abort?.abort(); set({ items: [], usage: { input: 0, output: 0 } }) },
}))
