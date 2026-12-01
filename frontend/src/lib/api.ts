import type { Diagram } from "../types/ir"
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

export interface StartRun {
  diagram: Diagram
  connection: string
  action: Action
  confirm?: string
  /** From Settings; used for Linux VMs whose diagram has no key of its own. */
  ssh_public_key?: string
}

export const startRun = (b: Backend, r: StartRun) => call<{ id: string }>(b, "POST", "/runs", r)
export const cancelRun = (b: Backend, id: string) => call<{ ok: boolean }>(b, "POST", `/runs/${id}/cancel`)

/**
 * Subscribe to a run. EventSource reconnects on its own and resends
 * Last-Event-ID, so the backend replays only what was missed.
 */
export function watchRun(b: Backend, id: string, onEvent: (e: DeployEvent) => void): () => void {
  const es = new EventSource(`${b.baseUrl}/runs/${id}/events?token=${encodeURIComponent(b.token)}`)
  const kinds = ["step", "resource", "log", "progress", "summary", "outputs", "end"]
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
export type CheckStatus = "signed_in" | "ready" | "sign_in_required" | "error"
export interface CheckResult { status: CheckStatus; identity?: Identity; error?: string }

export const getStatus = (b: Backend) => call<{ status: string; version: string }>(b, "GET", "/status")
export const listTemplates = (b: Backend) => call<TemplateInfo[]>(b, "GET", "/templates")
export const listConnections = (b: Backend) => call<Connection[]>(b, "GET", "/connections")
export const listMethods = (b: Backend, provider?: Provider) =>
  call<MethodInfo[]>(b, "GET", "/auth/methods" + (provider ? `?provider=${provider}` : ""))
/** Secret params are passed straight through to the backend, which puts them in the keychain. */
export const createConnection = (b: Backend, c: NewConnection) => call<Connection>(b, "POST", "/connections", c)
export const deleteConnection = (b: Backend, id: string) => call<void>(b, "DELETE", `/connections/${id}`)
/** Runs the method's interactive step (Azure opens the browser). Resolves when sign-in completes. */
export const loginConnection = (b: Backend, id: string) => call<{ ok: boolean }>(b, "POST", `/connections/${id}/login`)
/** Read-only: who this connection acts as, or why it cannot be used. */
export const testConnection = (b: Backend, id: string) => call<CheckResult>(b, "POST", `/connections/${id}/test`)

/** The first public key in ~/.ssh (ed25519, then ecdsa, then rsa). Rejects when there is none. */
export const getDefaultSshKey = (b: Backend) => call<{ path: string; key: string }>(b, "GET", "/ssh/default-key")
