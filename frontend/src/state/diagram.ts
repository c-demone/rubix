import type { Edge, Node, OnNodesChange } from "@xyflow/react"
import { create } from "zustand"
import type { ResourceData } from "../components/canvas/nodes"
import { applyLayout, toFlow } from "../lib/irConvert"
import type { Diagram } from "../types/ir"

interface DiagramState {
  /** The diagram as loaded or last edited. Layout lives in `nodes` until snapshot(). */
  diagram: Diagram | null
  nodes: Node<ResourceData>[]
  edges: Edge[]
  dirty: boolean

  load: (d: Diagram) => void
  onNodesChange: OnNodesChange<Node<ResourceData>>
  /** The diagram with current canvas positions and sizes written back in. */
  snapshot: () => Diagram | null
}

export const useDiagram = create<DiagramState>((set, get) => ({
  diagram: null,
  nodes: [],
  edges: [],
  dirty: false,

  load: (d) => {
    const { nodes, edges } = toFlow(d)
    set({ diagram: d, nodes, edges, dirty: false })
  },

  onNodesChange: (changes) =>
    set((s) => ({
      nodes: changes.applyTo(s.nodes),
      dirty: s.dirty || changes.toArray().some((c) => c.type === "position" || c.type === "dimensions"),
    })),

  snapshot: () => {
    const { diagram, nodes } = get()
    return diagram ? applyLayout(diagram, nodes) : null
  },
}))
