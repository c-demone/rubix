import { Handle, NodeResizer, Position, useConnection, type Node, type NodeProps } from "@xyflow/react"
import { linkBetween } from "../../lib/ops"
import type { Attachment } from "../../lib/irConvert"
import { planWord } from "../../lib/runText"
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
  /** Tooltip for the identity badge; unset when the resource has no identity. */
  identity?: string
  /** NSG and route table attached to it, drawn as badges. */
  attached?: Attachment[]
}

/**
 * Badges for what's attached but not drawn: a shield for an NSG, a route
 * sign for a route table. Named on a subnet's header; icon only on a VM.
 * Clicking one opens it in the inspector.
 */
function AttachBadges({ items, named }: { items?: Attachment[]; named: boolean }) {
  const select = useDiagram((s) => s.select)
  if (!items?.length) return null
  return (
    <span className={"rx-attach" + (named ? " is-named" : "")}>
      {items.map((a) => (
        <button key={a.id} className={`rx-attach__b is-${a.kind}`} title={`${a.kind === "nsg" ? "Network security group" : "Route table"}: ${a.name}`}
          onClick={(e) => { e.stopPropagation(); select(a.id) }} onPointerDown={(e) => e.stopPropagation()}>
          <svg viewBox="0 0 24 24" aria-hidden>{a.kind === "nsg"
            ? <path d="M12 3l7 3v5c0 5-3 8.5-7 10-4-1.5-7-5-7-10V6z" />
            : <><path d="M12 3v18" /><path d="M12 6h6l2 2-2 2h-6M12 13H6l-2 2 2 2h6" /></>}</svg>
          {named && <span>{a.name}</span>}
        </button>
      ))}
    </span>
  )
}
export type ResourceNodeType = Node<ResourceData, "resource">
export type ContainerNodeType = Node<ResourceData, "container">

function useNodeStatus(id: string) {
  return useDeploy((s) => s.resources[id])
}

function statusText(s: ReturnType<typeof useNodeStatus>, fallback?: string) {
  if (!s) return fallback
  // A Plan changes nothing: its resources stay "pending" and say what would happen.
  if (useDeploy.getState().action === "plan") return planWord(s.action)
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
      {/* Badges for what's attached to the box sit in one row under its icon,
          the first centred on it and the rest lining up to its left. */}
      {(data.identity || data.attached) && (
        <span className="rx-node__badges">
          {data.identity && (
            <span className="rx-idbadge" title={data.identity} aria-label={data.identity}>
              <svg viewBox="0 0 24 24" aria-hidden><rect x="3" y="5" width="18" height="14" rx="2" /><circle cx="9" cy="11" r="2.2" /><path d="M5.5 16.5c.6-1.8 2-2.7 3.5-2.7s2.9.9 3.5 2.7M15 10h3M15 13h3" /></svg>
            </span>
          )}
          <AttachBadges items={data.attached} named={false} />
        </span>
      )}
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
  // While a line is drawn, light up the containers it can end on (an NSG's
  // line onto a subnet). Ones it can't stay as they are, not dimmed: they
  // hold the boxes it might be aimed at.
  const fit = useConnectFit(id)
  return (
    <div
      className={`rx-container ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""} ${dropOk ? "drop-ok" : ""} ${fit === "ok" ? "connect-ok" : ""}`}
      style={{ ["--c" as string]: KIND_COLOR[data.kind] }}
    >
      <NodeResizer isVisible={selected} minWidth={160} minHeight={100} />
      <ReviewMark id={id} />
      {/* Invisible anchors so lines to and from a container can be drawn.
          A line is ended by releasing it anywhere over the container. */}
      <Handle type="target" position={Position.Left} className="rx-container__anchor" isConnectable={false} />
      <Handle type="source" position={Position.Right} className="rx-container__anchor" isConnectable={false} />
      <div className="rx-container__label">
        <ResourceIcon kind={data.kind} size={22} />
        <span>{data.name}</span>
        {data.subtitle && <em>{data.subtitle}</em>}
        <AttachBadges items={data.attached} named />
      </div>
    </div>
  )
}
