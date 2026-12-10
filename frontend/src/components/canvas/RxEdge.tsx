import { BaseEdge, getBezierPath, Position, useInternalNode, type EdgeProps, type InternalNode } from "@xyflow/react"
import { floatingEnds, type Rect, type Side } from "../../lib/floating"

const POS: Record<Side, Position> = { top: Position.Top, right: Position.Right, bottom: Position.Bottom, left: Position.Left }

function rect(n: InternalNode): Rect {
  const p = n.internals.positionAbsolute
  return { x: p.x, y: p.y, w: n.measured.width ?? n.width ?? 0, h: n.measured.height ?? n.height ?? 0 }
}

/**
 * A connection line: the usual curve and label, plus a wide invisible path
 * whose tooltip names the connection ("vm-web-1 reads from stwebassets
 * (443)"), since the line itself shows at most a port. The line floats: it
 * leaves each box from the side facing the other end.
 */
export function RxEdge(props: EdgeProps) {
  const from = useInternalNode(props.source)
  const to = useInternalNode(props.target)
  let ends = { sourceX: props.sourceX, sourceY: props.sourceY, sourcePosition: props.sourcePosition, targetX: props.targetX, targetY: props.targetY, targetPosition: props.targetPosition }
  if (from && to) {
    const { s, t } = floatingEnds(rect(from), rect(to))
    ends = { sourceX: s.x, sourceY: s.y, sourcePosition: POS[s.side], targetX: t.x, targetY: t.y, targetPosition: POS[t.side] }
  }
  const [path, labelX, labelY] = getBezierPath(ends)
  const title = typeof props.data?.title === "string" ? props.data.title : undefined
  return (
    <>
      <BaseEdge id={props.id} path={path} markerEnd={props.markerEnd} markerStart={props.markerStart} style={props.style}
        label={props.label} labelX={labelX} labelY={labelY} labelBgPadding={[4, 2]} labelBgBorderRadius={3} interactionWidth={0} />
      <path d={path} fill="none" stroke="transparent" strokeWidth={14} className="react-flow__edge-interaction">
        {title && <title>{title}</title>}
      </path>
    </>
  )
}
