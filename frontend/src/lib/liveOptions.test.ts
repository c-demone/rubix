import { describe, expect, it } from "vitest"
import type { OptionsList } from "./api"
import { liveProblem } from "./liveOptions"

const list = (source: OptionsList["source"]): OptionsList => ({
  field: "vm_size", region: "canadacentral", source,
  options: [
    { value: "Standard_D2s_v5", label: "Standard_D2s_v5" },
    { value: "Standard_ND96asr_v4", label: "Standard_ND96asr_v4", disabled: true, reason: "not available to this subscription here" },
  ],
})

describe("liveProblem", () => {
  it("is quiet for an offered size, an empty value or no list", () => {
    expect(liveProblem(list("azure"), "standard_d2s_v5")).toBe("")
    expect(liveProblem(list("azure"), "")).toBe("")
    expect(liveProblem(undefined, "Standard_X")).toBe("")
  })
  it("names the reason a size isn't available", () => {
    expect(liveProblem(list("azure"), "Standard_ND96asr_v4")).toBe("Standard_ND96asr_v4: not available to this subscription here")
  })
  it("flags sizes the region doesn't have, except against the built-in list", () => {
    expect(liveProblem(list("azure"), "Standard_D2s_v9")).toBe("Standard_D2s_v9 isn't offered to your subscription in canadacentral")
    expect(liveProblem(list("price-list"), "Standard_D2s_v9")).toBe("Standard_D2s_v9 isn't sold in canadacentral")
    expect(liveProblem(list("built-in"), "Standard_D2s_v9")).toBe("")
  })
})
