import { useEffect, useState } from "react"
import { getBackend, getHandoffs, type Handoff } from "../../lib/api"
import { isVirtualHub } from "../../lib/steps"
import { useDiagramConnection } from "../../state/connections"
import { hubSubnets, hubZones } from "../../lib/ops"
import type { Diagram, Resource } from "../../types/ir"

/**
 * For an existing network: what its owner still has to do, and the request to
 * send them, copied as Markdown: their side of the peering (values, Terraform
 * and CLI) the firewall rules the design needs, and
 * what its shared DNS zones need.
 */
export function HubSide({ diagram, resource: r }: { diagram: Diagram; resource: Resource }) {
  const [got, setGot] = useState<Handoff[] | null>(null)
  const [msg, setMsg] = useState("")
  const [copied, setCopied] = useState(false)
  const conn = useDiagramConnection()
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(false), 2000)
    return () => clearTimeout(t)
  }, [copied])
  const mode = r.properties.azure?.hub_peering ?? "spoke_only"
  const peered = diagram.edges.some((e) => e.relationship === "peered_with" && (e.source === r.id || e.target === r.id))

  if (!peered) return <p className="dim">Connect a virtual network to this one to peer them.</p>
  // The firewall part of the request needs traffic to go through it.
  const firewall = hubSubnets(diagram, r.id).some((s) => s.through)
  const dns = hubZones(diagram, r.id).some((z) => z.shared)

  const copy = async () => {
    setMsg("")
    try {
      // A diagram with no target yet: the spoke's subscription is the
      // connection's default.
      const target = diagram.metadata.target?.scope ? diagram.metadata.target : { ...diagram.metadata.target, scope: conn?.scope }
      const { handoffs } = await getHandoffs(await getBackend(), { ...diagram, metadata: { ...diagram.metadata, target } })
      const mine = handoffs.filter((h) => h.hub === r.id)
      setGot(mine)
      if (!mine.length) return setMsg("Nothing to send: fix the problems above first.")
      await navigator.clipboard.writeText(mine.map((h) => h.markdown).join("\n---\n\n"))
      setCopied(true)
      setMsg(`Copied ${mine.length === 1 ? "the request" : `${mine.length} requests`} as Markdown.${target.scope ? "" : " Choose where this diagram deploys (top bar) to fill in your subscription ID."}`)
    } catch (e) {
      setMsg(e instanceof Error && e.message ? `Couldn't copy: ${e.message}` : "Couldn't copy: is rubixd running?")
    }
  }

  const vwan = isVirtualHub(r)
  return (
    <div className="rx-hubside">
      <p>{vwan ? (mode === "both" ? "Rubix creates the connection in the hub. The identity that deploys needs rights on it."
          : mode !== "spoke_only" ? "Someone else connects your network. Rubix creates nothing for it."
          : r.properties.azure?.hub_side_ready ? "The owner has connected your network."
          : <><b>No traffic flows until the hub's owner connects your network.</b> Send them the request, then tick “Owner has connected it”.</>)
        : mode === "both" ? "Rubix creates both sides of each peering. The identity that deploys needs peer rights on this network."
        : mode !== "spoke_only" ? "Someone else creates these peerings (for example Azure Virtual Network Manager). Rubix creates nothing for them."
        : r.properties.azure?.hub_side_ready
        ? "The owner has created their side: the networks are connected."
        : <>Rubix creates your side of the peering. <b>No traffic flows until the owner creates theirs.</b> Send them the request, then tick “Owner has created their side”.</>}
      </p>
      {(firewall || dns) && <p>The request also covers {[firewall && "the firewall rules your design needs (add more under Advanced)", dns && "access to the shared DNS zones"].filter(Boolean).join(" and ")}.
        {mode === "both" && " If the hub is yours, that's your own list of what to change in it."}</p>}
      {(mode === "spoke_only" || firewall || dns) && <button className={"rx-btn" + (copied ? " is-copied" : "")} onClick={copy} aria-live="polite">
        {copied ? "✓ Copied" : "Copy request for the hub's owner"}
      </button>}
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
