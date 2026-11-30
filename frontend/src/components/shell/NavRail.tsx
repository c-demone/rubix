import { RubixMark } from "../brand/RubixMark"
import "./shell.css"

export type PageId = "design" | "deployments" | "costs" | "connections" | "templates" | "assistant" | "settings"

interface Item { id: PageId; label: string; d: string }

/** Rail entries, top to bottom. Icons are 24×24 stroke paths. */
const ITEMS: Item[] = [
  { id: "design", label: "Design", d: "M4 4h6v6H4zM14 14h6v6h-6zM7 10v4h7" },
  { id: "deployments", label: "Deployments", d: "M12 3v12M7 8l5-5 5 5M5 21h14" },
  { id: "costs", label: "Costs", d: "M4 20v-9M10 20V5M16 20v-6M2 20h20" },
  { id: "connections", label: "Connections", d: "M9 15l6-6M10 6l1-1a4 4 0 0 1 6 6l-1 1M14 18l-1 1a4 4 0 0 1-6-6l1-1" },
  { id: "templates", label: "Templates", d: "M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5" },
  { id: "assistant", label: "Assistant", d: "M12 3l2 5 5 2-5 2-2 5-2-5-5-2 5-2z" },
  { id: "settings", label: "Settings", d: "M4 7h9M17 7h3M4 17h3M11 17h9M15 5v4M9 15v4" },
]

const STEP = 48 // item height (44) + gap (4)

/**
 * The app's left rail: the Rubix mark, then one button per page. A single
 * highlight pill slides to the active item; the mark animates while a
 * deployment is running.
 */
export function NavRail({ active, busy, onSelect }: { active: PageId; busy: boolean; onSelect: (id: PageId) => void }) {
  const index = Math.max(0, ITEMS.findIndex((i) => i.id === active))
  return (
    <nav className="rx-rail glass" aria-label="Main">
      <div className="rx-rail__mark" title={busy ? "Rubix · deploying" : "Rubix"}>
        <RubixMark size={38} motion={busy ? "flow" : "static"} />
      </div>
      <div className="rx-rail__items">
        <span className="rx-rail__pill" aria-hidden style={{ transform: `translateY(${index * STEP}px)` }} />
        {ITEMS.map((it) => (
          <button key={it.id} className={"rx-rail__btn" + (it.id === active ? " on" : "")} onClick={() => onSelect(it.id)}
            aria-label={it.label} aria-current={it.id === active ? "page" : undefined} data-tip={it.label}>
            <svg width="20" height="20" viewBox="0 0 24 24" aria-hidden><path d={it.d} /></svg>
          </button>
        ))}
      </div>
    </nav>
  )
}
