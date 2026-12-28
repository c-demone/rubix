import { useEffect, useRef, useState, type ComponentProps, type KeyboardEvent, type RefObject } from "react"

const FOCUSABLE = "a[href],button:not(:disabled),input:not(:disabled),select:not(:disabled),textarea:not(:disabled),summary,[tabindex]:not([tabindex='-1'])"

interface Props extends Omit<ComponentProps<"div">, "ref"> {
  /** What Esc does: always the safe way out. Leave it out when a choice must be made. */
  onClose?: () => void
  ref?: RefObject<HTMLDivElement | null>
}

/**
 * The layer every dialog sits in. It takes the keyboard when it opens, keeps
 * Tab inside, closes on Esc, and gives focus back to where it was.
 */
export function Modal({ onClose, ref, className = "", onKeyDown, children, ...rest }: Props) {
  const own = useRef<HTMLDivElement>(null)
  const layer = ref ?? own
  const [before] = useState(() => document.activeElement)
  useEffect(() => {
    const el = layer.current
    if (el && !el.contains(document.activeElement)) el.focus()
    // Later, so a dialog that's only being re-mounted doesn't lose its field's focus.
    return () => queueMicrotask(() => { if (!el?.isConnected && before instanceof HTMLElement && before.isConnected) before.focus() })
  }, [layer, before])

  // A button that turns itself off while it works drops the focus to the page, where
  // the dialog can't hear the keyboard: take it back.
  useEffect(() => {
    const lost = (e: globalThis.KeyboardEvent) => {
      const el = layer.current
      if (!el || document.activeElement !== document.body || [...document.querySelectorAll(".rx-modal")].at(-1) !== el) return
      el.focus()
      if (e.key === "Escape" && onClose) { e.stopPropagation(); onClose() }
    }
    window.addEventListener("keydown", lost, true)
    return () => window.removeEventListener("keydown", lost, true)
  }, [layer, onClose])

  const keys = (e: KeyboardEvent<HTMLDivElement>) => {
    onKeyDown?.(e)
    if (e.defaultPrevented) return
    if (e.key === "Escape" && onClose) { e.stopPropagation(); onClose() }
    if (e.key === "Tab" && e.shiftKey && document.activeElement === e.currentTarget) { e.preventDefault(); wrap("last") }
  }
  // Tab off either end lands on an edge below, which sends it round. (Watching
  // for the last field instead misses radio buttons, where Tab skips some.)
  const wrap = (to: "first" | "last") => {
    const stops = [...(layer.current?.querySelectorAll<HTMLElement>(FOCUSABLE) ?? [])].filter((x) => !x.dataset.edge && x.getClientRects().length > 0)
    ;(stops.at(to === "first" ? 0 : -1) ?? layer.current)?.focus()
  }
  return (
    <div role="dialog" aria-modal="true" {...rest} ref={layer} tabIndex={-1} className={`rx-modal ${className}`.trim()} onKeyDown={keys}>
      <span className="rx-modal__edge" data-edge="start" tabIndex={0} aria-hidden onFocus={() => wrap("last")} />
      {children}
      <span className="rx-modal__edge" data-edge="end" tabIndex={0} aria-hidden onFocus={() => wrap("first")} />
    </div>
  )
}
