import { describe, expect, it, vi } from "vitest"
import type { Diagram } from "../types/ir"

const answers: ((allowed: boolean) => void)[] = []
vi.mock("../lib/api", async (orig) => ({
  ...(await orig<typeof import("../lib/api")>()),
  getBackend: async () => ({ baseUrl: "", token: "" }),
  checkConnectivity: () => new Promise((done) => answers.push((allowed) => done({ allowed, reason: "", path: [] }))),
}))

import { endsFor, INTERNET, useConnectivity } from "./connectivity"
import { useDiagram } from "./diagram"

const r = (id: string, type: string) => ({ id, type, name: id, canvas: { x: 0, y: 0, width: 0, height: 0 }, properties: {} })
const d = { resources: [r("vm-b", "compute.virtual_machine"), r("vm-a", "compute.virtual_machine"), r("lb", "network.load_balancer"), r("kv", "security.key_vault")], edges: [] } as unknown as Diagram

describe("endsFor", () => {
  it("lists other machines and load balancers by name, then the internet", () => {
    expect(endsFor(d, "vm-a").map((e) => e.id)).toEqual(["lb", "vm-b", INTERNET])
  })
})

describe("asking", () => {
  it("drops the answer to a question that changed, and can be asked again", async () => {
    useDiagram.setState({ diagram: d })
    const c = useConnectivity.getState
    c().start("vm-a")
    await vi.waitFor(() => expect(answers.length).toBe(1))
    c().set({ port: 80 })
    expect(c().busy).toBe(false)
    const again = c().run()
    await vi.waitFor(() => expect(answers.length).toBe(2))
    answers[1](true)
    await again
    answers[0](false) // the first question's answer, late
    await Promise.resolve()
    expect(c().result?.allowed).toBe(true)
    expect(c().busy).toBe(false)
  })
})
