import { contextBridge, ipcRenderer } from "electron"

// The renderer gets the backend address and token, and splash status updates.
// It never gets node, the filesystem, or the ability to spawn anything.
contextBridge.exposeInMainWorld("rubix", {
  // Lets CSS make room for platform chrome, e.g. the macOS window buttons.
  platform: process.platform,
  backend: () => ipcRenderer.invoke("rubix:backend") as Promise<{ baseUrl: string; token: string } | null>,
  onStatus: (cb: (text: string) => void) => {
    const h = (_: unknown, t: string) => cb(t)
    ipcRenderer.on("rubix:status", h)
    return () => ipcRenderer.removeListener("rubix:status", h)
  },
})

