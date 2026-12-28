import { Handle, NodeResizer, Position, useConnection, type Node, type NodeProps } from "@xyflow/react"
import { linkBetween } from "../../lib/ops"
import type { Attachment } from "../../lib/irConvert"
import type { GroupBadge as Group } from "../../lib/groups"
import { GroupBadge } from "./GroupBadge"
import { BadgeGlyph, BadgeTray } from "./BadgeTray"
import { boxBadges } from "../../lib/badges"
import { useHeaderFit } from "./useHeaderFit"
import { planWord } from "../../lib/runText"
import { useDeploy } from "../../state/deploy"
import { useDiagram } from "../../state/diagram"
import { useSchema } from "../../state/schema"
import { useToolbox } from "../../state/toolbox"
import { useSettings } from "../../state/settings"
import type { ResourceType } from "../../types/ir"
import { boxColour, type IconKind } from "./iconKinds"
import { ResourceIcon } from "./ResourceIcon"
import { ReviewMark } from "../review/ReviewMark"
import type { MouseEvent } from "react"
import "./nodes.css"

export interface ResourceData extends Record<string, unknown> {
  kind: IconKind
  /** IR resource type, for drop and connect checks. */
  type: ResourceType
  name: string
  subtitle?: string
  /** Tooltip for the identity badge; unset when the resource has no identity. */
  identity?: string
  /** The managed identity the identity badge opens, if it uses one. */
  identityId?: string
  /** NSG and route table attached to it, drawn as badges. */
  attached?: Attachment[]
  /** Private endpoints to it (storage, key vaults): the Private badge. */
  private?: { note: string; open: string }
  /** Its resource group, when the box around it doesn't already say so. */
  group?: Group
  /** The address of the firewall in a hub someone else owns. */
  firewall?: string
  /** Drawn in the resource group view, where boxes can be moved between groups but not connected or resized. */
  grouped?: boolean
  /** In that view, a group's own colour. */
  tone?: number
}

/**
 * Badges for what's attached but not drawn: a shield for an NSG, a route
 * sign for a route table. Named on a subnet's header; icon only on a VM.
 * Clicking one opens it in the inspector.
 */
