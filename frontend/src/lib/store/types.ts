import type { Diagram } from "../../types/ir"

/**
 * Where diagrams, recent files, recovery copies and user templates live.
 *
 * The UI only talks to this interface. The desktop app implements it in the
 * Electron main process (local files, native dialogs); a plain browser uses a
 * fallback (downloads, a file picker, localStorage); Rubix Server (v3) will
 * implement it over the API. Nothing else in the frontend reads or writes
 * files, so changing where diagrams live never touches the editor.
 */
export interface DiagramStore {
  /** "desktop" | "browser" | later "server"; for messages only. */
  readonly kind: string

  /** Asks the user for a file to open. Null when they cancel. */
  open(): Promise<Opened | null>
  /** Opens a file from the recent list. */
  openRecent(ref: string): Promise<Opened>
  /** Writes to a file opened or saved earlier. */
  save(ref: string, text: string): Promise<DocRef>
  /** Asks where to save. Null when they cancel. */
  saveAs(text: string, suggestedName: string): Promise<DocRef | null>

  recent(): Promise<DocRef[]>
  forgetRecent(ref: string): Promise<void>

  /** The crash-recovery copy of unsaved work (one per app). */
  writeRecovery(r: Recovery): Promise<void>
  readRecovery(): Promise<Recovery | null>
  clearRecovery(): Promise<void>

  templates(): Promise<UserTemplate[]>
  readTemplate(id: string): Promise<string>
  saveTemplate(meta: TemplateMeta, text: string): Promise<UserTemplate>
  updateTemplate(id: string, meta: TemplateMeta): Promise<UserTemplate>
  deleteTemplate(id: string): Promise<void>
  /** Saves a template as a file someone else can import. Null when cancelled. */
  exportTemplate(id: string): Promise<DocRef | null>
  /** Asks for a template file and adds it. Null when cancelled. */
  importTemplate(): Promise<UserTemplate | null>

  /** Keeps the window title, the macOS "edited" dot and the close guard in step. */
  setDocument(state: { name: string; dirty: boolean; ref?: string }): void
}

/** A file the store knows: `ref` is opaque to the UI (a path on desktop). */
export interface DocRef {
  ref: string
  /** File name without the .rubix.json extension. */
  name: string
  /** Where it is, for display (a shortened path on desktop). */
  where?: string
  openedAt?: string
}

export interface Opened extends DocRef { text: string }

export interface Recovery {
  /** The diagram text as it would be saved. */
  text: string
  /** The file it belongs to, if it was ever saved. */
  ref?: string
  name: string
  savedAt: string
}

export interface TemplateMeta { name: string; description: string; tags: string[] }

export interface UserTemplate extends TemplateMeta {
  id: string
  createdAt: string
  /** Resource count, so the picker can show it without reading the file. */
  resources: number
}

/** Diagrams are the IR as JSON, with the canvas layout written in. */
export type DiagramText = string
export type { Diagram }
