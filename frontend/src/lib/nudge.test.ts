import { expect, it } from "vitest"
import { nudge } from "./nudge"

it("slides only as far as it takes to show the box", () => {
  expect(nudge(100, 250, 800)).toBe(0)
  expect(nudge(700, 850, 800)).toBe(-74)
  expect(nudge(900, 1050, 800)).toBe(-274)
  expect(nudge(-60, 90, 800)).toBe(84)
})
it("leaves a box wider than the canvas alone while some of it shows", () => {
  expect(nudge(-100, 1200, 800)).toBe(0)
  expect(nudge(790, 2000, 800)).toBe(-766)
})
