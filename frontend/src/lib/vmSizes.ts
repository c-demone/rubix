import { withAzure } from "./clouds"
import type { LiveOption } from "./api"
import type { Diagram } from "../types/ir"

/** What each old t-shirt size deploys as (ir.LegacyVMSizes). */
export const LEGACY: Record<string, string> = {
  tiny: "Standard_B1ls", small: "Standard_B1s", medium: "Standard_B2s", large: "Standard_B4ms", xlarge: "Standard_B8ms",
}

/**
 * Rewrites sizes from diagrams saved before v0.5 as the exact Azure size:
 * an "Exact Azure size" (provider_override.size) wins, as it did when
 * deploying; otherwise the t-shirt size's mapping. Nothing that deploys
 * changes.
 */
export function migrateSizes(d: Diagram): Diagram {
  let changed = false
  const resources = d.resources.map((r) => {
    if (r.type !== "compute.virtual_machine" && r.type !== "compute.scale_set") return r
    const over = r.provider_override?.size
    const size = typeof over === "string" && over ? over : LEGACY[r.properties.azure?.size ?? ""]
    if (!size) return r
    changed = true
    const rest = { ...(r.provider_override ?? {}) }
    delete rest.size
    const out = withAzure(r, { size })
    if (Object.keys(rest).length) out.provider_override = rest
    else delete out.provider_override
    return out
  })
  return changed ? { ...d, resources } : d
}

export type Family = "B" | "D" | "E" | "F" | "H" | "N"

export const FAMILIES: { id: Family; label: string }[] = [
  { id: "B", label: "B burstable" }, { id: "D", label: "D general" }, { id: "E", label: "E memory" },
  { id: "F", label: "F compute" }, { id: "H", label: "H HPC" }, { id: "N", label: "N GPU" },
]

/** The family of a size: the letter after "Standard_" (HB, HC and HX are all H). */
export function familyOf(size: string): Family | undefined {
  const c = size.replace(/^standard_/i, "").charAt(0).toUpperCase()
  return (["B", "D", "E", "F", "H", "N"] as const).find((f) => f === c)
}

/** Common picks shown first, with a plain-language name. */
export const COMMON: { value: string; note: string }[] = [
  { value: "Standard_B1s", note: "Small" },
  { value: "Standard_B2s", note: "Small, 2 vCPUs" },
  { value: "Standard_D2s_v5", note: "General" },
  { value: "Standard_D4s_v5", note: "General, 4 vCPUs" },
  { value: "Standard_E8s_v5", note: "Memory" },
  { value: "Standard_HB120rs_v3", note: "HPC" },
]

/**
 * The sizes to list: matching the search (any part of the name) and the
 * family, without the ones that can't run as Spot when Spot is on.
 */
export function filterSizes(all: LiveOption[], q: string, family: Family | undefined, spot: boolean): LiveOption[] {
  const needle = q.trim().toLowerCase().replace(/^standard_/, "")
  return all.filter((o) => (!spot || !o.no_spot) && (!family || familyOf(o.value) === family) &&
    (!needle || o.value.toLowerCase().includes(needle)))
}
