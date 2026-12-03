import { describe, expect, it } from "vitest"
import { asNew, baseName, blank, fromText, slug, toText } from "./diagramFile"

describe("diagram files", () => {
  it("round-trips a diagram", () => {
    const d = blank()
    d.resources.push({ id: "rg", type: "management.resource_group", name: "rg", provider: "azure", properties: {}, canvas: { x: 1, y: 2, width: 3, height: 4 } })
    const back = fromText(toText(d))
    expect(back.resources).toEqual(d.resources)
    expect(back.metadata.id).toBe(d.metadata.id)
  })

  it("rejects what isn't a diagram, saying why", () => {
    expect(() => fromText("{nope", "notes.txt")).toThrow(/notes.txt isn't valid JSON/)
    expect(() => fromText(`{"hello":1}`)).toThrow(/isn't a Rubix diagram/)
    expect(() => fromText(`{"version":"2.0.0","metadata":{},"resources":[]}`)).toThrow(/newer Rubix/)
  })

  it("tolerates a diagram without edges", () => {
    expect(fromText(`{"version":"1.0.0","metadata":{"id":"x"},"resources":[]}`).edges).toEqual([])
  })

  it("makes names and copies", () => {
    expect(slug("HPC cluster (Slurm-style)")).toBe("hpc-cluster-slurm-style")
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
