import { useEffect, useState } from "react"
import { getBackend, getHandoffs, type Handoff } from "../../lib/api"
import { useSelectedConnection } from "../../state/connections"
import type { Diagram, Resource } from "../../types/ir"

/**
 * For an existing network peered spoke-side only: what the owner still has to
 * do, and the request to send them (values for their ticket, Terraform and CLI
 * for their side), copied as Markdown.
 */
export function HubSide({ diagram, resource: r }: { diagram: Diagram; resource: Resource }) {
  const [got, setGot] = useState<Handoff[] | null>(null)
  const [msg, setMsg] = useState("")
  const [copied, setCopied] = useState(false)
  const conn = useSelectedConnection()
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(false), 2000)
    return () => clearTimeout(t)
  }, [copied])
  const mode = r.properties.hub_peering ?? "spoke_only"
  const peered = diagram.edges.some((e) => e.relationship === "peered_with" && (e.source === r.id || e.target === r.id))

  if (mode !== "spoke_only") {
    return <p className="dim">{mode === "both"
      ? "Rubix creates both sides of each peering. The identity that deploys needs peer rights on this network."
      : "Someone else creates these peerings (for example Azure Virtual Network Manager). Rubix creates nothing for them."}</p>
  }
  if (!peered) return <p className="dim">Connect a virtual network to this one to peer them.</p>

  const copy = async () => {
    setMsg("")
    try {
      // Until the diagram has been deployed it has no target: the spoke's
      // subscription is the selected connection's.
      const target = diagram.metadata.target?.scope ? diagram.metadata.target : { ...diagram.metadata.target, scope: conn?.scope }
      const { handoffs } = await getHandoffs(await getBackend(), { ...diagram, metadata: { ...diagram.metadata, target } })
      const mine = handoffs.filter((h) => h.hub === r.id)
      setGot(mine)
      if (!mine.length) return setMsg("Nothing to send: fix the problems above first.")
      await navigator.clipboard.writeText(mine.map((h) => h.markdown).join("\n---\n\n"))
      setCopied(true)
      setMsg(`Copied ${mine.length === 1 ? "the request" : `${mine.length} requests`} as Markdown.${target.scope ? "" : " Select a connection to fill in your subscription ID."}`)
    } catch (e) {
      setMsg(e instanceof Error && e.message ? `Couldn't copy: ${e.message}` : "Couldn't copy: is rubixd running?")
    }
  }

  return (
    <div className="rx-hubside">
      <p>{r.properties.hub_side_ready
        ? "The owner has created their side: the networks are connected."
        : <>Rubix creates your side of the peering. <b>No traffic flows until the owner creates theirs.</b> Send them the request, then tick “Owner has created their side”.</>}
      </p>
      <button className={"rx-btn" + (copied ? " is-copied" : "")} onClick={copy} aria-live="polite">
        {copied ? "✓ Copied" : "Copy request for the platform team"}
      </button>
      {msg && <p className="dim" role="status">{msg}</p>}
      {got && got.length > 0 && (
        <details>
          <summary>Preview</summary>
          <pre>{got.map((h) => h.markdown).join("\n---\n\n")}</pre>
        </details>
      )}
    </div>
  )
}
