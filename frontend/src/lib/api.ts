import type { Diagram, Properties, Relationship, ResourceType } from "../types/ir"
import type { Action, DeployEvent } from "./events"

/** Electron's preload script injects these; the dev server falls back to env vars. */
export interface Backend { baseUrl: string; token: string }

declare global {
  interface Window {
    /** Injected by electron/preload.ts. Absent when running in a plain browser. */
    rubix?: {
      platform?: string
      backend: () => Promise<Backend | null>
      onStatus: (cb: (text: string) => void) => () => void
      /** File operations, done by the main process (electron/files.ts). */
      files?: Omit<import("./store/types").DiagramStore, "kind"> & {
        /** After "Save" in the close prompt: the save worked, close the window. */
        closeAfterSave: () => void
      }
      /** File and Edit menu actions. */
      onMenu?: (cb: (action: string) => void) => () => void
      /** In-app updates (desktop only). */
      updates?: {
        status: () => Promise<import("./updates").UpdateStatus>
        check: () => Promise<import("./updates").UpdateStatus>
        configure: (auto: boolean) => Promise<import("./updates").UpdateStatus>
        install: () => Promise<void>
        open: () => Promise<void>
        onStatus: (cb: (s: import("./updates").UpdateStatus) => void) => () => void
      }
      /** Prints a design document's HTML to PDF (desktop only). */
      printPDF?: (html: string) => Promise<Uint8Array>
      /** Restarts Rubix in demo mode, or out of it. */
      setDemo?: (on: boolean) => void
      /** Call once onMenu is subscribed: files opened from the OS are sent after it. */
      ready?: () => void
    }
  }
}

/** Inside Electron the main process supplies the address and per-launch token. */
export async function getBackend(): Promise<Backend> {
  return (await window.rubix?.backend()) ?? backendFromEnv()
}

export function backendFromEnv(): Backend {
  return {
    baseUrl: import.meta.env.VITE_RUBIX_URL ?? "http://127.0.0.1:9147",
    token: import.meta.env.VITE_RUBIX_TOKEN ?? "",
  }
}

