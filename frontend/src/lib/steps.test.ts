import { describe, expect, it } from "vitest"
import type { FieldSpec } from "./api"
import { resolveSpec, showsFor, snap, snapDependents } from "./steps"
import type { Resource } from "../types/ir"

const tiers = {
  "40": { min: 48, step: 48, max: 1536 },
  "125": { min: 16, step: 16, max: 512 },
  "500": { min: 4, step: 4, max: 128 },
}
const capacity: FieldSpec = {
  path: "properties.azure.lustre_capacity_tib", label: "Capacity (TiB)", kind: "number", min: 4,
  steps_by: { on: "properties.azure.lustre_throughput", ranges: tiers },
}
const tier: FieldSpec = { path: "properties.azure.lustre_throughput", label: "Throughput per TiB", kind: "enum" }
const lustre = (t: string, tib: number): Resource => ({
  id: "amlfs", type: "storage.lustre", name: "amlfs-1", provider: "azure", canvas: { x: 0, y: 0 },
  properties: { azure: { lustre_throughput: t, lustre_capacity_tib: tib } } as Resource["properties"],
})

describe("stepped number fields", () => {
  it("takes min, step and max from the tier", () => {
    expect(resolveSpec(capacity, lustre("500", 8))).toMatchObject({ min: 4, step: 4, max: 128 })
    expect(resolveSpec(capacity, lustre("40", 48))).toMatchObject({ min: 48, step: 48, max: 1536 })
    expect(resolveSpec(capacity, lustre("?", 48))).toBe(capacity) // unknown tier: unchanged
  })

  it("snaps to whole steps inside the range", () => {
    expect(snap(16, tiers["40"])).toBe(48) // below the minimum
    expect(snap(100, tiers["40"])).toBe(96)
    expect(snap(18, tiers["125"])).toBe(16)
    expect(snap(9999, tiers["500"])).toBe(128)
  })

  it("moves the capacity when the tier changes", () => {
    const r = snapDependents(lustre("40", 16), [tier, capacity], "properties.azure.lustre_throughput")
    expect(r.properties.azure?.lustre_capacity_tib).toBe(48)
    const same = lustre("500", 16)
    expect(snapDependents(same, [tier, capacity], "properties.azure.lustre_throughput")).toBe(same) // 16 is fine at 500 MB/s
    expect(snapDependents(lustre("40", 16), [tier, capacity], "name").properties.azure?.lustre_capacity_tib).toBe(16) // other fields don't snap
  })
})

describe("OS-specific fields", () => {
  const vm = (os: string): Resource => ({ id: "vm", type: "compute.virtual_machine", name: "vm-1", provider: "azure", canvas: { x: 0, y: 0 }, properties: { os } })
  const ssh: FieldSpec = { path: "properties.ssh_key", label: "SSH key", kind: "sshkey", os: "linux" }
  const vault: FieldSpec = { path: "properties.credential_vault", label: "Admin password vault", kind: "ref", os: "windows" }
  it("show only for their OS", () => {
    expect(showsFor(ssh, vm("ubuntu-22.04"))).toBe(true)
    expect(showsFor(vault, vm("ubuntu-22.04"))).toBe(false)
    expect(showsFor(ssh, vm("windows-2022"))).toBe(false)
    expect(showsFor(vault, vm("windows-2022"))).toBe(true)
    expect(showsFor(tier, lustre("125", 16))).toBe(true)
  })
})
