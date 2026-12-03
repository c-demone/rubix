import type { Diagram } from "../types/ir"

/**
 * The .rbx file format: the IR diagram as pretty-printed JSON, with
 * the canvas layout written in. One format for saved diagrams, recovery
 * copies and user templates, so any of them opens anywhere.
 */

export const EXT = ".rbx"
export const IR_VERSION = "1.0.0"

export function toText(d: Diagram): string {
  return JSON.stringify({ ...d, metadata: { ...d.metadata, updated_at: new Date().toISOString() } }, null, 2) + "\n"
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
  if (typeof o.version === "string" && o.version.split(".")[0] !== IR_VERSION.split(".")[0]) {
    throw new Error(`${what} was made by a newer Rubix (format ${o.version}). Update Rubix to open it.`)
  }
  return { ...o, edges: Array.isArray(o.edges) ? o.edges : [] } as Diagram
}

/** "HPC cluster (Slurm-style)" → "hpc-cluster-slurm-style". */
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
