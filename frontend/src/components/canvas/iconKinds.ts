import type { ResourceType } from "../../types/ir"

/**
 * Icon kinds Rubix draws. Each one maps to an official Azure Architecture Icon
 * when the user has downloaded or imported the pack (Settings › Appearance),
 * and to a simple stand-in glyph otherwise.
 */
export type IconKind =
  | "rg" | "vnet" | "xvnet" | "subnet" | "nsg" | "vm" | "vmss" | "disk" | "lb" | "nat" | "rt" | "afw" | "bas" | "pe" | "dns" | "storage" | "fileshare" | "lustre"
  | "sql" | "keyvault" | "aks" | "appgw" | "id" | "role" | "entra" | "log"

/** The categories boxes are coloured by (Settings › Appearance), with the canvas legend's labels. */
export type Category = "networking" | "compute" | "storage" | "data" | "security" | "management"

export const CATEGORY_COLOR: Record<Category, string> = {
  networking: "var(--go)", compute: "var(--azure-light)", storage: "var(--infracost)", data: "var(--terraform)",
  security: "var(--ir)", management: "var(--text-dim)",
}

export const CATEGORY_LABEL: Record<Category, string> = {
  networking: "Networking", compute: "Compute", storage: "Storage", data: "Data", security: "Security and identity", management: "Management",
}

export const KIND_CATEGORY: Record<IconKind, Category> = {
  vnet: "networking", xvnet: "networking", subnet: "networking", nsg: "networking", lb: "networking", nat: "networking", rt: "networking",
  afw: "networking", bas: "networking", pe: "networking", dns: "networking", appgw: "networking",
  vm: "compute", vmss: "compute", aks: "compute",
  disk: "storage", storage: "storage", fileshare: "storage", lustre: "storage",
  sql: "data",
  keyvault: "security", id: "security", role: "security", entra: "security",
  rg: "management", log: "management",
}

export const KIND_COLOR = Object.fromEntries(
  Object.entries(KIND_CATEGORY).map(([k, c]) => [k, CATEGORY_COLOR[c]]),
) as Record<IconKind, string>

/** A box's colour: its category's, or a neutral grey with category colours off. */
export const boxColour = (kind: IconKind, on: boolean) => (on ? KIND_COLOR[kind] : "var(--text-dim)")

export const KIND_LABEL: Record<IconKind, string> = {
  rg: "Resource group", vnet: "Virtual network", xvnet: "Existing virtual network", subnet: "Subnet", nsg: "Network security group",
  vm: "Virtual machine", vmss: "VM scale set", disk: "Managed disk", lb: "Load balancer", nat: "NAT gateway", rt: "Route table", afw: "Azure Firewall", bas: "Azure Bastion", pe: "Private endpoint", dns: "Private DNS zone", storage: "Storage account",
  fileshare: "File share", lustre: "Azure Managed Lustre", sql: "Azure SQL", keyvault: "Key Vault", aks: "AKS cluster", appgw: "Application gateway",
  id: "Managed identity", role: "Custom role", entra: "Entra user, group or app", log: "Log Analytics workspace",
}

