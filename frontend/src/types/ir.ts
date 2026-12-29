// ─────────────────────────────────────────────────────────────────────────────
// RUBIX IR TYPES
// TypeScript mirror of backend/ir/schema.go
// Keep these in sync. When schema.go changes, update here too.
// ─────────────────────────────────────────────────────────────────────────────

export const IR_VERSION = "2.0.0"

// ─────────────────────────────────────────────────────────────────────────────
// TOP LEVEL
// ─────────────────────────────────────────────────────────────────────────────

export interface Diagram {
  $schema?: string
  version:  string
  metadata: Metadata
  resources: Resource[]
  edges: Edge[]
}

// ─────────────────────────────────────────────────────────────────────────────
// METADATA
// ─────────────────────────────────────────────────────────────────────────────

export interface Metadata {
  id:          string
  name:        string
  description?: string
  provider:    Provider
  region:      string
  /** Pins the diagram to a cloud account. Identifiers only, never secrets. */
  target?:     Target
  /** Unset means development. Production: no Destroy, delete locks, data kept from Terraform. */
  environment?: Environment
  /** A dev copy: the production diagram its design is promoted into. */
  promotes_to?: { id: string; name?: string }
  /** Monthly budget: warned on in Rubix; an Azure budget with alerts when it has emails. */
  budget?:     Budget
  /** Tags on everything the diagram deploys (with ManagedBy and Diagram). */
  tags?:       Record<string, string>
  /** Tags every resource must carry; values, when listed, are the allowed ones. */
  required_tags?: { name: string; values?: string[] }[]
  /** Shared state in Azure Storage. Unset: encrypted on the deploying computer. */
  state?:      StateLocation
  created_at:  string   // ISO 8601 - serialised from Go time.Time
  updated_at:  string
}

export type Provider = "azure" | "aws" | "gcp"

/**
 * Where a diagram deploys. Azure: tenant + scope (subscription id).
 * AWS: scope (account id). GCP: scope (project id).
 * `connection` is a local alias each machine resolves to its own credentials.
 */
/** An encrypted blob per diagram in container, its data key wrapped by a Key Vault key. */
export interface StateLocation {
  store:     "azure"
  account:   string
  container: string
  /** Key Vault key ID: https://<vault>.vault.azure.net/keys/<name> */
  key:       string
}

export interface Budget {
  /** Per month, in currency. */
  monthly:   number
  /** The subscription's billing currency, ideally (Azure measures budgets in it). */
  currency:  "CAD" | "USD"
  /** Azure alerts at 80% and 100% of actual spend go here. None: Rubix only warns. */
  emails?:   string[]
  /** Also alert when the month is forecast to go over. */
  forecast?: boolean
}

export type Environment = "development" | "test" | "production"

/** Where a diagram deploys: a subscription in a tenant. IDs only; never secrets. */
export interface Target {
  /** The connection last used for it; any connection in the same tenant can stand in. */
  connection?: string
  tenant?:     string
  scope?:      string
  /** The subscription's display name, for the top bar. */
  scope_name?: string
}

// ─────────────────────────────────────────────────────────────────────────────
// RESOURCE
// ─────────────────────────────────────────────────────────────────────────────

export interface Resource {
  id:                string
  type:              ResourceType
  name:              string
  provider:          Provider
  region?:           string
  properties:        Properties
  canvas:            CanvasPosition
  /** The network box it's in: a virtual network or a subnet. */
  container_id?:     string
  /** The resource group it deploys into; unset follows the box around it. Read it with resourceGroupOf (lib/grants.ts). */
  resource_group?:   string
  provider_override?: Record<string, unknown>
}

export type ResourceType =
  // Management
  | "management.resource_group"
  // Compute
  | "compute.virtual_machine"
  | "compute.scale_set"
  // Networking
  | "network.vpc"
  | "network.subnet"
  | "network.security_group"
  | "network.load_balancer"
  | "network.nat_gateway"
  | "network.route_table"
  | "network.firewall"
  | "network.bastion"
  | "network.private_endpoint"
  | "network.private_dns_zone"
  | "network.existing_vnet"
  // Storage
  | "storage.block"
  | "storage.object"
  | "storage.fileshare"
  | "storage.lustre"
  // Identity
  | "identity.managed_identity"
  | "identity.role_definition"   // custom role; not drawn, edited from its resource group
  | "identity.entra_principal"   // an existing Entra user, group or app, by object ID; not drawn
  // Security
  | "security.key_vault"
  | "management.log_analytics"

