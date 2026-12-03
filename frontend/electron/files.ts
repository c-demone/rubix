import { app, dialog, ipcMain, type BrowserWindow } from "electron"
import { randomBytes } from "node:crypto"
import { existsSync } from "node:fs"
import { mkdir, readFile, rename, rm, writeFile } from "node:fs/promises"
import os from "node:os"
import path from "node:path"

/**
 * Desktop side of the DiagramStore (src/lib/store/types.ts). The renderer has
 * no filesystem access: it asks here, and this module only ever writes to
 * files the user picked in a dialog, opened, or saved before (the recent
 * list), plus its own folders under the app's user data directory:
 *
 *   recent.json             last 10 files
 *   recovery.json           unsaved work, for restore after a crash
 *   templates/index.json    user templates (name, description, tags)
 *   templates/<id>.rbx
 */

/** Rubix diagrams: JSON inside. Opening also accepts .rubix.json and .json. */
const EXT = ".rbx"
const MAX_RECENT = 10
const MAX_BYTES = 20 * 1024 * 1024 // a diagram is a few hundred KB at most
/** Diagrams the user saves: rw-r--r-- (less the umask), like any document. */
const USER_FILE = 0o644

interface DocRef { ref: string; name: string; where?: string; openedAt?: string }
interface Recovery { text: string; ref?: string; name: string; savedAt: string }
interface TemplateMeta { name: string; description: string; tags: string[] }
interface UserTemplate extends TemplateMeta { id: string; createdAt: string; resources: number }

const dir = () => app.getPath("userData")
const file = (...p: string[]) => path.join(dir(), ...p)

/** Paths the renderer may write to: picked, opened or saved this session, or recent. */
const allowed = new Set<string>()

const baseName = (p: string) => path.basename(p).replace(/\.rbx$|\.rubix\.json$|\.json$/i, "")
/** ~/designs/web.rbx instead of the full home path. */
const where = (p: string) => (p.startsWith(os.homedir()) ? "~" + p.slice(os.homedir().length) : p)
const ref = (p: string, openedAt?: string): DocRef => ({ ref: p, name: baseName(p), where: where(path.dirname(p)), openedAt })

/**
 * Write-then-rename, so a crash mid-write never leaves half a file. Rubix's
 * own files (recovery, recent, templates) are private to the user; diagrams
 * the user saves get normal permissions, so they can be shared.
 */
async function atomicWrite(p: string, text: string, mode = 0o600) {
  await mkdir(path.dirname(p), { recursive: true })
  const tmp = `${p}.${randomBytes(4).toString("hex")}.tmp`
  await writeFile(tmp, text, { encoding: "utf8", mode })
  await rename(tmp, p)
}

async function readJSON<T>(p: string, fallback: T): Promise<T> {
  try {
    return JSON.parse(await readFile(p, "utf8")) as T
  } catch {
    return fallback
  }
}

async function readDiagram(p: string): Promise<string> {
  const text = await readFile(p, "utf8")
  if (text.length > MAX_BYTES) throw new Error(`${path.basename(p)} is too large to be a Rubix diagram.`)
  return text
}

/** Resource count, for the template list. */
function countResources(text: string): number {
  try {
    const d = JSON.parse(text) as { resources?: unknown[] }
    return Array.isArray(d.resources) ? d.resources.length : 0
  } catch {
    return 0
  }
}

/** Ensures the .rbx extension (dialogs on Linux don't always add it). */
const withExt = (p: string) => (p.toLowerCase().endsWith(EXT) ? p : p.replace(/\.rubix\.json$|\.json$/i, "") + EXT)
/** Files Rubix will write over: .rbx, and the older .rubix.json / .json it can open. */
const isDiagramFile = (p: string) => /\.(rbx|json)$/i.test(p)

// ---- recent ------------------------------------------------------------------

async function recent(): Promise<DocRef[]> {
  const list = await readJSON<{ path: string; openedAt: string }[]>(file("recent.json"), [])
  // Drop files that were moved or deleted since.
  const live = list.filter((r) => existsSync(r.path)).slice(0, MAX_RECENT)
  for (const r of live) allowed.add(r.path)
  return live.map((r) => ref(r.path, r.openedAt))
}

