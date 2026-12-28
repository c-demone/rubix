import { shareDiagram } from "./agents"
import { create } from "zustand"
import { deleteAllChats, deleteChat, getBackend, getChat, listChats, pruneChats, saveChat, type ChatSummary } from "../lib/api"
import { chatTitle, stepDetail, streamChat, type ChatMessage, type ChatUsage } from "../lib/assistant"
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
  /** The diagram this chat is about, and the chat's own ID once it has a message. */
  diagramId?: string
  chatId?: string
  /** This diagram's saved chats, newest first (the open one too). */
  chats: ChatSummary[]
  /** Why a chat couldn't be saved or read. */
  historyError: string
  send: (text: string) => Promise<void>
  stop: () => void
  /** New chat. The one before stays in the history. */
  clear: () => void
  /** The open diagram changed: puts its last chat back. */
  openDiagram: (id: string | undefined) => Promise<void>
  openChat: (id: string) => Promise<void>
  removeChat: (id: string) => Promise<void>
  /** Settings › Assistant › Delete all chats: every diagram's. */
  removeAll: () => Promise<void>
}

const EMPTY = { items: [] as ChatItem[], usage: { input: 0, output: 0 }, chatId: undefined, busy: false }

let abort: AbortController | undefined
/** Counts answers and chat switches: an answer still arriving for an older one is dropped. */
let turn = 0
/** Saves run one after another, so an older copy never lands on a newer one. */
let saving: Promise<unknown> = Promise.resolve()

const message = (e: unknown) => (e instanceof Error ? e.message : String(e))

/**
 * The assistant's conversation. Each diagram has its own chats; rubixd keeps
 * them on this computer for the number of days in Settings › Assistant.
 */
export const useAssistant = create<State>((set, get) => {
  /** Leaves the chat on screen: stops an answer still arriving, whose words so far are saved. */
  const leave = () => { turn++; abort?.abort() }

  const save = () => {
    const { diagramId, chatId, items, usage } = get()
    if (!diagramId || !chatId || !items.length || useSettings.getState().keepChatDays < 1) return
    saving = saving.then(async () => {
      try {
        const sum = await saveChat(await getBackend(), diagramId, chatId, { title: chatTitle(items), items, usage })
        if (get().diagramId === diagramId) set((s) => ({ chats: [sum, ...s.chats.filter((c) => c.id !== sum.id)], historyError: "" }))
      } catch (e) {
        set({ historyError: `This chat couldn't be saved: ${message(e)}` })
      }
    })
  }

  return {
    ...EMPTY,
    draft: "",
    setDraft: (draft) => set({ draft }),
    chats: [],
    historyError: "",

    send: async (text) => {
      const q = text.trim()
      if (!q || get().busy) return
      const mine = ++turn
      /** Applies a change only while this answer's chat is still the one on screen. */
      const here = (f: (s: State) => Partial<State>) => { if (mine === turn) set(f) }
      set((s) => ({ items: [...s.items, { kind: "user", text: q }], busy: true, chatId: s.chatId ?? crypto.randomUUID() }))
      save()
      // The model sees the words only; tool steps stay in rubixd.
      const history: ChatMessage[] = get().items.flatMap((i) =>
        i.kind === "user" || i.kind === "assistant" ? [{ role: i.kind, text: i.text }] : [])
      const { provider, model, baseUrl } = useSettings.getState().llm
      const before = get().usage
      abort = new AbortController()
      try {
        await shareDiagram() // an edit made a moment ago may not have been sent yet
        await streamChat(history, { provider: provider === "none" ? "local" : provider, model, baseUrl }, {
          text: (t) => { here((s) => ({ items: [...s.items, { kind: "assistant", text: t }] })); if (mine === turn) save() },
          tool: (tool, failed, detail) => here((s) => ({ items: [...s.items, { kind: "tool", tool, failed, ...stepDetail(detail) }] })),
          usage: (u) => here(() => ({ usage: { input: before.input + u.input, output: before.output + u.output } })),
        }, abort.signal)
      } catch (e) {
        const msg = (e as Error).name === "AbortError" ? "Stopped." : message(e)
        here((s) => ({ items: [...s.items, { kind: "error", text: msg }] }))
      } finally {
        if (mine === turn) { set({ busy: false }); save() }
      }
    },
    stop: () => abort?.abort(),
    clear: () => { leave(); set(EMPTY) },

    openDiagram: async (id) => {
      const s = get()
      if (id === s.diagramId) return
      if (!s.diagramId && s.items.length) {
        // Said before any diagram was open: it belongs to the one that opened.
        set({ diagramId: id, chatId: s.chatId ?? crypto.randomUUID() })
        save()
        return
      }
      leave()
      const at = turn
      set({ ...EMPTY, diagramId: id, chats: [], historyError: "" })
      if (!id) return
      try {
        await saving // a chat just left behind may be this diagram's
        const chats = await listChats(await getBackend(), id)
        if (get().diagramId !== id) return
        set((x) => ({ chats: x.chats.length ? x.chats : chats }))
        // Unless they've started typing to it already, carry on where they left off.
        if (chats.length && turn === at) await get().openChat(chats[0].id)
      } catch { /* no history to show; saving will say if something is wrong */ }
    },

    openChat: async (id) => {
      const { diagramId, chatId } = get()
      if (!diagramId || id === chatId) return
      leave()
      const at = turn
      try {
        const c = await getChat(await getBackend(), diagramId, id)
        if (turn === at) set({ items: c.items as ChatItem[], usage: c.usage, chatId: id, busy: false, historyError: "" })
      } catch (e) {
        if (turn === at) set({ busy: false, historyError: `That chat couldn't be opened: ${message(e)}` })
      }
    },

    removeChat: async (id) => {
      const { diagramId, chatId } = get()
      if (!diagramId) return
      if (id === chatId) { leave(); set(EMPTY) }
      try {
        await saving
        await deleteChat(await getBackend(), diagramId, id)
        set((s) => ({ chats: s.chats.filter((c) => c.id !== id), historyError: "" }))
      } catch (e) {
        set({ historyError: `That chat couldn't be deleted: ${message(e)}` })
      }
    },

    removeAll: async () => {
      leave()
      set(EMPTY)
      await saving
      await deleteAllChats(await getBackend())
      set({ chats: [], historyError: "" })
    },
  }
})

/** Removes chats past their days, and drops them from the list. 0 days (not saving) removes nothing. */
export async function pruneOldChats(): Promise<number> {
  const days = useSettings.getState().keepChatDays
  if (days < 1) return 0
  const b = await getBackend()
  const { removed } = await pruneChats(b, days)
  const { diagramId } = useAssistant.getState()
  if (removed && diagramId) {
    const chats = await listChats(b, diagramId)
    if (useAssistant.getState().diagramId === diagramId) useAssistant.setState({ chats })
  }
  return removed
}
