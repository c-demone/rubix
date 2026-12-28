import { create } from "zustand"
import { checkConnectivity, getBackend, type ConnectivityQuery, type ConnectivityResult } from "../lib/api"
import type { Diagram, Resource } from "../types/ir"
import { useDiagram } from "./diagram"

/** The internet, as the network model names it. */
export const INTERNET = "internet"

/** What a flow can start from: machines (a scale set and a Lustre file system stand for their nodes). */
const SOURCE_TYPES = new Set(["compute.virtual_machine", "compute.scale_set", "storage.lustre"])
/** What a flow can go to: those, plus load balancers. */
const TARGET_TYPES = new Set([...SOURCE_TYPES, "network.load_balancer"])

export const canStart = (r: Resource) => SOURCE_TYPES.has(r.type)
export const canEnd = (r: Resource) => TARGET_TYPES.has(r.type)

/** The ends a box can check against: every other target in the diagram, then the internet. */
export function endsFor(d: Diagram, id: string): { id: string; name: string }[] {
  return [...d.resources.filter((r) => r.id !== id && canEnd(r)).map((r) => ({ id: r.id, name: r.name })).sort((a, b) => a.name.localeCompare(b.name)),
    { id: INTERNET, name: "The internet" }]
}

interface State {
  open: boolean
  query: ConnectivityQuery
  result: ConnectivityResult | null
  busy: boolean
  error: string
  /** Opens the panel from a box: it's the source if it can start a flow, else the target (from the internet). */
  start: (id: string) => void
  set: (q: Partial<ConnectivityQuery>) => void
  swap: () => void
  run: () => Promise<void>
  close: () => void
}

/** Counts questions: an answer to one that has since changed is dropped. */
let asked = 0

const blank: ConnectivityQuery = { source: "", target: "", port: 22, protocol: "tcp" }

export const useConnectivity = create<State>((set, get) => ({
  open: false,
  query: blank,
  result: null,
  busy: false,
  error: "",
  start: (id) => {
    const d = useDiagram.getState().diagram
    const r = d?.resources.find((x) => x.id === id)
    if (!d || !r) return
    const q = canStart(r) ? { ...get().query, source: id, target: endsFor(d, id)[0].id } : { ...get().query, source: INTERNET, target: id }
    set({ open: true, query: q, result: null, error: "" })
    void get().run()
  },
  set: (q) => { asked++; set((s) => ({ query: { ...s.query, ...q }, result: null, busy: false })) },
  swap: () => get().set({ source: get().query.target, target: get().query.source }),
  run: async () => {
    const d = useDiagram.getState().diagram
    const q = get().query
    if (!d || !q.source || !q.target) return
    const mine = ++asked
    set({ busy: true, error: "" })
    try {
      const result = await checkConnectivity(await getBackend(), d, q)
      if (mine === asked) set({ result, busy: false })
    } catch (e) {
      if (mine === asked) set({ error: e instanceof Error ? e.message : String(e), busy: false })
    }
  },
  close: () => set({ open: false, result: null, error: "" }),
}))