function AttachBadges({ items }: { items?: Attachment[] }) {
  const select = useDiagram((s) => s.select)
  if (!items?.length) return null
  return (
    <span className="rx-attach">
      {items.map((a) => (
        <button key={a.id} className={`rx-attach__b is-${a.kind}`} title={`${a.kind === "nsg" ? "Network security group" : "Route table"}: ${a.name}`}
          onClick={(e) => { e.stopPropagation(); select(a.id) }} onPointerDown={(e) => e.stopPropagation()}>
          <BadgeGlyph kind={a.kind} />
          <span>{a.name}</span>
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

const SIDES: [string, Position][] = [["t", Position.Top], ["r", Position.Right], ["b", Position.Bottom], ["l", Position.Left]]

/** A resource box. The service icon sits in the top-right corner. */
export function ResourceNode({ id, data, selected }: NodeProps<ResourceNodeType>) {
  const st = useNodeStatus(id)
  const fit = useConnectFit(id)
  const badges = boxBadges(data.attached, data.identity ? { note: data.identity, open: data.identityId } : undefined, data.private)
  const tint = useSettings((s) => s.categoryColours)
  return (
    <div
      className={`rx-node ${tint ? "tint" : ""} ${badges.length ? "has-tray" : ""} ${data.kind === "xvnet" ? "is-existing" : ""} ${data.firewall ? "has-fw" : ""} ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""} ${fit ? `connect-${fit}` : ""}`}
      style={{ ["--c" as string]: boxColour(data.kind, tint) }}
    >
      <ReviewMark id={id} />
      {/* The badge tray: what's attached to the box (its own NSG, its identity), under its icon. */}
      <BadgeTray badges={badges} />
      {/* Lines start from anywhere on the box's edge: a thin strip on each
          side. The target anchor is hidden; lines end by releasing over a box. */}
      <Handle type="target" position={Position.Left} className="rx-anchor" isConnectable={false} />
      {!data.grouped && SIDES.map(([side, pos]) => <Handle key={side} id={side} type="source" position={pos} className={`rx-ring rx-ring--${side}`} />)}
      <div className="rx-node__text">
        <b>{data.name}</b>
        <small>{statusText(st, data.subtitle)}</small>
      </div>
      <span className="rx-node__icon"><ResourceIcon kind={data.kind} /></span>
      {data.firewall && <div className="rx-node__fw" title={/^\d/.test(data.firewall) ? `The hub's firewall, at ${data.firewall}` : "The hub sends its networks' internet traffic through its firewall"}><ResourceIcon kind="afw" size={18} /> Firewall <em>{data.firewall}</em></div>}
      <GroupBadge group={data.group} />
    </div>
  )
}

export type EndpointNodeType = Node<ResourceData, "endpoint">

/**
 * A private endpoint: a small icon in its subnet, no label (its name, what
 * it reaches and its DNS zone show on hover). The service it reaches wears
 * the Private badge; selecting either draws a dashed line between them.
 */
export function EndpointNode({ id, data, selected }: NodeProps<EndpointNodeType>) {
  const st = useNodeStatus(id)
  return (
    <div className={`rx-pe ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""}`} title={data.subtitle} aria-label={data.name}>
      <ReviewMark id={id} />
      <Handle type="target" position={Position.Left} className="rx-anchor" isConnectable={false} />
      <Handle type="source" position={Position.Right} className="rx-anchor" />
      <ResourceIcon kind={data.kind} />
    </div>
  )
}

/** VNet and subnet; resource groups in their own view. The icon sits in the top-left of the label. */
export function ContainerNode({ id, data, selected, width }: NodeProps<ContainerNodeType>) {
  const st = useNodeStatus(id)
  // While a toolbox item is dragged, light up the containers it may go in.
  const dropOk = useToolbox((s) => !!s.dragging && !!useSchema.getState().byType[s.dragging]?.parents?.includes(data.type))
  // While a line is drawn, light up the containers it can end on (an NSG's
  // line onto a subnet). Ones it can't stay as they are, not dimmed: they
  // hold the boxes it might be aimed at.
  const fit = useConnectFit(id)
  const fitContainer = useDiagram((s) => s.fitContainer)
  const tint = useSettings((s) => s.categoryColours)
  const label = useHeaderFit(width, [data.name, data.subtitle, selected, data.group?.name, ...(data.attached ?? []).map((a) => a.name)].join("|"))
  const onDoubleClick = (e: MouseEvent) => {
    if (!(e.target as Element).closest(".react-flow__resize-control")) return
    e.stopPropagation()
    fitContainer(id)
  }
  return (
    <div onDoubleClickCapture={onDoubleClick}
      className={`rx-container ${selected ? "is-selected" : ""} ${st ? `is-${st.status}` : ""} ${dropOk ? "drop-ok" : ""} ${fit === "ok" ? "connect-ok" : ""} ${data.tone === undefined ? "" : `rx-tone-${data.tone}`}`}
      style={{ ["--c" as string]: data.tone === undefined ? boxColour(data.kind, tint) : "var(--g)" }}
    >
      {/* Always there, shown on hover: wide grab strips on every edge and corner.
          Double-clicking an edge fits the container to what's in it. */}
      {!data.grouped && <NodeResizer isVisible minWidth={160} minHeight={100} lineClassName="rx-resize-line" handleClassName="rx-resize-corner" />}
      <ReviewMark id={id} />
      {/* Invisible anchors so lines to and from a container can be drawn.
          A line is ended by releasing it anywhere over the container. */}
      <Handle type="target" position={Position.Left} className="rx-container__anchor" isConnectable={false} />
      <div className="rx-container__label" ref={label} title={[data.name, data.subtitle].filter(Boolean).join(" ")}>
        <ResourceIcon kind={data.kind} size={22} />
        <span className="rx-container__name">{data.name}</span>
        {data.subtitle && <em>{data.subtitle}</em>}
        <AttachBadges items={data.attached} />
        <GroupBadge group={data.group} />
        {selected && !data.grouped && <button className="rx-container__fit nodrag" title="Fit to contents" onClick={() => fitContainer(id)}>⤡</button>}
        {/* Drag from the dot at the end of the title to draw a line from the container. */}
        {!data.grouped && <Handle type="source" position={Position.Right} className="rx-container__connect" />}
      </div>
    </div>
  )
}
