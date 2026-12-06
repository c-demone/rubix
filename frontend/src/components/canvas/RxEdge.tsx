import { BaseEdge, getBezierPath, type EdgeProps } from "@xyflow/react"

/**
 * A connection line: the usual curve and label, plus a wide invisible path
 * whose tooltip names the connection ("vm-web-1 reads from stwebassets
 * (443)"), since the line itself shows at most a port.
 */
export function RxEdge(props: EdgeProps) {
  const [path, labelX, labelY] = getBezierPath(props)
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
