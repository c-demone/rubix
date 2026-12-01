import { useState } from "react"
import { DOCK_MIN, useDeploy } from "../../state/deploy"

const KEY_STEP = 24

/**
 * Drag handle on the dock's top edge. Drag up to grow, down to shrink.
 * Keyboard: focus it, then Up/Down arrows. Double-click minimizes the dock.
 */
export function DockResizeHandle() {
  const height = useDeploy((s) => s.height)
  const setHeight = useDeploy((s) => s.setHeight)
  const setMinimized = useDeploy((s) => s.setMinimized)
  const [dragging, setDragging] = useState(false)

  const onPointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    e.preventDefault()
    const el = e.currentTarget
    el.setPointerCapture(e.pointerId)
    const startY = e.clientY
    const startH = height
    setDragging(true)

    const move = (ev: PointerEvent) => setHeight(startH + (startY - ev.clientY))
    const up = () => {
      setDragging(false)
      el.removeEventListener("pointermove", move)
      el.removeEventListener("pointerup", up)
      el.removeEventListener("pointercancel", up)
    }
    el.addEventListener("pointermove", move)
    el.addEventListener("pointerup", up)
    el.addEventListener("pointercancel", up)
  }

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === "ArrowUp") { e.preventDefault(); setHeight(height + KEY_STEP) }
    if (e.key === "ArrowDown") { e.preventDefault(); setHeight(height - KEY_STEP) }
  }

  return (
    <div
      className={`rx-dock-resize${dragging ? " is-dragging" : ""}`}
      role="separator"
      aria-orientation="horizontal"
      aria-label="Resize deploy dock"
      aria-valuenow={height}
      aria-valuemin={DOCK_MIN}
      tabIndex={0}
      onPointerDown={onPointerDown}
      onKeyDown={onKeyDown}
      onDoubleClick={() => setMinimized(true)}
    />
  )
}
