// Mirror of backend/deploy/events.go. Keep in sync.

export type Status = "pending" | "running" | "done" | "failed"

export type StepName =
  | "validate" | "auth" | "preflight" | "compile" | "init" | "plan" | "apply" | "destroy" | "done"

export type EventKind =
  | "step" | "resource" | "log" | "progress" | "summary" | "outputs" | "end"

export interface DeployEvent {
  seq: number
  time: string
  kind: EventKind

  step?: string
  status?: Status

  addr?: string
  node_id?: string
  action?: string
  elapsed?: number

  level?: "info" | "warn" | "error"
  message?: string

  done?: number
  total?: number
  add?: number
  change?: number
  remove?: number

  outputs?: Record<string, unknown>
}

export type Action = "plan" | "apply" | "destroy"
