package ir

import (
    "time"
)

// Current IR schema version
// Increment when making breaking changes to the schema
const Version = "1.0.0"

// -------------------------------------
// Top Level
// -------------------------------------

// Diagram is the root object of every Rubix diagram file.
// Serialises to/from diagram.ir.json on disk.
type Diagram struct {
    Schema    string     `json:"$schema,omitempty"`
    Version   string     `json:"version"`
    Metadata  Metadata   `json:"metadata"`
    Resources []Resource `json:"resources"`
    Edges     []Edge     `json:"edges"`
}

// ------------------------------------
// Metadata
// ------------------------------------

// Metadata holds diagram-level information.
type Metadata struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description,omitempty"`
    Provider    Provider  `json:"provider"`
    Region      string     `json:"region"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// Provider is a supported cloud provider identifier.
type Provider string

const (
    ProviderAWS      Provider = "aws"
    ProviderAzure    Provider = "azure"
    ProviderGCP      Provider = "gcp"
)

// ------------------------------------
// Resource
// ------------------------------------

// Resource represents a single cloud resource node in the diagram graph.
// Type uses dot-notation abstract types (e.g. compute.virtual_machine)
// that are provider-agnostic. The compiler maps these to provider-specific
// Terraform resource types.
//
// ContainerID optionally references a container resource (ResourceGroup, VPC,
// or Subnet) that this resource visually and logically lives inside.
//
// Container hierarchy:
//
//	ResourceGroup
//	  └── VPC / VNet
//	        └── Subnet
//	              └── VirtualMachine, LoadBalancer, etc.
//
// We do not need a separate ContainerType - IsContainer() derives this from
// the resource Type field. ContainerID is both the visual and logical link.
// The compiler uses ContainerID alongside belongs_to edges to generate the
// correct Terraform resource references.

type Resource struct {
    ID                string      `json:"id"`
    Type              ResourceType `json:"type"`
    Name              string      `json:"name"`
    Provider          Provider  `json:"provider"`
    Region            string      `json:"region"`
    Properties        Properties  `json:"properties"`
    Canvas            CanvasPosition `json:"canvas"`
    ContainerID       string      `json:"container_id,omitempty"`
    ProviderOverrider map[string]any `json:"provider_overrider,omitempty"`
}

// ResourceType is the abstract cloud-agnostic resource type identifier.
// Format: category.specific_type

type ResourceType string

const (
    // Management
    TypeResourceGroup  ResourceType = "management.resource_group"

    // Compute
    TypeVirtualMachine ResourceType = "compute.virtual_machine"

    // Networking
    TypeVPC            ResourceType = "networking.vpc"
    TypeSubnet         ResourceType = "networking.subnet"
    TypeSecurityGroup  ResourceType = "networking.security_group"
    TypeLoadBalancer   ResourceType = "networking.load_balancer"

    // Storage
    TypeBlockStorage   ResourceType = "storage.block"
    TypeObjectStorage  ResourceType = "storage.object"
    TypeFileShare      ResourceType = "storage.fileshare"
)

// CanvasPosition holds the x/y coordinates of the node to the React Flow canvas.
// Persisted in the IR so the diagrams reload with the same layout.

type CanvasPosition struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
// ----------------------------------------------------------------------------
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
// ----------------------------------------------------------------------------

type Properties struct {
    
    // Management: Resource Group
    Tags map[string]string `json:"tags,omitempty"`

    // Compute: Virtual Machine
    // Size uses abstract t-shirt sizing: tiny/small/medium/large/xlarge
    // Compiler maps to provider-specific instance type.
    // Power users override via ProviderOverride.
    Size                    VMSize         `json:"size,omitempty"`
    OS                      string         `json:"os,omitempty"` // e.g. "ubuntu-22.04"
    OSArch                  string         `json:"os_arch,omitempty"` // e.g. "x86_64", "arm64"
    AdminUsername           string         `json:"admin_username,omitempty"`
    AdminPassword           string         `json:"admin_password,omitempty"`
    SSHKey                  string         `json:"ssh_key,omitempty"`
    PublicIP                bool           `json:"public_ip,omitempty"`
    PublicIPSKU             PublicIPSKU    `json:"public_ip_sku,omitempty"`
    UserData                string         `json:"user_data,omitempty"`
    CustomData              string         `json:"custom_data,omitempty"`
    RootVolumeGB            int            `json:"root_volume_gb,omitempty"`
    RootVolumeSKU           string         `json:"root_volume_sku,omitempty"`
    AvailabilityZone        string         `json:"availability_zone,omitempty"`
    AvailabilitySet         string         `json:"availability_set,omitempty"`
    UltraSSDEnabled         bool           `json:"ultra_ssd_enabled,omitempty"` // Azure-specific, but non-breaking to include in all providers
    AcceleratedNetworking   bool           `json:"accelerated_networking,omitempty"`
    BootDiagnostics         bool           `json:"boot_diagnostics,omitempty"`
    EncryptAtHost           bool           `json:"encrypt_at_host,omitempty"`
    ProximityPlacementGroup string         `json:"proximity_placement_group,omitempty"`
    IdentityType            VMIdentityType `json:"identity_type,omitempty"`
    VMExtensions            []VMExtension  `json:"vm_extensions,omitempty"`
    DataDisks               []DataDiskRef  `json:"data_disks,omitempty"`

    // Networking: VPC / VNet
    CIDRBlock            string   `json:"cidr_block,omitempty"`
    AdditionalCIDRs      []string `json:"additional_cidrs,omitempty"`
    DNSSupport           bool     `json:"dns_support,omitempty"`
    DNSHostnames         bool     `json:"dns_hostnames,omitempty"`
    EnableDDOSProtection bool     `json:"enable_ddos_protection,omitempty"`

    // Networking: Subnet
    // CIDRBlock is reused from VPC section above
    Public                         bool     `json:"public,omitempty"`
    ServiceEndpoints               []string `json:"service_endpoints,omitempty"`
    PrivateEndpointNetworkPolicies string   `json:"private_endpoint_network_policies,omitempty"`
    NATGateway                     string   `json:"nat_gateway,omitempty"`

    // Networking: Security Group
    SecurityGroupDescription string          `json:"description,omitempty"`
    IngressRules             []SecurityRule  `json:"ingress_rules,omitempty"`
    EgressRules              []SecurityRule  `json:"egress_rules,omitempty"`

    // Networking: Load Balancer
    LBType          LBType `json:"lb_type,omitempty"`
    Internal        bool   `json:"internal,omitempty"`
    Protocol        string `json:"protocol,omitempty"`
    Port            int    `json:"port,omitempty"`
    HealthCheckPath string `json:"health_check_path,omitempty"`
    LBSKU           LBSKU  `json:"lb_sku,omitempty"`

    // Storage: Block (Managed Disk)
    // DiskType: abstract type - compiler maps to DiskSKU.
	// DiskSKU: provider-specific SKU - set when user wants explicit control.
	// IOPS / ThroughputMBps: only for UltraSSD (Azure), io1/io2 (AWS), pd-extreme (GCP).
	// MultiAttach: allow attachment to multiple VMs - AWS io1/io2 only.

    SizeGB          int             `json:"size_gb,omitempty"`
    DiskType        DiskType        `json:"disk_type,omitempty"`
    DiskSKU         DiskSKU         `json:"disk_sku,omitempty"`
    IOPS            int             `json:"iops,omitempty"`
    ThroughputMBps  int             `json:"throughput_mbps,omitempty"`
    Encrypted       bool            `json:"encrypted,omitempty"`
    EncryptionKeyID string          `json:"encryption_key_id,omitempty"`
    SnapshotID      string          `json:"snapshot_id,omitempty"`
    MultiAttach     bool            `json:"multi_attach,omitempty"`
    CachingMode     DiskCachingMode `json:"caching_mode,omitempty"`

    // Storage: Object (Blob / S3/ GCS)
	// StorageClass: abstract tier - compiler maps to provider value.
	// AccountKind / AccountReplication: Azure-specific.
	// Versioning / PublicAccess / StaticWebsite: cross-cloud.
    StorageClass          StorageClass       `json:"storage_class,omitempty"`
    Versioning            bool               `json:"versioning,omitempty"`
    PublicAccess          bool               `json:"public_access,omitempty"`
    AllowBlobPublicAccess bool               `json:"allow_blob_public_access,omitempty"`
    ObjectReplication     bool               `json:"object_replication,omitempty"`
    StaticWebsite         bool               `json:"static_website,omitempty"`
    AccountKind           StorageAccountKind `json:"account_kind,omitempty"`
    AccountReplication    StorageReplication `json:"account_replication,omitempty"`
    MinTLSVersion         string             `json:"min_tls_version,omitempty"`
    LargeFileShareEnabled bool               `json:"large_file_share_enabled,omitempty"`
}

// ----------------------------------------------------------------------------
// Property enums
// ----------------------------------------------------------------------------

// VMSize is the abstract t-shirt size for compute resources
type VMSize string

const (
    VMSizeTiny   VMSize = "tiny"
    VMSizeSmall  VMSize = "small"
    VMSizeMedium VMSize = "medium"
    VMSizeLarge  VMSize = "large"
    VMSizeXLarge VMSize = "xlarge"
)

// LBType is the abstract load balancer type.
type LBType string

const (
    LBTypeApplication  LBType = "application"
    LBTypeNetwork      LBType = "network"
)

// DiskType is the abstract block storage type.
// Compiler maps to provider-specific storage SKUs.
type DiskType string

const (
    DiskTypeSSD     DiskType = "ssd"     // Azure: Premium_LRS
    DiskTypeHDD     DiskType = "hdd"     // Azure: Standard_LRS
    DiskTypeArchive DiskType = "archive" // Azure: StandardSSD_LRS
)

// StorageClass is the abstract storage access tier.
type StorageClass string

const (
    StorageClassStandard    StorageClass = "standard"   // Azure: Hot
    StorageClassInfrequent  StorageClass = "infrequent" // Azure: Cool
    StorageClassArchive     StorageClass = "archive"    // Azure: Archive
)

// SecurityRule defines single ingress or egress rule on a security group.
type SecurityRule struct {
    Protocol    string `json:"protocol"`  // e.g. "tcp", "udp", "*" (all)
    FromPort    int    `json:"from_port"` // e.g. 80, 443
    ToPort      int    `json:"to_port"`   // e.g. 80, 443
    CIDR        string `json:"cidr"`      // e.g. "0.0.0.0/0"
    Description string `json:"description,omitempty"`
}

// ----------------------------------------------------------------------------
// Edges
// ----------------------------------------------------------------------------

// Edge represents a directed relationship between two Resource nodes.
// The Relationship field drives compiler behaviour.
type Edge struct {
    ID           string       `json:"id"`
    Source       string       `json:"source"`
    Target       string       `json:"target"`
    Relationship Relationship `json:"relationship"`
    Properties   EdgeProps    `json:"properties"`
}

// Relationship defines the semantic meaning of an edge
type Relationship string

const (
    // RelBelongsto - subnet -> vnet, resource -> resource_group
    // Comppiler: sets parent reference ID on child resource
    RelBelongsto Relationship = "belongs_to"

    // RelDeployedIn - vm/lb -> subnet
    // Compiler: sets subnet_id on source resource
    RelDeployedIn Relationship = "deployed_in"

    // RelProtectedBy vm -> security_group
    // Compiler: sets NSG association on source resource
    RelProtectedBy Relationship = "protected_by"

    // RelMounts - vm -> managed_disk
    // Compiler: creates disk attachment resource
    RelMounts Relationship = "mounts"

    // RelReadsFrom - vm -> storage_account
    // Compiler: note only for PoC, IAM generation in V1
    RelReadsFrom Relationship = "reads_from"

    // RelRoutesTo - load_balancer -> vm
    RelRoutesTo Relationship = "routes_to"
)

// EdgeProps holds optional metadata on edge.
// Reserved for future use e.g. port mappings on routes_to edges.
type EdgeProps map[string]any

// Note: eventually things like Vnets, subnets, nsgs should be represented
// containers for resources not edges

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

/* IsContainer returns true if this resource types renders as a container node
   on the canvas - other resources can live inside of it. Container types
   (Resource groups, VNet, Subnet, etc) are rendered as resizable bounding
   boxes in React Flow. Non-container resources are dragged inside of them.
   ContainerID on a Resource records which container it belongs to.
*/
func isContainer(t ResourceType) bool {
    switch t {
    case TypeResourceGroup, TypeVPC, TypeSubnet:
        return true
    }
    return false
}