import { describe, expect, it } from "vitest"

// A store selector that builds a new array or object on every call never
// settles: React re-renders until "Maximum update depth exceeded" and the
// app goes blank (the category legend did this). Select the stored value
// and derive from it outside the selector, or return a string or number.
const BAD = /use[A-Z]\w*\(\s*\(?\s*s\s*\)?\s*=>[^\n]*?\.(map|filter|slice|concat|flatMap)\([^\n]*\)\s*\)/

// Every source file's text, read by Vite at test time.
const sources = import.meta.glob(["../**/*.ts", "../**/*.tsx", "!../**/*.test.*"], { query: "?raw", import: "default", eager: true }) as Record<string, string>

describe("store selectors", () => {
  it("never build a new array in the selector", () => {
    expect(Object.keys(sources).length).toBeGreaterThan(50)
    const offenders: string[] = []
    for (const [file, text] of Object.entries(sources)) {
      text.split("\n").forEach((line, i) => {
        if (BAD.test(line) && !line.includes(".join(")) offenders.push(`${file}:${i + 1}: ${line.trim()}`)
      })
    }
    expect(offenders).toEqual([])
  })
})
