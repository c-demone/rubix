import { beforeEach, describe, expect, it, vi } from "vitest"
import type { ChatEvents, ChatMessage, ChatModel } from "../lib/assistant"

const calls: { messages: ChatMessage[]; model: ChatModel }[] = []
vi.mock("../lib/assistant", async (orig) => ({
  ...(await orig<typeof import("../lib/assistant")>()),
  streamChat: async (messages: ChatMessage[], model: ChatModel, on: ChatEvents) => {
    calls.push({ messages, model })
    on.usage({ input: 100, output: 20 })
    on.tool("review", false)
    on.text("All clear.")
  },
}))

type Saved = { id: string; title: string; updated: string; items: unknown[]; usage: { input: number; output: number } }
const disk = new Map<string, Map<string, Saved>>()
let clock = 0
const shared: (string | null)[] = []
vi.mock("../lib/api", async (orig) => ({
  ...(await orig<typeof import("../lib/api")>()),
  getBackend: async () => ({ baseUrl: "", token: "" }),
  agentOpen: async (_: unknown, name: string) => void shared.push(name),
  agentClose: async () => void shared.push(null),
  listChats: async (_: unknown, d: string) => [...(disk.get(d)?.values() ?? [])].sort((a, b) => b.updated.localeCompare(a.updated)),
  getChat: async (_: unknown, d: string, id: string) => disk.get(d)!.get(id)!,
  saveChat: async (_: unknown, d: string, id: string, c: Omit<Saved, "id" | "updated">) => {
    const s = { ...structuredClone(c), id, updated: String(++clock).padStart(4, "0") }
    disk.set(d, (disk.get(d) ?? new Map()).set(id, s))
    return s
  },
  deleteChat: async (_: unknown, d: string, id: string) => void disk.get(d)?.delete(id),
}))

import { useAssistant } from "./assistant"
import { useSettings } from "./settings"

describe("assistant chat", () => {
  beforeEach(async () => {
    calls.length = 0
    shared.length = 0
    disk.clear()
    useSettings.getState().setKeepChatDays(30)
    useAssistant.getState().clear()
    await useAssistant.getState().openDiagram(undefined)
  })

  it("sends only the words, with the chosen model, and keeps the steps and tokens", async () => {
    useSettings.getState().setLlm({ provider: "gemini", model: "gemini-2.5-pro", baseUrl: "" })
    await useAssistant.getState().send("check it")
    await useAssistant.getState().send("and again")
    const s = useAssistant.getState()
    expect(s.items.map((i) => i.kind)).toEqual(["user", "tool", "assistant", "user", "tool", "assistant"])
    expect(calls[1].messages).toEqual([
      { role: "user", text: "check it" }, { role: "assistant", text: "All clear." }, { role: "user", text: "and again" }])
    expect(calls[0].model.provider).toBe("gemini")
    expect(s.usage).toEqual({ input: 200, output: 40 })
    expect(s.busy).toBe(false)
    expect(shared.length).toBeGreaterThanOrEqual(2) // rubixd has the diagram as it is before each answer
  })

  const texts = () => useAssistant.getState().items.flatMap((i) => ("text" in i ? [i.text] : []))
  const settled = () => vi.waitFor(() => expect(useAssistant.getState().chats.length).toBeGreaterThan(0))

  it("gives each diagram its own chat, and brings the last one back", async () => {
    const a = useAssistant.getState
    await a().openDiagram("web")
    await a().send("about web")
    await a().openDiagram("hpc")
    expect(texts()).toEqual([])
    await a().send("about hpc")
    await a().openDiagram("web")
    expect(texts()).toEqual(["about web", "All clear."])
    expect(a().usage).toEqual({ input: 100, output: 20 })
    // Carrying on adds to the same chat, with the earlier words.
    await a().send("and now?")
    expect(calls.at(-1)!.messages.map((m) => m.text)).toEqual(["about web", "All clear.", "and now?"])
    await vi.waitFor(() => expect([...disk.get("web")!.values()].map((c) => c.items.length)).toEqual([6]))
  })

  it("keeps the chat before a new one, to reopen or delete", async () => {
    const a = useAssistant.getState
    await a().openDiagram("web")
    await a().send("first")
    a().clear()
    await a().send("second")
    await vi.waitFor(() => expect(a().chats.map((c) => c.title)).toEqual(["second", "first"]))
    await a().openChat(a().chats[1].id)
    expect(texts()[0]).toBe("first")
    await a().removeChat(a().chatId!)
    expect(a().items).toEqual([])
    expect(a().chats.map((c) => c.title)).toEqual(["second"])
  })

  it("drops an answer that arrives after the diagram changed", async () => {
    const a = useAssistant.getState
    await a().openDiagram("web")
    const answering = a().send("slow question")
    const switching = a().openDiagram("hpc")
    await Promise.all([answering, switching])
    expect(a().items).toEqual([])
    expect(a().busy).toBe(false)
  })

  it("saves nothing at 0 days", async () => {
    useSettings.getState().setKeepChatDays(0)
    await useAssistant.getState().openDiagram("web")
    await useAssistant.getState().send("private")
    expect(disk.size).toBe(0)
  })

  it("a chat started with no diagram belongs to the one that opens", async () => {
    await useAssistant.getState().send("build me something")
    await useAssistant.getState().openDiagram("new")
    await settled()
    expect(texts()[0]).toBe("build me something")
    expect(disk.get("new")!.size).toBe(1)
  })
})
