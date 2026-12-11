import { create } from "zustand"
import { persist } from "zustand/middleware"
import {
  createConnection, deleteConnection, setConnectionProduction, getBackend, getDefaultSshKey, listConnections, listMethods, loginConnection,
  testConnection, type CheckResult, type Connection, type MethodInfo, type NewConnection,
} from "../lib/api"
import { useSettings } from "./settings"
import { useDiagram } from "./diagram"
import { pickConnection } from "../lib/target"

/** What the list shows for one connection. "checking" and "signing-in" are local, in-flight states. */
export type ConnState = CheckResult["status"] | "unknown" | "checking" | "signing-in"
export interface ConnStatus { state: ConnState; identity?: CheckResult["identity"]; error?: string; checkedAt?: number }

interface ConnectionsState {
  /** "idle" until the first load; "offline" when rubixd is not running. */
  load: "idle" | "loading" | "ready" | "offline"
  list: Connection[]
  methods: MethodInfo[]
  status: Record<string, ConnStatus>
  /** Connection last chosen in the target picker; used when a diagram's own isn't available. Persisted. */
  selected: string
  /** OpenSSH public key per connection id. Public, so plain storage is fine. Persisted. */
  sshKeys: Record<string, string>

  refresh: () => Promise<void>
  select: (id: string) => void
  /** Returns the new connection. Throws with the backend's message on failure. */
  add: (c: NewConnection) => Promise<Connection>
  remove: (id: string) => Promise<void>
  signIn: (id: string) => Promise<void>
  test: (id: string) => Promise<void>
  setSshKey: (id: string, key: string) => void
  /** Marks a connection as production (every diagram it deploys is). Throws with the backend's message. */
  setProduction: (id: string, on: boolean) => Promise<void>
}

const msg = (e: unknown) => (e instanceof Error ? e.message : String(e))

export const useConnections = create<ConnectionsState>()(
  persist(
    (set, get) => {
      const patch = (id: string, s: ConnStatus) => set((st) => ({ status: { ...st.status, [id]: s } }))

      /** Give a connection without a key the old Settings key, or the first one in ~/.ssh. */
      async function seedKey(id: string) {
        if (get().sshKeys[id]) return
        const legacy = useSettings.getState().sshPublicKey
        let key = legacy
        if (!key) {
          try { key = (await getDefaultSshKey(await getBackend())).key } catch { return }
        }
        if (key && !get().sshKeys[id]) get().setSshKey(id, key)
      }

      return {
        load: "idle",
        list: [],
        methods: [],
        status: {},
        selected: "",
        sshKeys: {},

        refresh: async () => {
          set({ load: get().load === "ready" ? "ready" : "loading" })
          try {
            const b = await getBackend()
            const [list, methods] = await Promise.all([listConnections(b), listMethods(b)])
            const ids = new Set(list.map((c) => c.id))
            set((st) => ({
              load: "ready",
              list,
              methods,
              selected: ids.has(st.selected) ? st.selected : list[0]?.id ?? "",
              // Forget keys of connections deleted elsewhere.
              sshKeys: Object.fromEntries(Object.entries(st.sshKeys).filter(([id]) => ids.has(id))),
            }))
            for (const c of list) void seedKey(c.id)
          } catch {
            set({ load: "offline" })
          }
        },

        select: (selected) => set({ selected }),

        add: async (input) => {
          const c = await createConnection(await getBackend(), input)
          set((st) => ({ list: [...st.list, c].sort((a, b) => a.name.localeCompare(b.name)), selected: st.selected || c.id }))
          patch(c.id, { state: "unknown" })
          void seedKey(c.id)
          return c
        },

        remove: async (id) => {
          await deleteConnection(await getBackend(), id)
          set((st) => {
            const list = st.list.filter((c) => c.id !== id)
            const status = { ...st.status }
            const sshKeys = { ...st.sshKeys }
            delete status[id]
            delete sshKeys[id]
            return { list, status, sshKeys, selected: st.selected === id ? list[0]?.id ?? "" : st.selected }
          })
        },

        signIn: async (id) => {
          patch(id, { state: "signing-in" })
          try {
            await loginConnection(await getBackend(), id)
          } catch (e) {
            patch(id, { state: "error", error: msg(e), checkedAt: Date.now() })
            return
          }
          await get().test(id)
        },

        test: async (id) => {
          const prev = get().status[id]
          patch(id, { ...prev, state: "checking" })
          try {
            const r = await testConnection(await getBackend(), id)
            patch(id, { state: r.status, identity: r.identity, error: r.error, checkedAt: Date.now() })
          } catch (e) {
            patch(id, { state: "error", error: msg(e), checkedAt: Date.now() })
          }
        },

        setSshKey: (id, key) => set((st) => ({ sshKeys: { ...st.sshKeys, [id]: key.trim() } })),

        setProduction: async (id, on) => {
          const c = await setConnectionProduction(await getBackend(), id, on)
          set((st) => ({ list: st.list.map((x) => (x.id === id ? c : x)) }))
        },
      }
    },
    {
      name: "rubix.connections",
      version: 1,
      // Only the choice and the public keys survive a restart; status is re-checked.
      partialize: (s) => ({ selected: s.selected, sshKeys: s.sshKeys }),
    },
  ),
)

/**
 * The connection the open diagram runs with: one in the diagram's tenant
 * (see pickConnection). Undefined when none reaches it.
 */
export function useDiagramConnection() {
  const target = useDiagram((s) => s.diagram?.metadata.target)
  const list = useConnections((s) => s.list)
  const chosen = useConnections((s) => s.selected)
  return pickConnection(list, target, chosen)
}

/** Short labels and tones for a status, shared by the page and the top-bar picker. */
export const STATUS_LABEL: Record<ConnState, { text: string; tone: "ok" | "warn" | "err" | "dim" }> = {
  signed_in: { text: "Signed in", tone: "ok" },
  ready: { text: "Ready", tone: "ok" },
  sign_in_required: { text: "Sign-in needed", tone: "warn" },
  error: { text: "Error", tone: "err" },
  unknown: { text: "Not checked", tone: "dim" },
  checking: { text: "Checking…", tone: "dim" },
  "signing-in": { text: "Waiting for browser…", tone: "dim" },
}
