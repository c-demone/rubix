import { describe, expect, it } from "vitest"
import { readEvents, tokens, chatTitle, chatWhen } from "./assistant"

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

describe("assistant text helpers", () => {
  it("reads a step's detail: a proposal or a draft sent back", async () => {
    const { stepDetail } = await import("./assistant")
    expect(stepDetail("p1")).toEqual({ proposal: "p1" })
    expect(stepDetail("draft:3")).toEqual({ draftProblems: 3 })
    expect(stepDetail()).toEqual({})
  })

  it("writes an Explain message the demo assistant can read the rule from", async () => {
    const { explainMessage } = await import("./assistant")
    const m = explainMessage({ rule: "net.ssh-from-internet", message: "vm accepts SSH", resource: "vm-1", severity: "error" }, "vm-login")
    expect(m.startsWith("Explain this finding")).toBe(true)
    expect(m).toContain("rule `net.ssh-from-internet` on `vm-1` (vm-login)")
  })

  it("turns the Markdown models write into paragraphs, list items, bold and code, and nothing else", async () => {
    const { miniMarkdown } = await import("./assistant")
    const b = miniMarkdown("## Title\n**Bold** and `code`\n\n- one\n2. two\n<script>x</script>")
    expect(b).toEqual([
      { kind: "p", parts: [{ t: "text", s: "Title\n" }, { t: "b", s: "Bold" }, { t: "text", s: " and " }, { t: "code", s: "code" }] },
      { kind: "li", parts: [{ t: "text", s: "one" }] },
      { kind: "li", parts: [{ t: "text", s: "two" }] },
      { kind: "p", parts: [{ t: "text", s: "<script>x</script>" }] },
    ])
  })
})

describe("chat list", () => {
  it("names a chat by its first question and says when it was used", () => {
    expect(chatTitle([{ kind: "user", text: " Build\n a  web app " }])).toBe("Build a web app")
    expect(chatTitle([{ kind: "user", text: "x".repeat(200) }])).toHaveLength(80)
    const now = new Date(2026, 11, 26, 22, 0)
    expect(chatWhen(new Date(2026, 11, 26, 9, 5).toISOString(), now)).toMatch(/^Today, /)
    expect(chatWhen(new Date(2026, 11, 25, 23, 59).toISOString(), now)).toMatch(/^Yesterday, /)
    expect(chatWhen(new Date(2025, 5, 1).toISOString(), now)).toContain("2025")
  })
})
