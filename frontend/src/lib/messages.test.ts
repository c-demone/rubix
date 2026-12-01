import { describe, expect, it } from "vitest"
import { humanize } from "./messages"

describe("humanize", () => {
  it("drops the field path the inspector already shows", () => {
    expect(humanize(`properties.cidr_block is invalid: "10.0.1.5/24" has host bits set - did you mean 10.0.1.0/24?`))
      .toBe(`"10.0.1.5/24" has host bits set - did you mean 10.0.1.0/24?`)
  })
  it("turns a plain requirement into Required.", () => {
    expect(humanize("compute.virtual_machine requires properties.size")).toBe("Required.")
    expect(humanize("storage.block requires properties.size_gb > 0")).toBe("Required.")
  })
  it("keeps either/or requirements readable", () => {
    expect(humanize("storage.block requires either properties.disk_type or properties.disk_sku"))
      .toBe("storage.block requires either disk_type or disk_sku")
  })
  it("leaves other messages alone", () => {
    expect(humanize("to_port must be >= from_port")).toBe("to_port must be >= from_port")
  })
})
