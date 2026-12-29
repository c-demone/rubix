package ir

import (
	"regexp"
	"time"
)

// Version is the current IR schema version.
// Increment when making breaking changes to the schema.
//
// 2: each cloud's own settings moved into a section (properties.azure). Format 1
// is still read (Properties.UnmarshalJSON), and saved again as 2.
const Version = "2.0.0"

// ─────────────────────────────────────────────────────────────────────────────
// TOP LEVEL
// ─────────────────────────────────────────────────────────────────────────────

// Diagram is the root object of every Rubix diagram file.
// Serialises to/from diagram.ir.json on disk.
type Diagram struct {
	Schema    string     `json:"$schema,omitempty"`
	Version   string     `json:"version"`
	Metadata  Metadata   `json:"metadata"`
	Resources []Resource `json:"resources"`
	Edges     []Edge     `json:"edges"`
}

// ─────────────────────────────────────────────────────────────────────────────
// METADATA
// ─────────────────────────────────────────────────────────────────────────────

// Metadata holds diagram-level information.
type Metadata struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Provider    Provider `json:"provider"`
	Region      string   `json:"region"`
	// Target pins the diagram to a cloud account. It holds identifiers only,
	// never secrets, so a diagram is safe to share or commit.
	Target *Target `json:"target,omitempty"`
	// Environment is development (the default when empty), test or
	// production. Production diagrams can't be destroyed, get Azure delete
	// locks on their resource groups and keep their data from Terraform.
	Environment Environment `json:"environment,omitempty"`
	// PromotesTo marks a dev copy: the production diagram its design is
	// promoted into once it's been rehearsed. Only the design moves; the
	// production diagram keeps its own target and environment.
	PromotesTo *PromotesTo `json:"promotes_to,omitempty"`
	// Budget is the diagram's monthly budget: warned on in Rubix, and created
	// in Azure with email alerts when it has an address to send them to.
	Budget *Budget `json:"budget,omitempty"`
	// Tags go on every resource the diagram deploys that takes tags (with
	// ManagedBy and Diagram). A resource group's tags also go on everything
	// in it; a resource's own tags win.
	Tags map[string]string `json:"tags,omitempty"`
	// RequiredTags are tags every deployed resource must carry; Review
	// (tags.required, tags.value) checks them.
	RequiredTags []RequiredTag `json:"required_tags,omitempty"`
	// State says where the deployment's state is kept: nil is encrypted on
	// the deploying computer; Azure shares it with everyone who deploys the
	// diagram. Names only, never secrets.
	State     *StateLocation `json:"state,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// RequiredTag is a tag every resource must carry, with the values allowed
// (any, when empty). The first allowed value is what Review's Fix sets.
type RequiredTag struct {
	Name   string   `json:"name"`
	Values []string `json:"values,omitempty"`
}

// TaggableTypes are the resource types the compiler writes tags on.
var TaggableTypes = map[ResourceType]bool{
	TypeScaleSet: true, TypeVirtualMachine: true, TypeManagedIdentity: true, TypeLogAnalytics: true,
	TypeResourceGroup: true, TypeBastion: true, TypeFirewall: true, TypeLoadBalancer: true, TypeNATGateway: true,
	TypePrivateDNSZone: true, TypePrivateEndpoint: true, TypeRouteTable: true, TypeSecurityGroup: true, TypeVPC: true,
	TypeKeyVault: true, TypeBlockStorage: true, TypeFileShare: true, TypeLustre: true, TypeObjectStorage: true,
}

// StateLocation is shared state in Azure Storage: an encrypted blob per
// diagram in Container, its data key wrapped by the Key Vault key Key.
type StateLocation struct {
	Store     string `json:"store"` // "azure"
	Account   string `json:"account"`
	Container string `json:"container"`
	// Key is the Key Vault key's ID (https://<vault>.vault.azure.net/keys/<name>).
	Key string `json:"key"`
}

// StateStoreAzure is the only shared store so far.
const StateStoreAzure = "azure"

// Budget is a monthly budget for everything a diagram deploys.
type Budget struct {
	// Monthly is the amount per month, in Currency.
	Monthly float64 `json:"monthly"`
	// Currency is CAD or USD. Azure measures a budget in the subscription's
	// billing currency, so it should be that one.
	Currency string `json:"currency"`
	// Emails get Azure's alerts at 80% and 100% of actual spend. Without
	// any, Rubix only warns in the app and creates no Azure budget.
	Emails []string `json:"emails,omitempty"`
	// Forecast also alerts when the month is forecast to go over.
	Forecast bool `json:"forecast,omitempty"`
}

// PromotesTo names the production diagram a dev copy is promoted into.
type PromotesTo struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// Environment says how carefully a diagram's deployment is treated.
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvTest        Environment = "test"
	EnvProduction  Environment = "production"
)

// IsProduction reports whether the diagram is production.
func (m Metadata) IsProduction() bool { return m.Environment == EnvProduction }

// Target identifies where a diagram deploys. Which fields apply depends on the
// provider: Azure uses Tenant + Scope (subscription), AWS uses Scope (account
// id), GCP uses Scope (project id). Connection is a local alias that each
// machine resolves to its own credentials; any connection in the same tenant
// can stand in for it.
type Target struct {
	Connection string `json:"connection,omitempty"`
	Tenant     string `json:"tenant,omitempty"`
	Scope      string `json:"scope,omitempty"`
	// ScopeName is the subscription's (or account's) display name, kept for
	// the top bar. Rubix never relies on it.
	ScopeName string `json:"scope_name,omitempty"`
}

// Provider is a supported cloud provider identifier.
type Provider string

const (
	ProviderAzure Provider = "azure"
	ProviderAWS   Provider = "aws"
	ProviderGCP   Provider = "gcp"
)

// ─────────────────────────────────────────────────────────────────────────────
// RESOURCE
// ─────────────────────────────────────────────────────────────────────────────

// Resource represents a single cloud resource node in the diagram graph.
// Type uses dot-notation abstract types (e.g. compute.virtual_machine)
// that are provider-agnostic. The compiler maps these to provider-specific
// Terraform resource types.
//
// ContainerID optionally references the network box (VPC or Subnet) that this
// resource visually and logically lives inside:
//
//	VPC / VNet
//	  └── Subnet
//	        └── VirtualMachine, LoadBalancer, etc.
//
// ResourceGroup is the id of the resource group it deploys into. Blank follows
// the box around it, so a VM is in its network's group unless it says
// otherwise. Read it with ResourceGroupOf, never directly: before v0.9 the
// resource group was itself the outermost container, and files written then
// (container_id naming a resource group) still work.
//
// We do not need a separate ContainerType - IsContainer() derives this from
// the resource Type field. ContainerID is both the visual and logical link.
// The compiler uses ContainerID alongside belongs_to edges to generate the
// correct Terraform resource references.
type Resource struct {
	ID               string         `json:"id"`
	Type             ResourceType   `json:"type"`
	Name             string         `json:"name"`
	Provider         Provider       `json:"provider"`
	Region           string         `json:"region,omitempty"`
	Properties       Properties     `json:"properties"`
	Canvas           CanvasPosition `json:"canvas"`
	ContainerID      string         `json:"container_id,omitempty"`
	ResourceGroup    string         `json:"resource_group,omitempty"`
	ProviderOverride map[string]any `json:"provider_override,omitempty"`
}

// ResourceType is the abstract cloud-agnostic resource type identifier.
// Format: category.specific_type
type ResourceType string

const (
	// Management
	TypeResourceGroup ResourceType = "management.resource_group"

	// Compute
	TypeVirtualMachine ResourceType = "compute.virtual_machine"
	TypeScaleSet       ResourceType = "compute.scale_set" // identical VMs: an HPC compute pool

	// Networking
	TypeVPC           ResourceType = "network.vpc"
	TypeSubnet        ResourceType = "network.subnet"
	TypeSecurityGroup ResourceType = "network.security_group"
	TypeLoadBalancer  ResourceType = "network.load_balancer"
	TypeNATGateway    ResourceType = "network.nat_gateway"
	TypeRouteTable    ResourceType = "network.route_table"
	TypeFirewall      ResourceType = "network.firewall"
	// Azure Bastion: SSH and RDP to VMs from the browser (or the native
	// client) without public IPs on them. Sits alone in AzureBastionSubnet;
	// the Developer SKU has no subnet and sits in the virtual network.
	TypeBastion ResourceType = "network.bastion"
	// A private endpoint: a network card in a subnet that reaches one
	// service (a storage account's blobs, a key vault) privately. Its target
	// is in the diagram (private_link_to) or outside it (pe_target_id).
	TypePrivateEndpoint ResourceType = "network.private_endpoint"
	// A private DNS zone (privatelink.*) that resolves private endpoints'
	// names to their private addresses for the virtual networks linked to it.
	// Not drawn on the canvas; its name is the zone's name.
	TypePrivateDNSZone ResourceType = "network.private_dns_zone"
	// An existing virtual network that someone else owns (usually the
	// organisation's hub): referenced by its Azure ID, never created, changed
	// or destroyed.
	TypeExistingVNet ResourceType = "network.existing_vnet"

	// Storage
	TypeBlockStorage  ResourceType = "storage.block"
	TypeObjectStorage ResourceType = "storage.object"
	TypeFileShare     ResourceType = "storage.fileshare"
	TypeLustre        ResourceType = "storage.lustre" // Azure Managed Lustre

	// Identity
	// A user-assigned managed identity: an Entra ID identity of its own that
	// VMs, scale sets and storage accounts use (uses_identity), so roles can be
	// granted once and outlive the resources that use it.
	TypeManagedIdentity ResourceType = "identity.managed_identity"
	// A custom Azure role: permissions of your own choosing, granted like a
	// built-in role. Not drawn on the canvas; edited from its resource group.
	TypeRoleDefinition ResourceType = "identity.role_definition"
	// An existing Microsoft Entra ID user, group or app (service principal),
	// known by its object ID, so roles can be granted to people and apps.
	// Rubix never creates or changes it; its name is a label for the diagram.
	TypeEntraPrincipal ResourceType = "identity.entra_principal"

	// Security
	// Azure Key Vault: secrets, keys and certificates. Access is by Azure
	// roles only (RBAC), never access policies.
	TypeKeyVault ResourceType = "security.key_vault"

	// Log Analytics workspace. Unless told not to, every resource in the
	// diagram that has logs sends them there (diagnostic settings).
	TypeLogAnalytics ResourceType = "management.log_analytics"
)

// CanvasPosition holds the x/y coordinates of the node on the React Flow canvas.
// Persisted in the IR so diagrams reload with the same layout.
type CanvasPosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	// Width and Height are set only for containers the user has sized. When
	// absent the frontend lays the diagram out automatically.
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

// IsContainer returns true if this resource type renders as a resizable
// bounding box on the canvas. Other resources are dragged inside containers.
//
// We do not need a separate ContainerType - this function derives containerness
// from the resource's own Type. VNet is a subtype of VPC and is inherently a
// container because it is a network boundary. Subnet lives inside VNet.
// ResourceGroup is the top-level Azure container.
func IsContainer(t ResourceType) bool {
	switch t {
	case TypeResourceGroup, TypeVPC, TypeSubnet:
		return true
	}
	return false
}

// ─────────────────────────────────────────────────────────────────────────────
// PROPERTIES
//
// Union struct covering all possible fields across all resource types.
// Fields are omitted from JSON when empty/zero so the IR stays clean.
// The compiler reads only the fields relevant to the resource type.
//
// VM SIZE OVERRIDE NOTE:
// The abstract VMSize (t-shirt size) is the default selection in the UI.
// The Properties Panel shows a dynamic table of all available instance types
// fetched from the provider API (Azure: /vmSizes, AWS: ec2 describe-instance-types,
// GCP: machine types). When a user picks a specific type from that table it is
// stored in ProviderOverride["size"] and takes precedence at compile time.
// ─────────────────────────────────────────────────────────────────────────────

type Properties struct {
	// Azure holds the settings that only Azure has, or whose values are Azure's
	// own names. They're under "azure" in a saved diagram, and read here as if
	// they were fields of Properties.
	AzureProperties `json:"azure,omitzero"`

	// ── Management: Resource Group ─────────────────────────────────────────
	Tags map[string]string `json:"tags,omitempty"`

	// ── Compute: Virtual Machine ───────────────────────────────────────────
	OS            string `json:"os,omitempty"`
	OSArch        string `json:"os_arch,omitempty"`
	AdminUsername string `json:"admin_username,omitempty"`
	AdminPassword string `json:"admin_password,omitempty"`
	// CredentialVault is the id of a key vault in the diagram. For Windows,
	// Terraform generates the admin password and keeps it there as the secret
	// "<name>-admin-password", so the password is never written down.
	CredentialVault  string `json:"credential_vault,omitempty"`
	SSHKey           string `json:"ssh_key,omitempty"` // public key text ("ssh-ed25519 AAAA… user@host"), not a file path
	PublicIP         bool   `json:"public_ip,omitempty"`
	UserData         string `json:"user_data,omitempty"`
	CustomData       string `json:"custom_data,omitempty"`
	RootVolumeGB     int    `json:"root_volume_gb,omitempty"`
	AvailabilityZone string `json:"availability_zone,omitempty"`
	PrivateIP        string `json:"private_ip,omitempty"`    // static private address; blank = dynamic
	IPForwarding     bool   `json:"ip_forwarding,omitempty"` // forwards traffic for others (firewall, router)

	// ── Compute: Scale Set ─────────────────────────────────────────────────
	// A scale set uses the VM fields above (size, OS, key, disk...) for every
	// instance, plus these.
	Instances    int           `json:"instances,omitempty"`      // how many VMs; 0 keeps the pool empty
	Spot         bool          `json:"spot,omitempty"`           // Azure Spot: spare capacity at a discount, can be taken back
	SpotMaxPrice float64       `json:"spot_max_price,omitempty"` // USD per hour per VM; 0 = up to the regular price
	DataDisks    []DataDiskRef `json:"data_disks,omitempty"`

	// ── Networking: VPC / VNet ─────────────────────────────────────────────
	CIDRBlock       string   `json:"cidr_block,omitempty"`
	AdditionalCIDRs []string `json:"additional_cidrs,omitempty"`
	DNSSupport      bool     `json:"dns_support,omitempty"`
	DNSHostnames    bool     `json:"dns_hostnames,omitempty"`
	DNSServers      []string `json:"dns_servers,omitempty"`

	// ── Networking: Subnet ─────────────────────────────────────────────────
	// CIDRBlock is reused from VPC section above
	Public     bool   `json:"public,omitempty"`
	NATGateway string `json:"nat_gateway,omitempty"`

	// ── Networking: Security Group (description also used by custom roles) ─
	SecurityGroupDescription string         `json:"description,omitempty"`
	IngressRules             []SecurityRule `json:"ingress,omitempty"`
	EgressRules              []SecurityRule `json:"egress,omitempty"`

	// ── Networking: Route Table ────────────────────────────────────────────
	// Subnets use it with routed_by edges.
	Routes []RouteEntry `json:"routes,omitempty"`

	// ── Networking: Azure Firewall ─────────────────────────────────────────
	FirewallRules []FirewallRule `json:"firewall_rules,omitempty"`

	// ── Networking: Load Balancer ──────────────────────────────────────────
	LBType          LBType `json:"lb_type,omitempty"`
	Internal        bool   `json:"internal,omitempty"`
	Protocol        string `json:"protocol,omitempty"`
	Port            int    `json:"port,omitempty"`
	HealthCheckPath string `json:"health_check_path,omitempty"`

	// ── Storage: Block (Managed Disk / EBS / Persistent Disk) ─────────────
	// DiskType: abstract type - compiler maps to DiskSKU.
	// DiskSKU: provider-specific SKU - set when user wants explicit control.
	// IOPS / ThroughputMBps: only for UltraSSD (Azure), io1/io2 (AWS), pd-extreme (GCP).
	// MultiAttach: allow attachment to multiple VMs - AWS io1/io2 only.
	SizeGB         int      `json:"size_gb,omitempty"`
	DiskType       DiskType `json:"disk_type,omitempty"`
	IOPS           int      `json:"iops,omitempty"`
	ThroughputMBps int      `json:"throughput_mbps,omitempty"`
	Encrypted      bool     `json:"encrypted,omitempty"`
	MultiAttach    bool     `json:"multi_attach,omitempty"`

	// ── Storage: Object (Blob / S3 / GCS) ─────────────────────────────────
	// StorageClass: abstract tier - compiler maps to provider value.
	// AccountKind / AccountReplication: Azure-specific.
	// Versioning / PublicAccess / StaticWebsite: cross-cloud.
	StorageClass      StorageClass `json:"storage_class,omitempty"`
	Versioning        bool         `json:"versioning,omitempty"`
	PublicAccess      bool         `json:"public_access,omitempty"`
	ObjectReplication bool         `json:"object_replication,omitempty"`
	StaticWebsite     bool         `json:"static_website,omitempty"`

	// ── Storage: File Share ────────────────────────────────────────────────
	// Azure: azurerm_storage_share inside azurerm_storage_account
	// AWS:   aws_efs_file_system (Elastic File System)
	// GCP:   google_filestore_instance
	//
	// FileShareSKU + FileShareProtocol drive which Terraform resource is used.
	// Premium + NFS on Azure requires FileStorage account kind.
	FileShareSizeGB   int               `json:"file_share_size_gb,omitempty"`
	FileShareProtocol FileShareProtocol `json:"file_share_protocol,omitempty"`
	BackupEnabled     bool              `json:"backup_enabled,omitempty"`

	// ── Security: Key Vault ────────────────────────────────────────────────
	// Log Analytics workspace.
	LogRetentionDays int `json:"log_retention_days,omitempty"` // 30 (default) to 730
	// LogCollect "none" stops the diagram's resources sending their logs
	// here; empty (default) sends them all.
	LogCollect string `json:"log_collect,omitempty"`
}

// AzureProperties are the settings under "azure" in a resource's properties.
//
// A setting is shared (in Properties) when it means the same, with the same
// values, on at least two of Azure, AWS and Google Cloud. Otherwise it goes
// here, and another cloud's in a section of its own.
type AzureProperties struct {
	// ── Compute: Virtual Machine ───────────────────────────────────────────
	Size VMSize `json:"size,omitempty"`
	// Own image instead of the built-in one for OS (see image.go). OS still
	// says Linux or Windows.
	ImageID  string `json:"image_id,omitempty"`  // managed or Compute Gallery image, by resource ID
	ImageURN string `json:"image_urn,omitempty"` // Marketplace: publisher:offer:sku:version
	// ImagePlan: the Marketplace image is sold with a purchase plan (its
	// publisher, offer and SKU); ImageAcceptTerms has Rubix accept its terms
	// in the subscription.
	ImagePlan               bool           `json:"image_plan,omitempty"`
	ImageAcceptTerms        bool           `json:"image_accept_terms,omitempty"`
	PublicIPSKU             PublicIPSKU    `json:"public_ip_sku,omitempty"`
	RootVolumeSKU           DiskSKU        `json:"root_volume_sku,omitempty"`
	AvailabilitySet         string         `json:"availability_set,omitempty"`
	UltraSSDEnabled         bool           `json:"ultra_ssd_enabled,omitempty"`
	AcceleratedNetworking   bool           `json:"accelerated_networking,omitempty"`
	BootDiagnostics         bool           `json:"boot_diagnostics,omitempty"`
	EncryptionAtHost        bool           `json:"encryption_at_host,omitempty"`
	ProximityPlacementGroup string         `json:"proximity_placement_group,omitempty"`
	IdentityType            VMIdentityType `json:"identity_type,omitempty"`
	// EntraLogin lets people sign in to a VM with their Microsoft Entra ID
	// account (AADSSHLoginForLinux or AADLoginForWindows). Azure needs the VM's
	// system-assigned identity for it. Who may sign in is granted with the
	// Virtual Machine User Login and Administrator Login roles.
	EntraLogin bool `json:"entra_login,omitempty"`

	// ── Compute: Scale Set ─────────────────────────────────────────────────
	SpotEviction string        `json:"spot_eviction,omitempty"` // Delete (default) | Deallocate
	VMExtensions []VMExtension `json:"vm_extensions,omitempty"`

	// ── Networking: VPC / VNet ─────────────────────────────────────────────
	EnableDDOSProtection bool `json:"enable_ddos_protection,omitempty"`

	// ── Networking: Existing VNet ──────────────────────────────────────────
	// Its address space is cidr_block and additional_cidrs, typed in as the
	// owner declares them. Peerings with it follow hub_peering.
	ExistingID        string `json:"existing_id,omitempty"`         // Azure resource ID of the VNet
	HubPeering        string `json:"hub_peering,omitempty"`         // spoke_only (default) | both | managed_elsewhere
	HubSideReady      bool   `json:"hub_side_ready,omitempty"`      // spoke_only: the owner has created their half
	UseRemoteGateways bool   `json:"use_remote_gateways,omitempty"` // spokes use its VPN/ExpressRoute gateway
	// HubFirewallIP is the private address of the firewall in this network.
	// Routes name it by this resource's id (RouteEntry.NextHopFirewall), so
	// they follow when it changes. FirewallAllow is what the design needs
	// through it beyond what Rubix works out: "host" or "host:port".
	HubFirewallIP string   `json:"hub_firewall_ip,omitempty"`
	FirewallAllow []string `json:"firewall_allow,omitempty"`
	// HubSecured: a Virtual WAN hub whose firewall takes its networks' internet
	// traffic (routing intent). The hub hands them that route; they need no
	// route table.
	HubSecured bool `json:"hub_secured,omitempty"`
	// Shared private DNS: the resource group that holds the organisation's
	// privatelink zones, who registers endpoints in them (Rubix, or an Azure
	// Policy of theirs), and the DNS servers spokes should use.
	HubDNSZones    string   `json:"hub_dns_zones,omitempty"`
	HubDNSByPolicy bool     `json:"hub_dns_by_policy,omitempty"`
	HubDNSServers  []string `json:"hub_dns_servers,omitempty"`

	// ── Networking: Private DNS zone ───────────────────────────────────────
	// ZoneHub is the existing network whose owner has this zone (among its
	// hub_dns_zones). Rubix then uses it and never creates or links it.
	ZoneHub string `json:"zone_hub,omitempty"`

	// ── Networking: Subnet ─────────────────────────────────────────────────
	ServiceEndpoints               []string `json:"service_endpoints,omitempty"`
	PrivateEndpointNetworkPolicies string   `json:"private_endpoint_network_policies,omitempty"`

	// ── Identity: custom role ──────────────────────────────────────────────
	// Permissions in Azure's form: "Microsoft.Storage/storageAccounts/read",
	// with * wildcards. Data actions act on data (blobs, files, secrets).
	RoleActions        []string `json:"role_actions,omitempty"`
	RoleNotActions     []string `json:"role_not_actions,omitempty"`
	RoleDataActions    []string `json:"role_data_actions,omitempty"`
	RoleNotDataActions []string `json:"role_not_data_actions,omitempty"`
	// RoleAssignableAt: where the role can be granted: its resource group
	// (default) or the whole subscription.
	RoleAssignableAt RoleAssignableAt `json:"role_assignable_at,omitempty"`
	// Entra principals (TypeEntraPrincipal)
	EntraObjectID string    `json:"entra_object_id,omitempty"`
	EntraKind     EntraKind `json:"entra_kind,omitempty"`

	// ── Networking: NAT Gateway ────────────────────────────────────────────
	// Subnets send outbound traffic through it with egress_via edges.
	IdleTimeoutMinutes int `json:"idle_timeout_minutes,omitempty"` // 4-120, Azure's default 4

	// ── Networking: Azure Firewall ─────────────────────────────────────────
	// Sits in a subnet named AzureFirewallSubnet; rules go into its policy.
	FirewallTier    string `json:"firewall_tier,omitempty"`     // basic | standard | premium
	ThreatIntelMode string `json:"threat_intel_mode,omitempty"` // Alert | Deny | Off

	// ── Networking: Azure Bastion ──────────────────────────────────────────
	// Sits in a subnet named AzureBastionSubnet (Developer: in the VNet).
	BastionSKU       string `json:"bastion_sku,omitempty"`       // developer | basic | standard | premium
	BastionTunneling bool   `json:"bastion_tunneling,omitempty"` // native client (az network bastion ssh/tunnel); Standard and Premium

	// ── Networking: Private endpoint ───────────────────────────────────────
	// PESubresource is the part of the target it reaches: blob, file, dfs,
	// queue, table or web on a storage account, vault on a key vault.
	PESubresource string `json:"pe_subresource,omitempty"`
	// PETargetID is the Azure resource ID of a target outside the diagram.
	PETargetID string `json:"pe_target_id,omitempty"`

	// ── Networking: Load Balancer ──────────────────────────────────────────
	LBSKU LBSKU `json:"lb_sku,omitempty"`

	// ── Storage: Block (Managed Disk / EBS / Persistent Disk) ─────────────
	DiskSKU         DiskSKU         `json:"disk_sku,omitempty"`
	EncryptionKeyID string          `json:"encryption_key_id,omitempty"`
	SnapshotID      string          `json:"snapshot_id,omitempty"`
	CachingMode     DiskCachingMode `json:"caching_mode,omitempty"`

	// ── Storage: Object (Blob / S3 / GCS) ─────────────────────────────────
	// BlobSoftDeleteDays keeps deleted blobs and containers recoverable for
	// this many days (1-365); 0 is off.
	BlobSoftDeleteDays int `json:"blob_soft_delete_days,omitempty"`
	// BlobContainers are private containers created in the account.
	BlobContainers        []string `json:"blob_containers,omitempty"`
	AllowBlobPublicAccess bool     `json:"allow_blob_public_access,omitempty"`
	// SharedKeyAccess keeps the account's access keys working. Off by
	// default: data access then needs Microsoft Entra ID (roles), not keys.
	SharedKeyAccess bool `json:"shared_key_access,omitempty"`
	// StorageNetwork: "" (all networks) or "private" (no public access:
	// reached through private endpoints only).
	StorageNetwork        string             `json:"storage_network,omitempty"`
	AccountKind           StorageAccountKind `json:"account_kind,omitempty"`
	AccountReplication    StorageReplication `json:"account_replication,omitempty"`
	MinTLSVersion         string             `json:"min_tls_version,omitempty"`
	LargeFileShareEnabled bool               `json:"large_file_share_enabled,omitempty"`

	// ── Storage: File Share ────────────────────────────────────────────────
	FileShareSKU        FileShareSKU        `json:"file_share_sku,omitempty"`
	FileShareAccessTier FileShareAccessTier `json:"file_share_access_tier,omitempty"`
	BackupPolicyID      string              `json:"backup_policy_id,omitempty"`

	// ── Storage: Azure Managed Lustre ──────────────────────────────────────
	// A parallel file system in its own subnet. Throughput is per TiB, and
	// each tier has its own minimum size and step (see LustreTiers).
	// AvailabilityZone (above) picks its zone; "1" when blank.
	LustreThroughput string `json:"lustre_throughput,omitempty"` // MB/s per TiB: "40", "125", "250" or "500"

	// ── Security: Key Vault ────────────────────────────────────────────────
	LogDailyCapGB float64 `json:"log_daily_cap_gb,omitempty"` // 0: no cap
	KeyVaultSKU   string  `json:"kv_sku,omitempty"`           // "standard" (default) or "premium" (HSM-backed keys)
	// Days a deleted vault or secret can be recovered: 7 to 90, 90 when 0.
	KeyVaultSoftDeleteDays int `json:"kv_soft_delete_days,omitempty"`
	// KeyVaultPurgeProtectionOff lets deleted items be purged before the
	// soft-delete period ends. Purge protection is on unless this is set; it
	// can't be turned off again once a vault has it.
	KeyVaultPurgeProtectionOff bool `json:"kv_purge_protection_off,omitempty"`
	// KeyVaultKeys are RSA keys created in the vault for wrapping data keys
	// (shared state); the key never leaves the vault.
	KeyVaultKeys []string `json:"kv_keys,omitempty"`
	// KeyVaultNetwork: "" (all networks), "selected" (the subnets of what
	// reads from it, and KeyVaultAllowedIPs) or "private" (no public access:
	// needs private endpoints, which come with private networking).
	KeyVaultNetwork    string   `json:"kv_network,omitempty"`
	KeyVaultAllowedIPs []string `json:"kv_allowed_ips,omitempty"`
	LustreCapacityTiB  int      `json:"lustre_capacity_tib,omitempty"`  // a multiple of the tier's step
	MaintenanceDay     string   `json:"maintenance_day,omitempty"`      // Sunday..Saturday; Saturday when blank
	MaintenanceTimeUTC string   `json:"maintenance_time_utc,omitempty"` // HH:MM; 22:00 when blank
	// Blob integration (a uses_blob connection to a storage account): the
	// container files are imported from and exported to, the container for
	// its logs, and the path prefix imported ("/" for all).
	LustreBlobContainer string `json:"lustre_blob_container,omitempty"` // "lustre" when blank
	LustreLogsContainer string `json:"lustre_logs_container,omitempty"` // "lustre-logs" when blank
	LustreImportPrefix  string `json:"lustre_import_prefix,omitempty"`  // "/" when blank
}

// LustreTier is one Azure Managed Lustre throughput tier: its smallest size,
// the step sizes go up in, and the largest size without a support request.
type LustreTier struct{ MinTiB, StepTiB, MaxTiB int }

// LustreTiers maps MB/s per TiB to the tier's sizes.
var LustreTiers = map[string]LustreTier{
	"40":  {48, 48, 1536},
	"125": {16, 16, 512},
	"250": {8, 8, 256},
	"500": {4, 4, 128},
}

// ─────────────────────────────────────────────────────────────────────────────
// PROPERTY ENUMS
// ─────────────────────────────────────────────────────────────────────────────

// VMSize is a VM or scale set size: the exact Azure size (Standard_D2s_v5).
// Diagrams saved before v0.5 may hold a t-shirt size (tiny…xlarge) or an
// exact size in ProviderOverride["size"]; both still compile, and the editor
// rewrites them as the exact size when it opens the diagram.
type VMSize string

// LegacyVMSizes is what each old t-shirt size deploys as.
var LegacyVMSizes = map[VMSize]string{
	VMSizeTiny:   "Standard_B1ls",
	VMSizeSmall:  "Standard_B1s",
	VMSizeMedium: "Standard_B2s",
	VMSizeLarge:  "Standard_B4ms",
	VMSizeXLarge: "Standard_B8ms",
}

var azureVMSize = regexp.MustCompile(`^Standard_[A-Za-z0-9_-]+$`)

// IsAzureVMSize says whether s looks like an Azure size name (Standard_…).
func IsAzureVMSize(s string) bool { return azureVMSize.MatchString(s) }

const (
	VMSizeTiny   VMSize = "tiny"   // Azure: Standard_B1ls  AWS: t3.nano   GCP: e2-micro
	VMSizeSmall  VMSize = "small"  // Azure: Standard_B1s   AWS: t3.micro  GCP: e2-small
	VMSizeMedium VMSize = "medium" // Azure: Standard_B2s   AWS: t3.small  GCP: e2-medium
	VMSizeLarge  VMSize = "large"  // Azure: Standard_B4ms  AWS: t3.medium GCP: e2-standard-4
	VMSizeXLarge VMSize = "xlarge" // Azure: Standard_B8ms  AWS: t3.large  GCP: e2-standard-8
)

// EntraKind is what an Entra principal is.
type EntraKind string

const (
	EntraGroup EntraKind = "group"
	EntraUser  EntraKind = "user"
	EntraApp   EntraKind = "service_principal"
)

// PrincipalType is the Azure principal type for a role assignment.
func (k EntraKind) PrincipalType() string {
	switch k {
	case EntraUser:
		return "User"
	case EntraApp:
		return "ServicePrincipal"
	}
	return "Group"
}

// RoleAssignableAt is where a custom role can be granted.
type RoleAssignableAt string

const (
	RoleAssignableResourceGroup RoleAssignableAt = ""
	RoleAssignableSubscription  RoleAssignableAt = "subscription"
)

// VMIdentityType says whether a resource gets a system-assigned managed
// identity (one Azure creates with the resource and deletes with it).
// User-assigned identities are their own resources, connected with
// uses_identity, so "user_assigned" here only means "no system-assigned one"
// and needs such a connection.
type VMIdentityType string

const (
	VMIdentityNone           VMIdentityType = ""
	VMIdentitySystemAssigned VMIdentityType = "system_assigned"
	VMIdentityUserAssigned   VMIdentityType = "user_assigned"
)

// VMExtension represents a VM extension to install.
// e.g. Azure Monitor Agent, Custom Script Extension.
type VMExtension struct {
	Name               string `json:"name"`
	Publisher          string `json:"publisher"`
	Type               string `json:"type"`
	TypeHandlerVersion string `json:"type_handler_version"`
}

// DataDiskRef references a BlockStorage resource to attach to a VM.
// LUN determines the device order (0, 1, 2...).
type DataDiskRef struct {
	DiskID  string          `json:"disk_id"`
	LUN     int             `json:"lun"`
	Caching DiskCachingMode `json:"caching,omitempty"`
}

// PublicIPSKU is the SKU for a public IP address.
type PublicIPSKU string

const (
	PublicIPSKUBasic    PublicIPSKU = "basic"
	PublicIPSKUStandard PublicIPSKU = "standard"
)

// LBType is from older diagrams. Every load balancer Rubix makes on Azure is
// layer 4, so it isn't offered: an application (layer 7) one needs Application
// Gateway, which is a resource of its own.
type LBType string

const (
	LBTypeApplication LBType = "application"
	LBTypeNetwork     LBType = "network"
)

// LBSKU is the SKU of the load balancer.
type LBSKU string

const (
	LBSKUBasic    LBSKU = "basic"
	LBSKUStandard LBSKU = "standard"
)

// DiskType is the abstract block storage type.
// Compiler maps this to a provider-specific DiskSKU.
type DiskType string

const (
	DiskTypeSSD     DiskType = "ssd"     // General purpose SSD
	DiskTypeHDD     DiskType = "hdd"     // Standard HDD
	DiskTypePremium DiskType = "premium" // Premium SSD
	DiskTypeUltra   DiskType = "ultra"   // Ultra high performance
	DiskTypeArchive DiskType = "archive" // Lowest cost
)

// DiskSKU is the provider-specific disk SKU.
// Used when DiskType abstraction is not granular enough.
type DiskSKU string

const (
	// Azure Managed Disk SKUs
	DiskSKUAzurePremiumLRS     DiskSKU = "Premium_LRS"
	DiskSKUAzureStandardLRS    DiskSKU = "Standard_LRS"
	DiskSKUAzureStandardSSDLRS DiskSKU = "StandardSSD_LRS"
	DiskSKUAzureStandardSSDZRS DiskSKU = "StandardSSD_ZRS"
	DiskSKUAzurePremiumZRS     DiskSKU = "Premium_ZRS"
	DiskSKUAzureUltraSSDLRS    DiskSKU = "UltraSSD_LRS"

	// AWS EBS Volume Types
	DiskSKUAWSGP3 DiskSKU = "gp3"
	DiskSKUAWSGP2 DiskSKU = "gp2"
	DiskSKUAWSIO1 DiskSKU = "io1"
	DiskSKUAWSIO2 DiskSKU = "io2"
	DiskSKUAWSST1 DiskSKU = "st1"
	DiskSKUAWSSC1 DiskSKU = "sc1"

	// GCP Persistent Disk Types
	DiskSKUGCPSSD      DiskSKU = "pd-ssd"
	DiskSKUGCPStandard DiskSKU = "pd-standard"
	DiskSKUGCPBalanced DiskSKU = "pd-balanced"
	DiskSKUGCPExtreme  DiskSKU = "pd-extreme"
)

// DiskCachingMode controls host caching on a disk attachment.
type DiskCachingMode string

const (
	DiskCachingNone      DiskCachingMode = "none"
	DiskCachingReadOnly  DiskCachingMode = "read_only"
	DiskCachingReadWrite DiskCachingMode = "read_write"
)

// StorageClass is the abstract object storage access tier.
type StorageClass string

const (
	StorageClassStandard   StorageClass = "standard"   // Azure: Hot    AWS: STANDARD      GCP: STANDARD
	StorageClassInfrequent StorageClass = "infrequent" // Azure: Cool   AWS: STANDARD_IA   GCP: NEARLINE
	StorageClassCold       StorageClass = "cold"       // Azure: Cold   AWS: GLACIER_IR    GCP: COLDLINE
	StorageClassArchive    StorageClass = "archive"    // Azure: Cold (accounts have no Archive tier; blobs do) AWS: DEEP_ARCHIVE GCP: ARCHIVE
)

// StorageAccountKind is Azure-specific storage account kind.
type StorageAccountKind string

const (
	StorageKindStorageV2        StorageAccountKind = "StorageV2"
	StorageKindBlobStorage      StorageAccountKind = "BlobStorage"
	StorageKindBlockBlobStorage StorageAccountKind = "BlockBlobStorage"
	StorageKindFileStorage      StorageAccountKind = "FileStorage"
)

// StorageReplication is the replication strategy for Azure storage accounts.
type StorageReplication string

const (
	StorageReplicationLRS   StorageReplication = "LRS"
	StorageReplicationGRS   StorageReplication = "GRS"
	StorageReplicationZRS   StorageReplication = "ZRS"
	StorageReplicationGZRS  StorageReplication = "GZRS"
	StorageReplicationRAGRS StorageReplication = "RAGRS"
	// RAGZRS: geo-zone redundant with read access to the secondary.
	StorageReplicationRAGZRS StorageReplication = "RAGZRS"
)

// FileShareProtocol is the protocol used to access the file share.
type FileShareProtocol string

const (
	FileShareProtocolSMB FileShareProtocol = "SMB" // Windows/Linux - Azure default
	FileShareProtocolNFS FileShareProtocol = "NFS" // Linux only - requires Premium on Azure
)

// FileShareSKU is the performance tier for a file share.
type FileShareSKU string

const (
	FileShareSKUStandard      FileShareSKU = "standard"             // Azure: Standard (StorageV2)
	FileShareSKUPremium       FileShareSKU = "premium"              // Azure: Premium (FileStorage)
	FileShareSKUAWSStandard   FileShareSKU = "efs_standard"         // AWS: EFS Standard
	FileShareSKUAWSOneZone    FileShareSKU = "efs_one_zone"         // AWS: EFS One Zone
	FileShareSKUGCPBasic      FileShareSKU = "filestore_basic"      // GCP: Filestore Basic
	FileShareSKUGCPEnterprise FileShareSKU = "filestore_enterprise" // GCP: Filestore Enterprise
)

// FileShareAccessTier is Azure-specific access tier for file shares.
type FileShareAccessTier string

const (
	FileShareAccessTierTransactionOptimized FileShareAccessTier = "transaction_optimized"
	FileShareAccessTierHot                  FileShareAccessTier = "hot"
	FileShareAccessTierCool                 FileShareAccessTier = "cool"
	FileShareAccessTierPremium              FileShareAccessTier = "premium"
)

// SecurityRule defines a single ingress or egress rule on a security group.
type SecurityRule struct {
	Name        string `json:"name,omitempty"`
	Protocol    string `json:"protocol"` // "tcp" | "udp" | "*" (all)
	FromPort    int    `json:"from_port"`
	ToPort      int    `json:"to_port"`
	CIDR        string `json:"cidr"`
	Description string `json:"description,omitempty"`
	Priority    int    `json:"priority,omitempty"`  // Azure NSG rule priority (100-4096)
	Direction   string `json:"direction,omitempty"` // "inbound" | "outbound"
	Action      string `json:"action,omitempty"`    // "allow" | "deny"
}

// RouteEntry is one user-defined route in a route table.
type RouteEntry struct {
	Name          string `json:"name"`
	AddressPrefix string `json:"address_prefix"` // destination, e.g. 0.0.0.0/0 or 10.2.0.0/16
	NextHopType   string `json:"next_hop_type"`  // see NextHop* below
	NextHopIP     string `json:"next_hop_ip,omitempty"`
	// NextHopFirewall names an Azure Firewall in the diagram, or an existing
	// network whose hub_firewall_ip is set, instead of an IP:
	// the compiler uses its private address.
	NextHopFirewall string `json:"next_hop_firewall,omitempty"`
}

// FirewallRule is one Azure Firewall rule. The firewall denies everything no
// rule allows; rules allow (network, application) or forward (dnat).
type FirewallRule struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`     // see FirewallRule* below
	Protocol string `json:"protocol"` // network: tcp|udp|icmp|any; application: https|http; dnat: tcp|udp
	Source   string `json:"source"`   // address range, or * for any
	// Network rules: where it may go, and which ports.
	Destination string `json:"destination,omitempty"` // address range, or *
	Ports       string `json:"ports,omitempty"`       // "443", "8000-8100" or *; for dnat the public port
	// Application rules: the domain names it may reach (wildcards like *.ubuntu.com).
	FQDNs []string `json:"fqdns,omitempty"`
	// DNAT rules: the private address and port the public port is forwarded to.
	TranslatedAddress string `json:"translated_address,omitempty"`
	TranslatedPort    int    `json:"translated_port,omitempty"`
}

