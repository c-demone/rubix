import { expect, it } from "vitest"
import type { Finding } from "./api"
import { findingKey, stopping } from "./risk"

const f = (rule: string, p: Partial<Finding> = {}): Finding => ({ rule, severity: "error", message: rule, source: "Rubix", resource: "vm", ...p })
const ssh = f("net.ssh-from-internet", { acceptable: true })
const company = f("contoso.region", { source: "Contoso" })

it("asks only when every error is a risk the person may take", () => {
  expect(stopping([ssh, f("x", { severity: "warning" })], [], false)).toEqual({ kind: "ask", errors: [ssh] })
  expect(stopping([ssh, company], [], false).kind).toBe("fix")
  expect(stopping([ssh], [], true).kind).toBe("fix")
  expect(stopping([], [], false).kind).toBe("nothing")
  expect(stopping(null, [], false).kind).toBe("nothing")
})

it("goes ahead with what was accepted, and nothing else", () => {
  const ok = [findingKey(ssh)]
  expect(stopping([ssh], ok, false).kind).toBe("nothing")
  expect(stopping([ssh, { ...ssh, resource: "vm-2" }], ok, false).kind).toBe("ask")
  expect(stopping([ssh, company], ok, false)).toEqual({ kind: "fix", errors: [company] })
  expect(stopping([ssh], ok, true).kind).toBe("fix")
})
