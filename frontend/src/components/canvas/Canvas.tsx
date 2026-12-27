import { CategoryLegend } from "./CategoryLegend"
import { ConnectivityPanel, ConnectivityPath } from "./Connectivity"
import { AgentProposals } from "./AgentProposals"
import { Background, BackgroundVariant, ConnectionMode, Controls, ReactFlow, SelectionMode, useReactFlow, type Connection, type IsValidConnection, type OnConnectEnd } from "@xyflow/react"
import { useCallback, useMemo, type DragEvent, type ReactNode } from "react"
import { useSettings } from "../../state/settings"
import { containerAt, dropTarget, linkBetween } from "../../lib/ops"
import { useDiagram } from "../../state/diagram"
import { editBox } from "../../state/edit"
import { useSchema } from "../../state/schema"
import { useToolbox } from "../../state/toolbox"
import type { ResourceType } from "../../types/ir"
import { DRAG_MIME, placementHint } from "../../lib/toolbox"
import { edgeTypes, nodeTypes } from "./nodeTypes"
import { lineLabel } from "../../lib/lines"
import { accessLook, accessParticipants } from "../../lib/grants"
import type { MenuAt } from "./ContextMenu"
import { SelectionBar } from "./SelectionBar"

/** Room around the diagram when it's fitted: titles stand on a box's top edge and badges hang below its bottom one. Give units: React Flow 13 reads a plain number as pixels. */
export const FIT = { padding: { top: "52px", bottom: "44px", x: "44px" }, maxZoom: 1.5 } as const

/** The resource group under a point in the resource group view. */
const containerUnder = (nodes: ReturnType<typeof useDiagram.getState>["nodes"], at: { x: number; y: number }) =>
  nodes.find((n) => n.type === "container" && at.x >= n.position.x && at.y >= n.position.y &&
    at.x <= n.position.x + Number(n.style?.width ?? 0) && at.y <= n.position.y + Number(n.style?.height ?? 0))?.id

/**
 * The design canvas. On top of showing the diagram it handles:
 *  - drag from one box's handle to another to connect them; only connections
 *    the schema allows are accepted, in either direction
 *  - drops from the toolbox: the new box goes in the innermost container
 *    under the pointer that its type may sit in
 *  - right-click, double-click and line selection
 */
