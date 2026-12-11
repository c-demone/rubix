import type { Badge, BadgeKind } from "../../lib/badges"
import { useDiagram } from "../../state/diagram"

/**
 * Badge glyphs, drawn to fill the same optical area (about 16 units of a
 * 24-unit box) with one stroke weight, so a tall shield and a wide ID card
 * read as the same size.
 */
export function BadgeGlyph({ kind }: { kind: BadgeKind }) {
  return (
    <svg className="rx-badge__glyph" viewBox="0 0 24 24" aria-hidden>
      {kind === "nsg" && <path d="M12 3.5l6.5 2.6v5.1c0 4.4-2.7 7.6-6.5 9.3-3.8-1.7-6.5-4.9-6.5-9.3V6.1z" />}
      {kind === "rt" && <><path d="M12 3.5v17" /><path d="M12 6.5h5.5l2 2.2-2 2.2H12M12 13.1H6.5l-2 2.2 2 2.2H12" /></>}
      {kind === "private" && <><rect x="5.5" y="10.5" width="13" height="10" rx="2" /><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5" /></>}
      {kind === "identity" && <><rect x="3.5" y="5.5" width="17" height="13" rx="2" /><circle cx="9" cy="11" r="2" /><path d="M5.9 16c.6-1.5 1.7-2.2 3.1-2.2s2.5.7 3.1 2.2M14.5 10h3.5M14.5 13h3.5" /></>}
    </svg>
  )
}

const MAX = 3

/**
 * The badge tray: a small recessed box under a box's icon, right-aligned with
 * it, holding one fixed-size cell per badge. It grows to the left; past
 * three badges the last cell becomes "+N", listing the rest on hover. Shown
 * only when there are badges.
 */
export function BadgeTray({ badges }: { badges: Badge[] }) {
  const select = useDiagram((s) => s.select)
  if (!badges.length) return null
  const shown = badges.length > MAX ? badges.slice(0, MAX - 1) : badges
  const rest = badges.slice(shown.length)
  return (
    <span className="rx-tray" onPointerDown={(e) => e.stopPropagation()}>
      {shown.map((b, i) => b.open ? (
        <button key={i} className={`rx-tray__cell is-${b.kind}`} title={b.title} aria-label={b.title}
          onClick={(e) => { e.stopPropagation(); select(b.open!) }}>
          <BadgeGlyph kind={b.kind} />
        </button>
      ) : (
        <span key={i} className={`rx-tray__cell is-${b.kind}`} title={b.title} aria-label={b.title}><BadgeGlyph kind={b.kind} /></span>
      ))}
      {rest.length > 0 && (
        <span className="rx-tray__cell rx-tray__more" title={rest.map((b) => b.title).join("\n")}>+{rest.length}</span>
      )}
    </span>
  )
}
