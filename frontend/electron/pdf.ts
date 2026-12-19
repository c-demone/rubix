import { BrowserWindow, ipcMain } from "electron"
import { mkdtemp, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import path from "node:path"

/**
 * Prints the design document's HTML (rubixd renders it) to an A4 PDF in a
 * hidden window with no scripts, no Node and no network beyond the page
 * itself, and hands the bytes back to the renderer to save.
 */
export function registerPDF() {
  ipcMain.handle("rubix:printPDF", async (_e, html: string) => {
    if (typeof html !== "string" || html.length > 64 << 20) throw new Error("not a document")
    const dir = await mkdtemp(path.join(tmpdir(), "rubix-doc-"))
    const file = path.join(dir, "design.html")
    const win = new BrowserWindow({ show: false, webPreferences: { javascript: false, sandbox: true, contextIsolation: true, nodeIntegration: false } })
    win.webContents.on("will-navigate", (e) => e.preventDefault())
    win.webContents.setWindowOpenHandler(() => ({ action: "deny" }))
    try {
      await writeFile(file, html, "utf8")
      await win.loadFile(file)
      return await win.webContents.printToPDF({ pageSize: "A4", printBackground: true, margins: { marginType: "default" } })
    } finally {
      win.destroy()
      await rm(dir, { recursive: true, force: true })
    }
  })
}
