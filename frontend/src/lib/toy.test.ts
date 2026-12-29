/// <reference types="node" />
import { readFileSync, readdirSync } from "node:fs"
import { describe, expect, it } from "vitest"
import type { Diagram } from "../types/ir"
import { mapSvg, toySvg } from "./toy"

const dir = new URL("../../../backend/templates/", import.meta.url)
const templates = readdirSync(dir).filter((f) => f.endsWith(".json")).map((f) => JSON.parse(readFileSync(new URL(f, dir), "utf8")) as { id: string; diagram: Diagram })
const diagram = (resources: unknown[], edges: unknown[] = []) => ({ version: "1.0.0", metadata: {}, resources, edges }) as unknown as Diagram
const r = (id: string, type: string, container_id?: string) => ({ id, type, name: id, container_id })

describe("the toy and the map", () => {
  it.each(templates.map((t) => [t.id, t.diagram] as const))("draws %s", (_, d) => {
    for (const pic of [toySvg(d), mapSvg(d)]) {
      expect(pic).toBeDefined()
      expect(pic!.viewBox).toMatch(/^-?\d+ -?\d+ \d+ \d+$/)
      expect(pic!.body).not.toMatch(/NaN|undefined|Infinity/)
    }
  })

  it("draws a plate for each network box, not the group, and a tile for each resource inside", () => {
    const d = diagram([r("rg", "management.resource_group"), r("v", "network.vpc", "rg"), r("s", "network.subnet", "v"), r("a", "compute.virtual_machine", "s"), r("b", "storage.object", "rg"), r("n", "network.security_group", "rg")],
      [{ source: "a", target: "b", relationship: "connects_to" }, { source: "a", target: "n", relationship: "connects_to" }])
    const map = mapSvg(d)!.body
    expect(map.match(/toy-area/g)).toHaveLength(2)
    expect(map.match(/translate/g)).toHaveLength(2) // the NSG is a badge, not a tile
    expect(map.match(/toy-link/g)).toHaveLength(1)
  })

  it("shows identities only when there's nothing else", () => {
    const role = r("x", "identity.role_definition")
    expect(mapSvg(diagram([role]))!.body.match(/translate/g)).toHaveLength(1)
    expect(mapSvg(diagram([role, r("a", "compute.virtual_machine")]))!.body.match(/translate/g)).toHaveLength(1)
  })

  it("puts none of the diagram's own text in the page, and skips types it doesn't know", () => {
    const evil = '"><script>alert(1)</script>'
    const d = diagram([r(evil, "compute.virtual_machine"), r("c", "constructor"), r("u", evil)], [{ source: evil, target: evil, relationship: evil }])
    for (const pic of [toySvg(d)!, mapSvg(d)!]) expect(pic.body).not.toContain("script")
    expect(mapSvg(d)!.body.match(/translate/g)).toHaveLength(1)
  })

  it("gives a company hub its own piece, with its firewall when it has one", () => {
    const hub = (properties: object) => toySvg(diagram([{ ...r("h", "network.existing_vnet"), properties }]))!.body
    expect(hub({})).toContain("stroke-dasharray")
    expect(hub({})).not.toContain("#7d2b12") // the firewall's mortar
    expect(hub({ azure: { hub_firewall_ip: "10.0.1.4" } })).toContain("#7d2b12")
    expect(hub({ azure: { hub_secured: true } })).toContain("#7d2b12")
  })

  it("draws a scale set as three servers in a row, and a disk as an open hard drive", () => {
    const body = (type: string) => toySvg(diagram([r("a", type)]))!.body
    const faces = (svg: string) => svg.match(/<path d="[^"]*Z" fill/g)!.length
    expect(faces(body("compute.scale_set"))).toBe(9) // three blocks of three faces
    expect(body("storage.block").match(/<ellipse/g)!.length).toBeGreaterThan(5) // shadow, platter, its tracks, the arm
  })

  it("has nothing to draw for an empty diagram", () => {
    expect(toySvg(diagram([]))).toBeUndefined()
    expect(mapSvg(diagram([]))).toBeUndefined()
  })
})
