import { useDiagram } from "./diagram"
import { useReview } from "./review"

/**
 * Opens a box for editing: selects it and shows the Inspector, switching away
 * from Review if it was open (they share the right-hand panel).
 */
export function editBox(id: string) {
  useDiagram.getState().select(id)
  useReview.getState().setOpen(false)
}
