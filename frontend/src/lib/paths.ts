import type { Resource } from "../types/ir"

/**
 * Reads and writes resource values by the paths the editor schema uses:
 * "name", "region", "properties.cidr_block", "provider_override.size".
 * Writing an empty value removes the key, matching Go's omitempty, so the
 * saved diagram stays as small as the backend would write it.
 */

const isEmpty = (v: unknown) =>
  v === undefined || v === null || v === "" || v === false || (Array.isArray(v) && v.length === 0) || (typeof v === "number" && Number.isNaN(v))

export function getAt(r: Resource, path: string): unknown {
  const [head, key] = path.split(".", 2)
  if (key === undefined) return (r as unknown as Record<string, unknown>)[head]
  const obj = (r as unknown as Record<string, Record<string, unknown> | undefined>)[head]
  return obj?.[key]
}

/** Returns a copy of r with path set to value (or removed when value is empty). */
export function setAt(r: Resource, path: string, value: unknown): Resource {
  const [head, key] = path.split(".", 2)
  const next = { ...r } as unknown as Record<string, unknown>
  if (key === undefined) {
    if (isEmpty(value) && head !== "name") delete next[head]
    else next[head] = value
    return next as unknown as Resource
  }
  const obj = { ...((next[head] as Record<string, unknown> | undefined) ?? {}) }
  if (isEmpty(value)) delete obj[key]
  else obj[key] = value
  // properties is required in the IR; provider_override is dropped when empty.
  if (head !== "properties" && Object.keys(obj).length === 0) delete next[head]
  else next[head] = obj
  return next as unknown as Resource
}
