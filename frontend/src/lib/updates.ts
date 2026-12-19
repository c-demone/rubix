/**
 * In-app updates (electron/updates.ts). Rubix isn't code-signed yet, so it
 * installs updates itself only where that works unsigned: Windows (the
 * installer) and Linux AppImage. On macOS and the Linux .deb it checks and
 * offers the download page.
 */
export type UpdateMode = "install" | "notify" | "off"

export interface UpdateStatus {
  mode: UpdateMode
  state: "idle" | "checking" | "none" | "available" | "downloading" | "ready" | "error"
  current?: string
  version?: string
  percent?: number
  message?: string
  checked?: string // ISO time of the last check
}

export const RELEASES_URL = "https://github.com/c-demone/rubix/releases"

/** How this copy of Rubix updates. Development builds don't. */
export function updateMode(platform: string, appImage: string | undefined, packaged: boolean): UpdateMode {
  if (!packaged) return "off"
  if (platform === "win32") return "install"
  if (platform === "linux") return appImage ? "install" : "notify"
  return "notify"
}

/** The page a "notify" update sends you to: the release's own page when the version is a plain semver. */
export function releasePage(version?: string): string {
  return version && /^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$/.test(version) ? `${RELEASES_URL}/tag/v${version}` : RELEASES_URL
}

/** Pre-release builds (1.0.0-rc.1) are offered pre-releases too; releases only releases. */
export const wantsPrereleases = (current: string) => current.includes("-")

/** What the Settings line says. */
export function statusText(s: UpdateStatus): string {
  switch (s.state) {
    case "checking": return "Checking for updates…"
    case "none": return s.mode === "off" ? "Updates work in the installed app." : `Rubix ${s.current ?? ""} is up to date.`
    case "available": return `Rubix ${s.version} is out.`
    case "downloading": return `Downloading Rubix ${s.version}… ${Math.round(s.percent ?? 0)}%`
    case "ready": return `Rubix ${s.version} is ready: restart to update.`
    case "error": return `Couldn't check for updates: ${s.message ?? "unknown error"}`
    default: return s.mode === "off" ? "Updates work in the installed app." : ""
  }
}
