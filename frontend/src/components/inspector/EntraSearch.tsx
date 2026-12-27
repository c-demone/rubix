import { useEffect, useRef, useState } from "react"
import { getBackend, searchPrincipals, type FoundPrincipal, type PrincipalSearch } from "../../lib/api"
import { entraByObjectId } from "../../lib/grants"
import { useDiagramConnection } from "../../state/connections"
import type { Diagram, EntraKind } from "../../types/ir"

const KIND: Record<EntraKind, string> = { group: "Group", user: "User", service_principal: "App" }

/** How long typing pauses before the directory is asked. */
const DEBOUNCE_MS = 300

/**
 * Searches the Microsoft Entra ID of the diagram's connection for a user, group or
 * app, and hands the pick to the fields below it (kind, name, object ID).
 * Searching is optional: when it can't search, its note says why and the
 * fields can still be typed in.
 */
export function EntraSearch({ diagram, onPick }: { diagram: Diagram; onPick: (p: FoundPrincipal) => void }) {
  const connection = useDiagramConnection()?.id ?? ""
  const [q, setQ] = useState("")
  const [answer, setAnswer] = useState<PrincipalSearch | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState("")
  const seq = useRef(0)

  useEffect(() => {
    const n = ++seq.current
    const term = q.trim()
    if (term.length < 2) return
    const t = setTimeout(() => {
      void (async () => {
        try {
          const a = await searchPrincipals(await getBackend(), connection, term)
          if (n === seq.current) { setAnswer(a); setError("") }
        } catch {
          if (n === seq.current) { setAnswer(null); setError("Rubix's backend isn't reachable. Type the details below.") }
        } finally {
          if (n === seq.current) setBusy(false)
        }
      })()
    }, DEBOUNCE_MS)
    return () => clearTimeout(t)
  }, [q, connection])

  const type = (value: string) => {
    setQ(value)
    const enough = value.trim().length >= 2
    setBusy(enough)
    if (!enough) { setAnswer(null); setError("") }
  }

  const pick = (p: FoundPrincipal) => {
    onPick(p)
    seq.current++ // drop any answer still on its way
    setQ(""); setAnswer(null); setBusy(false)
  }

  const found = answer?.principals ?? []
  const searched = q.trim().length >= 2 && !busy && answer && answer.source !== "none"
  return (
    <div className="rx-entra-search">
      <input type="search" aria-label="Search Entra ID" placeholder="Search your directory: name, sign-in name or object ID"
        value={q} spellCheck={false} onChange={(e) => type(e.target.value)}
        onKeyDown={(e) => { if (e.key === "Enter" && found.length > 0) { e.preventDefault(); pick(found[0]) } }} />
      {found.length > 0 && (
        <ul className="rx-entra-search__list" aria-label="Directory matches">
          {found.map((p) => {
            const inDiagram = !!entraByObjectId(diagram, p.id)
            return (
              <li key={p.id}>
                <button type="button" onClick={() => pick(p)} title={p.id}>
                  <span className={`rx-entra-search__kind is-${p.kind}`}>{KIND[p.kind]}</span>
                  <span className="rx-entra-search__name">
                    <b>{p.name}</b>
                    {(p.detail || inDiagram) && <small>{[p.detail, inDiagram && "in this diagram"].filter(Boolean).join(" · ")}</small>}
                  </span>
                </button>
              </li>
            )
          })}
        </ul>
      )}
      {busy && <small className="dim">Searching…</small>}
      {searched && found.length === 0 && <small className="dim">No matches in the directory.</small>}
      {answer?.source === "demo" && found.length > 0 && <small className="dim">Demo directory: made-up names.</small>}
      {answer?.note && !busy && <small className="dim">{answer.note}</small>}
      {error && <small className="dim">{error}</small>}
    </div>
  )
}