async function touchRecent(p: string, onChange: () => void) {
  const list = await readJSON<{ path: string; openedAt: string }[]>(file("recent.json"), [])
  const next = [{ path: p, openedAt: new Date().toISOString() }, ...list.filter((r) => r.path !== p)].slice(0, MAX_RECENT)
  await atomicWrite(file("recent.json"), JSON.stringify(next, null, 2))
  allowed.add(p)
  if (process.platform !== "linux") app.addRecentDocument(p)
  onChange()
}

// ---- templates ---------------------------------------------------------------

const tplIndex = () => readJSON<UserTemplate[]>(file("templates", "index.json"), [])
const writeIndex = (l: UserTemplate[]) => atomicWrite(file("templates", "index.json"), JSON.stringify(l, null, 2))
const tplPath = (id: string) => {
  if (!/^[a-z0-9-]{1,80}$/.test(id)) throw new Error("bad template id")
  return file("templates", `${id}${EXT}`)
}

function cleanMeta(m: TemplateMeta): TemplateMeta {
  const name = String(m.name ?? "").trim().slice(0, 80)
  if (!name) throw new Error("A template needs a name.")
  return {
    name,
    description: String(m.description ?? "").trim().slice(0, 400),
    tags: (Array.isArray(m.tags) ? m.tags : []).map((t) => String(t).trim().toLowerCase()).filter(Boolean).slice(0, 8),
  }
}

async function addTemplate(meta: TemplateMeta, text: string): Promise<UserTemplate> {
  const m = cleanMeta(meta)
  const slug = m.name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 60) || "template"
  const id = `${slug}-${randomBytes(3).toString("hex")}`
  await atomicWrite(tplPath(id), text)
  const t: UserTemplate = { ...m, id, createdAt: new Date().toISOString(), resources: countResources(text) }
  await writeIndex([t, ...(await tplIndex())])
  return t
}

// ---- IPC -----------------------------------------------------------------------

export interface DocState { name: string; dirty: boolean; ref?: string }

/**
 * Registers the file IPC handlers. `win` gives the main window (for dialogs
 * and the title); `onRecentChange` rebuilds the File › Open Recent menu.
 */