export function Canvas({ onMenu, onCloseMenu, children }: { onMenu: (m: MenuAt) => void; onCloseMenu: () => void; children?: ReactNode }) {
  const { nodes, edges, diagram, view, onNodesChange, onEdgesChange, select, connect, add, clearSelection } = useDiagram()
  const flow = useReactFlow()
  const grantLines = useSettings((s) => s.grantLines)
  const lineLabels = useSettings((s) => s.lineLabels)
  const selectedId = useDiagram((s) => {
    const sel = s.nodes.filter((n) => n.selected)
    return sel.length === 1 ? sel[0].id : null
  })
  // Role grant lines: the selected box's, every one, or none. The access view
  // shows every grant and hides every other line.
  const access = view === "access"
  const shown = useMemo(() => edges.map((e) => {
    if (access && !e.data?.grant) return e.hidden ? e : { ...e, hidden: true }
    if (e.data?.selectedOnly) {
      // Route lines: only for the selected subnet or firewall (the route table is a badge).
      const hidden = e.source !== selectedId && e.target !== selectedId
      return e.hidden === hidden ? e : { ...e, hidden }
    }
    if (!e.data?.grant && !e.data?.fixedLabel) {
      // Ports, the relationship's name, or nothing (Settings › Line labels).
      const label = lineLabel(lineLabels, String(e.data?.port ?? ""), String(e.data?.relationship ?? ""))
      return e.label === label ? e : { ...e, label }
    }
    if (!e.data?.grant) return e
    const hidden = !access && (grantLines === "off" || (grantLines === "selected" && e.source !== selectedId && e.target !== selectedId))
    return e.hidden === hidden ? e : { ...e, hidden }
  }), [edges, grantLines, selectedId, lineLabels, access])

  // Access view: boxes that hold or grant access as usual, containers as faint
  // outlines for context, everything else faded. The diagram isn't changed.
  const participants = useMemo(() => (access ? accessParticipants(edges.filter((e) => e.data?.grant), diagram) : null), [access, edges, diagram])
  // A selected endpoint outlines the subnet it sits in.
  const host = useMemo(() => {
    const n = selectedId ? nodes.find((x) => x.id === selectedId) : undefined
    return n?.type === "endpoint" ? n.parentId : undefined
  }, [nodes, selectedId])
  const shownNodes = useMemo(() => {
    const mark = (n: (typeof nodes)[number]) => {
      const has = !!n.className?.includes("is-pe-host")
      if ((n.id === host) === has) return n
      const className = n.id === host ? `${n.className ?? ""} is-pe-host`.trim() : n.className?.replace(/\bis-pe-host\b/, "").trim()
      return { ...n, className }
    }
    if (!participants) return host || nodes.some((n) => n.className?.includes("is-pe-host")) ? nodes.map(mark) : nodes
    return nodes.map((n) => {
      const look = accessLook(n.id, n.type === "container", participants)
      const className = [n.className?.replace(/\brx-access-\w+\b/g, "").trim(), look].filter(Boolean).join(" ")
      return n.className === className ? n : { ...n, className }
    })
  }, [nodes, participants, host])

  const valid: IsValidConnection = useCallback((c) => {
    const d = useDiagram.getState().diagram
    const schema = useSchema.getState().schema
    return !!d && !!schema && !!linkBetween(d, schema, c.source, c.target)
  }, [])

  const onConnect = useCallback((c: Connection) => {
    const d = useDiagram.getState().diagram
    const schema = useSchema.getState().schema
    const link = d && schema ? linkBetween(d, schema, c.source, c.target) : null
    if (link) connect(link.source, link.target, link.relationship)
  }, [connect])

  /**
   * Connections are made here rather than in React Flow's onConnect, which
   * only fires near a handle and snaps to the nearest one: a line released
   * inside a subnet, close to a VM's handle, went to the VM. The box under
   * the pointer wins (the innermost one: a VM over its subnet); a release
   * over empty canvas next to a handle still uses that handle's box.
   */
  const onConnectEnd: OnConnectEnd = useCallback((e, state) => {
    if (!state.fromNode) return
    const p = "changedTouches" in e ? e.changedTouches[0] : e
    const el = document.elementFromPoint(p.clientX, p.clientY)?.closest<HTMLElement>(".react-flow__node")
    // A container's body lets clicks through (so a drag there draws a
    // selection box): find the container under the pointer by its shape.
    const snap = el ? null : useDiagram.getState().snapshot()
    const under = snap ? containerAt(snap, flow.screenToFlowPosition({ x: p.clientX, y: p.clientY })) : undefined
    const to = el?.dataset.id ?? under ?? (state.isValid ? state.toNode?.id : undefined)
    if (to && to !== state.fromNode.id) onConnect({ source: state.fromNode.id, target: to, sourceHandle: null, targetHandle: null })
  }, [onConnect, flow])

  const onDragOver = (e: DragEvent) => {
    if (!e.dataTransfer.types.includes(DRAG_MIME)) return
    e.preventDefault()
    e.dataTransfer.dropEffect = "copy"
  }

  const onDrop = (e: DragEvent) => {
    const type = e.dataTransfer.getData(DRAG_MIME) as ResourceType
    const tb = useToolbox.getState()
    tb.setDragging(null)
    const schema = useSchema.getState().schema
    const info = schema?.types.find((t) => t.type === type)
    // The diagram with the canvas layout written in: right after a template
    // loads, positions and sizes exist only on the canvas.
    const current = useDiagram.getState().snapshot()
    if (!type || !current || !schema || !info) return
    e.preventDefault()
    const at = flow.screenToFlowPosition({ x: e.clientX, y: e.clientY })
    const parent = dropTarget(current, schema, type, at)
    if (view === "groups") {
      if (info.parents?.length) return tb.say(`${info.label} goes in a network. Add it in the Network view, then move it to a group here.`)
      return add(schema, type, containerUnder(nodes, at))
    }
    if (info.parents?.length && !parent) return tb.say(placementHint(info))
    add(schema, type, parent, at)
  }

  return (
    <ReactFlow nodes={shownNodes} edges={shown} nodeTypes={nodeTypes} edgeTypes={edgeTypes} onNodesChange={onNodesChange} onEdgesChange={onEdgesChange}
      key={`${diagram?.metadata.id} ${view === "groups"}`} fitView fitViewOptions={FIT} proOptions={{ hideAttribution: true }}
      nodesConnectable={view !== "groups"} connectionMode={ConnectionMode.Loose} isValidConnection={valid} onConnectEnd={onConnectEnd} connectionRadius={24} snapToGrid snapGrid={[11, 11]}
      // Drag on empty canvas draws a selection box (boxes fully inside it);
      // scroll or two fingers pan, pinch or ⌘/Ctrl+scroll zoom, Space+drag or
      // the middle button pan too. Shift, ⌘ or Ctrl+click adds to the selection.
      selectionOnDrag panOnDrag={[1]} panOnScroll zoomOnScroll={false} selectionMode={SelectionMode.Full}
      multiSelectionKeyCode={["Shift", "Meta", "Control"]} onPaneClick={clearSelection}
      onDragOver={onDragOver} onDrop={onDrop}
      onNodeDoubleClick={(_, n) => editBox(n.id)} deleteKeyCode={null}
      onNodeContextMenu={(e, n) => { e.preventDefault(); select(n.id); onMenu({ id: n.id, x: e.clientX, y: e.clientY }) }}
      onPaneContextMenu={(e) => e.preventDefault()} onMoveStart={onCloseMenu}>
      <Background variant={BackgroundVariant.Dots} gap={22} size={1} color="var(--glass-border-hi)" />
      <Controls showInteractive={false} fitViewOptions={FIT} />
      <CategoryLegend />
      <ConnectivityPath />
      <ConnectivityPanel />
      <AgentProposals />
      <SelectionBar />
      {participants && participants.size === 0 && (
        <div className="rx-access-empty" role="status">
          No one has access to anything in this diagram yet. Grant roles in a box's Access list, or connect a VM with
          an identity to storage (<i>reads from</i>).
        </div>
      )}
      {children}
    </ReactFlow>
  )
}
