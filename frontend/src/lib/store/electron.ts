import type { DiagramStore } from "./types"

/** The desktop store: every call goes to electron/files.ts in the main process. */
export function electronStore(): DiagramStore {
  const f = window.rubix!.files!
  return {
    kind: "desktop",
    open: f.open,
    openRecent: f.openRecent,
    save: f.save,
    saveAs: f.saveAs,
    recent: f.recent,
    forgetRecent: f.forgetRecent,
    writeRecovery: f.writeRecovery,
    readRecovery: f.readRecovery,
    clearRecovery: f.clearRecovery,
    templates: f.templates,
    readTemplate: f.readTemplate,
    saveTemplate: f.saveTemplate,
    updateTemplate: f.updateTemplate,
    deleteTemplate: f.deleteTemplate,
    exportTemplate: f.exportTemplate,
    importTemplate: f.importTemplate,
    setDocument: f.setDocument,
  }
}
