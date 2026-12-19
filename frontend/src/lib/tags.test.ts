import { describe, expect, it } from "vitest"
import { linesToRequired, linesToTags, requiredToLines, tagsToLines } from "./tags"

describe("tags", () => {
  it("round-trips tags", () => {
    const t = { Team: "hpc", CostCenter: "1234" }
    expect(tagsToLines(t)).toEqual(["CostCenter = 1234", "Team = hpc"])
    expect(linesToTags(["CostCenter = 1234", " Team=hpc ", "Empty", ""])).toEqual({ CostCenter: "1234", Team: "hpc", Empty: "" })
    expect(linesToTags([])).toBeUndefined()
  })
  it("round-trips required tags", () => {
    const r = linesToRequired(["CostCenter", "Environment: dev, prod"])
    expect(r).toEqual([{ name: "CostCenter" }, { name: "Environment", values: ["dev", "prod"] }])
    expect(requiredToLines(r)).toEqual(["CostCenter", "Environment: dev, prod"])
  })
})
