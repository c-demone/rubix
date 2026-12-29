import { sectioned } from "./clouds"
import type { Diagram } from "../types/ir"
import { flattenGroups } from "./groups"
import { migrateSizes } from "./vmSizes"

/**
 * The .rbx file format: the IR diagram as pretty-printed JSON, with
 * the canvas layout written in. One format for saved diagrams, recovery
 * copies and user templates, so any of them opens anywhere.
 */

export const EXT = ".rbx"
export const IR_VERSION = "2.0.0"

/**
 * Writes a diagram in its canonical form, so the same diagram always gives the
 * same text and a change shows up in git as a small diff:
 * - known objects (diagram, metadata, resource, canvas, edge) keep a fixed,
 *   readable key order; every other object has its keys sorted
 * - canvas positions and sizes are whole pixels, so a nudge below a pixel
 *   isn't a change
 * - empty values (undefined, null) are left out
 * - two-space indent, one value per line, newline at the end
 * Array order is kept: resources are listed in the order the editor needs
 * them (containers before what they hold).
 */
export function toText(d: Diagram): string {
  return JSON.stringify(canonical({ ...d, metadata: { ...d.metadata, updated_at: new Date().toISOString() } }, "diagram"), null, 2) + "\n"
}

type Kind = keyof typeof ORDER
const ORDER = {
  diagram: ["$schema", "version", "metadata", "resources", "edges"],
  metadata: ["id", "name", "description", "provider", "region", "environment", "promotes_to", "budget", "target", "created_at", "updated_at"],
  promotes_to: ["id", "name"],
  target: ["connection", "tenant", "scope", "scope_name"],
  resource: ["id", "type", "name", "provider", "region", "resource_group", "container_id", "properties", "canvas", "provider_override"],
  canvas: ["x", "y", "width", "height"],
  edge: ["id", "source", "target", "relationship", "properties"],
} as const

/** What kind of object sits under a key, for the fixed key orders above. */
const CHILD: Partial<Record<Kind, Record<string, Kind>>> = {
  diagram: { metadata: "metadata", resources: "resource", edges: "edge" },
  metadata: { target: "target", promotes_to: "promotes_to" },
  resource: { canvas: "canvas" },
}

function canonical(v: unknown, kind?: Kind): unknown {
  if (Array.isArray(v)) return v.map((x) => canonical(x, kind))
  if (v === null || typeof v !== "object") return v
  const o = v as Record<string, unknown>
  const fixed: readonly string[] = kind ? ORDER[kind] : []
  const keys = [...fixed.filter((k) => k in o), ...Object.keys(o).filter((k) => !fixed.includes(k)).sort()]
  const out: Record<string, unknown> = {}
  for (const k of keys) {
    const x = o[k]
    if (x === undefined || x === null) continue
    if (kind === "canvas" && typeof x === "number") {
      out[k] = Math.round(x) + 0 // + 0 turns -0 into 0
      continue
    }
    out[k] = canonical(x, kind ? CHILD[kind]?.[k] : undefined)
  }
  return out
}

/** Parses a file and checks it is a Rubix diagram, with a message a person can act on. */
export function fromText(text: string, what = "This file"): Diagram {
  let d: unknown
  try {
    d = JSON.parse(text)
  } catch {
    throw new Error(`${what} isn't valid JSON, so it isn't a Rubix diagram.`)
  }
  const o = d as Partial<Diagram> | null
  if (!o || typeof o !== "object" || !o.metadata || !Array.isArray(o.resources)) {
    throw new Error(`${what} isn't a Rubix diagram (no metadata or resources).`)
  }
  if (typeof o.version === "string" && Number(o.version.split(".")[0]) > Number(IR_VERSION.split(".")[0])) {
    throw new Error(`${what} was made by a newer Rubix (format ${o.version}). Update Rubix to open it.`)
  }
  // Sizes from before v0.5 (t-shirt sizes, "Exact Azure size") become the exact size.
  // Files written by hand or by other tools may leave out empty properties.
  // Before format 2 (v0.9) Azure's own settings sat beside the shared ones; now they're under "azure".
  // Before v0.9 the resource group was a box around everything; now it's a setting.
  return flattenGroups(migrateSizes({
    ...o, version: IR_VERSION, resources: o.resources.map((r) => sectioned({ ...r, properties: r.properties ?? {} })), edges: Array.isArray(o.edges) ? o.edges : [],
  } as Diagram))
}

/** "HPC cluster (Slurm)" → "hpc-cluster-slurm". */
export function slug(name: string): string {
  return name.toLowerCase().normalize("NFKD").replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 60) || "diagram"
}

/** "web-tier.rbx" → "web-tier"; older .rubix.json and plain .json files too. */
export const baseName = (file: string) => file.replace(/^.*[\\/]/, "").replace(/\.rbx$|\.rubix\.json$|\.json$/i, "")

function uuid(): string {
  return typeof crypto !== "undefined" && "randomUUID" in crypto
    ? crypto.randomUUID()
    : "d-" + Math.random().toString(36).slice(2) + Date.now().toString(36)
}

/** A new, empty Azure diagram. */
export function blank(region = "canadacentral"): Diagram {
  const now = new Date().toISOString()
  return {
    version: IR_VERSION,
    metadata: { id: uuid(), name: "Untitled", provider: "azure", region, created_at: now, updated_at: now },
    resources: [],
    edges: [],
  }
}

/** A copy that is a new diagram: fresh id and times, optional new name. */
export function asNew(d: Diagram, name?: string): Diagram {
  const now = new Date().toISOString()
  return { ...structuredClone(d), metadata: { ...d.metadata, id: uuid(), name: name ?? d.metadata.name, created_at: now, updated_at: now } }
}