// Resource type constants - use these instead of raw strings
export const ResourceTypes = {
  ResourceGroup:  "management.resource_group"  as ResourceType,
  VirtualMachine: "compute.virtual_machine"    as ResourceType,
  ScaleSet:       "compute.scale_set"          as ResourceType,
  VPC:            "network.vpc"                as ResourceType,
  Subnet:         "network.subnet"             as ResourceType,
  SecurityGroup:  "network.security_group"     as ResourceType,
  LoadBalancer:   "network.load_balancer"      as ResourceType,
  NATGateway:     "network.nat_gateway"        as ResourceType,
  RouteTable:     "network.route_table"        as ResourceType,
  Firewall:       "network.firewall"           as ResourceType,
  Bastion:        "network.bastion"            as ResourceType,
  PrivateEndpoint: "network.private_endpoint"  as ResourceType,
  PrivateDNSZone: "network.private_dns_zone"   as ResourceType,
  ExistingVNet:   "network.existing_vnet"      as ResourceType,
  BlockStorage:   "storage.block"              as ResourceType,
  ObjectStorage:  "storage.object"             as ResourceType,
  FileShare:      "storage.fileshare"          as ResourceType,
  Lustre:         "storage.lustre"             as ResourceType,
  ManagedIdentity: "identity.managed_identity" as ResourceType,
  RoleDefinition: "identity.role_definition" as ResourceType,
  EntraPrincipal: "identity.entra_principal" as ResourceType,
  KeyVault:       "security.key_vault"        as ResourceType,
  LogAnalytics:   "management.log_analytics"  as ResourceType,
} as const

// Mirror of Go IsContainer() - drives React Flow node rendering.
// Container types render as resizable bounding boxes.
// Non-container types render as regular nodes dragged inside them.
export function isContainer(type: ResourceType): boolean {
  return (
    type === ResourceTypes.ResourceGroup ||
    type === ResourceTypes.VPC ||
    type === ResourceTypes.Subnet
  )
}

export interface CanvasPosition {
  x: number
  y: number
  /** Containers only. Absent means "lay me out automatically". */
  width?: number
  height?: number
}

// ─────────────────────────────────────────────────────────────────────────────
// PROPERTIES
// Union of all possible fields across all resource types.
// Mirror of Go Properties struct - field names match JSON tags exactly.
// ─────────────────────────────────────────────────────────────────────────────

export interface Properties {
  /** Settings only Azure has, or whose values are Azure's own names. */
  azure?: AzureProperties

  // ── Management: Resource Group ───────────────────────────────────────────
  tags?: Record<string, string>

  // ── Compute: Virtual Machine ─────────────────────────────────────────────
  os?:                       string
  os_arch?:                  string
  admin_username?:           string
  admin_password?:           string
  /** Key vault keeping a Windows VM's generated admin password (its id). */
  credential_vault?:         string
  ssh_key?:                  string
  public_ip?:                boolean
  user_data?:                string
  custom_data?:              string
  root_volume_gb?:           number
  availability_zone?:        string
  private_ip?:               string

  // ── Compute: scale set (plus the VM fields above) ────────────────────────
  instances?:      number
  spot?:           boolean
  spot_max_price?: number
  ip_forwarding?:            boolean
  data_disks?:               DataDiskRef[]

  // ── Networking: VPC / VNet ───────────────────────────────────────────────
  cidr_block?:               string
  additional_cidrs?:         string[]
  dns_support?:              boolean
  dns_hostnames?:            boolean
  dns_servers?:              string[]

  // ── Networking: Subnet ───────────────────────────────────────────────────
  // cidr_block reused from VPC above
  public?:                            boolean
  nat_gateway?:                       string

  // ── Security: Key Vault ─────────────────────────────────────────────────
  /** Log Analytics workspace: retention (30–730 days), daily cap, "none" to not collect the diagram's logs. */
  log_retention_days?:      number
  log_collect?:             "none"

  // ── Networking: Security Group ───────────────────────────────────────────
  description?:   string
  ingress?:       SecurityRule[]
  egress?:        SecurityRule[]

  // ── Networking: Load Balancer ────────────────────────────────────────────
  lb_type?:          LBType
  internal?:         boolean
  protocol?:         string
  port?:             number
  health_check_path?: string

  // ── Networking: route table ──────────────────────────────────────────────
  routes?: RouteEntry[]

  // ── Networking: Azure Firewall ───────────────────────────────────────────
  firewall_rules?:    FirewallRule[]

  // ── Storage: Block ───────────────────────────────────────────────────────
  size_gb?:          number
  disk_type?:        DiskType
  iops?:             number
  throughput_mbps?:  number
  encrypted?:        boolean
  multi_attach?:     boolean