export const GLYPH: Record<IconKind, string> = {
  rg: '<path d="M5 4H3v16h2M19 4h2v16h-2"/><rect x="8" y="8" width="8" height="8" rx="1"/>',
  vnet: '<path d="M8 7l-5 5 5 5M16 7l5 5-5 5"/><circle cx="12" cy="12" r="1.2"/>',
  xvnet: '<path d="M7 7l-4 5 4 5M17 7l4 5-4 5"/><rect x="9" y="11" width="6" height="5" rx="1"/><path d="M10.5 11V9.5a1.5 1.5 0 0 1 3 0V11"/>',
  subnet: '<rect x="4" y="5" width="16" height="14" rx="2" stroke-dasharray="3 2"/>',
  nsg: '<path d="M12 3l7 3v6c0 4-3 7-7 9-4-2-7-5-7-9V6z"/>',
  vmss: '<rect x="3" y="10" width="12" height="8" rx="1.2"/><path d="M6.5 21h5M9 18v3M6 7V6.8h12V15M9 3.8V3.6h12V12"/>',
  vm: '<rect x="3" y="5" width="18" height="12" rx="1.5"/><path d="M9 21h6M12 17v4"/>',
  disk: '<rect x="4" y="2.5" width="16" height="19" rx="2.4"/><circle cx="12" cy="10" r="5"/><circle cx="12" cy="10" r=".8"/><path d="M16.6 18l-3-5.2"/>',
  lb: '<circle cx="12" cy="5" r="2"/><circle cx="5" cy="19" r="2"/><circle cx="19" cy="19" r="2"/><path d="M12 7v4M12 11L5 17M12 11l7 6"/>',
  afw: '<path d="M3 7h18M3 12h18M3 17h18M8 7v5M14 7v5M11 12v5M17 12v5M5 17v4M19 17v4"/><path d="M12 2c2 2 3 3 3 5a3 3 0 0 1-6 0c0-1 .5-2 1-2.5"/>',
  bas: '<path d="M5 21V9l7-5 7 5v12"/><path d="M9 21v-5h6v5M9 11h6"/>',
  pe: '<circle cx="12" cy="12" r="3"/><path d="M3 12h6M15 12h6"/><path d="M12 3v3M12 18v3" opacity=".5"/>',
  dns: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18"/>',
  rt: '<circle cx="5" cy="6" r="2"/><circle cx="5" cy="18" r="2"/><circle cx="19" cy="12" r="2"/><path d="M7 6h4l4 6M7 18h4l4-6h2"/>',
  nat: '<rect x="3" y="9" width="8" height="6" rx="1"/><path d="M11 12h9M17 9l3 3-3 3"/>',
  storage: '<rect x="4" y="4" width="16" height="5" rx="1"/><rect x="4" y="11" width="16" height="5" rx="1"/><path d="M8 19h8"/>',
  lustre: '<path d="M4 6h16M4 10h16M4 14h16M4 18h16"/><path d="M8 4v16M16 4v16" opacity=".5"/>',
  fileshare: '<path d="M3 7h7l2 2h9v10H3z"/>',
  sql: '<ellipse cx="12" cy="6" rx="7" ry="3"/><path d="M5 6v12c0 1.7 3.1 3 7 3s7-1.3 7-3V6M5 12c0 1.7 3.1 3 7 3s7-1.3 7-3"/>',
  keyvault: '<circle cx="8" cy="12" r="4"/><path d="M12 12h9M18 12v4M15 12v3"/>',
  log: '<path d="M4 19V5M4 19h16"/><path d="M7 15l4-4 3 3 5-6"/>',
  aks: '<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z"/><path d="M12 12l8-4.5M12 12v9M12 12L4 7.5"/>',
  appgw: '<path d="M12 3l9 9-9 9-9-9z"/><path d="M8 12h8"/>',
  role: '<circle cx="8" cy="15" r="4"/><path d="M11 12l9-9M17 6l3 3M14 9l2 2"/>',
  entra: '<circle cx="9" cy="8" r="3"/><path d="M3.5 19c.7-3.2 2.8-5 5.5-5s4.8 1.8 5.5 5"/><circle cx="17" cy="9" r="2.3"/><path d="M15.8 14.2c.4-.1.8-.2 1.2-.2 2.1 0 3.7 1.4 4.2 4"/>',
  id: '<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="9" cy="11" r="2.2"/><path d="M5.5 16.5c.6-1.8 2-2.7 3.5-2.7s2.9.9 3.5 2.7M15 10h3M15 13h3"/>',
}

/** IR resource type to icon kind. */
export const KIND_BY_TYPE: Partial<Record<ResourceType, IconKind>> = {
  "management.resource_group": "rg",
  "network.vpc": "vnet",
  "network.subnet": "subnet",
  "network.security_group": "nsg",
  "network.load_balancer": "lb",
  "network.nat_gateway": "nat",
  "network.route_table": "rt",
  "network.firewall": "afw",
  "network.bastion": "bas",
  "network.private_endpoint": "pe",
  "network.private_dns_zone": "dns",
  "network.existing_vnet": "xvnet",
  "compute.virtual_machine": "vm",
  "compute.scale_set": "vmss",
  "storage.block": "disk",
  "storage.object": "storage",
  "storage.fileshare": "fileshare",
  "storage.lustre": "lustre",
  "identity.managed_identity": "id",
  "identity.role_definition": "role",
  "identity.entra_principal": "entra",
  "security.key_vault": "keyvault",
  "management.log_analytics": "log",
}
