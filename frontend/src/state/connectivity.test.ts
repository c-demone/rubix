import { describe, expect, it } from "vitest"
import type { Diagram } from "../types/ir"
import { endsFor, INTERNET } from "./connectivity"

const r = (id: string, type: string) => ({ id, type, name: id, canvas: { x: 0, y: 0, width: 0, height: 0 }, properties: {} })
const d = { resources: [r("vm-b", "compute.virtual_machine"), r("vm-a", "compute.virtual_machine"), r("lb", "network.load_balancer"), r("kv", "security.key_vault")], edges: [] } as unknown as Diagram

describe("endsFor", () => {
  it("lists other machines and load balancers by name, then the internet", () => {
    expect(endsFor(d, "vm-a").map((e) => e.id)).toEqual(["lb", "vm-b", INTERNET])
  })
})
