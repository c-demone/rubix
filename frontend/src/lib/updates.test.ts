import { describe, expect, it } from "vitest"
import { releasePage, statusText, updateMode, wantsPrereleases } from "./updates"

describe("updates", () => {
  it("installs itself only where that works unsigned", () => {
    expect(updateMode("win32", undefined, true)).toBe("install")
    expect(updateMode("linux", "/home/me/Rubix.AppImage", true)).toBe("install")
    expect(updateMode("linux", undefined, true)).toBe("notify") // .deb
    expect(updateMode("darwin", undefined, true)).toBe("notify")
    expect(updateMode("win32", undefined, false)).toBe("off") // npm run app:dev
  })
  it("only ever opens Rubix's release pages", () => {
    expect(releasePage("1.0.1")).toBe("https://github.com/c-demone/rubix/releases/tag/v1.0.1")
    expect(releasePage("1.0.0-rc.2")).toBe("https://github.com/c-demone/rubix/releases/tag/v1.0.0-rc.2")
    expect(releasePage("1.0.1/../../evil")).toBe("https://github.com/c-demone/rubix/releases")
  })
  it("offers pre-releases only to pre-release builds", () => {
    expect(wantsPrereleases("1.0.0-rc.1")).toBe(true)
    expect(wantsPrereleases("1.0.0")).toBe(false)
  })
  it("says where things stand", () => {
    expect(statusText({ mode: "install", state: "downloading", version: "1.0.1", percent: 41.6 })).toBe("Downloading Rubix 1.0.1… 42%")
    expect(statusText({ mode: "notify", state: "none", current: "1.0.0" })).toBe("Rubix 1.0.0 is up to date.")
    expect(statusText({ mode: "off", state: "idle" })).toBe("Updates work in the installed app.")
  })
})