export function registerFileHandlers(win: () => BrowserWindow | null, doc: { state: DocState }, onRecentChange: () => void) {
  const filters = [{ name: "Rubix diagram", extensions: ["rbx", "json"] }]
  const saveFilters = [{ name: "Rubix diagram", extensions: ["rbx"] }]

  ipcMain.handle("files:open", async () => {
    const w = win()
    const r = w ? await dialog.showOpenDialog(w, { title: "Open diagram", properties: ["openFile"], filters }) : null
    if (!r || r.canceled || !r.filePaths[0]) return null
    const p = r.filePaths[0]
    const text = await readDiagram(p)
    await touchRecent(p, onRecentChange)
    return { ...ref(p), text }
  })

  ipcMain.handle("files:openRecent", async (_e, p: string) => {
    if (!allowed.has(p)) await recent()
    if (!allowed.has(p)) throw new Error("That file isn't in the recent list.")
    if (!existsSync(p)) throw new Error(`${path.basename(p)} was moved or deleted.`)
    const text = await readDiagram(p)
    await touchRecent(p, onRecentChange)
    return { ...ref(p), text }
  })

  ipcMain.handle("files:save", async (_e, p: string, text: string) => {
    if (!allowed.has(p)) await recent()
    if (!allowed.has(p) || !isDiagramFile(p)) throw new Error("Rubix can only save to a file you opened or picked.")
    await atomicWrite(p, String(text), USER_FILE)
    await touchRecent(p, onRecentChange)
    return ref(p)
  })

  ipcMain.handle("files:saveAs", async (_e, text: string, suggested: string) => {
    const w = win()
    const def = path.join(app.getPath("documents"), `${String(suggested).replace(/[\\/:*?"<>|]+/g, "-") || "diagram"}${EXT}`)
    const r = w ? await dialog.showSaveDialog(w, { title: "Save diagram", defaultPath: def, filters: saveFilters }) : null
    if (!r || r.canceled || !r.filePath) return null
    const p = withExt(r.filePath)
    allowed.add(p)
    await atomicWrite(p, String(text), USER_FILE)
    await touchRecent(p, onRecentChange)
    return ref(p)
  })

  ipcMain.handle("files:recent", () => recent())
  ipcMain.handle("files:forgetRecent", async (_e, p: string) => {
    const list = await readJSON<{ path: string; openedAt: string }[]>(file("recent.json"), [])
    await atomicWrite(file("recent.json"), JSON.stringify(list.filter((r) => r.path !== p), null, 2))
    onRecentChange()
  })

  ipcMain.handle("files:writeRecovery", (_e, r: Recovery) =>
    atomicWrite(file("recovery.json"), JSON.stringify({ text: String(r.text), ref: r.ref, name: String(r.name), savedAt: String(r.savedAt) })))
  ipcMain.handle("files:readRecovery", () => readJSON<Recovery | null>(file("recovery.json"), null))
  ipcMain.handle("files:clearRecovery", () => rm(file("recovery.json"), { force: true }))

  ipcMain.handle("files:templates", () => tplIndex())
  ipcMain.handle("files:readTemplate", (_e, id: string) => readDiagram(tplPath(id)))
  ipcMain.handle("files:saveTemplate", (_e, meta: TemplateMeta, text: string) => addTemplate(meta, String(text)))
  ipcMain.handle("files:updateTemplate", async (_e, id: string, meta: TemplateMeta) => {
    const m = cleanMeta(meta)
    const list = await tplIndex()
    const t = list.find((x) => x.id === id)
    if (!t) throw new Error("Template not found.")
    Object.assign(t, m)
    await writeIndex(list)
    return t
  })
  ipcMain.handle("files:deleteTemplate", async (_e, id: string) => {
    await rm(tplPath(id), { force: true })
    await writeIndex((await tplIndex()).filter((t) => t.id !== id))
  })
  ipcMain.handle("files:exportTemplate", async (_e, id: string) => {
    const t = (await tplIndex()).find((x) => x.id === id)
    if (!t) throw new Error("Template not found.")
    const d = JSON.parse(await readDiagram(tplPath(id)))
    // The template's name and description travel inside the file.
    d.metadata = { ...d.metadata, name: t.name, description: t.description }
    const w = win()
    const r = w ? await dialog.showSaveDialog(w, { title: "Export template", defaultPath: path.join(app.getPath("documents"), `${id.replace(/-[0-9a-f]{6}$/, "")}${EXT}`), filters: saveFilters }) : null
    if (!r || r.canceled || !r.filePath) return null
    const p = withExt(r.filePath)
    await atomicWrite(p, JSON.stringify(d, null, 2) + "\n", USER_FILE)
    return ref(p)
  })
  ipcMain.handle("files:importTemplate", async () => {
    const w = win()
    const r = w ? await dialog.showOpenDialog(w, { title: "Import template", properties: ["openFile"], filters }) : null
    if (!r || r.canceled || !r.filePaths[0]) return null
    const text = await readDiagram(r.filePaths[0])
    const d = JSON.parse(text) as { metadata?: { name?: string; description?: string }; resources?: unknown }
    if (!d.metadata || !Array.isArray(d.resources)) throw new Error(`${path.basename(r.filePaths[0])} isn't a Rubix diagram.`)
    return addTemplate({ name: d.metadata.name || baseName(r.filePaths[0]), description: d.metadata.description ?? "", tags: [] }, text)
  })

  ipcMain.on("files:setDocument", (_e, s: DocState) => {
    doc.state = { name: String(s.name ?? "Untitled"), dirty: !!s.dirty, ref: s.ref }
    const w = win()
    if (!w) return
    w.setTitle(`${doc.state.dirty ? "● " : ""}${doc.state.name} — Rubix`)
    if (process.platform === "darwin") {
      w.setDocumentEdited(doc.state.dirty)
      w.setRepresentedFilename(doc.state.ref && existsSync(doc.state.ref) ? doc.state.ref : "")
    }
  })
}

export { recent as recentFiles }

/** Lets the renderer open a file the OS handed to Rubix (double-click, Open With). */
export function allowPath(p: string) { allowed.add(p) }
