import { useEffect } from "react"
import { useDiagram } from "../state/diagram"

/**
 * True when the key press belongs to a text field that keeps its own undo.
 * Fields inside [data-rx-undo] (the inspector) edit the diagram directly, so
 * there ⌘Z undoes the diagram edit instead.
 */
function typing(t: EventTarget | null): boolean {
  const el = t as HTMLElement | null
  if (!el || el.closest("[data-rx-undo]")) return false
  return el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName)
}

/**
 * ⌘Z / Ctrl+Z undo; ⇧⌘Z, Ctrl+Shift+Z or Ctrl+Y redo. Ignored while typing
 * in a field and while `enabled` is false (e.g. a dialog is open).
 */
export function useUndoKeys(enabled: boolean) {
  useEffect(() => {
    if (!enabled) return
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey) || e.altKey || typing(e.target)) return
      const k = e.key.toLowerCase()
      if (k === "z" && !e.shiftKey) {
        e.preventDefault()
        useDiagram.getState().undo()
      } else if ((k === "z" && e.shiftKey) || (k === "y" && !e.metaKey)) {
        e.preventDefault()
        useDiagram.getState().redo()
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [enabled])
}