  // ── Storage: Object ──────────────────────────────────────────────────────
  storage_class?:           StorageClass
  versioning?:              boolean
  public_access?:           boolean
  object_replication?:      boolean
  static_website?:          boolean

  // ── Storage: File Share ──────────────────────────────────────────────────
  file_share_size_gb?:    number

  // ── Storage: Azure Managed Lustre ────────────────────────────────────────
  file_share_protocol?:   FileShareProtocol
  backup_enabled?:        boolean
}

/**
 * The settings under properties.azure. A setting is shared (in Properties) when
 * it means the same, with the same values, on at least two of Azure, AWS and
 * Google Cloud; otherwise it goes here.
 */
export interface AzureProperties {
  // ── Compute: Virtual Machine ─────────────────────────────────────────────
  size?:                     VMSize
  /** Own image: a managed or Compute Gallery image by resource ID… */
  image_id?:                 string
  /** …or a Marketplace image, publisher:offer:sku:version. */
  image_urn?:                string
  image_plan?:               boolean
  image_accept_terms?:       boolean
  public_ip_sku?:            PublicIPSKU
  root_volume_sku?:          DiskSKU
  availability_set?:         string
  ultra_ssd_enabled?:        boolean
  accelerated_networking?:   boolean

  // ── Compute: scale set (plus the VM fields above) ────────────────────────
  spot_eviction?:  "Delete" | "Deallocate"
  boot_diagnostics?:         boolean
  encryption_at_host?:       boolean
  proximity_placement_group?: string
  identity_type?:            VMIdentityType
  /** People sign in with Microsoft Entra ID (VMs). Azure needs the VM's own identity for it. */
  entra_login?:              boolean
  vm_extensions?:            VMExtension[]

  // ── Networking: VPC / VNet ───────────────────────────────────────────────
  enable_ddos_protection?:   boolean

  // ── Networking: Existing VNet ────────────────────────────────────────────
  // Someone else's network (the organisation's hub), referenced by its Azure ID.
  existing_id?:         string
  hub_peering?:         "spoke_only" | "both" | "managed_elsewhere"
  hub_side_ready?:      boolean
  use_remote_gateways?: boolean
  /** The private address of the firewall in it. Routes name the network (next_hop_firewall), so they follow a change. */
  hub_firewall_ip?:     string
  /** What the design needs through that firewall beyond what Rubix works out: "host" or "host:port". */
  firewall_allow?:      string[]
  /** A Virtual WAN hub whose firewall takes its networks' internet traffic: it gives them the route itself. */
  hub_secured?:         boolean
  /** The resource group with the organisation's shared privatelink zones, who registers endpoints in them, and the DNS servers spokes use. */
  hub_dns_zones?:       string
  hub_dns_by_policy?:   boolean
  hub_dns_servers?:     string[]
  /** On a private DNS zone: the existing network whose owner has it. Rubix uses it and never creates it. */
  zone_hub?:            string

  // ── Networking: Subnet ───────────────────────────────────────────────────
  service_endpoints?:                 string[]
  private_endpoint_network_policies?: string

  // ── Identity: custom role (description is shared with security groups) ─
  /** Permissions in Azure's form, e.g. Microsoft.Storage/storageAccounts/read; * is a wildcard. */
  role_actions?:          string[]
  role_not_actions?:      string[]
  role_data_actions?:     string[]
  role_not_data_actions?: string[]
  /** Where it can be granted: its resource group (unset) or the whole subscription. */
  role_assignable_at?:    "subscription"
  /** An Entra principal's object ID (a GUID) and what it is. */
  entra_object_id?:       string
  entra_kind?:            EntraKind

  // ── Security: Key Vault ─────────────────────────────────────────────────
  log_daily_cap_gb?:        number
  kv_sku?:                  "standard" | "premium"
  /** Days deleted items can be recovered: 7–90, 90 when unset. */
  kv_soft_delete_days?:     number
  /** Purge protection is on unless this is set. */
  kv_purge_protection_off?: boolean
  /** RSA keys created in the vault, for wrapping data keys (shared state). */
  kv_keys?: string[]
  /** Unset: all networks; "selected": the subnets of what uses it, and kv_allowed_ips; "private": no public access. */
  kv_network?:              "selected" | "private"
  kv_allowed_ips?:          string[]

  // ── Networking: Load Balancer ────────────────────────────────────────────
  lb_sku?:           LBSKU

  // ── Networking: NAT gateway ──────────────────────────────────────────────
  idle_timeout_minutes?: number

  // ── Networking: Azure Firewall ───────────────────────────────────────────
  firewall_tier?:     "basic" | "standard" | "premium"
  threat_intel_mode?: "Alert" | "Deny" | "Off"

