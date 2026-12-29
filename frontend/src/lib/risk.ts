import type { Finding } from "./api"

/** Names a finding when saying which ones a person accepted. Same as review.Finding.Key in Go. */
export const findingKey = (f: Finding) => `${f.rule}:${f.resource ?? ""}`

/**
 * What stops a Plan or Deploy. "ask": only errors a person may choose to go
 * ahead with, outside production. "fix": something has to be fixed first.
 * rubixd decides the same again.
 */
export function stopping(findings: Finding[] | null, accepted: string[], production: boolean): { kind: "nothing" | "ask" | "fix"; errors: Finding[] } {
  const errors = (findings ?? []).filter((f) => f.severity === "error" && (production || !f.acceptable || !accepted.includes(findingKey(f))))
  if (!errors.length) return { kind: "nothing", errors }
  return { kind: !production && errors.every((f) => f.acceptable) ? "ask" : "fix", errors }
}
