import { create } from "zustand"
import { asNew, blank, fromText, toText } from "../lib/diagramFile"
import { getStore, type DocRef, type Recovery, type TemplateMeta, type UserTemplate } from "../lib/store"
import type { Diagram } from "../types/ir"
import { useDeploy } from "./deploy"
import { useDiagram } from "./diagram"

/** Answer to "Save changes to X?" */
export type UnsavedAnswer = "save" | "discard" | "cancel"

interface DocumentState {
  /** The file this diagram was opened from or saved to; undefined until first saved. */
  ref?: string
  /** File name (or diagram name until it's saved). */
  name: string
  /** Template estimate in USD, when the diagram came from a built-in template. */
  costUsd?: number
  recent: DocRef[]
  templates: UserTemplate[]
  /** Unsaved work found at startup, offered for restore. */
  recovery: Recovery | null
  /** The template picker (New from Template…). */
  pickerOpen: boolean
  saveTemplateOpen: boolean
  /** Pending "Save changes?" question; answered by UnsavedDialog. */
  asking: { name: string; resolve: (a: UnsavedAnswer) => void } | null
  /** Last file error, shown as a toast. */
  error: string | null

  init: () => Promise<void>
  setPicker: (open: boolean) => void
  setSaveTemplate: (open: boolean) => void

  newBlank: () => Promise<void>
  open: () => Promise<void>
  openRecent: (ref: string) => Promise<void>
  /** A built-in template: a new, unsaved diagram. */
  openTemplate: (d: Diagram, name: string, costUsd?: number) => Promise<void>
  openUserTemplate: (t: UserTemplate) => Promise<void>

  /** Saves; asks where when the diagram was never saved. Resolves false when cancelled or failed. */
  save: () => Promise<boolean>
  saveAs: () => Promise<boolean>
  saveAsTemplate: (meta: TemplateMeta) => Promise<boolean>

  restore: () => void
  discardRecovery: () => Promise<void>
  /** Writes the recovery copy when there are unsaved changes. */
  autosave: () => Promise<void>

  refreshLists: () => Promise<void>
  /** Asks "Save changes?" when dirty; false means stop (cancelled, or save failed). */
  confirmLeave: () => Promise<boolean>
  clearError: () => void
}

const msg = (e: unknown) => (e instanceof Error ? e.message : String(e))
/** The diagram as it would be saved: IR with the canvas layout written in. */
const currentText = () => {
  const d = useDiagram.getState().snapshot()
  return d ? toText(d) : null
}

export const useDocument = create<DocumentState>()((set, get) => {
  /** Replaces what's on the canvas. Callers have already confirmed leaving. */
  function show(d: Diagram, name: string, ref?: string, costUsd?: number) {
    useDiagram.getState().load(d)
    useDeploy.getState().reset()
    useDeploy.getState().toggle(false)
    set({ ref, name, costUsd, pickerOpen: false })
    void getStore().clearRecovery()
  }

  async function guard<T>(fn: () => Promise<T>): Promise<T | undefined> {
    try {
      return await fn()
    } catch (e) {
      set({ error: msg(e) })
      return undefined
    }
  }

  return {
    name: "Untitled",
    recent: [],
    templates: [],
    recovery: null,
    pickerOpen: true,
    saveTemplateOpen: false,
    asking: null,
    error: null,

    init: async () => {
      await get().refreshLists()
      const r = await getStore().readRecovery().catch(() => null)
      if (r?.text) set({ recovery: r })
    },

    refreshLists: async () => {
      const s = getStore()
      const [recent, templates] = await Promise.all([s.recent().catch(() => []), s.templates().catch(() => [])])
      set({ recent, templates })
    },

    setPicker: (pickerOpen) => { if (pickerOpen) void get().refreshLists(); set({ pickerOpen }) },
    setSaveTemplate: (saveTemplateOpen) => set({ saveTemplateOpen }),

    confirmLeave: async () => {
      if (!useDiagram.getState().dirty || !useDiagram.getState().diagram) return true
      const answer = await new Promise<UnsavedAnswer>((resolve) => set({ asking: { name: get().name, resolve } }))
      set({ asking: null })
      if (answer === "cancel") return false
      if (answer === "save") return get().save()
      return true
    },

    newBlank: async () => {
      if (!(await get().confirmLeave())) return
      show(blank(), "Untitled")
    },

    open: async () => {
      if (!(await get().confirmLeave())) return
      await guard(async () => {
        const f = await getStore().open()
        if (!f) return
        show(fromText(f.text, f.name), f.name, f.ref)
        await get().refreshLists()
      })
    },

    openRecent: async (ref) => {
      if (!(await get().confirmLeave())) return
      await guard(async () => {
        try {
          const f = await getStore().openRecent(ref)
          show(fromText(f.text, f.name), f.name, f.ref)
        } finally {
          await get().refreshLists()
        }
      })
    },

    openTemplate: async (d, name, costUsd) => {
      if (!(await get().confirmLeave())) return
      show(asNew(d, name), name, undefined, costUsd)
    },

    openUserTemplate: async (t) => {
      if (!(await get().confirmLeave())) return
      await guard(async () => {
        const d = fromText(await getStore().readTemplate(t.id), t.name)
        show(asNew(d, t.name), t.name)
      })
    },

    save: async () => {
      const { ref } = get()
      if (!ref) return get().saveAs()
      const text = currentText()
      if (!text) return false
      const r = await guard(() => getStore().save(ref, text))
      if (!r) return false
      useDiagram.setState({ dirty: false })
      set({ name: r.name, ref: r.ref })
      await getStore().clearRecovery()
      await get().refreshLists()
      return true
    },

    saveAs: async () => {
      const text = currentText()
      if (!text) return false
      const r = await guard(() => getStore().saveAs(text, get().name))
      if (!r) return false
      useDiagram.setState({ dirty: false })
      set({ name: r.name, ref: r.ref })
      await getStore().clearRecovery()
      await get().refreshLists()
      return true
    },

    saveAsTemplate: async (meta) => {
      const text = currentText()
      if (!text) return false
      const t = await guard(() => getStore().saveTemplate(meta, text))
      if (!t) return false
      set({ saveTemplateOpen: false })
      await get().refreshLists()
      return true
    },

    restore: () => {
      const r = get().recovery
      if (!r) return
      try {
        const d = fromText(r.text, "The recovery copy")
        useDiagram.getState().load(d)
        useDiagram.setState({ dirty: true }) // restored work is still unsaved
        set({ ref: r.ref, name: r.name, recovery: null, pickerOpen: false, costUsd: undefined })
      } catch (e) {
        set({ error: msg(e), recovery: null })
      }
    },

    discardRecovery: async () => {
      set({ recovery: null })
      await getStore().clearRecovery()
    },

    autosave: async () => {
      if (!useDiagram.getState().dirty) return
      const text = currentText()
      if (!text) return
      const { ref, name } = get()
      await getStore().writeRecovery({ text, ref, name, savedAt: new Date().toISOString() }).catch(() => {})
    },

    clearError: () => set({ error: null }),
  }
})
