import type { Attachment } from "./irConvert"

/** What a badge stands for. Order here is the order in the tray: security first. */
export type BadgeKind = "nsg" | "rt" | "identity"
const ORDER: BadgeKind[] = ["nsg", "rt", "identity"]

export interface Badge { kind: BadgeKind; title: string; open?: string }

/** A box's badges: its own NSG (VMs), then its identity. */
export function boxBadges(attached?: Attachment[], identity?: { note: string; open?: string }): Badge[] {
  const out: Badge[] = (attached ?? []).map((a) => ({
    kind: a.kind, title: `${a.kind === "nsg" ? "Network security group" : "Route table"}: ${a.name}`, open: a.id,
  }))
  if (identity) out.push({ kind: "identity", title: identity.note, open: identity.open })
  return out.sort((a, b) => ORDER.indexOf(a.kind) - ORDER.indexOf(b.kind))
}

