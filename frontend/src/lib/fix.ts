import type { Fix } from "./api"
import type { Diagram, Resource } from "../types/ir"

/**
 * Applies a Review fix to a copy of the diagram. Paths are the ones findings
 * and issues use: "name", "properties.public_ip",
 * "properties.ingress[0].cidr". Setting undefined or null removes the key.
 * Ops that point at something missing are skipped, so a fix found on an older
 * diagram can't damage a newer one.
 */
export function applyFix(d: Diagram, fix: Fix): Diagram {
  let out: Diagram = { ...d, resources: [...d.resources], edges: [...d.edges] }
  for (const op of fix.ops) {
    if (op.op === "remove_edge") {
      out = { ...out, edges: out.edges.filter((e) => e.id !== op.edge) }
      continue
    }
    const i = out.resources.findIndex((r) => r.id === op.resource)
    if (i < 0) continue
    const r = setPath(out.resources[i], op.path, op.value)
    if (r) out.resources[i] = r
  }
  return out
}

/** "properties.ingress[0].cidr" → ["properties", "ingress", 0, "cidr"]. */
export function parsePath(path: string): (string | number)[] {
  const out: (string | number)[] = []
  for (const part of path.split(".")) {
    const m = part.match(/^([^[\]]+)((?:\[\d+\])*)$/)
    if (!m) return []
    out.push(m[1])
    for (const idx of m[2].matchAll(/\[(\d+)\]/g)) out.push(Number(idx[1]))
  }
  return out
}

function setPath(r: Resource, path: string, value: unknown): Resource | null {
  const keys = parsePath(path)
  if (!keys.length) return null
  const root = structuredClone(r) as unknown as Record<string | number, unknown>
  let at: Record<string | number, unknown> = root
  for (const k of keys.slice(0, -1)) {
    const next = at[k]
    if (next === undefined || next === null || typeof next !== "object") {
      // Create objects along the way, but never invent list items.
      if (typeof k === "number") return null
      at[k] = {}
    }
    at = at[k] as Record<string | number, unknown>
  }
  const last = keys[keys.length - 1]
  if (Array.isArray(at) && (typeof last !== "number" || last >= at.length)) return null
  if (value === undefined || value === null) delete at[last]
  else at[last] = value
  return root as unknown as Resource
}
