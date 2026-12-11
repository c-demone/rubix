import { asNew } from "./diagramFile"
import type { Diagram, Resource } from "../types/ir"

/**
 * A dev copy of a production diagram: a new diagram (new id) named
 * "<name> (dev)", development, with no target (the picker asks for its dev
 * subscription), pointing back at the production diagram it promotes into.
 */
export function devCopyOf(prod: Diagram): Diagram {
  const d = asNew(prod, `${prod.metadata.name} (dev)`)
  return {
    ...d,
    metadata: {
      ...d.metadata,
      environment: undefined,
      target: undefined,
      promotes_to: { id: prod.metadata.id, name: prod.metadata.name },
    },
  }
}

export interface Change { id: string; name: string; type: string }
export interface ChangeList {
  added: Change[]
  removed: Change[]
  changed: Change[]
  /** Lines (connections, grants) added or removed. */
  lines: { added: number; removed: number }
  region?: { from: string; to: string }
}

const brief = (r: Resource): Change => ({ id: r.id, name: r.name || r.id, type: r.type })
/** JSON with keys sorted and empty values dropped, so key order never counts as a change. */
function stable(v: unknown): string {
  if (Array.isArray(v)) return `[${v.map(stable).join(",")}]`
  if (v && typeof v === "object") {
    const o = v as Record<string, unknown>
    return `{${Object.keys(o).filter((k) => o[k] !== undefined && o[k] !== null).sort().map((k) => `${JSON.stringify(k)}:${stable(o[k])}`).join(",")}}`
  }
  return JSON.stringify(v)
}
/** A resource as it deploys: layout doesn't count. */
const deployed = (r: Resource) => stable({ ...r, canvas: undefined })
const lineKey = (e: Diagram["edges"][number]) => stable([e.source, e.target, e.relationship, e.properties ?? {}])

/** What promoting dev into prod changes, by resource id. Moving boxes isn't a change. */
export function changeList(prod: Diagram, dev: Diagram): ChangeList {
  const before = new Map(prod.resources.map((r) => [r.id, r]))
  const after = new Map(dev.resources.map((r) => [r.id, r]))
  const out: ChangeList = { added: [], removed: [], changed: [], lines: { added: 0, removed: 0 } }
  for (const r of dev.resources) {
    const old = before.get(r.id)
    if (!old) out.added.push(brief(r))
    else if (deployed(old) !== deployed(r)) out.changed.push(brief(r))
  }
  for (const r of prod.resources) if (!after.has(r.id)) out.removed.push(brief(r))
  const was = new Set((prod.edges ?? []).map(lineKey))
  const now = new Set((dev.edges ?? []).map(lineKey))
  for (const k of now) if (!was.has(k)) out.lines.added++
  for (const k of was) if (!now.has(k)) out.lines.removed++
  if (prod.metadata.region !== dev.metadata.region) out.region = { from: prod.metadata.region, to: dev.metadata.region }
  return out
}

export const noChanges = (c: ChangeList) =>
  !c.added.length && !c.removed.length && !c.changed.length && !c.lines.added && !c.lines.removed && !c.region

/**
 * The production diagram with the dev copy's design promoted into it:
 * resources, lines (and their layout) and region from dev; everything that
 * says what and where production is (id, name, target, environment) kept.
 */
export function promoted(prod: Diagram, dev: Diagram): Diagram {
  const metadata = { ...prod.metadata, region: dev.metadata.region }
  delete metadata.promotes_to
  return { ...prod, metadata, resources: structuredClone(dev.resources), edges: structuredClone(dev.edges ?? []) }
}

/** Why dev can't be promoted into prod, or "" when it can. */
export function promoteProblem(prod: Diagram, dev: Diagram): string {
  const to = dev.metadata.promotes_to
  if (!to) return "This diagram isn't a dev copy."
  if (prod.metadata.id !== to.id) {
    return `That file is "${prod.metadata.name}", not the production diagram this dev copy belongs to (${to.name ?? to.id}).`
  }
  return ""
}
