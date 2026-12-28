import { contextBridge, ipcRenderer } from "electron"

// The renderer gets the backend address and token, splash status updates, the
// file operations in electron/files.ts and menu actions. It never gets node,
// the filesystem, or the ability to spawn anything: files are read and written
// by the main process, only where the user picked or opened them.
contextBridge.exposeInMainWorld("rubix", {
  // Lets CSS make room for platform chrome, e.g. the macOS window buttons.
  platform: process.platform,
  backend: () => ipcRenderer.invoke("rubix:backend") as Promise<{ baseUrl: string; token: string } | null>,
  /** DiagramStore on the desktop: see electron/files.ts. Paths stay opaque refs. */
  files: {
    open: () => ipcRenderer.invoke("files:open"),
    openRecent: (ref: string) => ipcRenderer.invoke("files:openRecent", ref),
    save: (ref: string, text: string) => ipcRenderer.invoke("files:save", ref, text),
    saveAs: (text: string, suggested: string) => ipcRenderer.invoke("files:saveAs", text, suggested),
    recent: () => ipcRenderer.invoke("files:recent"),
    forgetRecent: (ref: string) => ipcRenderer.invoke("files:forgetRecent", ref),
    writeRecovery: (r: unknown) => ipcRenderer.invoke("files:writeRecovery", r),
    readRecovery: () => ipcRenderer.invoke("files:readRecovery"),
    clearRecovery: () => ipcRenderer.invoke("files:clearRecovery"),
    templates: () => ipcRenderer.invoke("files:templates"),
    readTemplate: (id: string) => ipcRenderer.invoke("files:readTemplate", id),
    saveTemplate: (meta: unknown, text: string) => ipcRenderer.invoke("files:saveTemplate", meta, text),
    updateTemplate: (id: string, meta: unknown) => ipcRenderer.invoke("files:updateTemplate", id, meta),
    deleteTemplate: (id: string) => ipcRenderer.invoke("files:deleteTemplate", id),
    exportTemplate: (id: string) => ipcRenderer.invoke("files:exportTemplate", id),
    importTemplate: () => ipcRenderer.invoke("files:importTemplate"),
    setDocument: (s: unknown) => ipcRenderer.send("files:setDocument", s),
    closeAfterSave: () => ipcRenderer.send("files:closeAfterSave"),
  },
  /** In-app updates (electron/updates.ts). */
  updates: {
    status: () => ipcRenderer.invoke("update:status"),
    check: () => ipcRenderer.invoke("update:check"),
    configure: (auto: boolean) => ipcRenderer.invoke("update:configure", auto),
    install: () => ipcRenderer.invoke("update:install"),
    open: () => ipcRenderer.invoke("update:open"),
    onStatus: (cb: (s: unknown) => void) => {
      const h = (_e: unknown, s: unknown) => cb(s)
      ipcRenderer.on("update:status", h)
      return () => ipcRenderer.removeListener("update:status", h)
    },
  },
  /** Restarts Rubix in demo mode (simulated deploys), or out of it. Asks about unsaved changes first. */
  setDemo: (on: boolean) => ipcRenderer.send("rubix:demo", on),
  /** Prints a design document's HTML to PDF bytes (electron/pdf.ts). */
  printPDF: (html: string) => ipcRenderer.invoke("rubix:printPDF", html) as Promise<Uint8Array>,
  /** Tells the main process the page is listening, so files the OS asked to open can follow. */
  ready: () => ipcRenderer.send("rubix:rendererReady"),
  /** File and Edit menu actions; returns an unsubscribe function. */
  onMenu: (cb: (action: string) => void) => {
    const h = (_: unknown, a: string) => cb(a)
    ipcRenderer.on("rubix:menu", h)
    return () => ipcRenderer.removeListener("rubix:menu", h)
  },
  onStatus: (cb: (text: string) => void) => {
    const h = (_: unknown, t: string) => cb(t)
    ipcRenderer.on("rubix:status", h)
    return () => ipcRenderer.removeListener("rubix:status", h)
  },
})

