import { describe, expect, it } from "vitest"
import { readEvents, tokens } from "./assistant"

const stream = (...chunks: string[]) => new ReadableStream<Uint8Array>({
  start(c) { for (const s of chunks) c.enqueue(new TextEncoder().encode(s)); c.close() },
})

describe("readEvents", () => {
  it("delivers text, tools and usage, split across chunks, and stops at done", async () => {
    const got: string[] = []
    await readEvents(stream(
      'event: usage\ndata: {"usage":{"input":10,"output":2}}\n\nevent: te',
      'xt\ndata: {"text":"Checking."}\n\n',
      'event: tool\ndata: {"tool":"propose_change","detail":"p1"}\n\nevent: done\ndata: {}\n\n',
      'event: text\ndata: {"text":"after done"}\n\n',
    ), {
      text: (t) => got.push(`text:${t}`),
      tool: (n, f, d) => got.push(`tool:${n}:${f}:${d}`),
      usage: (u) => got.push(`usage:${u.input}/${u.output}`),
    })
    expect(got).toEqual(["usage:10/2", "text:Checking.", "tool:propose_change:false:p1"])
  })

  it("rejects with the assistant's message on error", async () => {
    const noop = { text: () => {}, tool: () => {}, usage: () => {} }
    await expect(readEvents(stream('event: error\ndata: {"message":"the provider refused the key"}\n\n'), noop))
      .rejects.toThrow("refused the key")
  })

  it("abbreviates token counts", () => {
    expect([tokens(950), tokens(1234), tokens(45678)]).toEqual(["950", "1.2k", "46k"])
  })
})
