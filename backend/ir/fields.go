package ir

// This file describes the IR for editors: which resource types exist, which
// fields each one offers and how relationships may connect them. The frontend
// builds the inspector form from it (GET /schema), and the validator uses the
// same relationship table, so the two can never disagree.
//
// Only fields the Azure compiler actually emits are listed. Fields that would
// produce a Terraform TODO today (DDoS plan, Key Vault encryption, backup
// vaults, user-assigned identities, VM extensions) are left out until the
// resources they depend on exist (see the roadmap, batches B and C).
// Secrets never appear here: admin_password is deliberately absent.

// FieldKind tells the editor which control to draw.
type FieldKind string

const (
	KindText     FieldKind = "text"     // one line
	KindTextArea FieldKind = "textarea" // several lines (cloud-init)
	KindNumber   FieldKind = "number"
	KindBool     FieldKind = "bool"
	KindEnum     FieldKind = "enum"     // one of Options
	KindCIDR     FieldKind = "cidr"     // address space, e.g. 10.0.0.0/16
	KindCIDRList FieldKind = "cidrlist" // several address spaces
	KindList     FieldKind = "list"     // several strings (Options, when set, are suggestions)
	KindRules    FieldKind = "rules"    // NSG security rules
	KindRoutes   FieldKind = "routes"   // route table routes
	KindFWRules  FieldKind = "fwrules"  // Azure Firewall rules
	KindSSHKey   FieldKind = "sshkey"   // public key, or the connection's key
	KindLines    FieldKind = "lines"    // several strings, one per line (role permissions)
	KindRef      FieldKind = "ref"      // the id of another resource in the diagram, of type RefType
	KindTags     FieldKind = "tags"     // name = value pairs
	KindVMSize   FieldKind = "vmsize"   // an Azure VM size, picked from the live list (search, families)
)

