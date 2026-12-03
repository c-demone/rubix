import { create } from "zustand"
import { getBackend, getSchema, reviewDiagram, type EditorSchema, type Issue, type TypeInfo } from "../lib/api"
import { useReview } from "./review"
import type { Diagram, ResourceType } from "../types/ir"

interface SchemaState {
  /** From GET /schema; null until loaded or when rubixd is not running. */
  schema: EditorSchema | null
  byType: Partial<Record<ResourceType, TypeInfo>>
  /** Problems in the current diagram, from POST /review. */
  issues: Issue[]
  /** False when the last validation could not reach rubixd. */
  validated: boolean
  load: () => Promise<void>
  validate: (d: Diagram) => void
}

let timer: ReturnType<typeof setTimeout> | undefined
let seq = 0

export const useSchema = create<SchemaState>()((set) => ({
  schema: null,
  byType: {},
  issues: [],
  validated: false,

  load: async () => {
    try {
      const schema = await getSchema(await getBackend())
      set({ schema, byType: Object.fromEntries(schema.types.map((t) => [t.type, t])) })
    } catch {
      set({ schema: null, byType: {} })
    }
  },

  /** Debounced: typing in the inspector sends one request per pause, and late answers are dropped. */
  validate: (d) => {
    clearTimeout(timer)
    const mine = ++seq
    timer = setTimeout(async () => {
      try {
        // One request per pause gives the inspector its field messages and
        // the Review panel its findings.
        const { issues, findings, counts } = await reviewDiagram(await getBackend(), d)
        if (mine !== seq) return
        set({ issues, validated: true })
        useReview.getState().setReport(findings, counts)
      } catch {
        if (mine !== seq) return
        set({ issues: [], validated: false })
        useReview.getState().setReport(null)
      }
    }, 200)
  },
}))

/** Issues for one resource, keyed by field path ("" for ones with no field). */
export function issuesFor(issues: Issue[], resourceId: string): Map<string, string[]> {
  const m = new Map<string, string[]>()
  for (const i of issues) {
    if (i.resource !== resourceId) continue
    const k = i.field ?? ""
    m.set(k, [...(m.get(k) ?? []), i.message])
  }
  return m
}
