import { describe, expect, it } from "vitest"
import { boxBadges } from "./badges"

describe("box badges", () => {
  it("put security first, then identity, and say what each is", () => {
    const b = boxBadges([{ id: "nsg1", kind: "nsg", name: "nsg-web" }], { note: "Runs as id-web", open: "id" })
    expect(b).toEqual([
      { kind: "nsg", title: "Network security group: nsg-web", open: "nsg1" },
      { kind: "identity", title: "Runs as id-web", open: "id" },
    ])
    expect(boxBadges(undefined, { note: "Has its own (system-assigned) identity" })).toEqual([
      { kind: "identity", title: "Has its own (system-assigned) identity", open: undefined },
    ])
    expect(boxBadges()).toEqual([])
  })
})
