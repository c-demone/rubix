import { useDiagram } from "../state/diagram"
import { useDocument } from "../state/document"
import { useToolbox } from "../state/toolbox"
import { getStore } from "./store"
import { copyDiagnostics } from "./diagnostics"
import { useExport } from "../state/export"
import { useDesignDoc } from "../state/designDoc"

/** True when focus is in a text field outside the inspector (it keeps its own undo). */
const textFieldFocused = () => {
  const el = document.activeElement as HTMLElement | null
  return !!el && !el.closest("[data-rx-undo]") && (el.isContentEditable || ["INPUT", "TEXTAREA"].includes(el.tagName))
}

/** Runs a File or Edit menu action (desktop menu, or the same shortcuts in a browser). */
export function menuAction(a: string) {
  const d = useDocument.getState()
  if (a.startsWith("recent:")) return void d.openRecent(a.slice("recent:".length))
  switch (a) {
    case "new": return void d.newBlank()
    case "templates": return d.setPicker(true)
    case "open": return void d.open()
    case "save": return void d.save()
    case "saveAs": return void d.saveAs()
    case "devCopy": return void (useDiagram.getState().diagram && d.makeDevCopy())
    case "saveTemplate": return void (useDiagram.getState().diagram && d.setSaveTemplate(true))
    case "export": return void (useDiagram.getState().diagram && useExport.getState().setOpen(true))
    case "designDoc": return void (useDiagram.getState().diagram && useDesignDoc.getState().setOpen(true))
    case "saveAndClose": return void d.save().then((ok) => ok && window.rubix?.files?.closeAfterSave?.())
    case "discard": return void getStore().clearRecovery()
    case "undo": return textFieldFocused() ? void document.execCommand("undo") : useDiagram.getState().undo()
    case "redo": return textFieldFocused() ? void document.execCommand("redo") : useDiagram.getState().redo()
    case "toolbox": return useToolbox.getState().toggle()
    case "diagnostics": return void copyDiagnostics()
  }
}
