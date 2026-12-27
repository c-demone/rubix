/// <reference types="node" />
import { readFileSync, readdirSync } from "node:fs"
import { expect, it } from "vitest"

// Read from disk: Vitest hands back empty stylesheets when they're imported.
const src = new URL("../", import.meta.url)
const sheets = Object.fromEntries((readdirSync(src, { recursive: true }) as string[]).filter((f) => f.endsWith(".css"))
  .map((f) => [f, readFileSync(new URL(f.replaceAll("\\", "/"), src), "utf8")]))

/**
 * Every stylesheet loads together, so a class styled from scratch in two of
 * them mixes both. That once put the Connections page's cards on top of its
 * title (the canvas's connectivity panel used the same name).
 */
it("each class has its base style in one stylesheet", () => {
  const homes = new Map<string, Set<string>>()
  for (const [file, text] of Object.entries(sheets)) {
    for (const [, selectors] of text.replace(/\/\*[\s\S]*?\*\//g, "").matchAll(/([^{}]+)\{/g)) {
      for (const sel of selectors.split(",")) {
        const cls = /^\s*\.(rx-[\w-]+)\s*$/.exec(sel)?.[1]
        if (cls) homes.set(cls, (homes.get(cls) ?? new Set()).add(file))
      }
    }
  }
  expect(homes.size).toBeGreaterThan(200)
  expect([...homes].filter(([, files]) => files.size > 1).map(([cls, files]) => `.${cls}: ${[...files].join(", ")}`)).toEqual([])
})
