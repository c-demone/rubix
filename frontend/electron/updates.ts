import { app, BrowserWindow, ipcMain, shell } from "electron"
import electronUpdater from "electron-updater"
import { releasePage, updateMode, wantsPrereleases, type UpdateStatus } from "../src/lib/updates"

const { autoUpdater } = electronUpdater
const EVERY = 6 * 60 * 60 * 1000

/**
 * Checks GitHub Releases for a newer Rubix (the release workflow publishes the
 * latest*.yml files electron-updater reads). Windows and AppImage download in
 * the background and install on restart; macOS and .deb are told where to
 * download it. Settings, connections and keychain entries live outside the app,
 * so an update keeps them.
 */
export function registerUpdates(getWin: () => BrowserWindow | null) {
  const mode = updateMode(process.platform, process.env.APPIMAGE, app.isPackaged)
  let status: UpdateStatus = { mode, state: "idle", current: app.getVersion() }
  let timer: NodeJS.Timeout | undefined
  let first: NodeJS.Timeout | undefined
  const send = (s: Partial<UpdateStatus>) => {
    status = { ...status, ...s }
    getWin()?.webContents.send("update:status", status)
  }

  autoUpdater.autoDownload = mode === "install"
  autoUpdater.autoInstallOnAppQuit = mode === "install"
  autoUpdater.allowPrerelease = wantsPrereleases(app.getVersion())
  autoUpdater.logger = null
  autoUpdater.on("checking-for-update", () => send({ state: "checking", message: undefined }))
  autoUpdater.on("update-not-available", () => send({ state: "none", checked: new Date().toISOString() }))
  autoUpdater.on("update-available", (i) => send({ state: mode === "install" ? "downloading" : "available", version: i.version, percent: 0, checked: new Date().toISOString() }))
  autoUpdater.on("download-progress", (p) => send({ state: "downloading", percent: p.percent }))
  autoUpdater.on("update-downloaded", (i) => send({ state: "ready", version: i.version }))
  autoUpdater.on("error", (e) => send({ state: "error", message: String(e?.message ?? e).split("\n")[0] }))

  const check = async () => {
    if (mode === "off") return send({ state: "none" }), status
    if (status.state === "downloading" || status.state === "ready") return status
    try {
      await autoUpdater.checkForUpdates()
    } catch (e) {
      send({ state: "error", message: String((e as Error)?.message ?? e).split("\n")[0] })
    }
    return status
  }

  ipcMain.handle("update:status", () => status)
  ipcMain.handle("update:check", check)
  // The renderer says whether to check on its own (Settings › General).
  ipcMain.handle("update:configure", (_e, auto: unknown) => {
    clearTimeout(first)
    clearInterval(timer)
    if (auto === true && mode !== "off") {
      first = setTimeout(check, 20_000)
      timer = setInterval(check, EVERY)
    }
    return status
  })
  ipcMain.handle("update:install", () => {
    if (status.state === "ready") autoUpdater.quitAndInstall()
  })
  // Only ever Rubix's own release pages.
  ipcMain.handle("update:open", () => shell.openExternal(releasePage(status.version)))
}
