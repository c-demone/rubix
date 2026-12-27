import { useEffect } from "react"
import { useDiagram } from "../state/diagram"
import { useSchema } from "../state/schema"
import { useToolbox } from "../state/toolbox"
import { menuAction } from "./menuActions"
import { descendants } from "./ops"
import { editBox } from "../state/edit"
import { hasNativeMenu } from "./store"

/**
 * True when the key press belongs to a text field that keeps its own undo.
 * Fields inside [data-rx-undo] (the inspector) edit the diagram directly, so
 * there ⌘Z undoes the diagram edit instead.
 */
function typing(t: EventTarget | null): boolean {
  const el = t as HTMLElement | null
  if (!el) return false
  const field = el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName)
  return field && !el.closest("[data-rx-undo]")
}

/** True for any text field, including the inspector's. */
const inField = (t: EventTarget | null) => {
  const el = t as HTMLElement | null
  return !!el && (el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName))
}

/** True for a button or link, which Enter presses. */
const onControl = (t: EventTarget | null) => !!(t as HTMLElement | null)?.closest?.("button,a[href],summary,[role=tab],[role=menuitem]")

function selectedId(): string | undefined {
  const sel = useDiagram.getState().nodes.filter((n) => n.selected)
  return sel.length === 1 ? sel[0].id : undefined
}

/**
 * Canvas shortcuts, active while `enabled` (Design page, no dialog open):
 *  - ⌘Z / Ctrl+Z undo; ⇧⌘Z, Ctrl+Shift+Z or Ctrl+Y redo
 *  - ⌘A / Ctrl+A select everything, or everything inside the one selected container
 *  - Enter open the inspector for the selected box (unless a button has the keyboard: it presses that)
 *  - ⌘D / Ctrl+D duplicate the selected boxes (not containers)
 *  - Delete or Backspace delete the selected boxes (one confirmation for several)
 *  - Shift+F10 or the menu key open the right-click menu for it
 *  - ⌘K / Ctrl+K open or close the toolbox
 *  - ⌘S save, ⇧⌘S save as, ⌘O open, ⌘N new (browser only; the desktop menu has them)
 *  - Delete or Backspace on a selected line remove it
 */
export function useEditKeys(enabled: boolean, openMenu: (id: string) => void) {
  useEffect(() => {
    if (!enabled) return
    const onKey = (e: KeyboardEvent) => {
      const d = useDiagram.getState()
      const mod = e.metaKey || e.ctrlKey
      const k = e.key.toLowerCase()
      // In the desktop app the native menu owns these shortcuts (File, Edit);
      // handling them here too would run each one twice.
      if (mod && !e.altKey && !hasNativeMenu()) {
        const file = k === "s" ? (e.shiftKey ? "saveAs" : "save") : k === "e" && e.shiftKey ? "export" : k === "o" && !e.shiftKey ? "open" : k === "n" && !e.shiftKey ? "new" : null
        if (file) { e.preventDefault(); menuAction(file); return }
        if (!typing(e.target)) {
          if (k === "z" && !e.shiftKey) { e.preventDefault(); d.undo(); return }
          if ((k === "z" && e.shiftKey) || (k === "y" && !e.metaKey)) { e.preventDefault(); d.redo(); return }
        }
        if (k === "k" && !e.shiftKey) { e.preventDefault(); useToolbox.getState().toggle(); return }
      }
      if (inField(e.target)) return
      // A selected line: Delete removes it.
      const line = d.edges.find((x) => x.selected)
      if (line && !mod && (e.key === "Delete" || e.key === "Backspace")) {
        e.preventDefault()
        d.removeEdge(line.id)
        return
      }
      if (mod && k === "a" && !e.shiftKey) {
        e.preventDefault()
        const one = selectedId()
        const r = one ? d.diagram?.resources.find((x) => x.id === one) : undefined
        const inside = r && useSchema.getState().byType[r.type]?.container && d.diagram ? descendants(d.diagram, r.id) : null
        d.selectMany(inside?.length ? inside : d.nodes.map((n) => n.id))
        return
      }
      const many = d.nodes.filter((n) => n.selected).map((n) => n.id)
      if (many.length > 1 && !mod && (e.key === "Delete" || e.key === "Backspace")) {
        e.preventDefault()
        if (window.confirm(`Delete ${many.length} items, and everything inside them?`)) d.removeMany(many)
        return
      }
      if (many.length > 1 && mod && k === "d") {
        e.preventDefault()
        d.duplicateMany(many)
        return
      }
      const id = selectedId()
      if (!id) return
      if (e.key === "Enter" && !mod) {
        if (onControl(e.target)) return
        e.preventDefault()
        editBox(id)
        return
      }
      if (mod && k === "d") {
        e.preventDefault()
        const r = d.diagram?.resources.find((x) => x.id === id)
        if (r && !useSchema.getState().byType[r.type]?.container) d.duplicate(id)
      } else if (!mod && (e.key === "Delete" || e.key === "Backspace")) {
        e.preventDefault()
        d.remove(id)
      } else if (e.key === "ContextMenu" || (e.shiftKey && e.key === "F10")) {
        e.preventDefault()
        openMenu(id)
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [enabled, openMenu])
}
