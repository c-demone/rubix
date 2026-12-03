import { describe, expect, it } from "vitest"
import type { Finding } from "../lib/api"
import { merge } from "./review"

const f = (rule: string, severity: Finding["severity"]): Finding => ({ rule, severity, message: rule, source: "t" })

describe("merge", () => {
  it("adds preflight findings by severity and recounts", () => {
    const { findings, counts } = merge([f("a", "error"), f("b", "warning"), f("c", "info")], [f("preflight.size", "warning")])
    expect(findings!.map((x) => x.rule)).toEqual(["a", "b", "preflight.size", "c"])
    expect(counts).toEqual({ error: 1, warning: 2, info: 1 })
  })
  it("waits for Review before showing anything", () => {
    expect(merge(null, [f("preflight.quota", "warning")])).toEqual({ findings: null, counts: { error: 0, warning: 0, info: 0 } })
  })
})
