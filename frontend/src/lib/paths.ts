import type { Resource } from "../types/ir"

/**
 * Reads and writes resource values by the paths the editor schema uses:
 * "name", "region", "properties.cidr_block", "properties.azure.lb_sku".
 * Writing an empty value removes the key, matching Go's omitempty, so the
 * saved diagram stays as small as the backend would write it.
 */

const isEmpty = (v: unknown) =>
  v === undefined || v === null || v === "" || v === false || (Array.isArray(v) && v.length === 0) || (typeof v === "number" && Number.isNaN(v))

type Bag = Record<string, unknown>

export function getAt(r: Resource, path: string): unknown {
  return path.split(".").reduce<unknown>((at, key) => (at as Bag | undefined)?.[key], r)
}

/** Returns a copy of r with path set to value (or removed when value is empty). */
export function setAt(r: Resource, path: string, value: unknown): Resource {
  const put = (obj: Bag, keys: string[]): Bag => {
    const [key, ...rest] = keys
    const next = { ...obj }
    if (rest.length) {
      const inner = put((obj[key] as Bag | undefined) ?? {}, rest)
      // properties is required in the IR; a section inside it, or provider_override, is dropped when empty.
      if (key !== "properties" && Object.keys(inner).length === 0) delete next[key]
      else next[key] = inner
    } else if (isEmpty(value) && path !== "name") delete next[key]
    else next[key] = value
    return next
  }
  return put(r as unknown as Bag, path.split(".")) as unknown as Resource
}
