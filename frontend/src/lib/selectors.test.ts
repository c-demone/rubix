import { readdirSync, readFileSync, statSync } from "node:fs"
import { join } from "node:path"
import { describe, expect, it } from "vitest"

// A store selector that builds a new array or object on every call never
// settles: React re-renders until "Maximum update depth exceeded" and the
// app goes blank (the category legend did this). Select the stored value
// and derive from it outside the selector, or return a string or number.
const BAD = /use[A-Z]\w*\(\s*\(?\s*s\s*\)?\s*=>[^\n]*?\.(map|filter|slice|concat|flatMap)\([^\n]*\)\s*\)(?!\.join)/

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((f) => {
    const p = join(dir, f)
    if (statSync(p).isDirectory()) return files(p)
    return /\.tsx?$/.test(f) && !/\.test\./.test(f) ? [p] : []
  })
}

describe("store selectors", () => {
  it("never build a new array in the selector", () => {
    const offenders = files(join(__dirname, "..")).flatMap((f) =>
      readFileSync(f, "utf8").split("\n").map((l, i) => [f, i + 1, l] as const).filter(([, , l]) => BAD.test(l) && !l.includes(".join(")))
    expect(offenders.map(([f, n, l]) => `${f}:${n}: ${l.trim()}`)).toEqual([])
  })
})
