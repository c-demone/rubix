import { describe, expect, it } from "vitest"
import type { Resource } from "../types/ir"
import { getAt, setAt } from "./paths"

const vm = (): Resource => ({
  id: "vm1", type: "compute.virtual_machine", name: "web-1", provider: "azure",
  properties: { os: "ubuntu-22.04", azure: { size: "small" } }, canvas: { x: 0, y: 0 },
})

describe("paths", () => {
  it("reads top-level, properties and provider_override", () => {
    const r = { ...vm(), provider_override: { size: "Standard_D8s_v5" } }
    expect(getAt(r, "name")).toBe("web-1")
    expect(getAt(r, "properties.azure.size")).toBe("small")
    expect(getAt(r, "provider_override.size")).toBe("Standard_D8s_v5")
    expect(getAt(r, "region")).toBeUndefined()
  })

  it("writes without mutating the original", () => {
    const r = vm()
    const n = setAt(r, "properties.public_ip", true)
    expect(n.properties.public_ip).toBe(true)
    expect(r.properties.public_ip).toBeUndefined()
  })

  it("removes empty values like omitempty", () => {
    let r = setAt(vm(), "properties.public_ip", false)
    expect("public_ip" in r.properties).toBe(false)
    r = setAt(r, "properties.azure.service_endpoints", [])
    expect("service_endpoints" in r.properties).toBe(false)
    r = setAt(r, "region", "")
    expect("region" in r).toBe(false)
  })

  it("drops provider_override when its last key goes, but keeps properties", () => {
    let r = setAt(vm(), "provider_override.size", "Standard_HB120rs_v3")
    expect(r.provider_override).toEqual({ size: "Standard_HB120rs_v3" })
    r = setAt(r, "provider_override.size", "")
    expect("provider_override" in r).toBe(false)
    r = setAt(setAt(r, "properties.azure.size", ""), "properties.os", "")
    expect(r.properties).toEqual({})
  })

  it("keeps an empty name so validation can flag it", () => {
    expect(setAt(vm(), "name", "").name).toBe("")
  })
})
