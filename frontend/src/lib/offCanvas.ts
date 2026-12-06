import type { Resource, ResourceType } from "../types/ir"

/**
 * Types that are resources in the diagram but not boxes on the canvas
 * (the schema marks them off_canvas): custom roles, edited from their
 * resource group's inspector. Kept here too because layout and drawing run
 * without the schema.
 */
export const OFF_CANVAS: ReadonlySet<ResourceType> = new Set<ResourceType>(["identity.role_definition"])

export const onCanvas = (r: Resource) => !OFF_CANVAS.has(r.type)
