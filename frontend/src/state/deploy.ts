import { create } from "zustand"
import type { Action, DeployEvent, DestroyItem, Status } from "../lib/events"

export interface ResourceState { status: Status; action?: string; elapsed: number; addr: string }
export interface LogLine { seq: number; time: string; level: "info" | "warn" | "error"; message: string }
export interface StepState { status: Status; message?: string; startedAt?: number; seconds?: number }

/** Step order shown in the dock for each action. ENGINE is the one chosen in Settings. */
export const STEPS: Record<Action, { id: string; label: string }[]> = {
  plan: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "preflight", label: "Check VM sizes & quota" },
    { id: "compile", label: "Write ENGINE files" },
    { id: "init", label: "Start ENGINE" },
    { id: "plan", label: "Work out the changes" },
    { id: "done", label: "Done" },
  ],
  apply: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "preflight", label: "Check VM sizes & quota" },
    { id: "compile", label: "Write ENGINE files" },
    { id: "init", label: "Start ENGINE" },
    { id: "plan", label: "Work out the changes" },
    { id: "apply", label: "Applying resources" },
    { id: "done", label: "Done" },
  ],
  destroy_preview: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "compile", label: "Write ENGINE files" },
    { id: "init", label: "Start ENGINE" },
    { id: "plan", label: "What would be destroyed" },
    { id: "done", label: "Done" },
  ],
  destroy: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "compile", label: "Write ENGINE files" },
    { id: "init", label: "Start ENGINE" },
    { id: "plan", label: "Check it's what you reviewed" },
    { id: "destroy", label: "Destroying resources" },
    { id: "done", label: "Done" },
  ],
}

/**
 * The steps to show for a run. A production change window adds two around
 * the apply (remove the delete locks, put them back) once they start.
 */
export function stepsFor(action: Action, steps: Record<string, StepState>, engine = "OpenTofu") {
  const base = STEPS[action].map((x) => ({ ...x, label: x.label.replace("ENGINE", engine) }))
  if (action !== "apply" || !(steps.unlock || steps.relock)) return base
  return base.flatMap((x) => x.id !== "apply" ? [x] : [
    { id: "unlock", label: "Remove delete locks" },
    { id: "apply", label: "Applying the change" },
    { id: "relock", label: "Put delete locks back" },
  ])
}

/** Dock height limits (px). The max is also capped at 70% of the window. */
export const DOCK_MIN = 160
export const DOCK_DEFAULT = 340
const HEIGHT_KEY = "rubix.dock.height"

const clampHeight = (h: number) =>
  Math.round(Math.min(Math.max(h, DOCK_MIN), Math.max(DOCK_MIN, window.innerHeight * 0.7)))

function loadHeight() {
  try {
    const v = Number(localStorage.getItem(HEIGHT_KEY))
    return v > 0 ? clampHeight(v) : DOCK_DEFAULT
  } catch {
    return DOCK_DEFAULT
  }
}

interface DeployState {
  action: Action
  active: boolean
  open: boolean
  /** Collapsed to the status bar at the bottom of the window. */
  minimized: boolean
  height: number
  steps: Record<string, StepState>
  resources: Record<string, ResourceState>   // keyed by diagram node id
  logs: LogLine[]
  done: number
  total: number
  summary?: { add: number; change: number; remove: number }
  outputs?: Record<string, unknown>
  /** A destroy preview's list, once it has run. */
  destroyList?: DestroyItem[]
  /** What a deploy would delete or replace; it stopped before applying. */
  deleteList?: DestroyItem[]
  ended: boolean
  error?: string
  startedAt?: number

  begin: (action: Action) => void
  apply: (e: DeployEvent) => void
  toggle: (open?: boolean) => void
  setMinimized: (minimized?: boolean) => void
  setHeight: (height: number) => void
  reset: () => void
}

const empty = {
  active: false, steps: {}, resources: {}, logs: [], done: 0, total: 0,
  summary: undefined, outputs: undefined, destroyList: undefined, deleteList: undefined, ended: false, error: undefined, startedAt: undefined,
} satisfies Partial<DeployState>

export const useDeploy = create<DeployState>((set) => ({
  action: "apply",
  open: false,
  minimized: false,
  height: loadHeight(),
  ...empty,

  // A new run always shows the full dock, even if it was minimized before.
  begin: (action) => set({ ...empty, action, active: true, open: true, minimized: false, startedAt: Date.now() }),
  toggle: (open) => set((s) => ({ open: open ?? !s.open })),
  setMinimized: (minimized) => set((s) => ({ minimized: minimized ?? !s.minimized })),
  setHeight: (h) => {
    const height = clampHeight(h)
    try { localStorage.setItem(HEIGHT_KEY, String(height)) } catch { /* storage unavailable: height just won't persist */ }
    set({ height })
  },
  reset: () => set({ ...empty }),

  apply: (e) =>
    set((s) => {
      switch (e.kind) {
        case "step": {
          const prev = s.steps[e.step!] ?? { status: "pending" as Status }
          const startedAt = e.status === "running" ? Date.now() : prev.startedAt
          const seconds = e.status === "done" && prev.startedAt ? (Date.now() - prev.startedAt) / 1000 : prev.seconds
          return { steps: { ...s.steps, [e.step!]: { status: e.status!, message: e.message, startedAt, seconds } } }
        }
        case "resource": {
          const key = e.node_id || e.addr!
          return {
            resources: {
              ...s.resources,
              [key]: { status: e.status!, action: e.action, elapsed: e.elapsed ?? 0, addr: e.addr! },
            },
          }
        }
        case "log":
          return { logs: [...s.logs, { seq: e.seq, time: e.time, level: e.level ?? "info", message: e.message ?? "" }].slice(-2000) }
        case "progress":
          return { done: e.done ?? 0, total: e.total ?? 0 }
        case "summary":
          return { summary: { add: e.add ?? 0, change: e.change ?? 0, remove: e.remove ?? 0 } }
        case "outputs":
          return { outputs: e.outputs }
        case "destroy_list":
          return { destroyList: e.items ?? [] }
        case "delete_list":
          return { deleteList: e.items ?? [] }
        case "end":
          return { ended: true, active: false, error: e.status === "failed" ? e.message : undefined }
        default:
          return {}
      }
    }),
}))
