import { create } from "zustand"
import type { Action, DeployEvent, Status } from "../lib/events"

export interface ResourceState { status: Status; action?: string; elapsed: number; addr: string }
export interface LogLine { seq: number; time: string; level: "info" | "warn" | "error"; message: string }
export interface StepState { status: Status; message?: string; startedAt?: number; seconds?: number }

/** Step order shown in the dock for each action. */
export const STEPS: Record<Action, { id: string; label: string }[]> = {
  plan: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "compile", label: "Compile to Terraform" },
    { id: "init", label: "terraform init" },
    { id: "plan", label: "terraform plan" },
    { id: "done", label: "Done" },
  ],
  apply: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "compile", label: "Compile to Terraform" },
    { id: "init", label: "terraform init" },
    { id: "plan", label: "terraform plan" },
    { id: "apply", label: "Applying resources" },
    { id: "done", label: "Done" },
  ],
  destroy: [
    { id: "validate", label: "Validate diagram" },
    { id: "auth", label: "Check sign-in & target" },
    { id: "compile", label: "Compile to Terraform" },
    { id: "init", label: "terraform init" },
    { id: "destroy", label: "Destroying resources" },
    { id: "done", label: "Done" },
  ],
}

interface DeployState {
  action: Action
  active: boolean
  open: boolean
  steps: Record<string, StepState>
  resources: Record<string, ResourceState>   // keyed by diagram node id
  logs: LogLine[]
  done: number
  total: number
  summary?: { add: number; change: number; remove: number }
  outputs?: Record<string, unknown>
  ended: boolean
  error?: string
  startedAt?: number

  begin: (action: Action) => void
  apply: (e: DeployEvent) => void
  toggle: (open?: boolean) => void
  reset: () => void
}

const empty = {
  active: false, steps: {}, resources: {}, logs: [], done: 0, total: 0,
  summary: undefined, outputs: undefined, ended: false, error: undefined, startedAt: undefined,
} satisfies Partial<DeployState>

export const useDeploy = create<DeployState>((set) => ({
  action: "apply",
  open: false,
  ...empty,

  begin: (action) => set({ ...empty, action, active: true, open: true, startedAt: Date.now() }),
  toggle: (open) => set((s) => ({ open: open ?? !s.open })),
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
        case "end":
          return { ended: true, active: false, error: e.status === "failed" ? e.message : undefined }
        default:
          return {}
      }
    }),
}))
