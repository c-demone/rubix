import { Menu, shell, type BrowserWindow, type MenuItemConstructorOptions } from "electron"

/** Actions the menu sends to the renderer on "rubix:menu". */
export type MenuAction =
  | "new" | "open" | "save" | "saveAs" | "saveTemplate" | "devCopy" | "export" | "designDoc" | "templates"
  | "undo" | "redo" | "toolbox" | "diagnostics"
  | `recent:${string}`

const DOCS_URL = "https://c-demone.github.io/rubix/"
const ISSUES_URL = "https://github.com/c-demone/rubix/issues/new?template=bug.yml"

/**
 * The application menu. File and Edit items are handled by the renderer,
 * which knows the diagram; Undo and Redo go there too, so ⌘Z undoes diagram
 * edits on the canvas and typing in a text field. Cut, copy, paste and select
 * all stay native.
 */
export function buildMenu(win: () => BrowserWindow | null, recent: { ref: string; name: string; where?: string }[], dev: boolean, demo: { on: boolean; restart: (on: boolean) => void }) {
  const send = (a: MenuAction) => () => win()?.webContents.send("rubix:menu", a)
  const mac = process.platform === "darwin"

  const file: MenuItemConstructorOptions = {
    label: "File",
    submenu: [
      { label: "New", accelerator: "CmdOrCtrl+N", click: send("new") },
      { label: "New from Template…", accelerator: "CmdOrCtrl+Shift+N", click: send("templates") },
      { label: "Open…", accelerator: "CmdOrCtrl+O", click: send("open") },
      {
        label: "Open Recent",
        submenu: recent.length
          ? recent.map((r) => ({ label: `${r.name}${r.where ? `  —  ${r.where}` : ""}`, click: send(`recent:${r.ref}`) }))
          : [{ label: "No recent files", enabled: false }],
      },
      { type: "separator" },
      { label: "Save", accelerator: "CmdOrCtrl+S", click: send("save") },
      { label: "Save As…", accelerator: "CmdOrCtrl+Shift+S", click: send("saveAs") },
      { label: "Save as Template…", click: send("saveTemplate") },
      { label: "Make Dev Copy…", click: send("devCopy") },
      { type: "separator" },
      { label: "Export…", accelerator: "CmdOrCtrl+Shift+E", click: send("export") },
      { label: "Write Design Doc…", click: send("designDoc") },
      ...(mac ? [] : [{ type: "separator" } as MenuItemConstructorOptions, { role: "quit" } as MenuItemConstructorOptions]),
    ],
  }

  const edit: MenuItemConstructorOptions = {
    label: "Edit",
    submenu: [
      { label: "Undo", accelerator: "CmdOrCtrl+Z", click: send("undo") },
      { label: "Redo", accelerator: mac ? "Shift+Cmd+Z" : "Ctrl+Y", click: send("redo") },
      { type: "separator" },
      { role: "cut" }, { role: "copy" }, { role: "paste" }, { role: "selectAll" },
      { type: "separator" },
      { label: "Add Resource…", accelerator: "CmdOrCtrl+K", click: send("toolbox") },
    ],
  }

  const view: MenuItemConstructorOptions = {
    label: "View",
    submenu: [
      ...(dev ? [{ role: "reload" }, { role: "toggleDevTools" }, { type: "separator" }] as MenuItemConstructorOptions[] : []),
      { role: "resetZoom" }, { role: "zoomIn" }, { role: "zoomOut" },
      { type: "separator" },
      { role: "togglefullscreen" },
    ],
  }

  const template: MenuItemConstructorOptions[] = [
    ...(mac ? [{ role: "appMenu" } as MenuItemConstructorOptions] : []),
    file, edit, view,
    { role: "windowMenu" },
    {
      role: "help",
      submenu: [
        { label: "Rubix Documentation", click: () => void shell.openExternal(DOCS_URL) },
        { label: "Report a Problem…", click: () => void shell.openExternal(ISSUES_URL) },
        { type: "separator" },
        { label: demo.on ? "Leave Demo Mode" : "Restart in Demo Mode", click: () => demo.restart(!demo.on) },
        { label: "Copy Diagnostics", click: send("diagnostics") },
      ],
    },
  ]
  Menu.setApplicationMenu(Menu.buildFromTemplate(template))
}
