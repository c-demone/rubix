import { describe, expect, it } from "vitest"
import { diagnosticsText } from "./diagnostics"

describe("diagnosticsText", () => {
  it("wraps the report and the client details in a json block for an issue", () => {
    const t = diagnosticsText({ rubix: "0.7.0", terraform: "Terraform v1.9.8" }, { app: "browser" })
    expect(t.startsWith("```json\n")).toBe(true)
    expect(t.trimEnd().endsWith("```")).toBe(true)
    const body = JSON.parse(t.slice(8, t.lastIndexOf("```")))
    expect(body.rubix).toBe("0.7.0")
    expect(body.client.app).toBe("browser")
  })
})
