import { describe, expect, it } from "vitest"
import type { Connection } from "./api"
import { environmentOf, pickConnection, targetLabel } from "./target"
import type { Diagram } from "../types/ir"

const c = (id: string, tenant: string): Connection => ({ id, name: id, provider: "azure", method: "interactive", tenant, scope: `${id}-sub` })
const list = [c("a", "T1"), c("b", "t1"), c("x", "t2")]

describe("pickConnection", () => {
  it("prefers the diagram's own connection, then the chosen one, within the tenant", () => {
    expect(pickConnection(list, { tenant: "t1", scope: "s", connection: "b" }, "a")?.id).toBe("b")
    expect(pickConnection(list, { tenant: "t1", scope: "s" }, "b")?.id).toBe("b")
    expect(pickConnection(list, { tenant: "t1", scope: "s" }, "x")?.id).toBe("a")
  })

  it("never uses a connection from another tenant", () => {
    expect(pickConnection(list, { tenant: "t1", scope: "s", connection: "x" }, "x")?.id).toBe("a")
    expect(pickConnection(list, { tenant: "t9", scope: "s" }, "a")).toBeUndefined()
  })

  it("takes the chosen connection when the diagram has no target yet", () => {
    expect(pickConnection(list, undefined, "x")?.id).toBe("x")
    expect(pickConnection([], undefined, "")).toBeUndefined()
  })

  it("labels a target by name, else by ID", () => {
    expect(targetLabel({ scope: "1234", scope_name: "Prod" })).toBe("Prod")
    expect(targetLabel({ scope: "1234" })).toBe("1234")
    expect(targetLabel(undefined)).toBe("")
  })
})

describe("environmentOf", () => {
  const d = (environment?: Diagram["metadata"]["environment"]) => ({ metadata: { environment } }) as Diagram
  it("is development unless set", () => {
    expect(environmentOf(d(), undefined)).toEqual({ env: "development", byConnection: false })
    expect(environmentOf(d("test"), c("a", "t1"))).toEqual({ env: "test", byConnection: false })
  })
  it("is production when the connection is", () => {
    expect(environmentOf(d("test"), { ...c("a", "t1"), production: true })).toEqual({ env: "production", byConnection: true })
    expect(environmentOf(d("production"), { ...c("a", "t1"), production: true })).toEqual({ env: "production", byConnection: false })
  })
})
