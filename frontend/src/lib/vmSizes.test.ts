import { describe, expect, it } from "vitest"
import { familyOf, filterSizes, migrateSizes } from "./vmSizes"
import type { Diagram, Resource } from "../types/ir"

const vm = (id: string, size: string, override?: Record<string, unknown>): Resource =>
  ({ id, type: "compute.virtual_machine", name: id, provider: "azure", properties: { azure: { size } }, canvas: { x: 0, y: 0 }, ...(override ? { provider_override: override } : {}) })
const d = (...resources: Resource[]): Diagram =>
  ({ version: "1.0.0", metadata: { id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "" }, resources, edges: [] })

describe("VM sizes", () => {
  it("rewrites old sizes as the exact size they deployed as", () => {
    const out = migrateSizes(d(vm("a", "small"), vm("b", "xlarge", { size: "Standard_HB120rs_v3" }), vm("c", "Standard_D4s_v5"), vm("e", "large", { size: "Standard_D2s_v5", zone: "1" })))
    expect(out.resources.map((r) => r.properties.azure?.size)).toEqual(["Standard_B1s", "Standard_HB120rs_v3", "Standard_D4s_v5", "Standard_D2s_v5"])
    expect(out.resources[1].provider_override).toBeUndefined()
    expect(out.resources[3].provider_override).toEqual({ zone: "1" })
  })
  it("leaves a diagram with exact sizes as it is", () => {
    const x = d(vm("c", "Standard_D4s_v5"))
    expect(migrateSizes(x)).toBe(x)
  })
  it("groups HB, HC and HX as HPC", () => {
    expect(["Standard_HB120rs_v3", "Standard_HC44rs", "Standard_HX176rs", "Standard_NC24ads_A100_v4"].map(familyOf)).toEqual(["H", "H", "H", "N"])
  })
  it("filters by search, family and Spot", () => {
    const all = [{ value: "Standard_B2s", label: "", no_spot: true }, { value: "Standard_D2s_v5", label: "" }, { value: "Standard_D4s_v5", label: "" }]
    expect(filterSizes(all, "d4", undefined, false).map((o) => o.value)).toEqual(["Standard_D4s_v5"])
    expect(filterSizes(all, "", "B", false).map((o) => o.value)).toEqual(["Standard_B2s"])
    expect(filterSizes(all, "", undefined, true).map((o) => o.value)).toEqual(["Standard_D2s_v5", "Standard_D4s_v5"])
  })
})