// Firewall rule kinds.
const (
	FirewallRuleNetwork     = "network"
	FirewallRuleApplication = "application"
	FirewallRuleDNAT        = "dnat"
)

// Subnet names Azure requires for an Azure Firewall.
const (
	FirewallSubnetName           = "AzureFirewallSubnet"
	FirewallManagementSubnetName = "AzureFirewallManagementSubnet"
	// BastionSubnetName is the subnet Azure requires for Azure Bastion.
	BastionSubnetName = "AzureBastionSubnet"
)

// Next hop types a user route can use.
const (
	NextHopVirtualAppliance = "VirtualAppliance" // a VM or firewall at NextHopIP
	NextHopInternet         = "Internet"
	NextHopVnetLocal        = "VnetLocal"
	NextHopNone             = "None" // drop the traffic
)

// ─────────────────────────────────────────────────────────────────────────────
// EDGES
// ─────────────────────────────────────────────────────────────────────────────

// Edge represents a directed relationship between two Resource nodes.
// The Relationship field drives compiler behaviour.
type Edge struct {
	ID           string       `json:"id"`
	Source       string       `json:"source"`
	Target       string       `json:"target"`
	Relationship Relationship `json:"relationship"`
	Properties   EdgeProps    `json:"properties,omitempty"`
}

