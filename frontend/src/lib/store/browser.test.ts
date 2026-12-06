import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { browserStore } from "./browser"

/** A file handle that records what was written to it. */
function handle(name: string, text = "") {
  const h = {
    name, text,
    getFile: async () => ({ text: async () => h.text }),
    createWritable: async () => ({ write: async (t: string) => { h.text = t }, close: async () => {} }),
  }
  return h
}

describe("browser store with the File System Access API", () => {
  const mem = new Map<string, string>()
  beforeEach(() => {
    vi.stubGlobal("localStorage", {
      getItem: (k: string) => mem.get(k) ?? null, setItem: (k: string, v: string) => void mem.set(k, v), removeItem: (k: string) => void mem.delete(k),
    })
  })
  afterEach(() => { vi.unstubAllGlobals(); mem.clear() })

  it("Save As opens the save dialog and Save writes back to the picked file", async () => {
    const h = handle("hpc-design.rbx")
    const showSaveFilePicker = vi.fn(async () => h)
    vi.stubGlobal("window", { showSaveFilePicker })
    const store = browserStore()
    const r = await store.saveAs("{v1}", "HPC design")
    expect(showSaveFilePicker).toHaveBeenCalledWith(expect.objectContaining({ suggestedName: "HPC design.rbx" }))
    expect(r).toMatchObject({ name: "hpc-design", where: "your computer" })
    expect(h.text).toBe("{v1}")
    await store.save(r!.ref, "{v2}")
    expect(h.text).toBe("{v2}")
  })

  it("Cancel in the dialog saves nothing", async () => {
    vi.stubGlobal("window", { showSaveFilePicker: async () => { throw Object.assign(new Error("cancel"), { name: "AbortError" }) } })
    expect(await browserStore().saveAs("{}", "x")).toBeNull()
    expect(mem.size).toBe(0)
  })

  it("Open picks a file and Save writes back to it", async () => {
    const h = handle("web.rbx", "{web}")
    vi.stubGlobal("window", { showOpenFilePicker: async () => [h] })
    const store = browserStore()
    const opened = await store.open()
    expect(opened).toMatchObject({ name: "web", text: "{web}" })
    await store.save(opened!.ref, "{changed}")
    expect(h.text).toBe("{changed}")
  })
})
