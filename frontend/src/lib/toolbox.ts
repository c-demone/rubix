import type { TypeInfo } from "./api"

/** dataTransfer type for a resource dragged from the toolbox. */
export const DRAG_MIME = "application/x-rubix-type"

export const CATEGORY_ORDER = ["Management", "Networking", "Compute", "Storage", "Identity", "Security"]

/** One line under each item, so people know what they are adding. */
export const BLURB: Record<string, string> = {
  "management.resource_group": "Holds everything else",
  "network.vpc": "Address space for subnets",
  "network.subnet": "Where VMs and load balancers live",
  "network.security_group": "Firewall rules for VMs",
  "network.load_balancer": "Spreads traffic across VMs",
  "network.nat_gateway": "Fixed outbound IP for a subnet",
  "network.route_table": "Send traffic through a firewall",
  "network.firewall": "Managed firewall for a hub network",
  "network.bastion": "SSH and RDP to VMs without public IPs",
  "network.private_endpoint": "Reach a storage account or key vault privately",
  "network.existing_vnet": "Your organisation's hub, to peer a spoke with",
  "compute.virtual_machine": "Linux or Windows server",
  "compute.scale_set": "Pool of identical VMs (HPC compute, Spot)",
  "storage.block": "Extra disk for a VM",
  "storage.object": "Blobs, datasets, backups",
  "storage.fileshare": "Shared NFS or SMB folder",
  "storage.lustre": "Parallel file system for HPC (Managed Lustre)",
  "identity.managed_identity": "An identity VMs and storage run as",
  "security.key_vault": "Secrets, keys and certificates, accessed with roles",
}

const PARENT_WORD: Record<string, string> = {
  "management.resource_group": "a resource group",
  "network.vpc": "a virtual network",
  "network.subnet": "a subnet",
}

/** "A virtual machine goes inside a subnet." */
export function placementHint(t: TypeInfo): string {
  const where = (t.parents ?? []).map((p) => PARENT_WORD[p] ?? p).join(" or ")
  return where ? `${t.label} goes inside ${where}. Drop it there, or add one first.` : ""
}
