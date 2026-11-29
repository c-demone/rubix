// Bundles the Electron main and preload scripts and copies the splash page.
import { build } from "esbuild"
import { cpSync, mkdirSync } from "node:fs"

mkdirSync("dist-electron", { recursive: true })
const common = { bundle: true, platform: "node", target: "node22", external: ["electron"], format: "cjs", logLevel: "info" }
await build({ ...common, entryPoints: ["electron/main.ts"], outfile: "dist-electron/main.cjs" })
await build({ ...common, entryPoints: ["electron/preload.ts"], outfile: "dist-electron/preload.cjs" })
cpSync("electron/loading.html", "dist-electron/loading.html")