// Relationship defines the semantic meaning of an edge.
type Relationship string

const (
	RelBelongsTo   Relationship = "belongs_to"
	RelDeployedIn  Relationship = "deployed_in"
	RelProtectedBy Relationship = "protected_by"
	RelMounts      Relationship = "mounts"
	RelReadsFrom   Relationship = "reads_from"
	// RelWritesTo: a VM or scale set writes to storage, a share, Lustre or a
	// key vault. Like reads_from it carries traffic, and with an identity it
	// becomes a role assignment (a Contributor or Officer data role).
	RelWritesTo Relationship = "writes_to"
	// RelUsesBlob: an Azure Managed Lustre file system → the storage account
	// it imports files from and exports them to (Blob integration).
	RelUsesBlob   Relationship = "uses_blob"
	RelRoutesTo   Relationship = "routes_to"
	RelEgressVia  Relationship = "egress_via"
	RelPeeredWith Relationship = "peered_with" // VNet ↔ VNet, either direction
	RelRoutedBy   Relationship = "routed_by"   // subnet → route table
	// RelUsesIdentity: a VM, scale set or storage account → the user-assigned
	// managed identity it runs as (one resource can use several).
	RelUsesIdentity Relationship = "uses_identity"
	// RelHasRole: a principal (managed identity, or a resource with its
	// system-assigned identity) → the resource it holds a role on. The role's
	// name is in the edge's properties: {"role": "Storage Blob Data Reader"}.
	RelHasRole Relationship = "has_role"
	// Private networking: an endpoint reaches its target privately and
	// registers its address in a private DNS zone; a zone is linked to the
	// virtual networks that resolve names through it.
	RelPrivateLinkTo Relationship = "private_link_to" // private endpoint → storage account or key vault
	RelRegistersIn   Relationship = "registers_in"    // private endpoint → private DNS zone
	RelLinkedTo      Relationship = "linked_to"       // private DNS zone → virtual network
)

// EdgeProps holds optional metadata on an edge.
type EdgeProps map[string]any
