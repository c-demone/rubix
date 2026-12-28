import { create } from "zustand"
import { agentAnswer, agentClose, agentOpen, agentState, getBackend, type AgentProposal, type AgentSession } from "../lib/api"
import { useDiagram } from "./diagram"
import { useDocument } from "./document"

/**
 * The app's side of agents: it tells rubixd which diagram is open (so
 * `rubixd mcp` can read it) and asks every two seconds which agents are
 * connected and what they propose. rubixd is on this machine, so polling is
 * cheap and needs nothing kept open.
 */
interface State {
  sessions: AgentSession[]
  proposals: AgentProposal[]
  busy: string | null
  error: string
  accept: (p: AgentProposal) => Promise<void>
  reject: (p: AgentProposal, note?: string) => Promise<void>
}

export const useAgents = create<State>((set) => ({
  sessions: [],
  proposals: [],
  busy: null,
  error: "",
  accept: async (p) => {
    set({ busy: p.id, error: "" })
    try {
      await agentAnswer(await getBackend(), p.id, true, "")
      // One undoable edit, named for the agent.
      useDiagram.getState().edit(`${p.client}: ${p.summary.slice(0, 60)}`, () => p.diagram)
      set((s) => ({ proposals: s.proposals.filter((x) => x.id !== p.id), busy: null }))
    } catch (e) {
      set({ busy: null, error: e instanceof Error ? e.message : String(e) })
    }
  },
  reject: async (p, note = "") => {
    set({ busy: p.id, error: "" })
    try {
      await agentAnswer(await getBackend(), p.id, false, note)
      set((s) => ({ proposals: s.proposals.filter((x) => x.id !== p.id), busy: null }))
    } catch (e) {
      set({ busy: null, error: e instanceof Error ? e.message : String(e) })
    }
  },
}))

/** Tells rubixd which diagram is open, as it is right now. */
export async function shareDiagram() {
  const d = useDiagram.getState().diagram
  const b = await getBackend()
  if (d) await agentOpen(b, useDocument.getState().name, d)
  else await agentClose(b)
}

/** Starts sharing the open diagram and watching for agents; returns a stop function. */
export function startAgents(): () => void {
  let timer: ReturnType<typeof setTimeout> | undefined
  let stopped = false

  const push = async () => {
    try {
      await shareDiagram()
    } catch { /* rubixd not up yet: the next change or poll sends it */ }
  }
  const unsubD = useDiagram.subscribe((s, prev) => {
    if (s.diagram === prev.diagram) return
    clearTimeout(timer)
    timer = setTimeout(push, 400)
  })
  const unsubN = useDocument.subscribe((s, prev) => { if (s.name !== prev.name) void push() })
  void push()

  const poll = async () => {
    if (stopped) return
    try {
      const st = await agentState(await getBackend())
      useAgents.setState({ sessions: st.sessions, proposals: st.proposals })
    } catch { /* try again next time */ }
    setTimeout(poll, 2000)
  }
  void poll()

  return () => { stopped = true; clearTimeout(timer); unsubD(); unsubN() }
}
