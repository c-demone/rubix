import type { GroupBadge as Group } from "../../lib/groups"
import { useDiagram } from "../../state/diagram"

/** The chip that says which resource group a box is in. Clicking it opens that group in the resource group view. */
export function GroupBadge({ group }: { group?: Group }) {
  const showGroup = useDiagram((s) => s.showGroup)
  if (!group) return null
  return (
    <button className={`rx-rg rx-tone-${group.tone} nodrag`} title={`Resource group: ${group.name}. Click to see what's in it`}
      onClick={(e) => { e.stopPropagation(); showGroup(group.id) }} onPointerDown={(e) => e.stopPropagation()} onDoubleClick={(e) => e.stopPropagation()}>
      <svg viewBox="0 0 24 24" aria-hidden><path d="M3 7l9-4 9 4v10l-9 4-9-4z" /></svg>
      <span>{group.name}</span>
    </button>
  )
}
