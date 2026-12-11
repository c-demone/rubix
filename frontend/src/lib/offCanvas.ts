import type { Resource, ResourceType } from "../types/ir"

/**
 * Types that are resources in the diagram but not boxes on the canvas
 * (the schema marks them off_canvas), because reference architectures don't
 * draw them: custom roles; Entra users, groups and apps; managed identities, NSGs and route tables (shown
 * as badges on what uses them). Edited from another box's inspector. Kept
 * here too because layout and drawing run without the schema.
 */
export const OFF_CANVAS: ReadonlySet<ResourceType> = new Set<ResourceType>([
  "identity.role_definition", "identity.managed_identity", "identity.entra_principal", "network.security_group", "network.route_table", "network.private_dns_zone",
])

export const onCanvas = (r: Resource) => !OFF_CANVAS.has(r.type)
