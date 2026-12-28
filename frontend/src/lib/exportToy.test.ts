/// <reference types="node" />
import { readFileSync } from "node:fs"
import { describe, expect, it } from "vitest"
import type { Diagram } from "../types/ir"
import { TOY_THEME, toyDocument, type ToyOptions } from "./exportToy"

const r = (id: string, type: string, container_id?: string) => ({ id, type, name: id, container_id })
const d = { resources: [r("vnet-web", "network.vpc"), r("snet-app", "network.subnet", "vnet-web"), r("vm-<1>", "compute.virtual_machine", "snet-app"), r("stdata", "storage.object")],
  edges: [{ source: "vm-<1>", target: "stdata", relationship: "connects_to" }] } as unknown as Diagram
const o: ToyOptions = { view: "toy", theme: "light", transparent: false, names: true, legend: false }

describe("the toy as a picture file", () => {
  it.each(["toy", "map"] as const)("writes every colour on its shape, so slides can read the %s", (view) => {
    for (const theme of ["light", "dark"] as const) {
      const svg = toyDocument(d, { ...o, view, theme })!
      expect(svg).not.toMatch(/class=|var\(|<style|NaN|undefined/)
      expect(svg).toContain(TOY_THEME[theme].line)
    }
  })

  it("escapes names, and leaves them out when asked", () => {
    expect(toyDocument(d, o)).toContain("vm-&lt;1&gt;")
    expect(toyDocument(d, { ...o, names: false })).not.toContain("<text")
  })

  it("has a background unless it's transparent, and a legend of what's used", () => {
    expect(toyDocument(d, o)).toContain('fill="#ffffff"/>')
    expect(toyDocument(d, { ...o, transparent: true, names: false })).not.toContain('fill="#ffffff"')
    const legend = toyDocument(d, { ...o, legend: true })!
    for (const c of ["Networking", "Compute", "Storage"]) expect(legend).toContain(c)
    expect(legend).not.toContain("Management")
  })

  it("has nothing to draw for an empty diagram", () => {
    expect(toyDocument({ resources: [], edges: [] } as unknown as Diagram, o)).toBeUndefined()
  })

  it("uses the same colours as the start screen", () => {
    const css = readFileSync(new URL("../components/templates/templates.css", import.meta.url), "utf8")
    const rule = (prefix: string) => css.split("\n").find((l) => l.startsWith(prefix + ".rx-toy{--rg"))!
    for (const [theme, prefix] of [["dark", ""], ["light", '[data-theme="light"] ']] as const)
      for (const [name, value] of Object.entries(TOY_THEME[theme])) expect(rule(prefix)).toMatch(new RegExp(`--${name}:${value.replace(".", "\\.")}[;}]`))
  })
})
