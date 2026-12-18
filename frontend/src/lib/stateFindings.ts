import type { Finding } from "./api"
import type { Metadata } from "../types/ir"

/**
 * state.production-local: a production diagram whose state is only on the
 * deploying computer. A warning; with Settings › State › "Production diagrams
 * must use shared state" on, Deploy is also refused (by rubixd).
 */
export function stateFindings(m: Metadata | undefined, required: boolean): Finding[] {
  if (!m || m.environment !== "production" || m.state) return []
  return [{
    rule: "state.production-local", severity: required ? "error" : "warning", pillar: "reliability", source: "state",
    message: required
      ? "This production diagram keeps its state only on this computer, and Settings requires shared state for production: Deploy is refused until it has one."
      : "This production diagram keeps its state only on this computer: if this computer or its keychain is lost, Rubix can no longer manage what it deployed.",
    hint: "Choose an Azure Storage location and Key Vault key for it in Settings › State.",
  }]
}
