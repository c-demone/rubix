import type { Attachment } from "./irConvert"

/** What a badge stands for. Order here is the order in the tray: security first. */
export type BadgeKind = "nsg" | "rt" | "private" | "identity"
const ORDER: BadgeKind[] = ["nsg", "rt", "private", "identity"]

export interface Badge { kind: BadgeKind; title: string; open?: string }

/** A box's badges: its own NSG (VMs), then its identity. */
/** Its own NSG (VMs), private endpoints (storage, key vaults), then its identity. */
export function boxBadges(attached?: Attachment[], identity?: { note: string; open?: string }, priv?: { note: string; open?: string }): Badge[] {
  const out: Badge[] = (attached ?? []).map((a) => ({
    kind: a.kind, title: `${a.kind === "nsg" ? "Network security group" : "Route table"}: ${a.name}`, open: a.id,
  }))
  if (priv) out.push({ kind: "private", title: priv.note, open: priv.open })
  if (identity) out.push({ kind: "identity", title: identity.note, open: identity.open })
  return out.sort((a, b) => ORDER.indexOf(a.kind) - ORDER.indexOf(b.kind))
}

