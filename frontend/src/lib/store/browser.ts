import { baseName, EXT, fromText } from "../diagramFile"
import type { DiagramStore, DocRef, Opened, Recovery, TemplateMeta, UserTemplate } from "./types"

/**
 * The store when Rubix runs in a plain browser (dev server, tests, demo
 * pages). Where the browser has the File System Access API (Chrome, Edge),
 * Save As opens the system's save dialog and Open its open dialog, and Save
 * writes back to that file. Elsewhere Save As asks for a name and downloads
 * the file. Recent files, recovery and templates live in localStorage.
 */

/** The parts of the File System Access API used here (not in every TS DOM lib yet). */
interface FileHandle { name: string; getFile(): Promise<File>; createWritable(): Promise<{ write(t: string): Promise<void>; close(): Promise<void> }> }
type PickerTypes = { description: string; accept: Record<string, string[]> }[]
interface FSAccess {
  showSaveFilePicker?: (o: { suggestedName?: string; types?: PickerTypes }) => Promise<FileHandle>
  showOpenFilePicker?: (o: { types?: PickerTypes; multiple?: boolean }) => Promise<FileHandle[]>
}
const fs = () => (typeof window === "undefined" ? {} : (window as unknown as FSAccess))
const pickerTypes: PickerTypes = [{ description: "Rubix diagram", accept: { "application/json": [EXT, ".json"] } }]
const cancelled = (e: unknown) => (e as Error)?.name === "AbortError"

/** Files picked this session, by ref, so Save writes back to them. */
const handles = new Map<string, FileHandle>()

async function write(h: FileHandle, text: string) {
  const w = await h.createWritable()
  await w.write(text)
  await w.close()
}

const K = { files: "rubix.files", recent: "rubix.recent", recovery: "rubix.recovery", templates: "rubix.templates" }

function load<T>(k: string, fallback: T): T {
  try {
    const v = localStorage.getItem(k)
    return v ? (JSON.parse(v) as T) : fallback
  } catch {
    return fallback
  }
}
function put(k: string, v: unknown) {
  try {
    localStorage.setItem(k, JSON.stringify(v))
  } catch (e) {
    throw new Error(`The browser refused to store this (${(e as Error).message}). Free some space or use the desktop app.`, { cause: e })
  }
}

/** Saved text by ref; refs are "browser:<name>". */
const files = () => load<Record<string, string>>(K.files, {})

function download(name: string, text: string) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/json" }))
  const a = Object.assign(document.createElement("a"), { href: url, download: name })
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

function pickFile(): Promise<{ name: string; text: string } | null> {
  return new Promise((resolve) => {
    const input = Object.assign(document.createElement("input"), { type: "file", accept: `${EXT},.json,application/json` })
    input.onchange = async () => {
      const f = input.files?.[0]
      resolve(f ? { name: f.name, text: await f.text() } : null)
    }
    input.oncancel = () => resolve(null)
    input.click()
  })
}

function touch(r: DocRef) {
  const list = load<DocRef[]>(K.recent, []).filter((x) => x.ref !== r.ref)
  put(K.recent, [{ ...r, openedAt: new Date().toISOString() }, ...list].slice(0, 10))
}

function keep(name: string, text: string, where = "this browser"): DocRef {
  const r: DocRef = { ref: `browser:${name}`, name, where }
  put(K.files, { ...files(), [r.ref]: text })
  touch(r)
  return r
}

const tplId = (name: string) => `${name.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "") || "template"}-${Math.random().toString(16).slice(2, 8)}`
const count = (text: string) => { try { return fromText(text).resources.length } catch { return 0 } }

export function browserStore(): DiagramStore {
  const templates = () => load<(UserTemplate & { text: string })[]>(K.templates, [])
  /** The template without its diagram text. */
  const strip = (t: UserTemplate & { text: string }): UserTemplate => {
    const meta: Partial<typeof t> = { ...t }
    delete meta.text
    return meta as UserTemplate
  }

  const store: DiagramStore = {
    kind: "browser",

    async open(): Promise<Opened | null> {
      const pick = fs().showOpenFilePicker
      if (pick) {
        try {
          const [h] = await pick({ types: pickerTypes, multiple: false })
          const text = await (await h.getFile()).text()
          const r = keep(baseName(h.name), text, "your computer")
          handles.set(r.ref, h)
          return { ...r, text }
        } catch (e) {
          if (cancelled(e)) return null
          throw e
        }
      }
      const f = await pickFile()
      if (!f) return null
      const r = keep(baseName(f.name), f.text)
      return { ...r, text: f.text }
    },
    async openRecent(ref) {
      const text = files()[ref]
      if (text === undefined) throw new Error("That file is no longer stored in this browser.")
      const r = load<DocRef[]>(K.recent, []).find((x) => x.ref === ref) ?? { ref, name: ref.replace(/^browser:/, "") }
      touch(r)
      return { ...r, text }
    },
    async save(ref, text) {
      const name = ref.replace(/^browser:/, "")
      const h = handles.get(ref)
      if (h) await write(h, text)
      return keep(name, text, h ? "your computer" : undefined)
    },
    async saveAs(text, suggested) {
      const pick = fs().showSaveFilePicker
      if (pick) {
        try {
          const h = await pick({ suggestedName: `${suggested || "diagram"}${EXT}`, types: pickerTypes })
          await write(h, text)
          const r = keep(baseName(h.name), text, "your computer")
          handles.set(r.ref, h)
          return r
        } catch (e) {
          if (cancelled(e)) return null
          throw e
        }
      }
      const name = (window.prompt("Save as", suggested) ?? "").trim()
      if (!name) return null
      download(name + EXT, text)
      return keep(name, text)
    },

    recent: async () => load<DocRef[]>(K.recent, []),
    forgetRecent: async (ref) => put(K.recent, load<DocRef[]>(K.recent, []).filter((x) => x.ref !== ref)),

    writeRecovery: async (r: Recovery) => put(K.recovery, r),
    readRecovery: async () => load<Recovery | null>(K.recovery, null),
    clearRecovery: async () => localStorage.removeItem(K.recovery),

    templates: async () => templates().map(strip),
    async readTemplate(id) {
      const t = templates().find((x) => x.id === id)
      if (!t) throw new Error("Template not found.")
      return t.text
    },
    async saveTemplate(meta: TemplateMeta, text) {
      const t = { ...meta, id: tplId(meta.name), createdAt: new Date().toISOString(), resources: count(text), text }
      put(K.templates, [t, ...templates()])
      return strip(t)
    },
    async updateTemplate(id, meta) {
      const list = templates()
      const t = list.find((x) => x.id === id)
      if (!t) throw new Error("Template not found.")
      Object.assign(t, meta)
      put(K.templates, list)
      return strip(t)
    },
    deleteTemplate: async (id) => put(K.templates, templates().filter((t) => t.id !== id)),
    async exportTemplate(id) {
      const t = templates().find((x) => x.id === id)
      if (!t) throw new Error("Template not found.")
      const d = fromText(t.text)
      d.metadata = { ...d.metadata, name: t.name, description: t.description }
      download(id.replace(/-[0-9a-f]{6}$/, "") + EXT, JSON.stringify(d, null, 2) + "\n")
      return { ref: id, name: t.name }
    },
    async importTemplate() {
      const f = await pickFile()
      if (!f) return null
      const d = fromText(f.text, f.name)
      return store.saveTemplate({ name: d.metadata.name || baseName(f.name), description: d.metadata.description ?? "", tags: [] }, f.text)
    },

    setDocument: ({ name, dirty }) => { document.title = `${dirty ? "● " : ""}${name} — Rubix` },
  }
  return store
}
