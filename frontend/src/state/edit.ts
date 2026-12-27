import { useDiagram } from "./diagram"

/** Opens a box for editing: selects it and brings the Inspector to the front. */
export function editBox(id: string) {
  useDiagram.getState().select(id)
  useDiagram.getState().openInspector()
}
