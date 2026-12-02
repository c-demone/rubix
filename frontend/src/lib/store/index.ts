import { browserStore } from "./browser"
import { electronStore } from "./electron"
import type { DiagramStore } from "./types"

export type * from "./types"

let store: DiagramStore | undefined

/** The DiagramStore for where Rubix is running: desktop app or plain browser. */
export function getStore(): DiagramStore {
  store ??= window.rubix?.files ? electronStore() : browserStore()
  return store
}

/** True inside the desktop app, where the native menu owns File and Edit shortcuts. */
export const hasNativeMenu = () => !!window.rubix?.onMenu
