import type { Relationship, Resource } from "../types/ir"

/**
 * How connection lines read, like a reference architecture drawn in Visio:
 * traffic lines are labelled with the port they carry, everything else with
 * nothing (the arrowhead and what's at each end say what it is, and hovering
 * a line names it). Lines are coloured by kind.
 */

export type LineKind = "traffic" | "security" | "identity" | "structure"

export const LINE_KIND: Record<Relationship, LineKind> = {
  routes_to: "traffic", reads_from: "traffic", writes_to: "traffic", peered_with: "traffic",
  protected_by: "security", routed_by: "security",
  uses_identity: "identity", has_role: "identity",
  private_link_to: "traffic", registers_in: "structure", linked_to: "structure",
  mounts: "structure", egress_via: "structure", uses_blob: "structure", belongs_to: "structure", deployed_in: "structure",
}

/** Which label a line shows: its port (default), its relationship, or none. */
export type LineLabels = "ports" | "relationship" | "off"

/**
 * The port a connection carries, from what's at each end, or "" when it
 * isn't traffic (or the port depends on the workload, like peering).
 */
export function portLabel(rel: Relationship, source: Resource, target: Resource): string {
  if (rel === "routes_to" && source.type === "network.load_balancer") {
    const p = source.properties
    return `${p.protocol ?? "tcp"}/${p.port ?? 80}`.toLowerCase()
  }
  if (rel !== "reads_from" && rel !== "writes_to") return ""
  switch (target.type) {
    case "storage.object": return "443"
    case "security.key_vault": return "443"
    case "storage.fileshare": return target.properties.file_share_protocol === "NFS" ? "2049" : "445"
    case "storage.lustre": return "988, 1019–1023"
    default: return ""
  }
}

/** The label to draw for a line in the chosen mode. */
export const lineLabel = (mode: LineLabels, port: string, relationship: string) =>
  mode === "ports" ? port : mode === "relationship" ? relationship : ""
