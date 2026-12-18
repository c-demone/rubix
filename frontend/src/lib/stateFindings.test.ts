import { describe, expect, it } from "vitest"
import { stateFindings } from "./stateFindings"
import type { Metadata } from "../types/ir"

const meta = (m: Partial<Metadata>): Metadata => ({ id: "d", name: "d", provider: "azure", region: "canadacentral", created_at: "", updated_at: "", ...m })

describe("stateFindings", () => {
  it("warns only for production on local state", () => {
    expect(stateFindings(meta({}), false)).toEqual([])
    expect(stateFindings(meta({ environment: "production" }), false).map((f) => [f.rule, f.severity])).toEqual([["state.production-local", "warning"]])
    expect(stateFindings(meta({ environment: "production" }), true)[0].severity).toBe("error")
    expect(stateFindings(meta({ environment: "production", state: { store: "azure", account: "st", container: "c", key: "k" } }), true)).toEqual([])
  })
})
