// Mirror of backend/deploy/events.go. Keep in sync.

export type Status = "pending" | "running" | "done" | "failed"

export type StepName =
  | "validate" | "auth" | "preflight" | "compile" | "init" | "plan" | "apply" | "destroy" | "unlock" | "relock" | "done"

export type EventKind =
  | "step" | "resource" | "log" | "progress" | "summary" | "outputs" | "end" | "destroy_list" | "delete_list"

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

  /** destroy_list: what Destroy would remove, data-holding resources first. delete_list: what a deploy deletes or replaces. */
  items?: DestroyItem[]
}

/** One resource a destroy would remove. Mirror of deploy.DestroyItem. */
export interface DestroyItem {
  addr: string
  /** Terraform type, such as azurerm_storage_account. */
  type: string
  /** The diagram box it belongs to. */
  node_id?: string
  /** It holds data that's gone with it. */
  data?: boolean
  /** A deploy deletes it and creates it again (never set for Destroy). */
  replace?: boolean
}

/** destroy_preview plans a destroy and lists what it would remove; Destroy needs that list back. */
export type Action = "plan" | "apply" | "destroy_preview" | "destroy"
