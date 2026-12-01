/**
 * Undo/redo as a pure stack of snapshots. Every edit to a diagram becomes one
 * Entry holding the state before and after it, so undo and redo are just
 * "restore before" and "restore after". Pure functions keep it easy to test
 * and to hold in a zustand store.
 */

export interface Entry<T> {
  /** Shown in menus and tooltips: "Undo Move compute-01". */
  label: string
  before: T
  after: T
  /**
   * Edits with the same group made within GROUP_MS of each other merge into
   * one entry, so typing a name in the inspector is one undo, not one per key.
   */
  group?: string
  at: number
}

export interface History<T> {
  past: Entry<T>[]
  future: Entry<T>[]
}

/** Oldest entries are dropped past this many. */
export const LIMIT = 100
/** Window in which edits of the same group merge. */
export const GROUP_MS = 1000

export const empty = <T>(): History<T> => ({ past: [], future: [] })

/** Records an edit. Any redo entries are dropped: a new edit starts a new branch. */
export function record<T>(h: History<T>, label: string, before: T, after: T, group?: string, now = Date.now()): History<T> {
  const last = h.past[h.past.length - 1]
  if (group && last?.group === group && now - last.at < GROUP_MS) {
    // Same burst of edits: keep the oldest "before", take the newest "after".
    return { past: [...h.past.slice(0, -1), { ...last, label, after, at: now }], future: [] }
  }
  const past = [...h.past, { label, before, after, group, at: now }]
  return { past: past.length > LIMIT ? past.slice(past.length - LIMIT) : past, future: [] }
}

/** Steps back one edit. Returns the state to restore, or null when there is nothing to undo. */
export function undo<T>(h: History<T>): { history: History<T>; state: T; label: string } | null {
  const last = h.past[h.past.length - 1]
  if (!last) return null
  return { history: { past: h.past.slice(0, -1), future: [last, ...h.future] }, state: last.before, label: last.label }
}

/** Re-applies the last undone edit. Returns the state to restore, or null when there is nothing to redo. */
export function redo<T>(h: History<T>): { history: History<T>; state: T; label: string } | null {
  const next = h.future[0]
  if (!next) return null
  return { history: { past: [...h.past, { ...next, group: undefined }], future: h.future.slice(1) }, state: next.after, label: next.label }
}
