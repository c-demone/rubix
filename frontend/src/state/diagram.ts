import type { Edge, Node, OnEdgesChange, OnNodesChange } from "@xyflow/react"
import type { EditorSchema } from "../lib/api"
import { create } from "zustand"
import type { ResourceData } from "../components/canvas/nodes"
import { useRightPanel } from "./rightPanel"
import * as hist from "../lib/history"
import * as ops from "../lib/ops"
import { applyLayout, grantEdges, toFlow } from "../lib/irConvert"
import { GROUP, hasGroup } from "../lib/grants"
import { flattenGroups, setGroup } from "../lib/groups"
import { dropInGroup, toGroupFlow } from "../lib/groupView"
import type { Diagram, Relationship, Resource } from "../types/ir"
import { useSchema } from "./schema"
import { useToolbox } from "./toolbox"

/** What the canvas shows: networks (the default), resource groups, or who can reach what. */
export type CanvasView = "network" | "groups" | "access"

interface DiagramState {
  view: CanvasView
  setView: (v: CanvasView) => void
  /** Opens the resource group view with a group selected (a click on its badge). */
  showGroup: (id: string) => void
  /** Puts resources in a group; "" makes them follow their network. One undo step. */
  setGroup: (ids: string[], group: string) => void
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
  /**
   * Selects one box (or none). A resource that isn't a box (a custom role)
   * opens in the inspector instead. The inspector stays as it is: open, it
   * follows the selection; closed, it stays closed (a click only selects).
   */
  select: (id: string | null) => void
  /** Selects these boxes (⌘A, or after a selection box). */
  selectMany: (ids: string[]) => void
  /** Whether the inspector is open: a double-click, Enter or Edit opens it. */
  inspectorOpen: boolean
  openInspector: () => void
  /** Esc or ✕: closes the inspector, keeping the selection. */
  closeInspector: () => void
  /** A click on empty canvas: nothing selected, inspector closed. */
  clearSelection: () => void
  /** Deletes several boxes (and what's inside them) as one step. */
  removeMany: (ids: string[]) => void
  /** Copies several boxes (containers excluded) as one step and selects the copies. */
  duplicateMany: (ids: string[]) => void
  /** Moves several boxes into a container as one step. */
  moveManyTo: (ids: string[], parentId: string) => void
  /** Shrinks or grows a container to just fit what's in it. */
  fitContainer: (id: string) => void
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

/** Types that can't be put in a resource group, for menus. */
export const canGroup = (d: Diagram | null, id: string) => { const t = d?.resources.find((r) => r.id === id)?.type; return !!t && hasGroup(t) }

const nameOf = (d: Diagram | null, id: string) => d?.resources.find((r) => r.id === id)?.name || id

/**
 * Replaces the canvas with a diagram, keeping its saved layout. Nodes that
 * were selected stay selected, so the inspector stays open across edits.
 */
function show(d0: Diagram, prev: Node<ResourceData>[] = [], view: CanvasView = useDiagram.getState().view) {
  const d = flattenGroups(d0)
  const { nodes, edges } = view === "groups" ? groupFlow(d) : toFlow(d)
  const sel = new Set(prev.filter((n) => n.selected).map((n) => n.id))
  return { diagram: d, edges, nodes: sel.size ? nodes.map((n) => (sel.has(n.id) ? { ...n, selected: true } : n)) : nodes }
}

function groupFlow(d: Diagram): { nodes: Node<ResourceData>[]; edges: Edge[] } {
  const nodes = toGroupFlow(d)
  const at = new Map(nodes.map((n) => [n.id, n]))
  const xOf = (id: string) => { const n = at.get(id); return n ? n.position.x + (at.get(n.parentId ?? "")?.position.x ?? 0) : 0 }
  return { nodes, edges: grantEdges(d, xOf, new Set(at.keys())) }
}

export const useDiagram = create<DiagramState>((set, get) => ({
  diagram: null,
  nodes: [],
  edges: [],
  dirty: false,
  history: hist.empty(),
  dragStart: null,
  editing: null,
  inspectorOpen: false,
  view: "network",

  setView: (view) => {
    const d = get().snapshot() // the layout, before the boxes on screen change
    if (view === get().view) return
    set((s) => ({ view, ...(d ? show(d, s.nodes, view) : {}) }))
  },

  showGroup: (id) => {
    get().setView("groups")
    get().select(id)
  },

  setGroup: (ids, group) => {
    const d = get().diagram
    if (!d || !ids.length) return
    const what = ids.length > 1 ? `${ids.length} items` : nameOf(d, ids[0])
    get().edit(group ? `Put ${what} in ${nameOf(d, group)}` : `Put ${what} in its network's resource group`,
      (x) => ids.reduce((acc, id) => setGroup(acc, id, group), x))
  },

  load: (d) => set({ view: "network", ...show(d, [], "network"), dirty: false, history: hist.empty(), dragStart: null, editing: null, inspectorOpen: false }),

  onNodesChange: (changes) => {
    const moves = changes.toArray().filter((c) => c.type === "position")
    // First frame of a drag: remember where everything was.
    if (moves.some((c) => c.type === "position" && c.dragging) && !get().dragStart) {
      set({ dragStart: get().snapshot() })
    }
    set((s) => ({
      nodes: changes.applyTo(s.nodes),
      dirty: s.dirty || (moves.length > 0 && s.view !== "groups"),
      // Picking a box on the canvas closes an off-canvas resource.
      editing: changes.toArray().some((c) => c.type === "select" && c.selected) ? null : s.editing,
    }))
    // Drop: the drag becomes one undo step, unless nothing actually moved.
    const start = get().dragStart
    if (get().view === "groups") {
      if (!moves.some((c) => c.type === "position" && !c.dragging)) return
      const r = dropInGroup(get().diagram!, get().nodes, moves.map((c) => c.id))
      set({ dragStart: null })
      if (r.to) get().setGroup(r.changed, r.to)
      else set((s) => show(s.diagram!, s.nodes)) // back where it was
      return
    }
    if (start && moves.some((c) => c.type === "position" && c.dragging === false)) {
      let end = get().snapshot()!
      const moved = moves.map((c) => c.id)
      // Dropped on another container: move into it where it was dropped, or
      // put everything back if its type can't go there, and say why.
      const schema = useSchema.getState().schema
      if (schema) {
        const r = ops.dropMove(end, schema, moved)
        if ("error" in r) {
          set((s) => ({ ...show(start, s.nodes), dragStart: null }))
          useToolbox.getState().say(r.error)
          return
        }
        if (r.moves) {
          const label = moved.length > 1 ? `Move ${moved.length} items` : `Move ${nameOf(end, moved[0])} to ${nameOf(r.diagram, r.diagram.resources.find((x) => x.id === moved[0])?.container_id ?? "")}`
          set((s) => ({ ...show(r.diagram, s.nodes), dragStart: null, history: hist.record(s.history, label, start, r.diagram) }))
          return
        }
        end = r.diagram
      }
      const changed = moved.some((id) => {
        const a = start.resources.find((r) => r.id === id)?.canvas
        const b = end.resources.find((r) => r.id === id)?.canvas
        return a?.x !== b?.x || a?.y !== b?.y
      })
      const name = end.resources.find((r) => r.id === moved[0])?.name ?? moved[0]
      const label = moved.length > 1 ? `Move ${moved.length} items` : `Move ${name}`
      // Re-show: dropping near a container's edge may have grown it.
      set((s) => ({
        ...show(end, s.nodes),
        dragStart: null,
        history: changed ? hist.record(s.history, label, start, end) : s.history,
      }))
    }
  },

  onEdgesChange: (changes) => set((s) => ({ edges: changes.applyTo(s.edges) })),

  snapshot: () => {
    const { diagram, nodes, view } = get()
    // The group view's positions are its own: the diagram keeps the network's.
    if (view === "groups") return diagram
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
      const r = type === "network.bastion" ? ops.addBastion(d, schema, parentId, at) : ops.addResource(d, schema, type, parentId, at)
      id = r.id
      return r.diagram
    })
    // A resource group isn't on the network view: show it where it is.
    if (id && type === GROUP) get().setView("groups")
    if (id) { get().select(id); get().openInspector() }
  },

  select: (id) => {
    // An off-canvas resource (a custom role) only shows in the inspector, so bring it forward.
    if (id && !get().nodes.some((n) => n.id === id)) useRightPanel.getState().bring("inspector")
    set((s) => ({
      editing: id && !s.nodes.some((n) => n.id === id) ? id : null,
      inspectorOpen: id && !s.nodes.some((n) => n.id === id) ? true : s.inspectorOpen,
      nodes: s.nodes.map((n) => (n.selected === (n.id === id) ? n : { ...n, selected: n.id === id })),
      edges: s.edges.some((e) => e.selected) ? s.edges.map((e) => ({ ...e, selected: false })) : s.edges,
    }))
  },

  selectMany: (ids) => set((s) => {
    const want = new Set(ids)
    return {
      editing: null,
      nodes: s.nodes.map((n) => (n.selected === want.has(n.id) ? n : { ...n, selected: want.has(n.id) })),
      edges: s.edges.some((e) => e.selected) ? s.edges.map((e) => ({ ...e, selected: false })) : s.edges,
    }
  }),

  openInspector: () => { useRightPanel.getState().bring("inspector"); set({ inspectorOpen: true }) },
  closeInspector: () => set({ inspectorOpen: false, editing: null }),
  clearSelection: () => { get().select(null); set({ inspectorOpen: false }) },

  removeMany: (ids) => {
    const d = get().diagram
    if (!d || !ids.length) return
    if (ids.length === 1) return get().remove(ids[0])
    get().edit(`Delete ${ids.length} items`, (x) => ids.reduce((acc, id) => (acc.resources.some((r) => r.id === id) ? ops.remove(acc, id) : acc), x))
  },

  duplicateMany: (ids) => {
    const byType = useSchema.getState().byType
    const boxes = ids.filter((id) => { const t = get().diagram?.resources.find((r) => r.id === id)?.type; return t && !byType[t]?.container })
    if (!boxes.length) return
    const copies: string[] = []
    get().edit(boxes.length > 1 ? `Duplicate ${boxes.length} items` : `Duplicate ${nameOf(get().diagram, boxes[0])}`, (d) =>
      boxes.reduce((acc, id) => { const r = ops.duplicate(acc, id); copies.push(r.id); return r.diagram }, d))
    get().selectMany(copies)
  },

  moveManyTo: (ids, parentId) => {
    const d = get().diagram
    get().edit(`Move ${ids.length} items to ${nameOf(d, parentId)}`, (x) => ids.reduce((acc, id) => ops.moveTo(acc, id, parentId), x))
  },

  fitContainer: (id) => {
    get().edit(`Fit ${nameOf(get().diagram, id)} to contents`, (d) => ops.fitToContents(d, id))
  },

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
