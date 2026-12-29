import type { FieldSpec, NumberRange } from "./api"
import { getAt, setAt } from "./paths"
import type { Resource } from "../types/ir"

/**
 * Number fields whose range depends on another field: an Azure Managed
 * Lustre file system's size goes up in steps its throughput tier sets
 * (4 TiB at 500 MB/s, 48 TiB at 40 MB/s).
 */

/** Whether an existing network is a Virtual WAN hub, by its Azure ID (as ir.IsVirtualHub). */
export const isVirtualHub = (r?: Resource) => /\/providers\/microsoft\.network\/virtualhubs\//i.test(r?.properties.azure?.existing_id ?? "")

const VIRTUAL_HUB: Record<string, Partial<FieldSpec>> = {
  "properties.azure.hub_peering": { label: "Connection", help: "The hub holds the connection; your network has no side of its own.", options: [
    { value: "spoke_only", label: "Its owner connects your network" },
    { value: "both", label: "Rubix · you have rights on the hub" },
    { value: "managed_elsewhere", label: "Managed elsewhere · e.g. a pipeline" },
  ] },
  "properties.azure.hub_side_ready": { label: "Owner has connected it", help: "Tick this once the hub's owner confirms your network is connected." },
}
/** Fields of an existing network that only one kind of hub has. */
const HUB_ONLY: Record<string, "vnet" | "vwan"> = { "properties.azure.hub_firewall_ip": "vnet", "properties.azure.use_remote_gateways": "vnet", "properties.azure.hub_secured": "vwan" }

/** The field's range for this resource, or undefined when it has none. */
export function rangeOf(spec: FieldSpec, r: Resource): NumberRange | undefined {
  if (!spec.steps_by) return undefined
  return spec.steps_by.ranges[String(getAt(r, spec.steps_by.on) ?? "")]
}

/** The spec with min, max and step filled in from the resource's range. */
export function resolveSpec(spec: FieldSpec, r: Resource): FieldSpec {
  // A network joins a Virtual WAN hub by one connection, which the hub holds: there's no spoke side.
  if (isVirtualHub(r) && VIRTUAL_HUB[spec.path]) spec = { ...spec, ...VIRTUAL_HUB[spec.path] }
  const range = rangeOf(spec, r)
  return range ? { ...spec, min: range.min, max: range.max, step: range.step } : spec
}

/** The nearest allowed value: a whole number of steps, inside min and max. */
export function snap(v: number, range: NumberRange): number {
  const n = Math.round(v / range.step) * range.step
  return Math.min(range.max, Math.max(range.min, n))
}

/**
 * After `changed` is set on r, moves every field that steps by it onto its
 * new range: 16 TiB at 125 MB/s becomes 48 TiB when the tier changes to 40.
 */
export function snapDependents(r: Resource, fields: FieldSpec[], changed: string): Resource {
  let out = r
  for (const f of fields) {
    if (f.steps_by?.on !== changed) continue
    const range = rangeOf(f, out)
    const v = getAt(out, f.path)
    if (!range || typeof v !== "number") continue
    const s = snap(v, range)
    if (s !== v) out = setAt(out, f.path, s)
  }
  return out
}

/** Whether a field applies to r: an OS-specific field only for that OS. */
export function showsFor(spec: FieldSpec, r: Resource): boolean {
  // One left over from the other kind still shows, so it can be cleared.
  if (r.type === "network.existing_vnet" && HUB_ONLY[spec.path]) return (HUB_ONLY[spec.path] === "vwan") === isVirtualHub(r) || !!getAt(r, spec.path)
  if (!spec.os) return true
  const windows = (r.properties?.os ?? "").startsWith("windows")
  return spec.os === "windows" ? windows : !windows
}
