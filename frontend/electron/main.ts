import { app, BrowserWindow, dialog, ipcMain, shell } from "electron"
import { spawn, type ChildProcess } from "node:child_process"
import { randomBytes } from "node:crypto"
import { existsSync } from "node:fs"
import path from "node:path"
import { allowPath, recentFiles, registerFileHandlers, type DocState } from "./files"
import { buildMenu } from "./menu"
import { registerPDF } from "./pdf"
import { registerUpdates } from "./updates"

const DEV_URL = process.env.VITE_DEV_SERVER_URL // set by `npm run app:dev`
const READY_TIMEOUT_MS = 20_000
// The splash stays up at least this long so the loading animation is seen.
// Override with RUBIX_SPLASH_MS (e.g. 0 while iterating on the UI).
const MIN_SPLASH_MS = Number(process.env.RUBIX_SPLASH_MS ?? 5000)
let splashShownAt = 0
// Window and dock icon. Packaged builds also embed it via electron-builder.
const APP_ICON = path.join(app.getAppPath(), "build", "icon.png")

let splash: BrowserWindow | null = null
let main: BrowserWindow | null = null
let backend: ChildProcess | null = null
let info: { baseUrl: string; token: string } | null = null
let quitting = false
// Demo mode simulates sign-in and deploys. It lasts until Rubix closes: opening
// the app again is always the real thing.
const demo = process.argv.includes("--demo")
/** Set while quitting to start again, in or out of demo mode. */
let restart: { demo: boolean } | null = null
/** The open diagram, as the renderer last reported it (title, dirty, file). */
const doc: { state: DocState } = { state: { name: "Untitled", dirty: false } }
/** Set once the user chose Save or Don't Save, so the next close goes through. */
let closeConfirmed = false

// ---- Files the OS asks Rubix to open -----------------------------------------
// Double-clicking a .rbx file, "Open With", or dropping it on the dock icon.
// They can arrive before the window exists, so they wait until the renderer
// says it's listening, then open like a recent file (unsaved-changes prompt
// included).
const pendingOpen: string[] = []
let rendererReady = false
const isDiagramArg = (a: string) => /\.(rbx|json)$/i.test(a) && existsSync(a)

function openFromOS(p: string) {
  const abs = path.resolve(p)
  allowPath(abs)
  if (!rendererReady || !main) { pendingOpen.push(abs); return }
  main.webContents.send("rubix:menu", `recent:${abs}`)
  if (main.isMinimized()) main.restore()
  main.focus()
}

// One running Rubix: on Windows and Linux, double-clicking another file starts
// a second copy, which hands its file to this one and quits.
const gotLock = app.requestSingleInstanceLock()
if (!gotLock) app.quit()
app.on("second-instance", (_e, argv) => {
  argv.slice(1).filter(isDiagramArg).forEach(openFromOS)
  if (main) { if (main.isMinimized()) main.restore(); main.focus() }
})
// macOS sends files as events, even before the app is ready.
app.on("open-file", (e, p) => { e.preventDefault(); openFromOS(p) })
// Windows and Linux pass the file on the command line at first launch.
process.argv.slice(1).filter(isDiagramArg).forEach(openFromOS)

const rebuildMenu = () => { recentFiles().then((r) => buildMenu(() => main, r, !!DEV_URL, { on: demo, restart: restartIn })).catch(() => {}) }

/** Closes Rubix (asking about unsaved changes) and starts it again. */
function restartIn(on: boolean) {
  restart = { demo: on }
  app.quit()
}

/** Where the Go sidecar lives: bin/rubixd in dev, next to the app when packaged. */
function backendPath() {
  const name = process.platform === "win32" ? "rubixd.exe" : "rubixd"
  const candidates = app.isPackaged
    ? [path.join(process.resourcesPath, name)]
    : [path.join(app.getAppPath(), "..", "bin", name)]
  const found = candidates.find((p) => existsSync(p))
  if (!found) throw new Error(`Backend binary not found. Run "make backend" first.\nLooked in:\n${candidates.join("\n")}`)
  return found
}

function status(text: string) {
  splash?.webContents.send("rubix:status", text)
}

/** Starts rubixd and resolves once it prints RUBIX_READY:<port>. */
function startBackend(): Promise<{ baseUrl: string; token: string }> {
  return new Promise((resolve, reject) => {
    const token = randomBytes(32).toString("hex") // new every launch; only this window gets it
    let stderr = ""
    let settled = false
    const fail = (err: Error) => { if (!settled) { settled = true; reject(err) } }

    try {
      backend = spawn(backendPath(), ["--port", "0", ...(demo ? ["--demo"] : [])], {
        env: { ...process.env, RUBIX_TOKEN: token, RUBIX_ORIGINS: DEV_URL ?? "" },
        stdio: ["ignore", "pipe", "pipe"],
      })
    } catch (e) { return fail(e as Error) }

    const timer = setTimeout(() => fail(new Error("The backend did not start within 20 seconds.\n" + stderr)), READY_TIMEOUT_MS)
    let buf = ""
    backend.stdout!.on("data", (d: Buffer) => {
      buf += d.toString()
      // Exact line the Go side prints. Keep in sync with cmd/rubixd/main.go.
      const m = /RUBIX_READY:(\d+)/.exec(buf)
      if (m && !settled) {
        settled = true
        clearTimeout(timer)
        resolve({ baseUrl: `http://127.0.0.1:${m[1]}`, token })
      }
    })
    backend.stderr!.on("data", (d: Buffer) => { stderr = (stderr + d.toString()).slice(-4000) })
    backend.on("error", (e) => fail(e))
    backend.on("exit", (code) => {
      if (!settled) fail(new Error(`The backend exited with code ${code}.\n${stderr}`))
      else if (!quitting) dialog.showErrorBox("Rubix backend stopped", `The backend exited unexpectedly (code ${code}).\n\n${stderr}`)
    })
  })
}