  // ── Networking: Azure Bastion (in AzureBastionSubnet; Developer in the VNet) ─
  bastion_sku?:       "developer" | "basic" | "standard" | "premium"
  bastion_tunneling?: boolean

  // ── Networking: private endpoint (target by private_link_to, or pe_target_id) ─
  pe_subresource?:    "blob" | "file" | "dfs" | "queue" | "table" | "web" | "vault"
  pe_target_id?:      string

  // ── Storage: Block ───────────────────────────────────────────────────────
  disk_sku?:         DiskSKU
  encryption_key_id?: string
  snapshot_id?:      string
  caching_mode?:     DiskCachingMode

  // ── Storage: Object ──────────────────────────────────────────────────────
  /** Deleted blobs and containers recoverable this many days (1-365). */
  blob_soft_delete_days?:   number
  /** Private blob containers created in the account. */
  blob_containers?:         string[]
  allow_blob_public_access?: boolean
  /** Keep the access keys working (off: Entra ID only). */
  shared_key_access?:       boolean
  storage_network?:          "private"
  account_kind?:            StorageAccountKind
  account_replication?:     StorageReplication
  min_tls_version?:         string
  large_file_share_enabled?: boolean

  // ── Storage: Azure Managed Lustre ────────────────────────────────────────
  lustre_throughput?:    "40" | "125" | "250" | "500"
  lustre_capacity_tib?:  number
  maintenance_day?:      string
  maintenance_time_utc?: string
  /** Blob integration (uses_blob): the container imported from and exported to ("lustre"), its logs container ("lustre-logs") and the import prefix ("/"). */
  lustre_blob_container?: string
  lustre_logs_container?: string
  lustre_import_prefix?: string
  file_share_sku?:        FileShareSKU
  file_share_access_tier?: FileShareAccessTier
  backup_policy_id?:      string
}

// ─────────────────────────────────────────────────────────────────────────────
// PROPERTY ENUMS
// Mirror of Go type aliases and consts.
// Using string unions (not TS enums) so values serialise cleanly to JSON.
// ─────────────────────────────────────────────────────────────────────────────

/** An exact Azure size (Standard_D2s_v5). Diagrams saved before v0.5 may
 *  hold a t-shirt size (tiny…xlarge); they're rewritten when opened. */
export type VMSize = string

/** System-assigned identity on or off. User-assigned identities are resources
 *  connected with uses_identity; "user_assigned" is from older diagrams. */
export type VMIdentityType =
  | "system_assigned"
  | "user_assigned"

export interface VMExtension {
  name:                 string
  publisher:            string
  type:                 string
  type_handler_version: string
}

export interface DataDiskRef {
  disk_id:  string
  lun:      number
  caching?: DiskCachingMode
}

export type PublicIPSKU = "basic" | "standard"

export type LBType = "application" | "network"

export type LBSKU = "basic" | "standard"

export type DiskType =
  | "ssd"      // General purpose SSD
  | "hdd"      // Standard HDD
  | "premium"  // Premium SSD
  | "ultra"    // Ultra high performance
  | "archive"  // Lowest cost

export type DiskSKU =
  // Azure
  | "Premium_LRS"
  | "Standard_LRS"
  | "StandardSSD_LRS"
  | "StandardSSD_ZRS"
  | "Premium_ZRS"
  | "UltraSSD_LRS"
  // AWS
  | "gp3" | "gp2" | "io1" | "io2" | "st1" | "sc1"
  // GCP
  | "pd-ssd" | "pd-standard" | "pd-balanced" | "pd-extreme"

export type DiskCachingMode = "none" | "read_only" | "read_write"

export type StorageClass =
  | "standard"    // Azure: Hot    AWS: STANDARD      GCP: STANDARD
  | "infrequent"  // Azure: Cool   AWS: STANDARD_IA   GCP: NEARLINE
  | "cold"        // Azure: Cold   AWS: GLACIER_IR    GCP: COLDLINE
  | "archive"     // Azure: Cold (no Archive tier for accounts) AWS: DEEP_ARCHIVE GCP: ARCHIVE

export type StorageAccountKind =
  | "StorageV2"
  | "BlobStorage"
  | "BlockBlobStorage"
  | "FileStorage"

export type StorageReplication =
  | "LRS"
  | "GRS"
  | "ZRS"
  | "GZRS"
  | "RAGRS"
  | "RAGZRS"

export type FileShareProtocol = "SMB" | "NFS"

