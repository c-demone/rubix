import type { Connection } from "./api"
import type { Diagram, Environment, Target } from "../types/ir"

const same = (a?: string, b?: string) => !!a && !!b && a.toLowerCase() === b.toLowerCase()

/**
 * The connection a diagram runs with. A connection is an identity in a
 * tenant, so only connections in the diagram's tenant qualify: the one the
 * diagram remembers, else the one chosen in the top bar, else the first.
 * Without a target any connection does (the picker then sets one). Undefined
 * when no connection reaches the diagram's tenant.
 */
export function pickConnection(list: Connection[], target: Target | undefined, chosen: string): Connection | undefined {
  const fits = target?.tenant ? list.filter((c) => !c.tenant || same(c.tenant, target.tenant)) : list
  return fits.find((c) => c.id === target?.connection) ?? fits.find((c) => c.id === chosen) ?? fits[0]
}

/** What the top bar says about a target: its subscription's name, or its ID. */
export const targetLabel = (t: Target | undefined) => t?.scope_name || t?.scope || ""

/**
 * How a diagram is treated when it runs: its own environment, or production
 * when its connection is a production one (byConnection then says so).
 */
export function environmentOf(d: Diagram | null | undefined, conn: Connection | undefined): { env: Environment; byConnection: boolean } {
  const own = d?.metadata.environment ?? "development"
  if (own !== "production" && conn?.production) return { env: "production", byConnection: true }
  return { env: own, byConnection: false }
}

export const ENV_LABEL: Record<Environment, string> = { development: "Development", test: "Test", production: "Production" }
