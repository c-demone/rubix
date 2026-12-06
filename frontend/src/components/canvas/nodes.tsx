import { Handle, NodeResizer, Position, useConnection, type Node, type NodeProps } from "@xyflow/react"
import { grants, grantsOf } from "../../lib/grants"
import { linkBetween } from "../../lib/ops"
import { useSettings } from "../../state/settings"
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

/**
 * How many role grants a box takes part in, as a small badge, while the
 * canvas shows only the selected box's grant lines. Grants with the selected
 * box are drawn, so they aren't counted; hidden when none are left.
 */
function GrantBadge({ id, selected }: { id: string; selected?: boolean }) {
  const mode = useSettings((s) => s.grantLines)
  const n = useDiagram((s) => {
    if (!s.diagram) return 0
    const sel = s.nodes.filter((x) => x.selected)
    const shown = sel.length === 1 ? sel[0].id : null
    return grantsOf(grants(s.diagram), id).filter((g) => g.principal !== shown && g.scope !== shown).length
  })
  if (mode !== "selected" || selected || !n) return null
  return <span className="rx-grantbadge" title={`${n} role grant${n === 1 ? "" : "s"}: select it to see them`}>{n}</span>
}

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
      <GrantBadge id={id} selected={selected} />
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
      <GrantBadge id={id} selected={selected} />
      {/* Invisible anchors so lines to and from a container can be drawn.
          A line is ended by releasing it anywhere over the container. */}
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