export type FileShareSKU =
  | "standard"            // Azure Standard
  | "premium"             // Azure Premium
  | "efs_standard"        // AWS EFS Standard
  | "efs_one_zone"        // AWS EFS One Zone
  | "filestore_basic"     // GCP Filestore Basic
  | "filestore_enterprise" // GCP Filestore Enterprise

export type FileShareAccessTier =
  | "transaction_optimized"
  | "hot"
  | "cool"
  | "premium"

/** One user-defined route in a route table. */
export interface RouteEntry {
  name:           string
  address_prefix: string
  next_hop_type:  "VirtualAppliance" | "Internet" | "VnetLocal" | "None"
  next_hop_ip?:   string
  /** An Azure Firewall in the diagram, used instead of next_hop_ip. */
  next_hop_firewall?: string
}

/** One Azure Firewall rule; which fields apply depends on kind. */
export interface FirewallRule {
  name:     string
  kind:     "network" | "application" | "dnat"
  protocol: string // network: tcp|udp|icmp|any; application: https|http; dnat: tcp|udp
  source:   string
  destination?: string
  ports?:       string
  fqdns?:       string[]
  translated_address?: string
  translated_port?:    number
}

export interface SecurityRule {
  name?:        string
  protocol:     string   // "tcp" | "udp" | "*"
  from_port:    number
  to_port:      number
  cidr:         string
  description?: string
  priority?:    number   // Azure NSG: 100-4096
  direction?:   string   // "inbound" | "outbound"
  action?:      string   // "allow" | "deny"
}

// ─────────────────────────────────────────────────────────────────────────────
// EDGES
// ─────────────────────────────────────────────────────────────────────────────

export interface Edge {
  id:           string
  source:       string        // Resource.id
  target:       string        // Resource.id
  relationship: Relationship
  properties?:  Record<string, unknown>
}

export type Relationship =
  | "belongs_to"    // subnet → vpc, resource → resource_group
  | "deployed_in"   // vm/lb → subnet
  | "protected_by"  // vm → security_group
  | "mounts"        // vm → block storage
  | "reads_from"    // vm → object storage | file share
  | "writes_to"     // vm → object storage | file share | lustre | key vault (reading included)
  | "uses_blob"     // lustre → object storage (Blob integration: import and export)
  | "routes_to"     // load_balancer → vm
  | "egress_via"    // subnet → nat_gateway
  | "routed_by"     // subnet → route_table
  | "peered_with"   // vpc ↔ vpc (either direction)
  | "uses_identity" // vm | scale set | storage account → managed identity
  | "has_role"      // principal → scope; properties.role names the role
  | "private_link_to" // private endpoint → storage account | key vault
  | "registers_in"  // private endpoint → private DNS zone
  | "linked_to"     // private DNS zone → vpc

// ─────────────────────────────────────────────────────────────────────────────
// FRONTEND-ONLY TYPES
// These do not exist in schema.go - they are UI state only and never
// serialised to diagram.ir.json.
// ─────────────────────────────────────────────────────────────────────────────

// DeployStatus tracks the live state of a resource during plan/apply/destroy.
export type DeployStatus =
  | "idle"        // not yet planned
  | "planning"    // terraform plan in progress
  | "planned"     // plan complete, awaiting apply
  | "applying"    // terraform apply in progress
  | "deployed"    // successfully deployed
  | "destroying"  // terraform destroy in progress
  | "destroyed"   // successfully destroyed
  | "error"       // last operation failed

// ResourceUIState holds per-resource UI state in the Zustand store.
// Keyed by Resource.id.
export interface ResourceUIState {
  selected:     boolean
  hovered:      boolean
  deployStatus: DeployStatus
  errorMessage?: string
}

// DiagramUIState holds the overall diagram-level UI state.
export interface DiagramUIState {
  selectedResourceIds: string[]
  hoveredResourceId:   string | null
  isDeploying:         boolean
  isPlanning:          boolean
  lastPlanAt:          string | null
  lastApplyAt:         string | null
}

// CostBreakdown holds the parsed Infracost output per resource.
// Keyed by Resource.id (matched via Terraform resource address).
export interface CostBreakdown {
  totalMonthly:  number
  totalHourly:   number
  currency:      string
  byResource:    ResourceCost[]
  lastUpdatedAt: string
}

export interface ResourceCost {
  resourceId:   string   // maps back to Resource.id
  resourceName: string
  monthlyCost:  number
  hourlyCost:   number
  components:   CostComponent[]
}

export interface CostComponent {
  name:        string
  unit:        string
  monthlyCost: number
}
/** What an Entra principal is: a group (preferred), a user or an app. */
export type EntraKind = "group" | "user" | "service_principal"