// Option is one choice of an enum (or a suggestion for a list).
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field is one editable value of a resource. Path is where it lives in the
// resource JSON: "name", "region", "properties.cidr_block" or
// "provider_override.<key>". Validation issues use the same paths.
type Field struct {
	Path        string    `json:"path"`
	Label       string    `json:"label"`
	Kind        FieldKind `json:"kind"`
	Required    bool      `json:"required,omitempty"`
	Options     []Option  `json:"options,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Help        string    `json:"help,omitempty"`
	// Advanced fields start collapsed in the inspector.
	Advanced bool `json:"advanced,omitempty"`
	// Live names the list Azure can supply for this field (GET /options/{live}):
	// "vm_size", "disk_sku" or "region". Options, when set, are the fallback.
	Live string `json:"live,omitempty"`
	// Step is how far a number field's arrows move it.
	Step *float64 `json:"step,omitempty"`
	// StepsBy makes a number field's range depend on another field: a
	// Lustre file system's size goes up in steps set by its throughput tier.
	StepsBy *StepsBy `json:"steps_by,omitempty"`
	// RefType is the resource type a KindRef field picks from.
	RefType ResourceType `json:"ref_type,omitempty"`
	// OS shows the field only for "windows" or "linux" images (properties.os).
	OS string `json:"os,omitempty"`
}

// StepsBy gives a number field a minimum, step and maximum for each value of
// another field (On, a path like "properties.azure.lustre_throughput"). When that
// field changes, the editor moves the number onto the new range.
type StepsBy struct {
	On     string                 `json:"on"`
	Ranges map[string]NumberRange `json:"ranges"`
}

// NumberRange is one value's range in StepsBy.
type NumberRange struct {
	Min  float64 `json:"min"`
	Step float64 `json:"step"`
	Max  float64 `json:"max"`
}

// lustreSteps: capacity ranges per throughput tier, from LustreTiers.
func lustreSteps() *StepsBy {
	s := &StepsBy{On: "properties.azure.lustre_throughput", Ranges: map[string]NumberRange{}}
	for k, t := range LustreTiers {
		s.Ranges[k] = NumberRange{Min: float64(t.MinTiB), Step: float64(t.StepTiB), Max: float64(t.MaxTiB)}
	}
	return s
}

// TypeInfo describes one resource type for editors.
type TypeInfo struct {
	Type      ResourceType `json:"type"`
	Label     string       `json:"label"`
	Category  string       `json:"category"`
	Container bool         `json:"container,omitempty"`
	// Parents are the container types this type may be placed in. The
	// structural edge follows from the parent: deployed_in for a subnet,
	// belongs_to otherwise.
	Parents []ResourceType `json:"parents,omitempty"`
	// Grouped types deploy into a resource group: the one named in the
	// resource's resource_group, or its container's when that's left out. One
	// with no container must name it.
	Grouped bool `json:"in_resource_group,omitempty"`
	// NamePrefix starts the name of a new resource ("vm" → vm-1, "st" → st1).
	NamePrefix string `json:"name_prefix"`
	// OffCanvas types aren't drawn or in the toolbox: they're edited from
	// another box's inspector (custom roles, from their resource group).
	OffCanvas bool `json:"off_canvas,omitempty"`
	// Defaults are the properties a new resource starts with: enough to pass
	// validation, except address ranges, which the editor picks so they don't
	// overlap what is already in the diagram.
	Defaults Properties `json:"defaults"`
	// OverrideDefaults are provider_override values a new resource starts
	// with: an exact size where the t-shirt sizes don't fit (scale sets).
	OverrideDefaults map[string]any `json:"override_defaults,omitempty"`
	Fields           []Field        `json:"fields"`
}

// RelationshipRule says which resource types a relationship may connect.
// An empty Sources list means any source.
type RelationshipRule struct {
	Relationship Relationship   `json:"relationship"`
	Label        string         `json:"label"`
	Sources      []ResourceType `json:"sources,omitempty"`
	Targets      []ResourceType `json:"targets"`
	// Structural relationships are drawn by nesting boxes, not as lines.
	Structural bool `json:"structural,omitempty"`
	// Symmetric relationships mean the same in either direction (peering):
	// an edge B → A already connects A and B.
	Symmetric bool `json:"symmetric,omitempty"`
	// Grant relationships are role assignments: made in the inspector's
	// Access and Roles lists (they need a role), not by drawing a line.
	Grant bool `json:"grant,omitempty"`
}

// Schema is what GET /schema returns.
type Schema struct {
	Version       string             `json:"version"`
	Types         []TypeInfo         `json:"types"`
	Relationships []RelationshipRule `json:"relationships"`
	// Roles are the built-in Azure roles the Access lists offer.
	Roles []Role `json:"roles"`
	// SSHKeyFromConnection is the ssh_key value meaning "use the key set on the
	// deploying connection" (sent to Terraform as admin_ssh_public_key).
	SSHKeyFromConnection string `json:"ssh_key_from_connection"`
}

// SSHKeyFromConnection is the placeholder templates use for ssh_key. Anything
// that is not public key text makes the compiler use var.admin_ssh_public_key.
const SSHKeyFromConnection = "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"

// Relationships is the single table of allowed connections. The validator
// enforces it and the editor only offers connections it allows.
var Relationships = []RelationshipRule{
	{Relationship: RelBelongsTo, Label: "belongs to", Targets: []ResourceType{TypeVPC, TypeResourceGroup}, Structural: true},
	{Relationship: RelDeployedIn, Label: "deployed in", Targets: []ResourceType{TypeSubnet}, Structural: true},
	// A VM's NSG goes on its network interface; a subnet's on the subnet.
	// Azure applies both when both are set.
	{Relationship: RelProtectedBy, Label: "protected by", Sources: []ResourceType{TypeVirtualMachine, TypeScaleSet, TypeSubnet}, Targets: []ResourceType{TypeSecurityGroup}},
	{Relationship: RelMounts, Label: "mounts", Sources: []ResourceType{TypeVirtualMachine}, Targets: []ResourceType{TypeBlockStorage}},
	// Documents data access today; becomes a role assignment with batch C.
	// For a Lustre file system, "reads from" means the VMs mount it as Lustre clients.
	{Relationship: RelReadsFrom, Label: "reads from", Sources: []ResourceType{TypeVirtualMachine, TypeScaleSet}, Targets: []ResourceType{TypeObjectStorage, TypeFileShare, TypeLustre, TypeKeyVault}},
	// Writing includes reading: a writer gets the Contributor (or Officer)
	// data role instead of the Reader one.
	{Relationship: RelWritesTo, Label: "writes to", Sources: []ResourceType{TypeVirtualMachine, TypeScaleSet}, Targets: []ResourceType{TypeObjectStorage, TypeFileShare, TypeLustre, TypeKeyVault}},
	// Blob integration: the file system imports from and exports to the account.
	{Relationship: RelUsesBlob, Label: "imports from and exports to", Sources: []ResourceType{TypeLustre}, Targets: []ResourceType{TypeObjectStorage}},
	{Relationship: RelRoutesTo, Label: "routes to", Sources: []ResourceType{TypeLoadBalancer}, Targets: []ResourceType{TypeVirtualMachine, TypeScaleSet}},
	// One edge peers two VNets both ways; its direction doesn't matter.
	// An existing VNet (the organisation's hub) can be peered with too.
	{Relationship: RelPeeredWith, Label: "peered with", Sources: []ResourceType{TypeVPC, TypeExistingVNet}, Targets: []ResourceType{TypeVPC, TypeExistingVNet}, Symmetric: true},
	// The subnet's outbound internet traffic leaves through the NAT gateway.
	// The subnet's traffic follows the route table's routes.
	{Relationship: RelRoutedBy, Label: "uses routes from", Sources: []ResourceType{TypeSubnet}, Targets: []ResourceType{TypeRouteTable}},
	{Relationship: RelEgressVia, Label: "sends outbound traffic through", Sources: []ResourceType{TypeSubnet}, Targets: []ResourceType{TypeNATGateway}},
	// The resource runs as this user-assigned managed identity (as well as
	// its own system-assigned one, if it has one).
	{Relationship: RelUsesIdentity, Label: "uses identity", Sources: identityUsers, Targets: []ResourceType{TypeManagedIdentity}},
	{Relationship: RelHasRole, Label: "has a role on", Sources: principalTypes, Targets: grantScopes, Grant: true},
	{Relationship: RelPrivateLinkTo, Label: "private endpoint for", Sources: []ResourceType{TypePrivateEndpoint}, Targets: []ResourceType{TypeObjectStorage, TypeKeyVault}},
	{Relationship: RelRegistersIn, Label: "registers in", Sources: []ResourceType{TypePrivateEndpoint}, Targets: []ResourceType{TypePrivateDNSZone}},
	{Relationship: RelLinkedTo, Label: "linked to", Sources: []ResourceType{TypePrivateDNSZone}, Targets: []ResourceType{TypeVPC}},
}

// identityUsers are the types that can use managed identities, system- or
// user-assigned.
var identityUsers = []ResourceType{TypeVirtualMachine, TypeScaleSet, TypeObjectStorage}

// The system-assigned identity switch (properties.azure.identity_type) isn't a
// form field: the inspector's Identity section shows it, with the managed
// identities a resource uses, for every type in identityUsers.

// RelationshipRuleFor looks up one relationship's rule.
func RelationshipRuleFor(r Relationship) (RelationshipRule, bool) {
	for _, rule := range Relationships {
		if rule.Relationship == r {
			return rule, true
		}
	}
	return RelationshipRule{}, false
}

func num(f float64) *float64 { return &f }

func opts(pairs ...string) []Option {
	out := make([]Option, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Option{Value: pairs[i], Label: pairs[i+1]})
	}
	return out
}

// Fields every resource has.
var commonFields = []Field{
	{Path: "name", Label: "Name", Kind: KindText, Required: true,
		Help: "Becomes the Azure resource name."},
	{Path: "region", Label: "Region", Kind: KindText, Placeholder: "same as the diagram", Advanced: true, Live: "region",
		Help: "Azure region, e.g. canadacentral. Blank uses the diagram's region."},
}

var diskSKUs = azureOptions("disk.sku")

// VM images, shared by VMs and scale sets.
var (
	vmImages = opts(
		"ubuntu-22.04", "Ubuntu 22.04 LTS", "ubuntu-20.04", "Ubuntu 20.04 LTS", "debian-12", "Debian 12",
		"rhel-9", "Red Hat Enterprise Linux 9", "windows-2022", "Windows Server 2022", "windows-2019", "Windows Server 2019")
)

var (
	inSubnet = []ResourceType{TypeSubnet}
)

var types = []TypeInfo{
	{Type: TypeResourceGroup, Label: "Resource group", Category: "Management", Container: true, NamePrefix: "rg"},
	{Type: TypeVPC, Label: "Virtual network", Category: "Networking", Container: true, NamePrefix: "vnet", Fields: []Field{
		{Path: "properties.cidr_block", Label: "Address space", Kind: KindCIDR, Required: true, Placeholder: "10.0.0.0/16"},
		{Path: "properties.additional_cidrs", Label: "More address spaces", Kind: KindCIDRList, Advanced: true},
		{Path: "properties.dns_servers", Label: "DNS servers", Kind: KindList, Advanced: true,
			Help: "Blank uses Azure-provided DNS."},
	}},
	// Top level: it lives in someone else's resource group and subscription.
	{Type: TypeExistingVNet, Label: "Existing virtual network", Category: "Networking", NamePrefix: "vnet-hub",
		Defaults: Properties{HubPeering: PeeringSpokeOnly}, Fields: []Field{
			{Path: "properties.azure.existing_id", Label: "Azure resource ID", Kind: KindText, Required: true,
				Placeholder: "/subscriptions/…/resourceGroups/…/providers/Microsoft.Network/virtualNetworks/…",
				Help:        "The hub's ID, from its Properties page in the Azure portal: a virtual network's, or a Virtual WAN hub's (…/virtualHubs/…). Rubix never creates, changes or deletes it."},
			{Path: "properties.cidr_block", Label: "Address space", Kind: KindCIDR, Required: true, Placeholder: "10.0.0.0/16",
				Help: "As the network's owner declares it. Rubix checks your networks don't overlap it."},
			{Path: "properties.additional_cidrs", Label: "More address spaces", Kind: KindCIDRList, Advanced: true},
			{Path: "properties.azure.hub_peering", Label: "Peering", Kind: KindEnum, Required: true, Options: opts(
				PeeringSpokeOnly, "Spoke side only · the owner creates theirs",
				PeeringBoth, "Both sides · it's yours, or you have peer rights on it",
				PeeringManagedElsewhere, "Managed elsewhere · e.g. Virtual Network Manager"),
				Help: "Azure connects a peering only once both sides exist."},
			{Path: "properties.azure.hub_side_ready", Label: "Owner has created their side", Kind: KindBool,
				Help: "Spoke side only: tick this once the network's owner confirms the hub side of the peering exists."},
			{Path: "properties.azure.use_remote_gateways", Label: "Use its VPN/ExpressRoute gateway", Kind: KindBool, Advanced: true,
				Help: "Spokes reach on-premises through this network's gateway. It must have one and allow gateway transit."},
			{Path: "properties.azure.hub_firewall_ip", Label: "Firewall private IP", Kind: KindText, Placeholder: "10.0.1.4",
				Help: "The address of the firewall in this network, from its owner. Leave blank if it has none."},
			{Path: "properties.azure.hub_secured", Label: "Its firewall takes internet traffic", Kind: KindBool,
				Help: "For a Virtual WAN hub with an internet routing policy (a secured hub). It gives your network the route itself."},
			{Path: "properties.azure.firewall_allow", Label: "Also ask the firewall to allow", Kind: KindLines, Advanced: true, Placeholder: "github.com",
				Help: "What your software needs beyond what Rubix works out, one per line: a domain (HTTPS), or host:port. Goes in the request for the hub's owner."},
			{Path: "properties.azure.hub_dns_zones", Label: "Shared private DNS zones", Kind: KindText, Advanced: true, Placeholder: "/subscriptions/…/resourceGroups/rg-dns",
				Help: "The ID of the resource group that holds the organisation's privatelink zones. Your private endpoints can then use them instead of zones of their own."},
			{Path: "properties.azure.hub_dns_by_policy", Label: "Azure Policy registers endpoints", Kind: KindBool, Advanced: true,
				Help: "Their policy adds each new private endpoint to the shared zones, so Rubix leaves that to it. Leave off if whoever deploys has rights on the zones."},
			{Path: "properties.azure.hub_dns_servers", Label: "DNS servers for spokes", Kind: KindList, Advanced: true, Placeholder: "10.0.2.4",
				Help: "Their DNS resolver, if spokes use one. Blank: the shared zones have to be linked to your network."},
		}},
	{Type: TypeSubnet, Label: "Subnet", Category: "Networking", Container: true, Parents: []ResourceType{TypeVPC}, NamePrefix: "snet", Fields: []Field{
		{Path: "properties.cidr_block", Label: "Address range", Kind: KindCIDR, Required: true, Placeholder: "10.0.1.0/24",
			Help: "Must sit inside the virtual network's address space. Azure keeps 5 addresses per subnet."},
		{Path: "properties.azure.service_endpoints", Label: "Service endpoints", Kind: KindList, Advanced: true,
			Options: opts("Microsoft.Storage", "Storage", "Microsoft.KeyVault", "Key Vault", "Microsoft.Sql", "SQL",
				"Microsoft.ContainerRegistry", "Container Registry")},
		{Path: "properties.azure.private_endpoint_network_policies", Label: "Private endpoint network policies", Kind: KindEnum, Advanced: true,
			Options: opts("Enabled", "Enabled", "Disabled", "Disabled")},
	}},
	{Type: TypeSecurityGroup, Label: "Network security group", Category: "Networking", NamePrefix: "nsg", OffCanvas: true,
		Defaults: Properties{SecurityGroupDescription: "Network security group"}, Fields: []Field{
			{Path: "properties.description", Label: "Description", Kind: KindText, Required: true},
			{Path: "properties.ingress", Label: "Inbound rules", Kind: KindRules,
				Help: "Azure checks rules in priority order (lowest first); the first match wins."},
			{Path: "properties.egress", Label: "Outbound rules", Kind: KindRules},
		}},
	{Type: TypeNATGateway, Label: "NAT gateway", Category: "Networking", NamePrefix: "nat",
		Defaults: Properties{IdleTimeoutMinutes: 4}, Fields: []Field{
			{Path: "properties.azure.idle_timeout_minutes", Label: "Idle timeout (minutes)", Kind: KindNumber, Min: num(4), Max: num(120),
				Placeholder: "4", Help: "How long an idle outbound connection stays open. Connect subnets to it to give them a fixed outbound address."},
		}},
	// NSGs and route tables aren't drawn: reference architectures show them as
	// a badge on the subnet (or VM) they're attached to.
	{Type: TypeRouteTable, Label: "Route table", Category: "Networking", NamePrefix: "rt", OffCanvas: true, Fields: []Field{
		{Path: "properties.routes", Label: "Routes", Kind: KindRoutes,
			Help: "Azure picks the most specific matching route; a route here beats Azure's own route for the same range. Connect subnets to use it."},
	}},
	{Type: TypeFirewall, Label: "Azure Firewall", Category: "Networking", Parents: inSubnet, NamePrefix: "afw",
		Defaults: Properties{FirewallTier: "standard"}, Fields: []Field{
			{Path: "properties.azure.firewall_tier", Label: "Tier", Kind: KindEnum, Required: true, Options: azureOptions("firewall.tier")},
			{Path: "properties.firewall_rules", Label: "Rules", Kind: KindFWRules,
				Help: "The firewall blocks everything no rule allows. Network rules allow addresses and ports; application rules allow domain names over HTTP(S); DNAT rules forward a public port to a private address."},
			{Path: "properties.azure.threat_intel_mode", Label: "Threat intelligence", Kind: KindEnum, Advanced: true,
				Options: azureOptions("firewall.threat_intel_mode"), Placeholder: "Default: alert and deny (alert only on Basic)",
				Help: "Microsoft's feed of known malicious addresses and domains."},
		}},
	{Type: TypePrivateEndpoint, Label: "Private endpoint", Category: "Networking", Parents: inSubnet, NamePrefix: "pe", Defaults: Properties{PESubresource: "blob"}, Fields: []Field{
		{Path: "properties.azure.pe_subresource", Label: "Reaches", Kind: KindEnum, Required: true, Options: opts(
			"blob", "Blobs (blob)", "file", "File shares (file)", "dfs", "Data Lake (dfs)", "queue", "Queues (queue)", "table", "Tables (table)",
			"web", "Static website (web)", "vault", "Key vault (vault)"),
			Help: "The part of the service this endpoint reaches. A storage account needs one endpoint per part used (blob and file are separate)."},
		{Path: "properties.azure.pe_target_id", Label: "Target outside the diagram", Kind: KindText, Advanced: true,
			Placeholder: "/subscriptions/…/providers/Microsoft.Storage/storageAccounts/…",
			Help:        "The Azure resource ID of an existing storage account or key vault. Leave empty when the target is in the diagram (connect the endpoint to it)."},
	}},
	{Type: TypePrivateDNSZone, Label: "Private DNS zone", Category: "Networking", NamePrefix: "privatelink", OffCanvas: true, Fields: []Field{
		{Path: "properties.azure.zone_hub", Label: "Whose zone", Kind: KindRef, RefType: TypeExistingVNet, Placeholder: "Rubix makes it",
			Help: "Pick your organisation's hub to use the zone it already has. Fill in its shared private DNS zones first."},
	}},
	// Bastion sits alone in AzureBastionSubnet; adding one to a virtual
	// network makes that subnet (a free /26) as well.
	{Type: TypeBastion, Label: "Azure Bastion", Category: "Networking", Parents: []ResourceType{TypeSubnet, TypeVPC}, NamePrefix: "bas",
		Defaults: Properties{BastionSKU: BastionBasic}, Fields: []Field{
			{Path: "properties.azure.bastion_sku", Label: "SKU", Kind: KindEnum, Required: true, Options: azureOptions("bastion.sku"),
				Help: "Sign in to VMs over SSH or RDP from the Azure portal, with no public IP on them. Basic and above reach VMs in peered networks too; Developer only its own network."},
			{Path: "properties.azure.bastion_tunneling", Label: "Native client", Kind: KindBool,
				Help: "Connect with az network bastion ssh or tunnel from your own terminal (Standard or Premium)."},
		}},
	{Type: TypeLoadBalancer, Label: "Load balancer", Category: "Networking", Parents: inSubnet, NamePrefix: "lb",
		Defaults: Properties{LBType: LBTypeNetwork, LBSKU: LBSKUStandard, Protocol: "tcp", Port: 80}, Fields: []Field{
			{Path: "properties.lb_type", Label: "Type", Kind: KindEnum, Required: true,
				Options: opts("network", "Network (layer 4)", "application", "Application (layer 7)")},
			{Path: "properties.internal", Label: "Internal", Kind: KindBool,
				Help: "A private address in its subnet instead of a public IP: for traffic between tiers, or in front of firewall VMs."},
			{Path: "properties.private_ip", Label: "Private IP address", Kind: KindText, Placeholder: "dynamic",
				Help: "Internal only: a fixed frontend address in the subnet. Routes that point at the load balancer need one."},
			{Path: "properties.azure.lb_sku", Label: "SKU", Kind: KindEnum, Options: azureOptions("load_balancer.sku")},
			{Path: "properties.protocol", Label: "Protocol", Kind: KindEnum, Options: opts("tcp", "TCP", "udp", "UDP")},
			{Path: "properties.port", Label: "Port", Kind: KindNumber, Min: num(1), Max: num(65535), Placeholder: "80"},
			{Path: "properties.health_check_path", Label: "Health check path", Kind: KindText, Placeholder: "/healthz",
				Help: "Blank probes the TCP port instead of an HTTP path."},
		}},
	{Type: TypeVirtualMachine, Label: "Virtual machine", Category: "Compute", Parents: inSubnet, NamePrefix: "vm",
		Defaults: Properties{Size: "Standard_B1s", OS: "ubuntu-22.04", SSHKey: SSHKeyFromConnection}, Fields: []Field{
			{Path: "properties.azure.size", Label: "Size", Kind: KindVMSize, Required: true, Live: "vm_size"},
			{Path: "properties.os", Label: "Operating system", Kind: KindEnum, Required: true, Options: vmImages},
			{Path: "properties.azure.image_id", Label: "Image resource ID", Kind: KindText, Advanced: true,
				Placeholder: "/subscriptions/…/providers/Microsoft.Compute/galleries/…/images/…",
				Help:        "Boot from your own image: a managed image or a Compute Gallery image (its latest version, or …/versions/1.2.0). Operating system above still decides the Linux or Windows settings."},
			{Path: "properties.azure.image_urn", Label: "Marketplace image", Kind: KindText, Advanced: true, Placeholder: "publisher:offer:sku:latest",
				Help: "Any Marketplace image, as `az vm image list --all` shows it."},
			{Path: "properties.azure.image_plan", Label: "Image has a purchase plan", Kind: KindBool, Advanced: true,
				Help: "Some Marketplace images (CycleCloud, many vendor images) must be deployed with their plan."},
			{Path: "properties.azure.image_accept_terms", Label: "Accept the image's terms", Kind: KindBool, Advanced: true,
				Help: "Accepts the publisher's terms in the subscription when deploying. Leave off if they're already accepted there (az vm image terms show)."},
			{Path: "properties.ssh_key", Label: "SSH key", Kind: KindSSHKey, Required: true, OS: "linux",
				Help: "The connection's key is set on the Connections page."},
			{Path: "properties.admin_username", Label: "Admin username", Kind: KindText, Placeholder: "azureuser"},
			{Path: "properties.credential_vault", Label: "Admin password vault", Kind: KindRef, RefType: TypeKeyVault, Required: true, OS: "windows",
				Help: "Rubix generates the admin password and keeps it in this key vault as <name>-admin-password, so it's never written down."},
			{Path: "properties.public_ip", Label: "Public IP address", Kind: KindBool,
				Help: "Reachable from the internet. Prefer a bastion or VPN for admin access."},
			{Path: "properties.azure.public_ip_sku", Label: "Public IP SKU", Kind: KindEnum, Advanced: true,
				Options: azureOptions("public_ip.sku")},
			{Path: "properties.availability_zone", Label: "Availability zone", Kind: KindEnum, Advanced: true,
				Options: opts("1", "Zone 1", "2", "Zone 2", "3", "Zone 3")},
			{Path: "properties.root_volume_gb", Label: "OS disk size (GB)", Kind: KindNumber, Min: num(30), Max: num(4095), Advanced: true,
				Placeholder: "image default"},
			{Path: "properties.azure.root_volume_sku", Label: "OS disk type", Kind: KindEnum, Options: diskSKUs, Advanced: true, Live: "disk_sku"},
			{Path: "properties.private_ip", Label: "Private IP address", Kind: KindText, Advanced: true, Placeholder: "dynamic",
				Help: "A fixed address in the subnet. Routes that send traffic to this VM need one."},
			{Path: "properties.ip_forwarding", Label: "IP forwarding", Kind: KindBool, Advanced: true,
				Help: "Lets the VM pass on traffic addressed to others: needed for a firewall or router (a virtual appliance)."},
			{Path: "properties.azure.accelerated_networking", Label: "Accelerated networking", Kind: KindBool, Advanced: true,
				Help: "Needs a size that supports it (most D, E, F, HB and HC series)."},
			{Path: "properties.azure.boot_diagnostics", Label: "Boot diagnostics", Kind: KindBool, Advanced: true},
			{Path: "properties.azure.encryption_at_host", Label: "Encryption at host", Kind: KindBool, Advanced: true,
				Help: "Must be enabled on the subscription first (Microsoft.Compute/EncryptionAtHost)."},
			{Path: "properties.custom_data", Label: "Custom data (cloud-init)", Kind: KindTextArea, Advanced: true},
		}},
	{Type: TypeScaleSet, Label: "VM scale set", Category: "Compute", Parents: inSubnet, NamePrefix: "vmss",
		// Pools are usually Spot or HPC, and B-series sizes can't run as Spot.
		Defaults: Properties{Size: "Standard_D2s_v5", OS: "ubuntu-22.04", SSHKey: SSHKeyFromConnection, Instances: 2}, Fields: []Field{
			{Path: "properties.instances", Label: "Instances", Kind: KindNumber, Required: true, Min: num(0), Max: num(1000), Placeholder: "2",
				Help: "How many identical VMs. 0 keeps the pool defined but empty (a scheduler such as Slurm or CycleCloud can grow it)."},
			{Path: "properties.azure.size", Label: "Size", Kind: KindVMSize, Required: true, Live: "vm_size"},
			{Path: "properties.os", Label: "Operating system", Kind: KindEnum, Required: true, Options: vmImages},
			{Path: "properties.azure.image_id", Label: "Image resource ID", Kind: KindText, Advanced: true,
				Placeholder: "/subscriptions/…/providers/Microsoft.Compute/galleries/…/images/…",
				Help:        "Boot from your own image: a managed image or a Compute Gallery image (its latest version, or …/versions/1.2.0). Operating system above still decides the Linux or Windows settings."},
			{Path: "properties.azure.image_urn", Label: "Marketplace image", Kind: KindText, Advanced: true, Placeholder: "publisher:offer:sku:latest",
				Help: "Any Marketplace image, as `az vm image list --all` shows it."},
			{Path: "properties.azure.image_plan", Label: "Image has a purchase plan", Kind: KindBool, Advanced: true,
				Help: "Some Marketplace images (CycleCloud, many vendor images) must be deployed with their plan."},
			{Path: "properties.azure.image_accept_terms", Label: "Accept the image's terms", Kind: KindBool, Advanced: true,
				Help: "Accepts the publisher's terms in the subscription when deploying. Leave off if they're already accepted there (az vm image terms show)."},
			{Path: "properties.ssh_key", Label: "SSH key", Kind: KindSSHKey, Required: true, OS: "linux",
				Help: "The connection's key is set on the Connections page."},
			{Path: "properties.admin_username", Label: "Admin username", Kind: KindText, Placeholder: "azureuser"},
			{Path: "properties.credential_vault", Label: "Admin password vault", Kind: KindRef, RefType: TypeKeyVault, Required: true, OS: "windows",
				Help: "Rubix generates the admin password and keeps it in this key vault as <name>-admin-password, so it's never written down."},
			{Path: "properties.spot", Label: "Spot", Kind: KindBool,
				Help: "Azure's spare capacity at a large discount. Azure can take the VMs back at short notice: fine for jobs that checkpoint or can rerun."},
			{Path: "properties.azure.spot_eviction", Label: "When Azure takes Spot VMs back", Kind: KindEnum, Advanced: true,
				Options: opts("Delete", "Delete them (no further charge)", "Deallocate", "Stop them (disks kept and billed)")},
			{Path: "properties.spot_max_price", Label: "Spot price limit (USD/hour per VM)", Kind: KindNumber, Advanced: true, Min: num(0),
				Placeholder: "regular price", Help: "Azure evicts the VMs when the Spot price goes above this. Blank pays up to the regular price, so price never evicts them."},
			{Path: "properties.root_volume_gb", Label: "OS disk size (GB)", Kind: KindNumber, Min: num(30), Max: num(4095), Advanced: true,
				Placeholder: "image default"},
			{Path: "properties.azure.root_volume_sku", Label: "OS disk type", Kind: KindEnum, Options: diskSKUs, Advanced: true, Live: "disk_sku"},
			{Path: "properties.azure.accelerated_networking", Label: "Accelerated networking", Kind: KindBool, Advanced: true,
				Help: "Needs a size that supports it (most D, E, F, HB and HC series)."},
			{Path: "properties.azure.encryption_at_host", Label: "Encryption at host", Kind: KindBool, Advanced: true,
				Help: "Must be enabled on the subscription first (Microsoft.Compute/EncryptionAtHost)."},
			{Path: "properties.custom_data", Label: "Custom data (cloud-init)", Kind: KindTextArea, Advanced: true},
		}},
	{Type: TypeBlockStorage, Label: "Managed disk", Category: "Storage", NamePrefix: "disk",
		Defaults: Properties{SizeGB: 128, DiskType: DiskTypePremium}, Fields: []Field{
			{Path: "properties.size_gb", Label: "Size (GB)", Kind: KindNumber, Required: true, Min: num(1), Max: num(65536)},
			{Path: "properties.disk_type", Label: "Disk type", Kind: KindEnum, Required: true, Options: opts(
				"premium", "Premium SSD", "ssd", "SSD (premium)", "hdd", "Standard HDD", "ultra", "Ultra disk")},
			{Path: "properties.azure.disk_sku", Label: "Exact SKU", Kind: KindEnum, Options: diskSKUs, Advanced: true, Live: "disk_sku",
				Help: "Overrides Disk type."},
			{Path: "properties.iops", Label: "IOPS", Kind: KindNumber, Min: num(100), Advanced: true, Help: "Ultra disks only."},
			{Path: "properties.throughput_mbps", Label: "Throughput (MB/s)", Kind: KindNumber, Min: num(1), Advanced: true,
				Help: "Ultra disks only."},
		}},
	{Type: TypeObjectStorage, Label: "Storage account", Category: "Storage", NamePrefix: "st",
		Defaults: Properties{StorageClass: StorageClassStandard, AccountReplication: "LRS", MinTLSVersion: "TLS1_2"}, Fields: []Field{
			{Path: "properties.storage_class", Label: "Access tier", Kind: KindEnum,
				Options: azureOptions("storage.access_tier")},
			{Path: "properties.azure.account_replication", Label: "Redundancy", Kind: KindEnum, Options: azureOptions("storage.sku")},
			{Path: "properties.azure.account_kind", Label: "Account kind", Kind: KindEnum, Advanced: true, Options: azureOptions("storage.kind")},
			{Path: "properties.versioning", Label: "Blob versioning", Kind: KindBool, Advanced: true},
			{Path: "properties.azure.blob_soft_delete_days", Label: "Soft delete (days)", Kind: KindNumber, Advanced: true, Placeholder: "Off",
				Help: "Deleted blobs and containers stay recoverable this long (1–365)."},
			{Path: "properties.azure.blob_containers", Label: "Containers", Kind: KindLines, Advanced: true, Placeholder: "tfstate",
				Help: "Private blob containers to create, one per line: lowercase letters, digits and dashes."},
			{Path: "properties.azure.storage_network", Label: "Network access", Kind: KindEnum, Placeholder: "All networks",
				Options: opts("private", "Private only"),
				Help:    "Private only turns public access off: the account is reached through its private endpoints."},
			{Path: "properties.azure.allow_blob_public_access", Label: "Allow anonymous blob access", Kind: KindBool, Advanced: true,
				Help: "Lets anyone read blobs in public containers. Leave off unless you host public files."},
			{Path: "properties.azure.shared_key_access", Label: "Allow access keys", Kind: KindBool, Advanced: true,
				Help: "Off: data access needs Microsoft Entra ID (a role for the VM's identity), not the account's keys. Turn on only for apps that can only use keys or SAS tokens."},
			{Path: "properties.static_website", Label: "Static website", Kind: KindBool, Advanced: true},
			{Path: "properties.azure.min_tls_version", Label: "Minimum TLS", Kind: KindEnum, Advanced: true,
				Options: azureOptions("storage.min_tls_version")},
		}},
	{Type: TypeLustre, Label: "Azure Managed Lustre", Category: "Storage", Parents: inSubnet, NamePrefix: "amlfs",
		Defaults: Properties{LustreThroughput: "125", LustreCapacityTiB: 16}, Fields: []Field{
			{Path: "properties.azure.lustre_throughput", Label: "Throughput per TiB", Kind: KindEnum, Required: true, Options: opts(
				"40", "40 MB/s · from 48 TiB, steps of 48", "125", "125 MB/s · from 16 TiB, steps of 16",
				"250", "250 MB/s · from 8 TiB, steps of 8", "500", "500 MB/s · from 4 TiB, steps of 4")},
			{Path: "properties.azure.lustre_capacity_tib", Label: "Capacity (TiB)", Kind: KindNumber, Required: true, Min: num(4), Placeholder: "16",
				StepsBy: lustreSteps(),
				Help:    "Total throughput is capacity × throughput per TiB: 16 TiB at 125 MB/s gives 2 GB/s."},
			{Path: "properties.availability_zone", Label: "Availability zone", Kind: KindEnum, Advanced: true,
				Options: opts("1", "Zone 1", "2", "Zone 2", "3", "Zone 3"), Placeholder: "Zone 1",
				Help: "Put it in the same zone as the compute that uses it."},
			{Path: "properties.azure.maintenance_day", Label: "Maintenance day", Kind: KindEnum, Advanced: true, Placeholder: "Saturday",
				Options: opts("Sunday", "Sunday", "Monday", "Monday", "Tuesday", "Tuesday", "Wednesday", "Wednesday",
					"Thursday", "Thursday", "Friday", "Friday", "Saturday", "Saturday")},
			{Path: "properties.azure.maintenance_time_utc", Label: "Maintenance time (UTC)", Kind: KindText, Advanced: true, Placeholder: "22:00",
				Help: "Azure may update the file system during a 30-minute window starting then each week."},
			{Path: "properties.azure.lustre_blob_container", Label: "Blob container", Kind: KindText, Advanced: true, Placeholder: "lustre",
				Help: "With Blob integration (connect the file system to a storage account): the container files are imported from and exported to. Rubix creates it."},
			{Path: "properties.azure.lustre_logs_container", Label: "Logs container", Kind: KindText, Advanced: true, Placeholder: "lustre-logs",
				Help: "Where import and export jobs write their logs."},
			{Path: "properties.azure.lustre_import_prefix", Label: "Import prefix", Kind: KindText, Advanced: true, Placeholder: "/",
				Help: "Only paths under this prefix are imported when the file system is created."},
		}},
	{Type: TypeFileShare, Label: "File share", Category: "Storage", NamePrefix: "share",
		Defaults: Properties{FileShareSizeGB: 100, FileShareProtocol: FileShareProtocolSMB, FileShareSKU: FileShareSKUStandard}, Fields: []Field{
			{Path: "properties.file_share_size_gb", Label: "Quota (GB)", Kind: KindNumber, Required: true, Min: num(1), Max: num(102400)},
			{Path: "properties.file_share_protocol", Label: "Protocol", Kind: KindEnum, Required: true,
				Options: azureOptions("file_share.protocol")},
			{Path: "properties.azure.file_share_sku", Label: "Tier", Kind: KindEnum, Options: opts("premium", "Premium", "standard", "Standard")},
			{Path: "properties.azure.file_share_access_tier", Label: "Access tier", Kind: KindEnum, Advanced: true, Options: azureOptions("file_share.access_tier")},
		}},
	// Nothing to set: what it may do comes from the roles granted to it, and
	// what uses it from uses_identity connections. Not drawn: reference
	// architectures don't show identities as boxes, so a badge on what uses
	// one stands for it, and it's managed from that box's Identity section.
	{Type: TypeManagedIdentity, Label: "Managed identity", Category: "Identity", NamePrefix: "id", OffCanvas: true, Fields: []Field{}},
	{Type: TypeLogAnalytics, Label: "Log Analytics workspace", Category: "Management", NamePrefix: "log",
		Defaults: Properties{LogRetentionDays: 30}, Fields: []Field{
			{Path: "properties.log_collect", Label: "Logs from this diagram", Kind: KindEnum, Placeholder: "Sent here",
				Options: opts("none", "Not sent here"),
				Help:    "Sent here: every storage account, file share, key vault, firewall, Bastion and NSG in the diagram sends its logs and metrics to this workspace (diagnostic settings)."},
			{Path: "properties.log_retention_days", Label: "Keep logs for (days)", Kind: KindNumber, Min: num(30), Placeholder: "30",
				Help: "30 days are included; longer retention is charged per GB per month (up to 730 days)."},
			{Path: "properties.azure.log_daily_cap_gb", Label: "Daily cap (GB)", Kind: KindNumber, Min: num(0), Advanced: true, Placeholder: "No cap",
				Help: "Stops collecting for the rest of the day once reached: a guard against surprise bills, at the cost of missing logs."},
		}},
	{Type: TypeKeyVault, Label: "Key vault", Category: "Security", NamePrefix: "kv", Fields: []Field{
		{Path: "properties.azure.kv_network", Label: "Network access", Kind: KindEnum, Placeholder: "All networks",
			Options: opts("selected", "Selected networks", "private", "Private only"),
			Help:    "Selected networks lets in the subnets of what reads from the vault, and the IP ranges below. Private only turns public access off: it's reached through private endpoints."},
		{Path: "properties.azure.kv_allowed_ips", Label: "Allowed IP ranges", Kind: KindCIDRList, Placeholder: "203.0.113.0/24",
			Help: "With selected networks: addresses that may reach the vault, such as your office."},
		{Path: "properties.azure.kv_sku", Label: "Tier", Kind: KindEnum, Advanced: true, Placeholder: "Standard",
			Options: azureOptions("key_vault.sku")},
		{Path: "properties.azure.kv_soft_delete_days", Label: "Recover deleted items for (days)", Kind: KindNumber, Advanced: true, Min: num(7), Max: num(90), Placeholder: "90"},
		{Path: "properties.azure.kv_keys", Label: "Keys", Kind: KindLines, Advanced: true, Placeholder: "team-hpc",
			Help: "RSA keys to create, one per line, for wrapping data keys (shared state). Rubix gives the deploying account Key Vault Crypto Officer to create them."},
		{Path: "properties.azure.kv_purge_protection_off", Label: "Allow purging deleted items early", Kind: KindBool, Advanced: true,
			Help: "Off by default: with purge protection nobody, including an attacker, can permanently delete secrets before the recovery period ends."},
	}},
	{Type: TypeEntraPrincipal, Label: "Entra user, group or app", Category: "Identity", NamePrefix: "Entra principal", OffCanvas: true,
		Defaults: Properties{EntraKind: EntraGroup},
		Fields: []Field{
			{Path: "properties.azure.entra_kind", Label: "Kind", Kind: KindEnum, Required: true,
				Options: opts(string(EntraGroup), "Group", string(EntraUser), "User", string(EntraApp), "App (service principal)"),
				Help:    "Prefer groups: people come and go, and the group's owner manages who's in it."},
			{Path: "properties.azure.entra_object_id", Label: "Object ID", Kind: KindText, Required: true, Placeholder: "00000000-0000-0000-0000-000000000000",
				Help: "On its Overview page in Microsoft Entra ID (for an app, under Enterprise applications)."},
		}},
	{Type: TypeRoleDefinition, Label: "Custom role", Category: "Identity", NamePrefix: "Custom role", OffCanvas: true,
		Defaults: Properties{RoleDataActions: []string{"Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read"}},
		Fields: []Field{
			{Path: "properties.description", Label: "Description", Kind: KindText, Placeholder: "Read job outputs and submit jobs"},
			{Path: "properties.azure.role_actions", Label: "Actions", Kind: KindLines, Placeholder: "Microsoft.Compute/virtualMachines/read",
				Help: "Management operations it allows, one per line. * is a wildcard: Microsoft.Compute/virtualMachines/*/read."},
			{Path: "properties.azure.role_data_actions", Label: "Data actions", Kind: KindLines, Placeholder: "Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read",
				Help: "Operations on data (blobs, files, secrets), one per line."},
			{Path: "properties.azure.role_not_actions", Label: "Except actions", Kind: KindLines, Advanced: true,
				Help: "Taken back out of Actions, e.g. */delete. This doesn't deny: another role can still allow them."},
			{Path: "properties.azure.role_not_data_actions", Label: "Except data actions", Kind: KindLines, Advanced: true},
			{Path: "properties.azure.role_assignable_at", Label: "Can be granted on", Kind: KindEnum, Placeholder: "Its resource group",
				Options: opts("subscription", "The whole subscription"),
				Help:    "Defining a role for the subscription needs permission to create roles there (Owner or User Access Administrator)."},
		}},
}

// EditorSchema returns the schema served at GET /schema.
func EditorSchema() Schema {
	out := make([]TypeInfo, len(types))
	for i, t := range types {
		common := commonFields
		if t.Type == TypeExistingVNet {
			// Its Azure name comes from its ID, and it stays where its owner put it.
			common = []Field{{Path: "name", Label: "Name", Kind: KindText, Required: true,
				Help: "A label for the diagram only: the network keeps its own name in Azure."}}
		}
		if t.Type == TypeEntraPrincipal {
			// It lives in the directory, not a region, and Azure knows it by its object ID.
			common = []Field{{Path: "name", Label: "Name", Kind: KindText, Required: true,
				Help: "A label for the diagram, such as the group's display name. Azure goes by the object ID."}}
		}
		if t.Type == TypeRoleDefinition {
			// A role has no region, and its name is unique across the directory.
			common = []Field{{Path: "name", Label: "Name", Kind: KindText, Required: true,
				Help: "The role's name in Azure. It must be unique in your directory, so include what it's for."}}
		}
		t.Fields = append(append([]Field{}, common...), t.Fields...)
		if TaggableTypes[t.Type] {
			help := "Name = value, one per line. Added to the diagram's own tags; a resource group's go on everything in it."
			t.Fields = append(t.Fields, Field{Path: "properties.tags", Label: "Tags", Kind: KindTags, Advanced: true,
				Placeholder: "CostCenter = 1234", Help: help})
		}
		t.Grouped = HasGroup(t.Type)
		out[i] = t
	}
	return Schema{Version: Version, Types: out, Relationships: Relationships, Roles: Roles, SSHKeyFromConnection: SSHKeyFromConnection}
}
