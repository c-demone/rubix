import type { Edge, Node, OnNodesChange } from "@xyflow/react"
import { create } from "zustand"
import type { ResourceData } from "../components/canvas/nodes"
import * as hist from "../lib/history"
import { applyLayout, toFlow } from "../lib/irConvert"
import type { Diagram } from "../types/ir"

interface DiagramState {
  /** The diagram as loaded or last edited. Layout lives in `nodes` until snapshot(). */
  diagram: Diagram | null
  nodes: Node<ResourceData>[]
  edges: Edge[]
  dirty: boolean
  /** Undo/redo stack of whole-diagram snapshots (layout included). */
  history: hist.History<Diagram>
  /** Snapshot taken when a drag starts, so the whole drag is one undo step. */
  dragStart: Diagram | null

  load: (d: Diagram) => void
  onNodesChange: OnNodesChange<Node<ResourceData>>
  /** The diagram with current canvas positions and sizes written back in. */
  snapshot: () => Diagram | null
  /**
   * The only way to change the diagram. `fn` gets a copy that includes the
   * current layout and returns the new diagram; the change becomes one undo
   * step. Pass `group` (e.g. "name:vm1") to merge rapid edits like typing.
   */
  edit: (label: string, fn: (d: Diagram) => Diagram, group?: string) => void
  undo: () => void
  redo: () => void
}

/** Replaces the canvas with a diagram, keeping its saved layout. */
const show = (d: Diagram) => ({ diagram: d, ...toFlow(d) })

export const useDiagram = create<DiagramState>((set, get) => ({
  diagram: null,
  nodes: [],
  edges: [],
  dirty: false,
  history: hist.empty(),
  dragStart: null,

  load: (d) => set({ ...show(d), dirty: false, history: hist.empty(), dragStart: null }),

  onNodesChange: (changes) => {
    const moves = changes.toArray().filter((c) => c.type === "position")
    // First frame of a drag: remember where everything was.
    if (moves.some((c) => c.type === "position" && c.dragging) && !get().dragStart) {
      set({ dragStart: get().snapshot() })
    }
    set((s) => ({
      nodes: changes.applyTo(s.nodes),
      dirty: s.dirty || moves.length > 0,
    }))
    // Drop: the drag becomes one undo step, unless nothing actually moved.
    const start = get().dragStart
    if (start && moves.some((c) => c.type === "position" && c.dragging === false)) {
      const end = get().snapshot()!
      const moved = moves.map((c) => c.id)
      const changed = moved.some((id) => {
        const a = start.resources.find((r) => r.id === id)?.canvas
        const b = end.resources.find((r) => r.id === id)?.canvas
        return a?.x !== b?.x || a?.y !== b?.y
      })
      const name = end.resources.find((r) => r.id === moved[0])?.name ?? moved[0]
      const label = moved.length > 1 ? `Move ${moved.length} items` : `Move ${name}`
      set((s) => ({
        dragStart: null,
        history: changed ? hist.record(s.history, label, start, end) : s.history,
        diagram: end,
      }))
    }
  },

  snapshot: () => {
    const { diagram, nodes } = get()
    return diagram ? applyLayout(diagram, nodes) : null
  },

  edit: (label, fn, group) => {
    const before = get().snapshot()
    if (!before) return
    const after = fn(structuredClone(before))
    set((s) => ({ ...show(after), dirty: true, history: hist.record(s.history, label, before, after, group) }))
  },

  undo: () => {
    const r = hist.undo(get().history)
    if (r) set({ ...show(r.state), history: r.history, dirty: true, dragStart: null })
  },

  redo: () => {
    const r = hist.redo(get().history)
    if (r) set({ ...show(r.state), history: r.history, dirty: true, dragStart: null })
  },
}))

/** Labels for the Undo/Redo buttons and menu items; undefined when unavailable. */
export const useUndoLabels = () => ({
  undo: useDiagram((s) => s.history.past.at(-1)?.label),
  redo: useDiagram((s) => s.history.future[0]?.label),
})
