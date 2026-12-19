import { useState } from "react"
import { useAgents } from "../../state/agents"
import "./agents.css"

const KIND = { added: "+", removed: "−", changed: "~" } as const

/**
 * Agents on the canvas: a quiet chip (top-right) while one is connected, and
 * a card (top-centre) for each change it proposes. Accept applies it as one
 * edit, so Undo takes it back; Reject can say why, and the agent sees it.
 */
export function AgentProposals() {
  const { sessions, proposals, busy, error, accept, reject } = useAgents()
  const [noting, setNoting] = useState<string | null>(null)
  const [note, setNote] = useState("")
  const p = proposals[0]

  return (
    <>
      {sessions.length > 0 && (
        <div className="rx-agentchip" role="status" title="Connected through rubixd mcp. Agents can read diagrams and propose changes; nothing is applied without you.">
          <span className="dot" aria-hidden />{sessions.length === 1 ? `${sessions[0].client} connected` : `${sessions.length} agents connected`}
        </div>
      )}
      {p && (
        <section className="rx-proposal" aria-label={`Change proposed by ${p.client}`}>
          <header>
            <b>{p.client} proposes a change</b>
            {proposals.length > 1 && <span className="dim">1 of {proposals.length}</span>}
          </header>
          <p>{p.summary}</p>
          <ul>
            {(p.changes ?? []).slice(0, 6).map((c) => (
              <li key={c.kind + c.id} className={c.kind}><i aria-hidden>{KIND[c.kind]}</i>{c.name}<small>{c.kind}</small></li>
            ))}
            {(p.changes?.length ?? 0) > 6 && <li className="dim">and {p.changes!.length - 6} more</li>}
            {p.edges_changed > 0 && <li className="dim">{p.edges_changed} connection{p.edges_changed === 1 ? "" : "s"} changed</li>}
          </ul>
          <p className="rx-proposal__review dim">
            Review: {(p.counts?.error ?? 0)} errors, {(p.counts?.warning ?? 0)} warnings. Accepting is one edit: Undo takes it back.
          </p>
          {noting === p.id && (
            <input autoFocus placeholder="Why not? The agent sees this (optional)" value={note} maxLength={300} onChange={(e) => setNote(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter") { void reject(p, note); setNoting(null); setNote("") } }} />
          )}
          {error && <p className="rx-proposal__error" role="alert">{error}</p>}
          <footer>
            {noting === p.id
              ? <button className="rx-btn" disabled={busy === p.id} onClick={() => { void reject(p, note); setNoting(null); setNote("") }}>Send and reject</button>
              : <button className="rx-btn" disabled={busy === p.id} onClick={() => setNoting(p.id)}>Reject…</button>}
            <button className="rx-btn apply" disabled={busy === p.id} onClick={() => void accept(p)}>Accept</button>
          </footer>
        </section>
      )}
    </>
  )
}
