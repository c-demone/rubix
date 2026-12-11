import { describe, expect, it } from "vitest"
import { borderPoint, floatingEnds } from "./floating"

describe("floating connections", () => {
  const a = { x: 0, y: 0, w: 100, h: 50 }
  it("leaves from the side facing the other box", () => {
    expect(borderPoint(a, { x: 300, y: 0, w: 100, h: 50 })).toEqual({ x: 100, y: 25, side: "right" })
    expect(borderPoint(a, { x: 0, y: 300, w: 100, h: 50 })).toEqual({ x: 50, y: 50, side: "bottom" })
    expect(borderPoint(a, { x: -300, y: 0, w: 100, h: 50 }).side).toBe("left")
    expect(borderPoint(a, { x: 0, y: -300, w: 100, h: 50 }).side).toBe("top")
  })
  it("runs straight up from a box to the container it sits in", () => {
    const { s, t } = floatingEnds({ x: 20, y: 60, w: 40, h: 20 }, { x: 0, y: 0, w: 200, h: 200 })
    expect(s).toEqual({ x: 40, y: 60, side: "top" })
    expect(t).toEqual({ x: 40, y: 0, side: "top" })
  })
})
