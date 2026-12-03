import { Handle, NodeResizer, Position, useConnection, type Node, type NodeProps } from "@xyflow/react"
import { linkBetween } from "../../lib/ops"
import { useDeploy } from "../../state/deploy"
import { useDiagram } from "../../state/diagram"
import { useSchema } from "../../state/schema"
import { useToolbox } from "../../state/toolbox"
import type { ResourceType } from "../../types/ir"
import { KIND_COLOR, type IconKind } from "./iconKinds"
import { ResourceIcon } from "./ResourceIcon"
import { ReviewMark } from "../review/ReviewMark"
import "./nodes.css"

export interface ResourceData extends Record<string, unknown> {
  kind: IconKind
  /** IR resource type, for drop and connect checks. */
  type: ResourceType
  name: string
  subtitle?: string
}
export type ResourceNodeType = Node<ResourceData, "resource">
export type ContainerNodeType = Node<ResourceData, "container">

function useNodeStatus(id: string) {
  return useDeploy((s) => s.resources[id])
}

function statusText(s: ReturnType<typeof useNodeStatus>, fallback?: string) {
  if (!s) return fallback
  switch (s.status) {
    case "pending": return `queued · ${s.action ?? ""}`
    case "running": return `${s.action === "delete" ? "destroying" : "creating"}… ${formatSecs(s.elapsed)}`
    case "done": return `✓ ${s.action === "delete" ? "destroyed" : "created"} ${Math.round(s.elapsed)}s`
    case "failed": return "✕ failed"
  }
}

const formatSecs = (n: number) => `${Math.floor(n / 60)}:${String(Math.floor(n % 60)).padStart(2, "0")}`

/**
 * While a line is being dragged from another box: "ok" when this box can be
 * connected to it, "no" when it can't, undefined otherwise.
 */
function useConnectFit(id: string): "ok" | "no" | undefined {
  const from = useConnection((c) => (c.inProgress ? c.fromNode.id : null))
  return useDiagram((s) => {
    const schema = useSchema.getState().schema
    if (!from || from === id || !s.diagram || !schema) return undefined
    return linkBetween(s.diagram, schema, from, id) ? "ok" : "no"
  })
}

/** A resource box. The service icon sits in the top-right corner. */
export function ResourceNode({ id, data, selected }: NodeProps<ResourceNodeType>) {
  const st = useNodeStatus(id)
  const fit = useConnectFit(id)
  return (
    <div
      className={`rx-node ${data.kind === "xvnet" ? "is-existing" : ""} ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""} ${fit ? `connect-${fit}` : ""}`}
      style={{ ["--c" as string]: KIND_COLOR[data.kind] }}
    >
      <ReviewMark id={id} />
      <Handle type="target" position={Position.Left} />
      <div className="rx-node__text">
        <b>{data.name}</b>
        <small>{statusText(st, data.subtitle)}</small>
      </div>
      <span className="rx-node__icon"><ResourceIcon kind={data.kind} /></span>
      <Handle type="source" position={Position.Right} />
    </div>
  )
}

/** Resource group, VNet and subnet. The icon sits in the top-left of the label. */
export function ContainerNode({ id, data, selected }: NodeProps<ContainerNodeType>) {
  const st = useNodeStatus(id)
  // While a toolbox item is dragged, light up the containers it may go in.
  const dropOk = useToolbox((s) => !!s.dragging && !!useSchema.getState().byType[s.dragging]?.parents?.includes(data.type))
  return (
    <div
      className={`rx-container ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""} ${dropOk ? "drop-ok" : ""}`}
      style={{ ["--c" as string]: KIND_COLOR[data.kind] }}
    >
      <NodeResizer isVisible={selected} minWidth={160} minHeight={100} />
      <ReviewMark id={id} />
      {/* Invisible anchors so lines from a container (a subnet protected by an
          NSG) can be drawn; connections are made with right-click › Connect to. */}
      <Handle type="target" position={Position.Left} className="rx-container__anchor" isConnectable={false} />
      <Handle type="source" position={Position.Right} className="rx-container__anchor" isConnectable={false} />
      <div className="rx-container__label">
        <ResourceIcon kind={data.kind} size={22} />
        <span>{data.name}</span>
        {data.subtitle && <em>{data.subtitle}</em>}
      </div>
    </div>
  )
}
