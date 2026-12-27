import { useLayoutEffect, useRef } from "react"

/**
 * How much of a container's header shows, from everything to the least:
 * badge names go first (the icon stays, its name on hover), then the
 * subtitle (an address range), and last the name is cut short.
 */
export const HEADER_LEVELS = ["full", "icons", "name", "short"] as const

/** Room the Fit button takes (its width and the gap before it, nodes.css). Kept free when it isn't showing, so selecting a box doesn't change its header. */
const FIT_BUTTON = 22

/**
 * Keeps a container's header inside its box: picks the fullest level that
 * fits, again whenever the box or what's in the header (key) changes. Set
 * on the element (data-fit) rather than in state, as resizing runs this on
 * every frame. Zoom scales the box and its header alike, so it plays no part.
 */
export function useHeaderFit(width: number | undefined, key: string) {
  const ref = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const fit = () => {
      const room = (el.parentElement?.clientWidth ?? 0) - 24 // 12px in from each side
      if (room <= 0) return
      const spare = el.querySelector(".rx-container__fit") ? 0 : FIT_BUTTON
      for (const level of HEADER_LEVELS) {
        el.dataset.fit = level
        if (el.scrollWidth + spare <= room) return
      }
    }
    fit()
    // Measured again once the fonts are in: they change every width.
    let live = true
    void document.fonts?.ready.then(() => { if (live) fit() })
    return () => { live = false }
  }, [width, key])
  return ref
}