async function call<T>(b: Backend, method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(b.baseUrl + path, {
    method,
    headers: { Authorization: `Bearer ${b.token}`, "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  return res.status === 204 ? (undefined as T) : res.json()
}

/** An open shell on a VM through Azure Bastion. host_key: its SSH fingerprint (trusted on first use). */
export interface TerminalSession { id: string; vm: string; bastion: string; user: string; host_key?: string }

export const openTerminal = (b: Backend, r: { diagram: Diagram; connection: string; resource: string; cols: number; rows: number }) =>
  call<TerminalSession>(b, "POST", "/terminal", r)
export const terminalInput = (b: Backend, id: string, data: string) =>
  call<void>(b, "POST", `/terminal/${id}/input`, { data: btoa(String.fromCharCode(...new TextEncoder().encode(data))) })
export const terminalResize = (b: Backend, id: string, cols: number, rows: number) =>
  call<void>(b, "POST", `/terminal/${id}/resize`, { cols, rows })
export const closeTerminal = (b: Backend, id: string) => call<void>(b, "DELETE", `/terminal/${id}`)

/** Streams a terminal's output (bytes); onEnd when the shell exits. Returns a stop function. */
export function streamTerminal(b: Backend, id: string, onData: (bytes: Uint8Array) => void, onEnd: () => void): () => void {
  const es = new EventSource(`${b.baseUrl}/terminal/${id}/stream?token=${encodeURIComponent(b.token)}`)
  es.addEventListener("data", (e) => onData(Uint8Array.from(atob((e as MessageEvent).data), (c) => c.charCodeAt(0))))
  es.addEventListener("end", () => { es.close(); onEnd() })
  es.onerror = () => { if (es.readyState === EventSource.CLOSED) onEnd() }
  return () => es.close()
}

export interface StartRun {
  diagram: Diagram
  connection: string
  action: Action
  /** Destroy, and a production change window: the diagram's name, typed by the user. */
  confirm?: string
  /** Destroy: the addresses reviewed in the preview. Deploy: what it deletes or replaces, reviewed. */
  expect?: string[]
  /** Production change window: data-holding addresses the user agreed to lose. */
  release?: string[]
  /** Settings › Deployed versions kept. */
  keep_versions?: number
  /** From Settings; used for Linux VMs whose diagram has no key of its own. */
  ssh_public_key?: string
  /** Settings › State: production Deploys need shared state. */
  shared_state_for_production?: boolean
  /** Review errors the person was shown and goes ahead with anyway (findingKey). */
  accept?: string[]
}

/** One successful deploy of a diagram, kept for rollback. Mirror of deploy.Version. */
export interface DeployedVersion {
  number: number
  /** v0007-20261211T192233Z.rbx in the data folder's deployed/<diagram id>/ */
  file: string
  time: string
  diagram_name: string
  environment?: string
  connection: string
  principal?: string
  tenant?: string
  subscription?: string
  change_window?: boolean
  backup?: string
}
export const getDeployedVersions = (b: Backend, diagramId: string) =>
  call<DeployedVersion[]>(b, "GET", `/deployed/${encodeURIComponent(diagramId)}`)
export const getDeployedVersion = (b: Backend, diagramId: string, n: number) =>
  call<Diagram>(b, "GET", `/deployed/${encodeURIComponent(diagramId)}/${n}`)

/** One past run, for the Deployments page. Mirror of deploy.RunRecord. */
export interface RunRecord {
  id: string
  started: string
  ended: string
  action: Action
  diagram_id: string
  diagram_name: string
  environment?: string
  connection: string
  principal?: string
  subscription?: string
  status: "done" | "failed" | "cancelled"
  /** A deploy that stopped to have its deletes reviewed: nothing applied. */
  waiting?: boolean
  error?: string
  add: number
  change: number
  remove: number
  version?: number
  change_window?: boolean
  /** Whether the run's logs are still kept (the newest 200 runs). */
  events: boolean
}
export const getRunHistory = (b: Backend, diagram?: string) =>
  call<RunRecord[]>(b, "GET", `/runs${diagram ? `?diagram=${encodeURIComponent(diagram)}` : ""}`)
/** Help › Copy Diagnostics: versions, connections, recent runs and the diagram, with secrets removed. */
export const getDiagnostics = (b: Backend, diagram: Diagram | null) =>
  call<Record<string, unknown>>(b, "POST", "/diagnostics", diagram ? { diagram } : {})
export const getRunRecord = (b: Backend, id: string) => call<DeployEvent[]>(b, "GET", `/runs/${encodeURIComponent(id)}/record`)

export const startRun = (b: Backend, r: StartRun) => call<{ id: string }>(b, "POST", "/runs", r)
export const cancelRun = (b: Backend, id: string) => call<{ ok: boolean }>(b, "POST", `/runs/${id}/cancel`)

/**
 * Subscribe to a run. EventSource reconnects on its own and resends
 * Last-Event-ID, so the backend replays only what was missed.
 */
export function watchRun(b: Backend, id: string, onEvent: (e: DeployEvent) => void): () => void {
  const es = new EventSource(`${b.baseUrl}/runs/${id}/events?token=${encodeURIComponent(b.token)}`)
  const kinds: DeployEvent["kind"][] = ["step", "resource", "log", "progress", "summary", "outputs", "destroy_list", "delete_list", "end"]
  for (const k of kinds) {
    es.addEventListener(k, (m) => {
      const e = JSON.parse((m as MessageEvent).data) as DeployEvent
      onEvent(e)
      if (e.kind === "end") es.close()
    })
  }
  return () => es.close()
}

// ---- templates, connections, status ------------------------------------------

export interface TemplateInfo {
  id: string
  name: string
  /** The heading it's listed under on the start screen. */
  group: string
  /** One short line. */
  summary: string
  description: string
  tags: string[]
  /** Things the template cannot know, such as your SSH public key. */
  needs: string[]
  /** Rough monthly list price in USD; 0 means free. Format with useMoney(). */
  approx_monthly_usd: number
  diagram: Diagram
}

export type Provider = "azure" | "aws" | "gcp"

/** A saved connection. Holds no secrets: those live in the OS keychain. */
export interface Connection {
  id: string
  name: string
  provider: Provider
  method: string
  tenant?: string
  scope?: string
  /** Non-secret method parameters only. */
  params?: Record<string, string>
  /** Every diagram deployed with it is production. */
  production?: boolean
  created_at?: string
}

/** One input an auth method needs. Secret values go to the keychain, never to disk. */
export interface MethodParam { key: string; label: string; secret?: boolean; required?: boolean; help?: string }

export type Strength = "no-stored-secret" | "stored-key" | "stored-secret"

/** From GET /auth/methods, safest first. */
export interface MethodInfo {
  provider: Provider
  name: string
  label: string
  description: string
  strength: Strength
  recommended?: boolean
  /** Needs Sign in before first use. */
  interactive?: boolean
  params: MethodParam[]
}

export interface NewConnection {
  name: string
  provider: Provider
  method: string
  tenant: string
  scope: string
  params: Record<string, string>
}

export interface Identity { principal: string; tenant?: string; scope?: string }

/** A subscription a connection's identity can deploy to. default: the connection's own. */
export interface Subscription { id: string; name: string; default?: boolean }
/** GET /connections/{id}/subscriptions. source "connection": only its own (with a note why). */
export interface SubscriptionList { tenant?: string; source: "azure" | "demo" | "connection"; note?: string; subscriptions: Subscription[] }
export type CheckStatus = "signed_in" | "ready" | "sign_in_required" | "error"
export interface CheckResult { status: CheckStatus; identity?: Identity; error?: string }

// ---- editor schema and validation --------------------------------------------

export type FieldKind = "text" | "textarea" | "number" | "bool" | "enum" | "cidr" | "cidrlist" | "list" | "rules" | "routes" | "fwrules" | "sshkey" | "lines" | "tags" | "ref" | "vmsize"
export interface FieldOption { value: string; label: string }
/** One editable value of a resource. `path` is "name", "properties.cidr_block", "provider_override.size"… */
export interface FieldSpec {
  path: string
  label: string
  kind: FieldKind
  required?: boolean
  options?: FieldOption[]
  min?: number
  max?: number
  placeholder?: string
  help?: string
  advanced?: boolean
  /** Azure can supply this field's choices: GET /options/{live}. */
  live?: "vm_size" | "disk_sku" | "region"
  /** How far a number field's arrows move it. */
  step?: number
  /** A number field whose range depends on another field (Lustre capacity on its tier). */
  steps_by?: { on: string; ranges: Record<string, NumberRange> }
  /** A "ref" field holds the id of a resource of this type. */
  ref_type?: ResourceType
  /** Shown only for Windows or only for Linux images (properties.os). */
  os?: "windows" | "linux"
}
export interface NumberRange { min: number; step: number; max: number }
export interface TypeInfo {
  type: ResourceType
  label: string
  category: string
  container?: boolean
  /** Container types this type may sit in. */
  parents?: ResourceType[]
  /** New resources are named prefix-1, prefix-2… (storage accounts: prefix1). */
  name_prefix: string
  /** Properties a new resource starts with. */
  defaults: Properties
  /** Not drawn and not in the toolbox: edited from another box's inspector (custom roles). */
  off_canvas?: boolean
  /** provider_override values a new resource starts with (a scale set's exact size). */
  override_defaults?: Record<string, unknown>
  fields: FieldSpec[]
}
/** grant: a role assignment, made in the inspector's Access and Roles lists rather than by drawing a line. */
export interface RelationshipRule { relationship: Relationship; label: string; sources?: ResourceType[]; targets: ResourceType[]; structural?: boolean; symmetric?: boolean; grant?: boolean }
/** A built-in Azure role Rubix offers, and the types it can be granted on. */
export interface Role { name: string; kind: "data" | "control" | "privileged"; description: string; scopes: ResourceType[] }
export interface EditorSchema { version: string; types: TypeInfo[]; relationships: RelationshipRule[]; roles?: Role[]; ssh_key_from_connection: string }
/** One validation problem, located on a resource or edge field. */
export interface Issue { rule?: string; resource?: string; edge?: string; field?: string; message: string }

export type Severity = "error" | "warning" | "info"
export type Pillar = "reliability" | "security" | "cost" | "operations" | "performance"
/** One step of a network path. at is a resource id or "internet". */
export interface Hop { at: string; name: string; note?: string }
/** One step of a fix: set a field on a resource, or remove a connection. */
export type FixOp =
  | { op: "set"; resource: string; path: string; value?: unknown }
  | { op: "remove_edge"; edge: string }
export interface Fix { label: string; ops: FixOp[] }
/** One item in the Review panel, from POST /review. */
export interface Finding {
  rule: string
  severity: Severity
  pillar?: Pillar
  message: string
  hint?: string
  source: string
  resource?: string
  edge?: string
  field?: string
  path?: Hop[]
  fix?: Fix
  /** An error a person may deploy with anyway, outside production. */
  acceptable?: boolean
}
export interface ReviewReport { issues: Issue[]; findings: Finding[]; counts: Record<Severity, number> }

export const getSchema = (b: Backend) => call<EditorSchema>(b, "GET", "/schema")
export const validateDiagram = (b: Backend, d: Diagram) => call<{ issues: Issue[] }>(b, "POST", "/validate", d)
export const reviewDiagram = (b: Backend, d: Diagram) => call<ReviewReport>(b, "POST", "/review", d)

/** VM sizes and vCPU quota checked against the connection's subscription, as Review findings. */
export const getPreflight = (b: Backend, d: Diagram, connection: string) =>
  call<{ findings: Finding[]; skipped?: string }>(b, "POST", `/preflight?connection=${encodeURIComponent(connection)}`, d)

/** The request for the owner of an existing network to create their side of a spoke-only peering. */
export interface Handoff { hub: string; spoke: string; title: string; markdown: string }
export const getHandoffs = (b: Backend, d: Diagram) => call<{ handoffs: Handoff[] }>(b, "POST", "/handoff", d)

/** One choice from GET /options/{field}. Disabled ones carry the reason. */
export interface LiveOption {
  value: string
  label: string
  disabled?: boolean
  reason?: string
  /** Linux pay-as-you-go per hour, in the currency asked for. */
  hourly?: number
  vcpus?: number
  memory_gb?: number
  gpus?: number
  zones?: string[]
  /** A VM size Azure doesn't sell as Spot. */
  no_spot?: boolean
}
export interface OptionsList {
  field: string
  region?: string
  /** azure: the connection's subscription; price-list: Azure's public prices; built-in: Rubix's list. */
  source: "azure" | "price-list" | "built-in"
  updated?: string
  stale?: boolean
  note?: string
  options: LiveOption[]
}
export const getSubscriptions = (b: Backend, connection: string) =>
  call<SubscriptionList>(b, "GET", `/connections/${encodeURIComponent(connection)}/subscriptions`)

export const getOptions = (b: Backend, field: string, q: { region?: string; connection?: string; subscription?: string; currency?: string }) =>
  call<OptionsList>(b, "GET", `/options/${field}?` + new URLSearchParams(Object.entries(q).filter(([, v]) => v) as [string, string][]).toString())

/** One Entra user, group or app from GET /principals. */
export interface FoundPrincipal {
  /** Object ID, lower-case. */
  id: string
  kind: import("../types/ir").EntraKind
  name: string
  /** Sign-in name, mail, or what kind of app. */
  detail?: string
}
/** From GET /principals. "none": no search was made, and the note says why (when there is a reason). */
export interface PrincipalSearch {
  source: "entra" | "demo" | "none"
  note?: string
  principals: FoundPrincipal[]
}
/** Searches the connection's Microsoft Entra ID (read-only). Never rejects for a directory problem: the note explains it. */
export const searchPrincipals = (b: Backend, connection: string, q: string) =>
  call<PrincipalSearch>(b, "GET", "/principals?" + new URLSearchParams({ connection, q }).toString())

/** One resource's share of a cost estimate. */
export interface CostLine {
  resource: string
  name: string
  monthly: number
  /** priced; usage (billed by use, not counted); free; missing (no price). */
  kind: "priced" | "usage" | "free" | "missing"
  detail?: string
  note?: string
}
/** From POST /cost: list prices from Azure's retail price list. */
export interface CostEstimate {
  currency: "CAD" | "USD"
  monthly: number
  lines: CostLine[]
  as_of?: string
  stale?: boolean
  offline?: boolean
  missing: number
}
export const estimateCost = (b: Backend, d: Diagram, currency: string) =>
  call<CostEstimate>(b, "POST", `/cost?currency=${encodeURIComponent(currency)}`, d)

/** From POST /spend: what the deployed diagram has cost, from Azure Cost Management. */
export interface SpendReport {
  status: "ok" | "not-deployed" | "unavailable"
  message?: string
  /** Made-up figures (demo mode). */
  demo?: boolean
  /** The subscription's billing currency. */
  currency?: string
  this_month: number
  last_month: number
  /** This month's total if the last week's pace holds. */
  expected?: number
  /** The latest day Azure has charges for. */
  through?: string
  daily?: { date: string; amount: number }[]
  lines?: { resource: string; name: string; this_month: number; last_month: number }[]
  /** Spend in the diagram's resource groups that belongs to no box. */
  others?: { name: string; type?: string; this_month: number; last_month: number }[]
  fetched: string
}
export const getSpend = (b: Backend, diagram: Diagram, connection: string, refresh: boolean) =>
  call<SpendReport>(b, "POST", "/spend", { diagram, connection, refresh })

export const getStatus = (b: Backend) => call<{ status: string; version: string }>(b, "GET", "/status")
export const listTemplates = (b: Backend) => call<TemplateInfo[]>(b, "GET", "/templates")
export const listConnections = (b: Backend) => call<Connection[]>(b, "GET", "/connections")
export const listMethods = (b: Backend, provider?: Provider) =>
  call<MethodInfo[]>(b, "GET", "/auth/methods" + (provider ? `?provider=${provider}` : ""))
/** Secret params are passed straight through to the backend, which puts them in the keychain. */
export const createConnection = (b: Backend, c: NewConnection) => call<Connection>(b, "POST", "/connections", c)
export const deleteConnection = (b: Backend, id: string) => call<void>(b, "DELETE", `/connections/${id}`)
/** Marks a connection as production, or not. */
export const setConnectionProduction = (b: Backend, id: string, production: boolean) =>
  call<Connection>(b, "PATCH", `/connections/${id}`, { production })
/** Runs the method's interactive step (Azure opens the browser). Resolves when sign-in completes. */
export const loginConnection = (b: Backend, id: string) => call<{ ok: boolean }>(b, "POST", `/connections/${id}/login`)
/** Read-only: who this connection acts as, or why it cannot be used. */
export const testConnection = (b: Backend, id: string) => call<CheckResult>(b, "POST", `/connections/${id}/test`)

/** The first public key in ~/.ssh (ed25519, then ecdsa, then rsa). Rejects when there is none. */
export const getDefaultSshKey = (b: Backend) => call<{ path: string; key: string }>(b, "GET", "/ssh/default-key")

// ---- Azure icon pack (downloaded or imported by the user, kept by rubixd) ----

export interface IconPack { version: string; files: Record<string, string>; missing: string[]; source?: string }
export interface IconPackState { installed: IconPack | null; icons: Record<string, string>; terms_url: string }

export const getIconPack = (b: Backend) => call<IconPackState>(b, "GET", "/icons/azure")
export const latestIconPack = (b: Backend) => call<{ version: string; url: string }>(b, "GET", "/icons/azure/latest")
export const downloadIconPack = (b: Backend) => call<IconPack>(b, "POST", "/icons/azure/download")
export const removeIconPack = (b: Backend) => call<void>(b, "DELETE", "/icons/azure")

/** Installs a pack zip the user picked (sent as the raw body). */
export async function importIconPack(b: Backend, file: Blob): Promise<IconPack> {
  const res = await fetch(b.baseUrl + "/icons/azure/import", { method: "POST", headers: { Authorization: `Bearer ${b.token}` }, body: file })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  return res.json()
}

/** Settings › Engine: OpenTofu (default) or Terraform, and its check. */
export type EngineKind = "tofu" | "terraform"
export interface EngineConfig { engine: EngineKind; path?: string }
export interface EngineStatus {
  engine: EngineKind
  label: string
  path?: string
  bin?: string
  version?: string
  min: string
  ok: boolean
  message?: string
  /** rubixd runs in demo mode, which needs no engine. */
  demo?: boolean
}
export const getEngine = (b: Backend) => call<EngineStatus>(b, "GET", "/engine")
export const putEngine = (b: Backend, c: EngineConfig) => call<EngineStatus>(b, "PUT", "/engine", c)

/** Settings › Rule packs. Mirror of rules.PackInfo. */
export interface PackInfo {
  name: string
  slug: string
  version?: string
  description?: string
  rules: number
  source: "builtin" | "user" | "institution"
  enabled: boolean
  locked: boolean
  error?: string
}
export const getPacks = (b: Backend) => call<PackInfo[]>(b, "GET", "/packs")
/** content is the file's bytes, base64-encoded. */
export const installPack = (b: Backend, filename: string, content: string) => call<PackInfo>(b, "POST", "/packs", { filename, content })
export const setPackEnabled = (b: Backend, slug: string, enabled: boolean) => call<PackInfo[]>(b, "PATCH", `/packs/${encodeURIComponent(slug)}`, { enabled })
export const removePack = (b: Backend, slug: string) => call<PackInfo[]>(b, "DELETE", `/packs/${encodeURIComponent(slug)}`)

/** Settings › State: a diagram's state, its kept versions and its lock. */
export interface StateVersion { id: string; serial: number; written_by?: string; written_at: string; current?: boolean }
export interface StateInfo {
  where: string
  key: string
  versions: StateVersion[]
  locked: boolean
  lock?: { ID: string; Who?: string; Operation?: string; Created?: string }
}
export const getStateInfo = (b: Backend, diagram: Diagram, connection: string) =>
  call<StateInfo>(b, "POST", "/state/info", { diagram, connection })
export const restoreState = (b: Backend, diagram: Diagram, connection: string, version: string, confirm: string) =>
  call<{ serial: number }>(b, "POST", "/state/restore", { diagram, connection, version, confirm })
export const unlockState = (b: Backend, diagram: Diagram, connection: string, confirm: string) =>
  call<void>(b, "POST", "/state/unlock", { diagram, connection, confirm })

/** One question for the network model: can traffic get from source to target? */
export interface ConnectivityQuery { source: string; target: string; port: number; protocol: "tcp" | "udp" | "icmp" | "*" }
export interface ConnectivityStep { id: string; name: string; note?: string }
export interface ConnectivityResult {
  allowed: boolean
  reason: string
  path: ConnectivityStep[]
  rule?: string
  rule_nsg?: string
  firewall?: string
  dnat?: string
  /** An existing network whose own firewall decides: Rubix can't see its rules, so this isn't "blocked". */
  leaves_to?: string
}
export const checkConnectivity = (b: Backend, d: Diagram, q: ConnectivityQuery) =>
  call<ConnectivityResult>(b, "POST", "/connectivity", { diagram: d, ...q })

/** Agents connected through `rubixd mcp`, and the changes they propose. */
export interface AgentSession { id: string; client: string; started: string; last_seen: string }
export interface AgentChange { kind: "added" | "removed" | "changed"; id: string; name: string; type: string }
export interface AgentProposal {
  id: string
  client: string
  summary: string
  diagram: Diagram
  changes: AgentChange[] | null
  edges_changed: number
  counts: Record<string, number> | null
  created: string
}
export interface AgentState { sessions: AgentSession[]; proposals: AgentProposal[] }
export const agentOpen = (b: Backend, name: string, diagram: Diagram) => call<void>(b, "PUT", "/agent/app/open", { name, diagram })
export const agentClose = (b: Backend) => call<void>(b, "DELETE", "/agent/app/open")
export const agentState = (b: Backend) => call<AgentState>(b, "GET", "/agent/app/state")
export const agentAnswer = (b: Backend, id: string, accept: boolean, note = "") =>
  call<unknown>(b, "POST", `/agent/app/proposals/${id}/answer`, { accept, note })

/** Settings › Assistant. Mirror of the backend's provider list; keys are never sent back. */
export interface AssistantProviderInfo {
  id: string
  name: string
  default_model: string
  needs_key: boolean
  key_help: string
  base_url: string
  base_url_editable: boolean
  has_key: boolean
}
export const getAssistantProviders = (b: Backend) => call<AssistantProviderInfo[]>(b, "GET", "/assistant/providers")
export const setAssistantKey = (b: Backend, provider: string, key: string) => call<void>(b, "PUT", `/assistant/keys/${provider}`, { key })
export const deleteAssistantKey = (b: Backend, provider: string) => call<void>(b, "DELETE", `/assistant/keys/${provider}`)

/** One line of a saved chat. Mirror of backend/chats.Item. */
export interface SavedChatItem { kind: string; text?: string; tool?: string; failed?: boolean; proposal?: string; draftProblems?: number }
export interface ChatSummary { id: string; title: string; updated: string }
export interface SavedChat extends ChatSummary { items: SavedChatItem[]; usage: { input: number; output: number } }
const chatPath = (diagram: string, id = "") => `/assistant/chats${id && `/${id}`}?diagram=${encodeURIComponent(diagram)}`
export const listChats = (b: Backend, diagram: string) => call<ChatSummary[]>(b, "GET", chatPath(diagram))
export const getChat = (b: Backend, diagram: string, id: string) => call<SavedChat>(b, "GET", chatPath(diagram, id))
export const saveChat = (b: Backend, diagram: string, id: string, c: Pick<SavedChat, "title" | "items" | "usage">) => call<ChatSummary>(b, "PUT", chatPath(diagram, id), c)
export const deleteChat = (b: Backend, diagram: string, id: string) => call<void>(b, "DELETE", chatPath(diagram, id))
export const deleteAllChats = (b: Backend) => call<void>(b, "DELETE", "/assistant/chats")
/** Removes chats nobody has added to for this many days. */
export const pruneChats = (b: Backend, days: number) => call<{ removed: number }>(b, "POST", "/assistant/chats/prune", { days })
