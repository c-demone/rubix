import { describe, expect, it } from "vitest"
import type { Edge, Node } from "@xyflow/react"
import { exportName, layout, toDrawio, toSVG } from "./export"

const nodes = [
  { id: "rg", type: "container", position: { x: 0, y: 0 }, style: { width: 400, height: 300 }, data: { kind: "rg", name: "rg-hpc" } },
  { id: "vnet", type: "container", parentId: "rg", position: { x: 20, y: 40 }, style: { width: 300, height: 200 }, data: { kind: "vnet", name: "vnet-hpc", subtitle: "10.0.0.0/16" } },
  { id: "vm", type: "resource", parentId: "vnet", position: { x: 30, y: 50 }, data: { kind: "vm", name: "vm-<login>", subtitle: "Ubuntu" } },
  { id: "kv", type: "resource", position: { x: 450, y: 60 }, data: { kind: "keyvault", name: "kv-hpc" } },
] as unknown as Node<Record<string, unknown>>[]
const edges = [{ id: "e1", source: "vm", target: "kv", label: "443" }] as Edge[]

describe("export", () => {
  it("lays boxes out in canvas coordinates", () => {
    const vm = layout(nodes).find((b) => b.id === "vm")!
    expect([vm.x, vm.y, vm.w, vm.h, vm.depth]).toEqual([50, 90, 150, 58, 2])
  })
  it("draws an SVG with escaped names, the line label and an optional legend", () => {
    const svg = toSVG(nodes, edges, { theme: "light", legend: true, colours: true })
    expect(svg).toContain("vm-&lt;login&gt;")
    expect(svg).toContain(">443<")
    expect(svg).toContain("COLOURS")
    expect(svg).toContain("Security and identity")
    expect(toSVG(nodes, edges, { theme: "dark", legend: false, colours: true })).not.toContain("COLOURS")
  })
  it("writes draw.io with containers as groups and relative positions", () => {
    const x = toDrawio(nodes, edges, "HPC")
    expect(x).toContain('container=1')
    expect(x).toMatch(/value="vm-&lt;login&gt;&lt;br&gt;.*parent="n4"><mxGeometry x="30" y="50"/)
    expect(x).toContain('edge="1" parent="1" source="n')
    expect(x).toContain('value="443"')
  })
  it("names files safely", () => {
    expect(exportName("HPC: prod/east", "svg")).toBe("HPC prodeast.svg")
  })
})
