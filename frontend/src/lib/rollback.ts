import type { Diagram } from "../types/ir"

/**
 * The diagram made to match a deployed version: its resources, lines and
 * region, keeping the current name, target and environment (where it deploys
 * now, and how carefully). Deploying it then applies the rollback.
 */
export function rolledBack(current: Diagram, version: Diagram): Diagram {
  return {
    ...current,
    metadata: { ...current.metadata, region: version.metadata.region },
    resources: version.resources,
    edges: version.edges,
  }
}
