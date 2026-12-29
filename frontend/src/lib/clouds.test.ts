import { expect, it } from "vitest"
import type { Diagram, Resource } from "../types/ir"
import { sectioned, withAzure } from "./clouds"
import { fromText, toText } from "./diagramFile"
import { getAt, setAt } from "./paths"

const vm = (properties: object) => ({ id: "vm", type: "compute.virtual_machine", name: "vm", provider: "azure", canvas: { x: 0, y: 0 }, properties }) as Resource

it("moves Azure's settings from an older file into their section", () => {
  expect(sectioned(vm({ os: "debian-12", size: "Standard_B1s" })).properties).toEqual({ os: "debian-12", azure: { size: "Standard_B1s" } })
  const now = vm({ os: "debian-12", azure: { size: "Standard_B1s" } })
  expect(sectioned(now)).toBe(now)
  // What's in the section already wins.
  expect(sectioned(vm({ size: "Standard_D2s_v5", azure: { size: "Standard_B1s" } })).properties).toEqual({ azure: { size: "Standard_B1s" } })
})

it("opens a format 1 file, t-shirt sizes included, and saves it as format 2", () => {
  const old = { version: "1.0.0", metadata: { id: "d", name: "d" }, resources: [vm({ size: "small" }), { ...vm({}), id: "b", provider_override: { size: "Standard_B2s" } }], edges: [] }
  const d: Diagram = fromText(JSON.stringify(old))
  expect(d.resources.map((r) => r.properties)).toEqual([{ azure: { size: "Standard_B1s" } }, { azure: { size: "Standard_B2s" } }])
  expect(JSON.parse(toText(d)).version).toBe("2.0.0")
})

it("sets and clears a setting in the section", () => {
  const r = setAt(vm({ os: "debian-12" }), "properties.azure.size", "Standard_B1s")
  expect(getAt(r, "properties.azure.size")).toBe("Standard_B1s")
  expect(setAt(r, "properties.azure.size", "").properties).toEqual({ os: "debian-12" })
  expect(withAzure(r, { entra_login: true }).properties.azure).toEqual({ size: "Standard_B1s", entra_login: true })
  expect(withAzure(r, { size: undefined }).properties).toEqual({ os: "debian-12" })
})