function createSplash() {
  splash = new BrowserWindow({
    width: 420, height: 460, frame: false, resizable: false, show: false, center: true,
    backgroundColor: "#0a0c10", skipTaskbar: true,
    webPreferences: { preload: path.join(__dirname, "preload.cjs"), contextIsolation: true, nodeIntegration: false, sandbox: true },
  })
  splash.loadFile(path.join(__dirname, "loading.html"))
  splash.once("ready-to-show", () => splash?.show())
}

function createMain() {
  main = new BrowserWindow({
    width: 1440, height: 900, minWidth: 1000, minHeight: 640, show: false, backgroundColor: "#0a0c10",
    titleBarStyle: process.platform === "darwin" ? "hiddenInset" : "default",
    // macOS window buttons sit in their own strip above the nav rail.
    trafficLightPosition: { x: 22, y: 18 },
    icon: APP_ICON,
    webPreferences: { preload: path.join(__dirname, "preload.cjs"), contextIsolation: true, nodeIntegration: false, sandbox: true },
  })
  // Anything that is not the app itself opens in the system browser.
  main.webContents.setWindowOpenHandler(({ url }) => { shell.openExternal(url); return { action: "deny" } })
  main.webContents.on("will-navigate", (e, url) => {
    if (DEV_URL ? !url.startsWith(DEV_URL) : !url.startsWith("file://")) { e.preventDefault(); shell.openExternal(url) }
  })
  // Unsaved changes: ask before the window goes (also on quit).
  main.on("close", (e) => {
    if (closeConfirmed || !doc.state.dirty || !main) return
    e.preventDefault()
    const choice = dialog.showMessageBoxSync(main, {
      type: "warning",
      message: `Save changes to “${doc.state.name}” before closing?`,
      detail: "Your changes will be lost if you don't save them.",
      buttons: ["Save", "Don't Save", "Cancel"],
      defaultId: 0, cancelId: 2, noLink: true,
    })
    if (choice === 2) { restart = null; return }
    if (choice === 1) {
      closeConfirmed = true
      main.webContents.send("rubix:menu", "discard")
      main.close()
      return
    }
    // Save: the renderer saves, then confirms with files:closeAfterSave.
    main.webContents.send("rubix:menu", "saveAndClose")
  })
  if (DEV_URL) main.loadURL(DEV_URL)
  else main.loadFile(path.join(app.getAppPath(), "dist", "index.html"))
  main.once("ready-to-show", () => {
    const wait = Math.max(0, MIN_SPLASH_MS - (Date.now() - splashShownAt))
    setTimeout(() => {
      main?.show()
      // Close the splash a beat after the main window appears so it never flashes.
      setTimeout(() => { splash?.close(); splash = null }, 250)
    }, wait)
  })
}

app.whenReady().then(async () => {
  if (!gotLock) return
  ipcMain.handle("rubix:backend", () => info)
  ipcMain.on("rubix:rendererReady", () => {
    rendererReady = true
    pendingOpen.splice(0).forEach(openFromOS)
  })
  ipcMain.on("rubix:demo", (_e, on: unknown) => restartIn(on === true))
  registerFileHandlers(() => main, doc, rebuildMenu)
  registerPDF()
  registerUpdates(() => main)
  ipcMain.on("files:closeAfterSave", () => { closeConfirmed = true; main?.close() })
  rebuildMenu()
  if (process.platform === "darwin" && existsSync(APP_ICON)) app.dock?.setIcon(APP_ICON)
  createSplash()
  splashShownAt = Date.now()
  status("STARTING BACKEND…")
  try {
    info = await startBackend()
    status("LOADING WORKSPACE…")
    createMain()
  } catch (e) {
    splash?.close()
    dialog.showErrorBox("Rubix could not start", (e as Error).message)
    app.quit()
  }
})

function stopBackend() {
  quitting = true
  if (backend && !backend.killed) backend.kill("SIGTERM")
  if (restart) app.relaunch({
    execPath: process.env.APPIMAGE || process.execPath, // an AppImage's own path, not where it's unpacked
    args: [...process.argv.slice(1).filter((a) => a !== "--demo" && !isDiagramArg(a)), ...(restart.demo ? ["--demo"] : [])],
  })
}
// will-quit, not before-quit: a "Save changes?" Cancel can still stop the quit.
app.on("will-quit", stopBackend)
app.on("window-all-closed", () => app.quit())
