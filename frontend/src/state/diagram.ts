import type { Edge, Node, OnEdgesChange, OnNodesChange } from "@xyflow/react"
import type { EditorSchema } from "../lib/api"
import { create } from "zustand"
import type { ResourceData } from "../components/canvas/nodes"
import * as hist from "../lib/history"
import * as ops from "../lib/ops"
import { applyLayout, toFlow } from "../lib/irConvert"
import type { Diagram, Relationship, Resource } from "../types/ir"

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
  /** Only selection reaches here: lines are added and removed through edit(). */
  onEdgesChange: OnEdgesChange
  /** The diagram with current canvas positions and sizes written back in. */
  snapshot: () => Diagram | null
  /**
   * The only way to change the diagram. `fn` gets a copy that includes the
   * current layout and returns the new diagram; the change becomes one undo
   * step. Pass `group` (e.g. "name:vm1") to merge rapid edits like typing.
   */
  edit: (label: string, fn: (d: Diagram) => Diagram, group?: string) => void
  /** edit() for one resource. */
  editResource: (id: string, label: string, fn: (r: Resource) => Resource, group?: string) => void
  /** Removes a drawn connection (edge) by id. */
  removeEdge: (id: string) => void
  /** Selects one box (or none). A resource that isn't a box (a custom role) opens in the inspector instead. */
  select: (id: string | null) => void
  /** The off-canvas resource open in the inspector (a custom role), if any. */
  editing: string | null
  /** Copies a box next to itself and selects the copy. */
  duplicate: (id: string) => void
  /** Deletes a box, everything inside it and its connections. */
  remove: (id: string) => void
  connect: (source: string, target: string, relationship: Relationship) => void
  /** Moves a box into another resource group, VNet or subnet. */
  moveTo: (id: string, parentId: string) => void
  /** Adds a new resource from the schema's defaults and selects it. */
  add: (schema: EditorSchema, type: Resource["type"], parentId?: string, at?: { x: number; y: number }) => void
  undo: () => void
  redo: () => void
}

const nameOf = (d: Diagram | null, id: string) => d?.resources.find((r) => r.id === id)?.name || id

/**
 * Replaces the canvas with a diagram, keeping its saved layout. Nodes that
 * were selected stay selected, so the inspector stays open across edits.
 */
function show(d: Diagram, prev: Node<ResourceData>[] = []) {
  const { nodes, edges } = toFlow(d)
  const sel = new Set(prev.filter((n) => n.selected).map((n) => n.id))
  return { diagram: d, edges, nodes: sel.size ? nodes.map((n) => (sel.has(n.id) ? { ...n, selected: true } : n)) : nodes }
}

export const useDiagram = create<DiagramState>((set, get) => ({
  diagram: null,
  nodes: [],
  edges: [],
  dirty: false,
  history: hist.empty(),
  dragStart: null,
  editing: null,

  load: (d) => set({ ...show(d), dirty: false, history: hist.empty(), dragStart: null, editing: null }),

  onNodesChange: (changes) => {
    const moves = changes.toArray().filter((c) => c.type === "position")
    // First frame of a drag: remember where everything was.
    if (moves.some((c) => c.type === "position" && c.dragging) && !get().dragStart) {
      set({ dragStart: get().snapshot() })
    }
    set((s) => ({
      nodes: changes.applyTo(s.nodes),
      dirty: s.dirty || moves.length > 0,
      // Picking a box on the canvas closes an off-canvas resource.
      editing: changes.toArray().some((c) => c.type === "select" && c.selected) ? null : s.editing,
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

  onEdgesChange: (changes) => set((s) => ({ edges: changes.applyTo(s.edges) })),

  snapshot: () => {
    const { diagram, nodes } = get()
    return diagram ? applyLayout(diagram, nodes) : null
  },

  edit: (label, fn, group) => {
    const before = get().snapshot()
    if (!before) return
    const after = fn(structuredClone(before))
    set((s) => ({ ...show(after, s.nodes), dirty: true, history: hist.record(s.history, label, before, after, group) }))
  },

  editResource: (id, label, fn, group) =>
    get().edit(label, (d) => ({ ...d, resources: d.resources.map((r) => (r.id === id ? fn(r) : r)) }), group),

  removeEdge: (id) => {
    const d = get().diagram
    const e = d?.edges.find((x) => x.id === id)
    if (!d || !e) return
    const name = (rid: string) => d.resources.find((r) => r.id === rid)?.name ?? rid
    get().edit(`Remove ${name(e.source)} ${e.relationship.replace("_", " ")} ${name(e.target)}`,
      (x) => ({ ...x, edges: x.edges.filter((y) => y.id !== id) }))
  },

  duplicate: (id) => {
    const name = nameOf(get().diagram, id)
    let copy = ""
    get().edit(`Duplicate ${name}`, (d) => {
      const r = ops.duplicate(d, id)
      copy = r.id
      return r.diagram
    })
    if (copy) get().select(copy)
  },

  remove: (id) => {
    const d = get().diagram
    if (!d) return
    const inside = ops.descendants(d, id).length
    get().edit(`Delete ${nameOf(d, id)}${inside ? ` and ${inside} inside` : ""}`, (x) => ops.remove(x, id))
  },

  connect: (source, target, relationship) => {
    const d = get().diagram
    get().edit(`Connect ${nameOf(d, source)} to ${nameOf(d, target)}`, (x) => ops.connect(x, source, target, relationship))
  },

  moveTo: (id, parentId) => {
    const d = get().diagram
    get().edit(`Move ${nameOf(d, id)} to ${nameOf(d, parentId)}`, (x) => ops.moveTo(x, id, parentId))
  },

  add: (schema, type, parentId, at) => {
    const label = schema.types.find((t) => t.type === type)?.label.toLowerCase() ?? type
    let id = ""
    get().edit(`Add ${label}`, (d) => {
      const r = ops.addResource(d, schema, type, parentId, at)
      id = r.id
      return r.diagram
    })
    if (id) get().select(id)
  },

  select: (id) => set((s) => ({
    editing: id && !s.nodes.some((n) => n.id === id) ? id : null,
    nodes: s.nodes.map((n) => (n.selected === (n.id === id) ? n : { ...n, selected: n.id === id })),
    edges: s.edges.some((e) => e.selected) ? s.edges.map((e) => ({ ...e, selected: false })) : s.edges,
  })),

  undo: () => {
    const r = hist.undo(get().history)
    if (r) set((s) => ({ ...show(r.state, s.nodes), history: r.history, dirty: true, dragStart: null }))
  },

  redo: () => {
    const r = hist.redo(get().history)
    if (r) set((s) => ({ ...show(r.state, s.nodes), history: r.history, dirty: true, dragStart: null }))
  },
}))

/** The one selected resource, if exactly one box is selected, else the off-canvas one being edited. */
export const useSelectedResource = () =>
  useDiagram((s) => {
    const sel = s.nodes.filter((n) => n.selected)
    if (sel.length === 1) return s.diagram?.resources.find((r) => r.id === sel[0].id)
    return s.editing && !sel.length ? s.diagram?.resources.find((r) => r.id === s.editing) : undefined
  })

/** Labels for the Undo/Redo buttons and menu items; undefined when unavailable. */
export const useUndoLabels = () => ({
  undo: useDiagram((s) => s.history.past.at(-1)?.label),
  redo: useDiagram((s) => s.history.future[0]?.label),
})
