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

import { useAssistant } from "./assistant"
import { useSettings } from "./settings"

describe("assistant chat", () => {
  beforeEach(() => { calls.length = 0; useAssistant.getState().clear() })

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
  })
})
