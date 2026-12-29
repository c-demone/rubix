import { afterEach, describe, expect, it, vi } from "vitest"
import type { Diagram } from "../types/ir"
import { asNew, baseName, blank, fromText, slug, toText } from "./diagramFile"

describe("diagram files", () => {
  it("round-trips a diagram", () => {
    const d = blank()
    d.resources.push({ id: "rg", type: "management.resource_group", name: "rg", provider: "azure", properties: {}, canvas: { x: 1, y: 2, width: 3, height: 4 } })
    const back = fromText(toText(d))
    expect(back.resources).toEqual(d.resources)
    expect(back.metadata.id).toBe(d.metadata.id)
  })

  afterEach(() => vi.useRealTimers())

  it("writes the same diagram the same way, whatever order its keys are in", () => {
    const at = "2026-12-01T00:00:00.000Z"
    vi.useFakeTimers({ toFake: ["Date"] })
    vi.setSystemTime(new Date("2026-12-02T12:00:00.000Z"))
    const a = {
      version: "2.0.0",
      metadata: { id: "d", name: "n", provider: "azure", region: "canadacentral", created_at: at, updated_at: at },
      resources: [
        { id: "vm", type: "compute.virtual_machine", name: "vm-1", provider: "azure", container_id: "snet",
          properties: { os: "ubuntu-22.04", tags: { owner: "c", env: "dev" }, azure: { size: "Standard_B1s" } }, canvas: { x: 10.4, y: -0.2 } },
        { id: "rg", type: "management.resource_group", name: "rg", provider: "azure", properties: {}, canvas: { x: 0, y: 0, width: 300.6, height: 200 } },
      ],
      edges: [{ id: "e1", source: "vm", target: "nsg", relationship: "protected_by" }],
    } as unknown as Diagram
    // Same content, keys scrambled, a sub-pixel nudge and an empty value.
    const b = {
      edges: [{ relationship: "protected_by", target: "nsg", source: "vm", id: "e1" }],
      resources: [
        { canvas: { y: 0.3, x: 9.6 }, properties: { tags: { env: "dev", owner: "c" }, os: "ubuntu-22.04", azure: { size: "Standard_B1s" } },
          container_id: "snet", provider: "azure", name: "vm-1", type: "compute.virtual_machine", id: "vm", region: undefined },
        { canvas: { height: 200, width: 300.6, y: 0, x: 0 }, properties: {}, provider: "azure", name: "rg", type: "management.resource_group", id: "rg" },
      ],
      metadata: { updated_at: at, created_at: at, region: "canadacentral", provider: "azure", name: "n", id: "d", description: null },
      version: "2.0.0",
    } as unknown as Diagram
    const ta = toText(a)
    expect(toText(b)).toBe(ta)
    // Reading it back and writing it again changes nothing.
    expect(toText(fromText(ta))).toBe(ta)
    // Fixed order where it helps a reader, sorted keys elsewhere, whole pixels, resource order kept.
    expect(ta).toBe(`{
  "version": "2.0.0",
  "metadata": {
    "id": "d",
    "name": "n",
    "provider": "azure",
    "region": "canadacentral",
    "created_at": "${at}",
    "updated_at": "2026-12-02T12:00:00.000Z"
  },
  "resources": [
    {
      "id": "vm",
      "type": "compute.virtual_machine",
      "name": "vm-1",
      "provider": "azure",
      "container_id": "snet",
      "properties": {
        "azure": {
          "size": "Standard_B1s"
        },
        "os": "ubuntu-22.04",
        "tags": {
          "env": "dev",
          "owner": "c"
        }
      },
      "canvas": {
        "x": 10,
        "y": 0
      }
    },
    {
      "id": "rg",
      "type": "management.resource_group",
      "name": "rg",
      "provider": "azure",
      "properties": {},
      "canvas": {
        "x": 0,
        "y": 0,
        "width": 301,
        "height": 200
      }
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "vm",
      "target": "nsg",
      "relationship": "protected_by"
    }
  ]
}
`)
  })

  it("rejects what isn't a diagram, saying why", () => {
    expect(() => fromText("{nope", "notes.txt")).toThrow(/notes.txt isn't valid JSON/)
    expect(() => fromText(`{"hello":1}`)).toThrow(/isn't a Rubix diagram/)
    expect(() => fromText(`{"version":"3.0.0","metadata":{},"resources":[]}`)).toThrow(/newer Rubix/)
  })

  it("tolerates a resource without properties", () => {
    const d = { version: "2.0.0", metadata: {}, resources: [{ id: "a", type: "network.vpc", name: "a" }] }
    expect(fromText(JSON.stringify(d)).resources[0].properties).toEqual({})
  })

  it("tolerates a diagram without edges", () => {
    expect(fromText(`{"version":"2.0.0","metadata":{"id":"x"},"resources":[]}`).edges).toEqual([])
  })

  it("makes names and copies", () => {
    expect(slug("HPC cluster (Slurm)")).toBe("hpc-cluster-slurm")
    expect(slug("***")).toBe("diagram")
    expect(baseName("/home/c/designs/web-tier.rbx")).toBe("web-tier")
    expect(baseName("C:\\Users\\c\\hpc.rbx")).toBe("hpc")
    expect(baseName("old.rubix.json")).toBe("old")
    expect(baseName("export.json")).toBe("export")
    const d = blank()
    const c = asNew(d, "Copy")
    expect(c.metadata.id).not.toBe(d.metadata.id)
    expect(c.metadata.name).toBe("Copy")
  })
})
