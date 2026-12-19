import { beforeEach, describe, expect, it, vi } from "vitest"

const answers: unknown[] = []
vi.mock("../lib/api", () => ({
  getBackend: async () => ({ baseUrl: "", token: "" }),
  agentAnswer: async (_b: unknown, id: string, accept: boolean, note: string) => { answers.push({ id, accept, note }) },
  agentOpen: async () => {}, agentClose: async () => {}, agentState: async () => ({ sessions: [], proposals: [] }),
}))

import { useAgents } from "./agents"
import { useDiagram } from "./diagram"
import type { AgentProposal } from "../lib/api"
import type { Diagram } from "../types/ir"

const proposal = (id: string): AgentProposal => ({
  id, client: "Claude Code", summary: "Add a node", created: "", edges_changed: 0, counts: { error: 0 }, changes: [],
  diagram: { metadata: { id: "d", name: "after" }, resources: [], edges: [] } as unknown as Diagram,
})

describe("agent proposals", () => {
  beforeEach(() => { answers.length = 0; useAgents.setState({ proposals: [proposal("p1"), proposal("p2")] }) })

  it("accepting tells rubixd and applies the diagram as one edit", async () => {
    const edit = vi.spyOn(useDiagram.getState(), "edit").mockImplementation(() => {})
    await useAgents.getState().accept(proposal("p1"))
    expect(answers).toEqual([{ id: "p1", accept: true, note: "" }])
    expect(edit).toHaveBeenCalledWith("Claude Code: Add a node", expect.any(Function))
    expect(useAgents.getState().proposals.map((p) => p.id)).toEqual(["p2"])
  })

  it("rejecting sends the note and applies nothing", async () => {
    const edit = vi.spyOn(useDiagram.getState(), "edit").mockImplementation(() => {})
    edit.mockClear()
    await useAgents.getState().reject(proposal("p2"), "too big")
    expect(answers).toEqual([{ id: "p2", accept: false, note: "too big" }])
    expect(edit).not.toHaveBeenCalled()
  })
})
