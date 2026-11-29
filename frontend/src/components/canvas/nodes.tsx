import { Handle, NodeResizer, Position, type Node, type NodeProps } from "@xyflow/react"
import { useDeploy } from "../../state/deploy"
import { KIND_COLOR, type IconKind } from "./iconKinds"
import { ResourceIcon } from "./ResourceIcon"
import "./nodes.css"

export interface ResourceData extends Record<string, unknown> {
  kind: IconKind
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

/** A resource box. The service icon sits in the top-right corner. */
export function ResourceNode({ id, data, selected }: NodeProps<ResourceNodeType>) {
  const st = useNodeStatus(id)
  return (
    <div
      className={`rx-node ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""}`}
      style={{ ["--c" as string]: KIND_COLOR[data.kind] }}
    >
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
  return (
    <div
      className={`rx-container ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""}`}
      style={{ ["--c" as string]: KIND_COLOR[data.kind] }}
    >
      <NodeResizer isVisible={selected} minWidth={160} minHeight={100} />
      <div className="rx-container__label">
        <ResourceIcon kind={data.kind} size={22} />
        <span>{data.name}</span>
        {data.subtitle && <em>{data.subtitle}</em>}
      </div>
    </div>
  )
}
