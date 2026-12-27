/// <reference types="node" />
import { readdirSync } from "node:fs"
import { expect, it } from "vitest"
import { TEMPLATE_DRAWING } from "./templateDrawings"

it("every built-in template has its own icon", () => {
  const ids = readdirSync(new URL("../../../../backend/templates/", import.meta.url)).filter((f) => f.endsWith(".json")).map((f) => f.slice(0, -5))
  expect(Object.keys(TEMPLATE_DRAWING).sort()).toEqual(ids.sort())
})
