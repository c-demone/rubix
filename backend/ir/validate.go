package ir

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION ERROR
// ─────────────────────────────────────────────────────────────────────────────

// Issue is one validation problem, located precisely enough for the UI to put
// it next to the right field: a resource (or edge) id plus a field path such
// as "properties.cidr_block" or "properties.ingress[0].to_port".
type Issue struct {
	// Rule names the check that found it: "schema" for the validator,
	// "graph.loop", "net.subnet-overlap" and so on for later checks.
	Rule     string `json:"rule,omitempty"`
	Resource string `json:"resource,omitempty"`
	Edge     string `json:"edge,omitempty"`
	Field    string `json:"field,omitempty"`
	Message  string `json:"message"`
}

// ValidationError holds all errors found during IR validation.
// We collect all errors rather than stopping at the first one so the
// user sees everything wrong with their diagram in one pass.
type ValidationError struct {
	// Errors are the same problems as Issues, prefixed with where they are
	// ("resources[3] (vm1): ..."), for logs and the deploy dock.
	Errors []string
	Issues []Issue
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf(
		"IR validation failed with %d error(s):\n  - %s",
		len(e.Errors),
		strings.Join(e.Errors, "\n  - "),
	)
}

func (e *ValidationError) HasErrors() bool {
	return len(e.Errors) > 0
}

// ─────────────────────────────────────────────────────────────────────────────
// PUBLIC API
// ─────────────────────────────────────────────────────────────────────────────

// Validate checks a Diagram for structural correctness before compilation.
// Returns a *ValidationError listing all problems, or nil if valid.
func Validate(d *Diagram) error {
	v := &validator{diagram: d}
	v.run()
	if v.errors.HasErrors() {
		return &v.errors
	}
	return nil
}

// Check returns every problem in a diagram as located Issues. It never
// fails: an empty slice means the diagram is valid. The inspector calls it
// (through POST /validate) after every edit.
func Check(d *Diagram) []Issue {
	v := &validator{diagram: d}
	v.run()
	if v.errors.Issues == nil {
		return []Issue{}
	}
	for i := range v.errors.Issues {
		if v.errors.Issues[i].Rule == "" {
			v.errors.Issues[i].Rule = "schema"
		}
	}
	return v.errors.Issues
}

// ─────────────────────────────────────────────────────────────────────────────
// INTERNAL VALIDATOR
// ─────────────────────────────────────────────────────────────────────────────

var (
	budgetEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

// ─────────────────────────────────────────────────────────────────────────────

type validator struct {
	diagram *Diagram
	errors  ValidationError
}

func (v *validator) run() {
	v.checkMetadata()
	v.checkResources()
	v.checkEdges()
	v.checkLogWorkspaces()
}

// checkLogWorkspaces: one workspace collects the diagram's logs; others are
// set to not collect them.
func (v *validator) checkLogWorkspaces() {
	first := ""
	for _, r := range v.diagram.Resources {
		if r.Type != TypeLogAnalytics || r.Properties.LogCollect == "none" {
			continue
		}
		if first == "" {
			first = r.Name
			continue
		}
		v.errors.Errors = append(v.errors.Errors, r.Name+": "+first+" already collects this diagram's logs")
		v.errors.Issues = append(v.errors.Issues, Issue{Resource: r.ID, Field: "properties.log_collect",
			Message: first + " already collects this diagram's logs: set one of them to Not sent here"})
	}
}

// addError records a diagram-level problem (metadata, missing ids).
func (v *validator) addError(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	v.errors.Errors = append(v.errors.Errors, msg)
	v.errors.Issues = append(v.errors.Issues, Issue{Message: msg})
}

// metaError records a problem with the diagram's metadata.
func (v *validator) metaError(field, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	v.errors.Errors = append(v.errors.Errors, msg)
	v.errors.Issues = append(v.errors.Issues, Issue{Field: "metadata." + field, Message: msg})
}

// resError records a problem with one field of one resource. prefix keeps the
// long form ("resources[3] (vm1)") used in Errors.
func (v *validator) resError(prefix, id, field, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	v.errors.Errors = append(v.errors.Errors, prefix+": "+msg)
	v.errors.Issues = append(v.errors.Issues, Issue{Resource: id, Field: field, Message: msg})
}

// edgeError records a problem with one edge.
func (v *validator) edgeError(prefix, id, field, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	v.errors.Errors = append(v.errors.Errors, prefix+": "+msg)
	v.errors.Issues = append(v.errors.Issues, Issue{Edge: id, Field: field, Message: msg})
}

// ─────────────────────────────────────────────────────────────────────────────
// METADATA
// ─────────────────────────────────────────────────────────────────────────────

var (
	stateAccount   = regexp.MustCompile(`^[a-z0-9]{3,24}$`)
	stateContainer = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{1,61})[a-z0-9]$`)
	vaultKeyName   = regexp.MustCompile(`^[A-Za-z0-9-]{1,127}$`)
	stateKey       = regexp.MustCompile(`^https://[a-z0-9-]{3,24}\.vault\.(azure\.net|azure\.cn|usgovcloudapi\.net)/keys/[A-Za-z0-9-]{1,127}(/[0-9a-f]{32})?$`)
)

func (v *validator) checkMetadata() {
	m := v.diagram.Metadata
	if m.ID == "" {
		v.metaError("id", "metadata.id is required")
	}
	if m.Name == "" {
		v.metaError("name", "metadata.name is required")
	}
	if b := m.Budget; b != nil {
		if b.Monthly <= 0 {
			v.metaError("budget.monthly", "the monthly budget must be more than 0")
		}
		if b.Currency != "CAD" && b.Currency != "USD" {
			v.metaError("budget.currency", "the budget's currency must be CAD or USD, not %q", b.Currency)
		}
		for _, e := range b.Emails {
			if !budgetEmail.MatchString(e) {
				v.metaError("budget.emails", "%q isn't an email address", e)
			}
		}
	}
	if msg := tagProblem(m.Tags); msg != "" {
		v.metaError("tags", "%s", msg)
	}
	seenReq := map[string]bool{}
	for _, rt := range m.RequiredTags {
		if msg := tagProblem(map[string]string{rt.Name: ""}); msg != "" || strings.TrimSpace(rt.Name) == "" {
			v.metaError("required_tags", "required tag %q: %s", rt.Name, strings.TrimPrefix(msg, "tag "))
		}
		if seenReq[strings.ToLower(rt.Name)] {
			v.metaError("required_tags", "the required tag %s is listed twice", rt.Name)
		}
		seenReq[strings.ToLower(rt.Name)] = true
	}
	if s := m.State; s != nil {
		if s.Store != StateStoreAzure {
			v.metaError("state.store", "state can be kept in azure (or, with no state setting, on this computer), not %q", s.Store)
		}
		if !stateAccount.MatchString(s.Account) {
			v.metaError("state.account", "%q isn't a storage account name (3-24 lowercase letters and digits)", s.Account)
		}
		if !stateContainer.MatchString(s.Container) || strings.Contains(s.Container, "--") {
			v.metaError("state.container", "%q isn't a container name (3-63 lowercase letters, digits and single dashes)", s.Container)
		}
		if !stateKey.MatchString(s.Key) {
			v.metaError("state.key", "shared state needs a Key Vault key, like https://kv-state.vault.azure.net/keys/team-hpc")
		}
	}
	switch m.Environment {
	case "", EnvDevelopment, EnvTest, EnvProduction:
	default:
		v.metaError("environment", "metadata.environment must be development, test or production, not %q", m.Environment)
	}
	if p := m.PromotesTo; p != nil {
		switch {
		case p.ID == "":
			v.metaError("promotes_to", "metadata.promotes_to needs the production diagram's id")
		case p.ID == m.ID:
			v.metaError("promotes_to", "a dev copy can't promote into itself")
		case m.Environment == EnvProduction:
			v.metaError("promotes_to", "a dev copy can't be production: promote it into its production diagram instead")
		}
	}
	if m.Provider == "" {
		v.metaError("provider", "metadata.provider is required")
	} else if !isValidProvider(m.Provider) {
		v.metaError("provider", "metadata.provider %q is not supported (use: azure, aws, gcp)", m.Provider)
	}
	if m.Region == "" {
		v.metaError("region", "metadata.region is required")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// RESOURCES
// ─────────────────────────────────────────────────────────────────────────────

func (v *validator) checkResources() {
	// maps id → ResourceType for ContainerID + edge reference checks
	ids := make(map[string]ResourceType)

	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)

		if r.ID == "" {
			v.addError("resources[%d].id is required", i)
		} else if _, exists := ids[r.ID]; exists {
			v.resError(prefix, r.ID, "id", "duplicate id - every resource must have a unique id")
		} else {
			ids[r.ID] = r.Type
		}

		if r.Type == "" {
			v.resError(prefix, r.ID, "type", "type is required")
		} else if !isValidResourceType(r.Type) {
			v.resError(prefix, r.ID, "type", "type %q is not supported", r.Type)
		}

		if r.Name == "" {
			v.resError(prefix, r.ID, "name", "name is required")
		}

		if r.Provider == "" {
			v.resError(prefix, r.ID, "provider", "provider is required")
		} else if !isValidProvider(r.Provider) {
			v.resError(prefix, r.ID, "provider", "provider %q is not supported", r.Provider)
		}

		v.checkResourceProperties(prefix, r)
	}

	// Second pass: validate ContainerID and ResourceGroup references now that all IDs are known
	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		if r.ResourceGroup != "" {
			t, exists := ids[r.ResourceGroup]
			switch {
			case r.Type == TypeSubnet:
				v.resError(prefix, r.ID, "resource_group", "%s is in its network's resource group; Azure has no other way", r.Name)
			case !HasGroup(r.Type):
				v.resError(prefix, r.ID, "resource_group", "%s doesn't go in a resource group", r.Name)
			case !exists:
				v.resError(prefix, r.ID, "resource_group", "%s's resource group no longer exists", r.Name)
			case t != TypeResourceGroup:
				v.resError(prefix, r.ID, "resource_group", "%s's resource group is %q, which isn't one", r.Name, r.ResourceGroup)
			}
		}
		if r.ResourceGroup == "" && HasGroup(r.Type) && ResourceGroupOf(v.diagram, r.ID) == "" && !v.nested(r.ID) {
			v.resError(prefix, r.ID, "resource_group", "%s isn't in a resource group: pick one", r.Name)
		}
		if r.ContainerID == "" {
			continue
		}
		containerType, exists := ids[r.ContainerID]
		if !exists {
			v.resError(prefix, r.ID, "container_id", "container_id %q references a non-existent resource", r.ContainerID)
		} else if !IsContainer(containerType) {
			v.resError(prefix, r.ID, "container_id",
				"container_id %q references %s which is not a container type",
				r.ContainerID, containerType,
			)
		}
	}
}

func (v *validator) checkResourceProperties(prefix string, r Resource) {
	p := r.Properties
	// fail records a problem with one property of r.
	fail := func(field, format string, args ...any) {
		v.resError(prefix, r.ID, PropertyPath(field), format, args...)
	}
	if len(p.Tags) > 0 {
		if !TaggableTypes[r.Type] {
			fail("tags", "%s doesn't take tags in Azure", r.Name)
		} else if msg := tagProblem(p.Tags); msg != "" {
			fail("tags", "%s", msg)
		}
	}

	if r.Type == TypeEntraPrincipal {
		switch p.EntraKind {
		case EntraGroup, EntraUser, EntraApp:
		default:
			fail("entra_kind", "say whether %s is a user, a group or an app", r.Name)
		}
		if !objectIDRe.MatchString(p.EntraObjectID) {
			fail("entra_object_id", "the object ID is a GUID, like 00000000-0000-0000-0000-000000000000")
		}
		if r.ContainerID != "" {
			v.resError(prefix, r.ID, "container_id", "%s belongs to the directory, not a resource group", r.Name)
		}
	}

	if containsType(identityUsers, r.Type) {
		switch p.IdentityType {
		case VMIdentityNone, VMIdentitySystemAssigned, VMIdentityUserAssigned:
		default:
			fail("identity_type", "identity_type must be system_assigned or blank")
		}
	}

	switch r.Type {

	case TypeVirtualMachine, TypeScaleSet:
		if p.Size == "" {
			fail("size", "%s requires properties.azure.size", r.Type)
		} else if !isValidVMSize(p.Size) {
			fail("size", "properties.azure.size %q isn't an Azure VM size (e.g. Standard_D2s_v5)", p.Size)
		}
		if p.OS == "" {
			fail("os", "%s requires properties.os", r.Type)
		}
		validateImage(p, fail)
		if !IsWindowsOS(p.OS) && p.SSHKey == "" && p.AdminPassword == "" {
			fail("ssh_key", "%s requires either properties.ssh_key or properties.admin_password", r.Type)
		}
		if r.Type == TypeScaleSet {
			if p.Instances < 0 || p.Instances > 1000 {
				fail("instances", "a scale set holds 0 to 1000 instances")
			}
			if p.PublicIP {
				fail("public_ip", "Rubix doesn't give scale set instances public IPs; put a load balancer or a firewall DNAT rule in front")
			}
			if p.PrivateIP != "" {
				fail("private_ip", "scale set instances get their addresses from Azure; a fixed address is for single VMs")
			}
			switch p.SpotEviction {
			case "", "Delete", "Deallocate":
			default:
				fail("spot_eviction", "eviction must be Delete or Deallocate")
			}
			if (p.SpotEviction != "" || p.SpotMaxPrice != 0) && !p.Spot {
				fail("spot", "Spot settings only apply with Spot turned on")
			}
			if p.SpotMaxPrice < 0 {
				fail("spot_max_price", "the price limit can't be negative; leave it blank to pay up to the regular price")
			}
		}
		if p.AvailabilityZone != "" && p.AvailabilitySet != "" {
			fail("availability_zone", "properties.availability_zone and properties.azure.availability_set are mutually exclusive")
		}
		if p.UltraSSDEnabled && p.DiskType != DiskTypeUltra {
			fail("ultra_ssd_enabled", "properties.azure.ultra_ssd_enabled requires properties.disk_type to be %q", DiskTypeUltra)
		}

	case TypeVPC:
		if p.CIDRBlock == "" {
			fail("cidr_block", "network.vpc requires properties.cidr_block")
		} else if err := validateCIDR(p.CIDRBlock); err != nil {
			fail("cidr_block", "properties.cidr_block is invalid: %s", err)
		}
		for i, cidr := range p.AdditionalCIDRs {
			if err := validateCIDR(cidr); err != nil {
				fail(fmt.Sprintf("additional_cidrs[%d]", i), "properties.additional_cidrs[%d] is invalid: %s", i, err)
			}
		}

	case TypeSubnet:
		if p.CIDRBlock == "" {
			fail("cidr_block", "network.subnet requires properties.cidr_block")
		} else if err := validateCIDR(p.CIDRBlock); err != nil {
			fail("cidr_block", "properties.cidr_block is invalid: %s", err)
		}

	case TypeSecurityGroup:
		if p.SecurityGroupDescription == "" {
			fail("description", "network.security_group requires properties.description")
		}
		for i, rule := range p.IngressRules {
			v.checkSecurityRule(prefix, r.ID, fmt.Sprintf("ingress[%d]", i), rule)
		}
		for i, rule := range p.EgressRules {
			v.checkSecurityRule(prefix, r.ID, fmt.Sprintf("egress[%d]", i), rule)
		}

	case TypeRouteTable:
		names := map[string]bool{}
		prefixes := map[string]bool{}
		for i, rt := range p.Routes {
			at := fmt.Sprintf("routes[%d]", i)
			if rt.Name == "" {
				fail(at+".name", "route %d needs a name", i+1)
			} else if names[rt.Name] {
				fail(at+".name", "route name %q is used twice", rt.Name)
			}
			names[rt.Name] = true
			if pfx, err := netip.ParsePrefix(rt.AddressPrefix); err != nil || pfx.Masked() != pfx || !pfx.Addr().Is4() {
				fail(at+".address_prefix", "route %s: %q isn't an IPv4 address range like 10.2.0.0/16", rt.Name, rt.AddressPrefix)
			} else if prefixes[pfx.String()] {
				fail(at+".address_prefix", "route %s: another route already covers %s", rt.Name, pfx)
			} else {
				prefixes[pfx.String()] = true
			}
			switch rt.NextHopType {
			case NextHopVirtualAppliance:
				if rt.NextHopFirewall != "" {
					if rt.NextHopIP != "" {
						fail(at+".next_hop_ip", "route %s: give the firewall or an IP address, not both", rt.Name)
					}
				} else if a, err := netip.ParseAddr(rt.NextHopIP); err != nil || !a.Is4() {
					fail(at+".next_hop_ip", "route %s: a virtual appliance needs its private IPv4 address", rt.Name)
				}
			case NextHopInternet, NextHopVnetLocal, NextHopNone:
				if rt.NextHopIP != "" || rt.NextHopFirewall != "" {
					fail(at+".next_hop_ip", "route %s: only a virtual appliance next hop takes an IP address or firewall", rt.Name)
				}
			default:
				fail(at+".next_hop_type", "route %s: next hop must be VirtualAppliance, Internet, VnetLocal or None", rt.Name)
			}
		}

	case TypeFirewall:
		switch p.FirewallTier {
		case "", "basic", "standard", "premium":
		default:
			fail("firewall_tier", "tier must be basic, standard or premium")
		}
		switch p.ThreatIntelMode {
		case "", "Alert", "Off":
		case "Deny":
			if p.FirewallTier == "basic" {
				fail("threat_intel_mode", "Basic firewalls can only alert on threat intelligence, not deny")
			}
		default:
			fail("threat_intel_mode", "threat intelligence mode must be Alert, Deny or Off")
		}
		names := map[string]bool{}
		for i, fr := range p.FirewallRules {
			at := fmt.Sprintf("firewall_rules[%d]", i)
			if fr.Name == "" {
				fail(at+".name", "firewall rule %d needs a name", i+1)
			} else if names[fr.Name] {
				fail(at+".name", "firewall rule name %q is used twice", fr.Name)
			}
			names[fr.Name] = true
			checkFirewallRule(fr, func(field, format string, args ...any) {
				fail(at+"."+field, "firewall rule %s: "+format, append([]any{fr.Name}, args...)...)
			})
		}

	case TypeExistingVNet:
		if strings.TrimSpace(p.ExistingID) == "" {
			fail("existing_id", "an existing virtual network needs its Azure resource ID")
		} else if _, ok := ParseVNetID(p.ExistingID); !ok {
			fail("existing_id", "not a virtual network ID: it looks like /subscriptions/<id>/resourceGroups/<group>/providers/Microsoft.Network/virtualNetworks/<name> (or virtualHubs/<name> for a Virtual WAN hub)")
		}
		vhub := IsVirtualHub(p)
		if p.HubSecured && !vhub {
			fail("hub_secured", "only a Virtual WAN hub gives out this route; for a virtual network fill in its firewall's private IP")
		}
		if p.UseRemoteGateways && vhub {
			fail("use_remote_gateways", "not needed: networks on a Virtual WAN hub always use its gateways")
		}
		if p.CIDRBlock == "" {
			fail("cidr_block", "enter the network's address space, so Rubix can check yours doesn't overlap it")
		} else if err := validateCIDR(p.CIDRBlock); err != nil {
			fail("cidr_block", "properties.cidr_block is invalid: %s", err)
		}
		for i, cidr := range p.AdditionalCIDRs {
			if err := validateCIDR(cidr); err != nil {
				fail(fmt.Sprintf("additional_cidrs[%d]", i), "properties.additional_cidrs[%d] is invalid: %s", i, err)
			}
		}
		switch p.HubPeering {
		case "", PeeringSpokeOnly, PeeringBoth, PeeringManagedElsewhere:
		default:
			fail("hub_peering", "peering must be spoke_only, both or managed_elsewhere")
		}
		if p.HubFirewallIP != "" && vhub {
			fail("hub_firewall_ip", "not used with a Virtual WAN hub: tick Its firewall takes internet traffic instead")
		} else if p.HubFirewallIP != "" {
			if a, err := netip.ParseAddr(p.HubFirewallIP); err != nil || !a.Is4() {
				fail("hub_firewall_ip", "the firewall's private IP isn't an IPv4 address like 10.0.1.4")
			} else if !inSpaces(a, p) {
				fail("hub_firewall_ip", "%s isn't in this network's address space", a)
			}
		}
		for i, x := range p.FirewallAllow {
			if _, _, err := ParseAllow(x); err != nil {
				fail(fmt.Sprintf("firewall_allow[%d]", i), "%q %s", x, err)
			}
		}
		if p.HubDNSZones != "" {
			if _, ok := ParseGroupID(p.HubDNSZones); !ok {
				fail("hub_dns_zones", "not a resource group ID: it looks like /subscriptions/<id>/resourceGroups/<group>")
			}
		} else if p.HubDNSByPolicy {
			fail("hub_dns_by_policy", "fill in the shared private DNS zones first")
		}
		for i, x := range p.HubDNSServers {
			if a, err := netip.ParseAddr(x); err != nil || !a.Is4() {
				fail(fmt.Sprintf("hub_dns_servers[%d]", i), "%q isn't an IPv4 address", x)
			}
		}
		if p.HubSideReady && HubPeering(p) != PeeringSpokeOnly {
			fail("hub_side_ready", "only applies when Rubix creates the spoke side only")
		}

	case TypeNATGateway:
		if p.IdleTimeoutMinutes != 0 && (p.IdleTimeoutMinutes < 4 || p.IdleTimeoutMinutes > 120) {
			fail("idle_timeout_minutes", "idle timeout must be between 4 and 120 minutes")
		}

	case TypeLoadBalancer:
		if p.LBType == "" {
			fail("lb_type", "network.load_balancer requires properties.lb_type")
		} else if !isValidLBType(p.LBType) {
			fail("lb_type", "properties.lb_type %q is invalid (use: application/network)", p.LBType)
		}

	case TypeBlockStorage:
		if p.SizeGB <= 0 {
			fail("size_gb", "storage.block requires properties.size_gb > 0")
		}
		if p.DiskType == "" && p.DiskSKU == "" {
			fail("disk_type", "storage.block requires either properties.disk_type or properties.azure.disk_sku")
		}
		if p.DiskType != "" && !isValidDiskType(p.DiskType) {
			fail("disk_type", "properties.disk_type %q is invalid (use: ssd/hdd/premium/ultra/archive)", p.DiskType)
		}
		if (p.IOPS > 0 || p.ThroughputMBps > 0) && p.DiskType != DiskTypeUltra {
			field := "iops"
			if p.IOPS == 0 {
				field = "throughput_mbps"
			}
			fail(field, "properties.iops and properties.throughput_mbps are only valid for disk_type %q", DiskTypeUltra)
		}

	case TypeObjectStorage:
		if p.StorageClass != "" && !isValidStorageClass(p.StorageClass) {
			fail("storage_class", "properties.storage_class %q is invalid (use: standard/infrequent/cold/archive)", p.StorageClass)
		}
		if p.AccountReplication != "" && !isValidStorageReplication(p.AccountReplication) {
			fail("account_replication", "properties.azure.account_replication %q is invalid", p.AccountReplication)
		}
		if d := p.BlobSoftDeleteDays; d < 0 || d > 365 {
			fail("blob_soft_delete_days", "deleted blobs can be kept for 1 to 365 days (0 turns soft delete off), not %d", d)
		}
		seen := map[string]bool{}
		for _, c := range p.BlobContainers {
			if !stateContainer.MatchString(c) || strings.Contains(c, "--") {
				fail("blob_containers", "%q isn't a container name: 3-63 lowercase letters, digits and single dashes", c)
			}
			if seen[c] {
				fail("blob_containers", "the container %s is listed twice", c)
			}
			seen[c] = true
		}

	case TypeLogAnalytics:
		if d := p.LogRetentionDays; d != 0 && (d < 30 || d > 730) {
			fail("log_retention_days", "logs are kept for 30 to 730 days, not %d", d)
		}
		if p.LogDailyCapGB < 0 {
			fail("log_daily_cap_gb", "the daily cap can't be negative")
		}
		switch p.LogCollect {
		case "", "none":
		default:
			fail("log_collect", "log_collect must be empty (send the diagram's logs here) or none")
		}

	case TypeKeyVault:
		if !keyVaultName.MatchString(r.Name) || strings.Contains(r.Name, "--") {
			fail("name", "a key vault's name is 3 to 24 letters, digits and single hyphens, starting with a letter and not ending with a hyphen")
		}
		switch p.KeyVaultSKU {
		case "", "standard", "premium":
		default:
			fail("kv_sku", "kv_sku must be standard or premium")
		}
		if p.KeyVaultSoftDeleteDays != 0 && (p.KeyVaultSoftDeleteDays < 7 || p.KeyVaultSoftDeleteDays > 90) {
			fail("kv_soft_delete_days", "deleted items can be recovered for 7 to 90 days")
		}
		keys := map[string]bool{}
		for _, k := range p.KeyVaultKeys {
			if !vaultKeyName.MatchString(k) {
				fail("kv_keys", "%q isn't a key name: 1-127 letters, digits and dashes", k)
			}
			if keys[strings.ToLower(k)] {
				fail("kv_keys", "the key %s is listed twice", k)
			}
			keys[strings.ToLower(k)] = true
		}
		switch p.KeyVaultNetwork {
		case "", "selected", "private":
		default:
			fail("kv_network", "kv_network must be selected, private or blank")
		}
		for j, ip := range p.KeyVaultAllowedIPs {
			if _, _, err := net.ParseCIDR(ip); err != nil && net.ParseIP(ip) == nil {
				fail(fmt.Sprintf("kv_allowed_ips[%d]", j), "%q isn't an IP address or range", ip)
			}
		}

	case TypeLustre:
		tier, ok := LustreTiers[p.LustreThroughput]
		if !ok {
			fail("lustre_throughput", "throughput must be 40, 125, 250 or 500 MB/s per TiB")
		} else if p.LustreCapacityTiB < tier.MinTiB || p.LustreCapacityTiB%tier.StepTiB != 0 {
			fail("lustre_capacity_tib", "the %s MB/s tier comes in steps of %d TiB, from %d TiB", p.LustreThroughput, tier.StepTiB, tier.MinTiB)
		}
		switch p.MaintenanceDay {
		case "", "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday":
		default:
			fail("maintenance_day", "maintenance day must be a day of the week, such as Saturday")
		}
		if t := p.MaintenanceTimeUTC; t != "" {
			var h, m int
			if n, err := fmt.Sscanf(t, "%d:%d", &h, &m); err != nil || n != 2 || len(t) != 5 || h > 23 || m > 59 || h < 0 || m < 0 {
				fail("maintenance_time_utc", "maintenance time must be HH:MM in UTC, such as 22:00")
			}
		}
		switch p.AvailabilityZone {
		case "", "1", "2", "3":
		default:
			fail("availability_zone", "zone must be 1, 2 or 3")
		}
		for _, f := range []struct{ field, v string }{{"lustre_blob_container", p.LustreBlobContainer}, {"lustre_logs_container", p.LustreLogsContainer}} {
			if f.v != "" && !containerNameRE.MatchString(f.v) {
				fail(f.field, "a container name is 3 to 63 lowercase letters, digits and single hyphens, starting with a letter or digit")
			}
		}
		if lustreContainer(p) == lustreLogsContainer(p) {
			fail("lustre_logs_container", "the logs need their own container, not the one files are imported from")
		}
		if x := p.LustreImportPrefix; x != "" && !strings.HasPrefix(x, "/") {
			fail("lustre_import_prefix", "the import prefix is a path starting with /, such as /projects")
		}

	case TypeFileShare:
		if p.FileShareSizeGB <= 0 {
			fail("file_share_size_gb", "storage.fileshare requires properties.file_share_size_gb > 0")
		}
		if p.FileShareProtocol == "" {
			fail("file_share_protocol", "storage.fileshare requires properties.file_share_protocol")
		} else if !isValidFileShareProtocol(p.FileShareProtocol) {
			fail("file_share_protocol", "properties.file_share_protocol %q is invalid (use: SMB/NFS)", p.FileShareProtocol)
		}
		if p.FileShareProtocol == FileShareProtocolNFS && p.FileShareSKU != FileShareSKUPremium {
			fail("file_share_sku", "NFS protocol requires properties.azure.file_share_sku to be %q (Azure requirement)", FileShareSKUPremium)
		}

	case TypeResourceGroup:
		// Tags are optional - nothing required
	}
}

// checkSecurityRule validates one NSG rule. list is "ingress[i]" or "egress[i]".
func (v *validator) checkSecurityRule(prefix, id, list string, rule SecurityRule) {
	fail := func(field, format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		v.errors.Errors = append(v.errors.Errors, prefix+" "+list+": "+msg)
		v.errors.Issues = append(v.errors.Issues, Issue{Resource: id, Field: "properties." + list + "." + field, Message: msg})
	}
	if rule.Protocol == "" {
		fail("protocol", "protocol is required")
	}
	if rule.CIDR == "" {
		fail("cidr", "an address is required: a CIDR such as 10.0.0.0/8, an IP, or 0.0.0.0/0 for any address")
	} else if rule.CIDR != "*" && !IsServiceTag(rule.CIDR) {
		if err := validateCIDRorIP(rule.CIDR); err != nil {
			fail("cidr", "cidr %q is invalid: %s (or use a service tag: %s)", rule.CIDR, err, strings.Join(ServiceTags, ", "))
		}
	}
	if rule.FromPort < 0 || rule.FromPort > 65535 {
		fail("from_port", "from_port must be between 0 and 65535")
	}
	if rule.ToPort < 0 || rule.ToPort > 65535 {
		fail("to_port", "to_port must be between 0 and 65535")
	}
	if rule.ToPort < rule.FromPort {
		fail("to_port", "to_port must be >= from_port")
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// EDGES
// ─────────────────────────────────────────────────────────────────────────────

func (v *validator) checkEdges() {
	resourceIDs := make(map[string]ResourceType)
	for _, r := range v.diagram.Resources {
		resourceIDs[r.ID] = r.Type
	}

	edgeIDs := make(map[string]bool)

	for i, e := range v.diagram.Edges {
		prefix := fmt.Sprintf("edges[%d] (%s)", i, e.ID)

		if e.ID == "" {
			v.addError("edges[%d].id is required", i)
		} else if edgeIDs[e.ID] {
			v.edgeError(prefix, e.ID, "id", "duplicate id - every edge must have a unique id")
		} else {
			edgeIDs[e.ID] = true
		}

		if e.Source == "" {
			v.edgeError(prefix, e.ID, "source", "source is required")
		} else if _, ok := resourceIDs[e.Source]; !ok {
			v.edgeError(prefix, e.ID, "source", "source %q references a non-existent resource", e.Source)
		}

		if e.Target == "" {
			v.edgeError(prefix, e.ID, "target", "target is required")
		} else if _, ok := resourceIDs[e.Target]; !ok {
			v.edgeError(prefix, e.ID, "target", "target %q references a non-existent resource", e.Target)
		}

		if e.Relationship == "" {
			v.edgeError(prefix, e.ID, "relationship", "relationship is required")
		} else if !isValidRelationship(e.Relationship) {
			v.edgeError(prefix, e.ID, "relationship", "relationship %q is not valid", e.Relationship)
		}

		if e.Source != "" && e.Target != "" {
			v.checkRelationshipSemantics(prefix, e.ID, e.Relationship, resourceIDs[e.Source], resourceIDs[e.Target])
		}
	}
	v.validatePeerings()
	v.validatePrivateIPs()
	v.validateFirewalls()
	v.validateBastions()
	v.validatePrivateEndpoints()
	v.validateIdentities()
	v.validateLustreBlob()
	v.validateGrants()
	v.validateCustomRoles()
	v.validatePasswords()
}

// keyVaultName: Azure's rule for vault names, which are global (they're DNS names).
var keyVaultName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9-]{1,22}[A-Za-z0-9]$`)

// permission is Azure's form for an operation: provider and resource types
// separated by slashes, with * wildcards (Microsoft.Storage/*/read, *).
var permission = regexp.MustCompile(`^(\*|[A-Za-z0-9.*]+(/[A-Za-z0-9.*_-]+)+)$`)

// validateCustomRoles: a custom role allows something, its permissions are in
// Azure's form, and no two roles share a name (Azure names are tenant-wide,
// and the built-in names are taken).
func (v *validator) validateCustomRoles() {
	names := map[string]bool{}
	for i, r := range v.diagram.Resources {
		if r.Type != TypeRoleDefinition {
			continue
		}
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		p := r.Properties
		if len(p.RoleActions) == 0 && len(p.RoleDataActions) == 0 {
			v.resError(prefix, r.ID, "properties.azure.role_actions", "%s allows nothing: add actions or data actions", r.Name)
		}
		for _, f := range []struct {
			path string
			list []string
		}{{"properties.azure.role_actions", p.RoleActions}, {"properties.azure.role_data_actions", p.RoleDataActions},
			{"properties.azure.role_not_actions", p.RoleNotActions}, {"properties.azure.role_not_data_actions", p.RoleNotDataActions}} {
			for j, a := range f.list {
				if !permission.MatchString(a) {
					v.resError(prefix, r.ID, fmt.Sprintf("%s[%d]", f.path, j), "%q isn't a permission: use Azure's form, e.g. Microsoft.Storage/storageAccounts/read", a)
				}
			}
		}
		switch p.RoleAssignableAt {
		case RoleAssignableResourceGroup, RoleAssignableSubscription:
		default:
			v.resError(prefix, r.ID, "properties.azure.role_assignable_at", "role_assignable_at must be subscription or blank")
		}
		lower := strings.ToLower(r.Name)
		if _, builtin := RoleByName(r.Name); builtin {
			v.resError(prefix, r.ID, "name", "%s is a built-in role's name: pick another", r.Name)
		} else if names[lower] {
			v.resError(prefix, r.ID, "name", "two custom roles are called %s: role names must be unique", r.Name)
		}
		names[lower] = true
	}
}

// validateGrants: each has_role edge names a role that can be granted on its
// target, a principal holds each role on a scope once, and a resource that
// holds a role has a system-assigned identity to hold it with.
func (v *validator) validateGrants() {
	byID := map[string]Resource{}
	for _, r := range v.diagram.Resources {
		byID[r.ID] = r
	}
	seen := map[[3]string]bool{}
	noIdentity := map[string]bool{}
	for i, e := range v.diagram.Edges {
		if e.Relationship != RelHasRole {
			continue
		}
		prefix := fmt.Sprintf("edges[%d] (%s)", i, e.ID)
		src, ok1 := byID[e.Source]
		dst, ok2 := byID[e.Target]
		if !ok1 || !ok2 {
			continue // reported as a missing end
		}
		name := EdgeRole(e)
		if def := EdgeRoleDef(e); def != "" {
			custom, ok := byID[def]
			switch {
			case name != "":
				v.edgeError(prefix, e.ID, "properties.role", "%s's access to %s names both a built-in and a custom role", src.Name, dst.Name)
			case !ok || custom.Type != TypeRoleDefinition:
				v.edgeError(prefix, e.ID, "properties.role_definition", "%s's custom role on %s no longer exists", src.Name, dst.Name)
			case !CanGrantOn(v.diagram, custom, dst.ID):
				v.edgeError(prefix, e.ID, "properties.role_definition", "%s can only be granted inside %s, not on %s; make it grantable on the whole subscription, or define it there",
					custom.Name, byID[ResourceGroupOf(v.diagram, def)].Name, dst.Name)
			}
			name = "custom:" + def
		} else {
			role, known := RoleByName(name)
			switch {
			case name == "":
				v.edgeError(prefix, e.ID, "properties.role", "%s's access to %s needs a role", src.Name, dst.Name)
			case !known:
				v.edgeError(prefix, e.ID, "properties.role", "%q isn't a role Rubix knows", name)
			case !containsType(role.Scopes, dst.Type):
				v.edgeError(prefix, e.ID, "properties.role", "%s can't be granted on a %s", name, strings.ToLower(TypeLabel(dst.Type)))
			}
		}
		if e.Source == e.Target {
			v.edgeError(prefix, e.ID, "target", "%s can't be granted a role on itself", src.Name)
		}
		k := [3]string{e.Source, e.Target, name}
		if seen[k] {
			shown := name
			if def := EdgeRoleDef(e); def != "" {
				shown = byID[def].Name
			}
			v.edgeError(prefix, e.ID, "properties.role", "%s already has %s on %s", src.Name, shown, dst.Name)
		}
		seen[k] = true
		if src.Type != TypeManagedIdentity && src.Type != TypeEntraPrincipal && !HasSystemIdentity(src) && !noIdentity[src.ID] {
			noIdentity[src.ID] = true
			msg := fmt.Sprintf("%s holds roles but has no system-assigned identity to hold them with", src.Name)
			v.errors.Errors = append(v.errors.Errors, prefix+": "+msg)
			v.errors.Issues = append(v.errors.Issues, Issue{Rule: "identity.no-identity", Resource: src.ID, Field: "properties.azure.identity_type", Message: msg})
		}
	}
}

// containerNameRE is a valid Blob container name.
var containerNameRE = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9]|-[a-z0-9]){2,62}$`)

func lustreContainer(p Properties) string     { return orDefault(p.LustreBlobContainer, "lustre") }
func lustreLogsContainer(p Properties) string { return orDefault(p.LustreLogsContainer, "lustre-logs") }

// LustreBlob is a Lustre file system's Blob integration settings, defaults filled in.
func LustreBlob(p Properties) (container, logs, prefix string) {
	return lustreContainer(p), lustreLogsContainer(p), orDefault(p.LustreImportPrefix, "/")
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// validateLustreBlob: a Lustre file system imports from one storage account.
func (v *validator) validateLustreBlob() {
	seen := map[string]bool{}
	for i, e := range v.diagram.Edges {
		if e.Relationship != RelUsesBlob {
			continue
		}
		if seen[e.Source] {
			v.edgeError(fmt.Sprintf("edges[%d] (%s)", i, e.ID), e.ID, "target", "%s already uses a storage account for Blob integration; it can use one", e.Source)
		}
		seen[e.Source] = true
	}
}

// validateIdentities: identity_type "user_assigned" (from diagrams made
// before managed identities were resources) needs a uses_identity connection,
// and a resource uses each identity at most once.
func (v *validator) validateIdentities() {
	uses := map[string]map[string]bool{}
	for i, e := range v.diagram.Edges {
		if e.Relationship != RelUsesIdentity {
			continue
		}
		if uses[e.Source] == nil {
			uses[e.Source] = map[string]bool{}
		}
		if uses[e.Source][e.Target] {
			v.edgeError(fmt.Sprintf("edges[%d] (%s)", i, e.ID), e.ID, "target", "%s already uses this identity", e.Source)
		}
		uses[e.Source][e.Target] = true
	}
	for i, r := range v.diagram.Resources {
		if r.Properties.IdentityType == VMIdentityUserAssigned && len(uses[r.ID]) == 0 {
			v.resError(fmt.Sprintf("resources[%d] (%s)", i, r.ID), r.ID, "properties.azure.identity_type",
				"%s is set to use a user-assigned identity but isn't connected to one: add a Managed identity and connect %s to it (uses identity)", r.Name, r.Name)
		}
	}
}

// checkFirewallRule checks one rule's fields for its kind.
func checkFirewallRule(r FirewallRule, fail func(field, format string, args ...any)) {
	addr := func(field, s string) {
		if s == "" {
			fail(field, "needs an address range, or * for any")
		} else if s != "*" {
			if err := validateCIDRorIP(s); err != nil {
				fail(field, "%s", err)
			}
		}
	}
	addr("source", r.Source)
	switch r.Kind {
	case FirewallRuleNetwork:
		switch r.Protocol {
		case "tcp", "udp", "any":
			if _, _, err := ParsePorts(r.Ports); err != nil {
				fail("ports", "%s", err)
			}
		case "icmp":
			if r.Ports != "" && r.Ports != "*" {
				fail("ports", "ICMP has no ports; use *")
			}
		default:
			fail("protocol", "protocol must be tcp, udp, icmp or any")
		}
		addr("destination", r.Destination)
	case FirewallRuleApplication:
		if r.Protocol != "https" && r.Protocol != "http" {
			fail("protocol", "protocol must be https or http")
		}
		if len(r.FQDNs) == 0 {
			fail("fqdns", "needs at least one domain name, such as *.ubuntu.com")
		}
		for _, f := range r.FQDNs {
			if !validFQDN(f) {
				fail("fqdns", "%q isn't a domain name (a leading *. is allowed)", f)
			}
		}
	case FirewallRuleDNAT:
		if r.Protocol != "tcp" && r.Protocol != "udp" {
			fail("protocol", "protocol must be tcp or udp")
		}
		if from, to, err := ParsePorts(r.Ports); err != nil || from != to || from == 0 {
			fail("ports", "a DNAT rule forwards one public port, such as 2222")
		}
		if a, err := netip.ParseAddr(r.TranslatedAddress); err != nil || !a.Is4() {
			fail("translated_address", "needs the private IPv4 address to forward to")
		}
		if r.TranslatedPort < 1 || r.TranslatedPort > 65535 {
			fail("translated_port", "needs the port to forward to (1-65535)")
		}
	default:
		fail("kind", "kind must be network, application or dnat")
	}
}

// ParsePorts reads "443", "8000-8100", or "*" (or "") for any port, which
// comes back as 0, 0.
func ParsePorts(s string) (from, to int, err error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "*" {
		return 0, 0, nil
	}
	a, b, isRange := strings.Cut(s, "-")
	if _, err := fmt.Sscanf(strings.TrimSpace(a), "%d", &from); err != nil {
		return 0, 0, fmt.Errorf("%q isn't a port, a range like 8000-8100, or *", s)
	}
	to = from
	if isRange {
		if _, err := fmt.Sscanf(strings.TrimSpace(b), "%d", &to); err != nil {
			return 0, 0, fmt.Errorf("%q isn't a port, a range like 8000-8100, or *", s)
		}
	}
	if from < 1 || to > 65535 || to < from {
		return 0, 0, fmt.Errorf("ports must be 1-65535, low to high")
	}
	return from, to, nil
}

func validFQDN(s string) bool {
	s = strings.TrimPrefix(s, "*.")
	if s == "" || len(s) > 253 || !strings.Contains(s, ".") {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// validateFirewalls checks what Azure requires around an Azure Firewall: its
// own subnet named AzureFirewallSubnet, at least a /26, holding nothing else
// and with no NSG; one more such subnet for a Basic firewall's management
// traffic; and routes that name a firewall name one that exists.
func (v *validator) validateFirewalls() {
	byID := map[string]Resource{}
	for _, r := range v.diagram.Resources {
		byID[r.ID] = r
	}
	parentVNet := func(s Resource) string {
		for _, e := range v.diagram.Edges {
			if e.Source == s.ID && e.Relationship == RelBelongsTo {
				return e.Target
			}
		}
		return s.ContainerID
	}
	big := func(s Resource) bool {
		p, err := netip.ParsePrefix(s.Properties.CIDRBlock)
		return err == nil && p.Bits() <= 26
	}
	fwIn := map[string]string{} // firewall subnet id → firewall id
	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		switch r.Type {
		case TypeFirewall:
			s, ok := byID[r.ContainerID]
			if !ok || s.Type != TypeSubnet {
				continue // container errors are reported elsewhere
			}
			if s.Name != FirewallSubnetName {
				v.resError(prefix, r.ID, "container_id", "an Azure Firewall must sit in a subnet named %s (this one is %s)", FirewallSubnetName, s.Name)
			} else if !big(s) {
				v.resError(prefix, r.ID, "container_id", "%s must be at least a /26 (64 addresses)", FirewallSubnetName)
			}
			if other, taken := fwIn[s.ID]; taken {
				v.resError(prefix, r.ID, "container_id", "%s already holds %s; one firewall per subnet", s.Name, byID[other].Name)
			}
			fwIn[s.ID] = r.ID
			if r.Properties.FirewallTier == "basic" {
				found := false
				for _, o := range v.diagram.Resources {
					if o.Type == TypeSubnet && o.Name == FirewallManagementSubnetName && parentVNet(o) == parentVNet(s) && big(o) {
						found = true
					}
				}
				if !found {
					v.resError(prefix, r.ID, "properties.azure.firewall_tier",
						"a Basic firewall also needs a subnet named %s (at least a /26) in the same virtual network", FirewallManagementSubnetName)
				}
			}
		case TypeRouteTable:
			for j, rt := range r.Properties.Routes {
				if rt.NextHopFirewall == "" {
					continue
				}
				fw, ok := byID[rt.NextHopFirewall]
				if ok && fw.Type == TypeExistingVNet {
					if fw.Properties.HubFirewallIP == "" {
						v.resError(prefix, r.ID, fmt.Sprintf("properties.routes[%d].next_hop_firewall", j),
							"route %s: enter %s's firewall private IP first", rt.Name, fw.Name)
					}
					continue
				}
				if !ok || fw.Type != TypeFirewall {
					v.resError(prefix, r.ID, fmt.Sprintf("properties.routes[%d].next_hop_firewall", j),
						"route %s: next_hop_firewall %q isn't an Azure Firewall in the diagram", rt.Name, rt.NextHopFirewall)
				}
			}
		}
	}
	// Nothing else may sit in the firewall's subnet, and it can't have an NSG.
	for i, r := range v.diagram.Resources {
		if r.Type == TypeFirewall {
			continue
		}
		if s, ok := byID[r.ContainerID]; ok && s.Type == TypeSubnet && (s.Name == FirewallSubnetName || s.Name == FirewallManagementSubnetName) {
			v.resError(fmt.Sprintf("resources[%d] (%s)", i, r.ID), r.ID, "container_id", "%s is reserved for the firewall; move %s to another subnet", s.Name, r.Name)
		}
	}
	for i, e := range v.diagram.Edges {
		if s, ok := byID[e.Source]; ok && e.Relationship == RelProtectedBy && s.Type == TypeSubnet &&
			(s.Name == FirewallSubnetName || s.Name == FirewallManagementSubnetName) {
			v.edgeError(fmt.Sprintf("edges[%d] (%s)", i, e.ID), e.ID, "source", "Azure doesn't allow an NSG on %s; the firewall's own rules filter its traffic", s.Name)
		}
	}
}

// validatePrivateIPs: a fixed private address (a VM's, or an internal load
// balancer's frontend) must be a usable address in its subnet (Azure keeps the
// first four and the last), and no two resources can share one.
func (v *validator) validatePrivateIPs() {
	byID := map[string]Resource{}
	for _, r := range v.diagram.Resources {
		byID[r.ID] = r
	}
	owner := map[netip.Addr]string{}
	for i, r := range v.diagram.Resources {
		if (r.Type != TypeVirtualMachine && r.Type != TypeLoadBalancer) || r.Properties.PrivateIP == "" {
			continue
		}
		if r.Type == TypeLoadBalancer && !r.Properties.Internal {
			v.resError(fmt.Sprintf("resources[%d] (%s)", i, r.ID), r.ID, "properties.private_ip",
				"only an internal load balancer has a private frontend address")
			continue
		}
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		fail := func(format string, args ...any) {
			v.resError(prefix, r.ID, "properties.private_ip", format, args...)
		}
		a, err := netip.ParseAddr(r.Properties.PrivateIP)
		if err != nil || !a.Is4() {
			fail("%q isn't an IPv4 address", r.Properties.PrivateIP)
			continue
		}
		if s, ok := byID[r.ContainerID]; ok && s.Type == TypeSubnet {
			if n, err := netip.ParsePrefix(s.Properties.CIDRBlock); err == nil {
				n = n.Masked()
				switch {
				case !n.Contains(a):
					fail("%s isn't in %s's range %s", a, s.Name, n)
					continue
				case reservedIn(n, a):
					fail("Azure keeps %s in %s (the first four addresses and the last); pick another", a, n)
					continue
				}
			}
		}
		if other, taken := owner[a]; taken {
			fail("%s is already %s's address", a, byID[other].Name)
			continue
		}
		owner[a] = r.ID
	}
}

// reservedIn reports whether Azure reserves a in subnet n.
func reservedIn(n netip.Prefix, a netip.Addr) bool {
	b, x := n.Addr().As4(), a.As4()
	base := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	ip := uint32(x[0])<<24 | uint32(x[1])<<16 | uint32(x[2])<<8 | uint32(x[3])
	last := base | (1<<(32-n.Bits()) - 1)
	return ip-base < 4 || ip == last
}

// validatePeerings: a VNet can't peer with itself, and one connection peers
// two VNets both ways, so a second one between the same pair is a mistake.
func (v *validator) validatePeerings() {
	seen := map[[2]string]string{}
	for i, e := range v.diagram.Edges {
		if e.Relationship != RelPeeredWith || e.Source == "" || e.Target == "" {
			continue
		}
		prefix := fmt.Sprintf("edges[%d] (%s)", i, e.ID)
		if e.Source == e.Target {
			v.edgeError(prefix, e.ID, "target", "a virtual network can't be peered with itself")
			continue
		}
		pair := [2]string{e.Source, e.Target}
		if pair[0] > pair[1] {
			pair[0], pair[1] = pair[1], pair[0]
		}
		if first, ok := seen[pair]; ok {
			v.edgeError(prefix, e.ID, "target", "these virtual networks are already peered by %s; one connection peers them both ways", first)
			continue
		}
		seen[pair] = e.ID
	}
	v.validateExisting()
}

// validateExisting: Rubix manages neither side of a peering between two
// existing VNets; each existing VNet is referenced once; and a VNet can use
// a remote gateway through one peering only.
func (v *validator) validateExisting() {
	byID := map[string]Resource{}
	ids := map[string]string{}
	for i, r := range v.diagram.Resources {
		byID[r.ID] = r
		if r.Type != TypeExistingVNet {
			continue
		}
		if x, ok := ParseVNetID(r.Properties.ExistingID); ok {
			k := strings.ToLower(x.Subscription + "/" + x.ResourceGroup + "/" + x.Name)
			if other, dup := ids[k]; dup {
				v.resError(fmt.Sprintf("resources[%d] (%s)", i, r.ID), r.ID, "properties.azure.existing_id", "%s already refers to this network", other)
			}
			ids[k] = r.Name
		}
	}
	for i, r := range v.diagram.Resources {
		if r.Type != TypePrivateDNSZone || r.Properties.ZoneHub == "" {
			continue
		}
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		if hub, ok := byID[r.Properties.ZoneHub]; !ok || hub.Type != TypeExistingVNet {
			v.resError(prefix, r.ID, "properties.azure.zone_hub", "%s's hub isn't in the diagram any more", r.Name)
		} else if hub.Properties.HubDNSZones == "" {
			v.resError(prefix, r.ID, "properties.azure.zone_hub", "fill in %s's shared private DNS zones first", hub.Name)
		}
	}
	gateways := map[string]string{}
	for i, e := range v.diagram.Edges {
		a, b := byID[e.Source], byID[e.Target]
		if e.Relationship != RelPeeredWith || a.ID == "" || b.ID == "" || a.ID == b.ID {
			continue
		}
		prefix := fmt.Sprintf("edges[%d] (%s)", i, e.ID)
		if a.Type == TypeExistingVNet && b.Type == TypeExistingVNet {
			v.edgeError(prefix, e.ID, "target", "Rubix can't peer two existing networks: it manages neither of them")
			continue
		}
		if b.Type == TypeExistingVNet {
			a, b = b, a
		}
		if a.Type != TypeExistingVNet || !a.Properties.UseRemoteGateways || HubPeering(a.Properties) == PeeringManagedElsewhere {
			continue
		}
		if other, taken := gateways[b.ID]; taken {
			v.edgeError(prefix, e.ID, "target", "%s already uses %s's gateway; a network can use a remote gateway through one peering only", b.Name, other)
			continue
		}
		gateways[b.ID] = a.Name
	}
}

// checkRelationshipSemantics applies the Relationships table: which resource
// types each relationship may start and end at.
func (v *validator) checkRelationshipSemantics(prefix, id string, rel Relationship, source, target ResourceType) {
	rule, ok := RelationshipRuleFor(rel)
	if !ok {
		return
	}
	if len(rule.Sources) > 0 && !containsType(rule.Sources, source) {
		v.edgeError(prefix, id, "source", "%s source must be %s (got %s)", rel, joinTypes(rule.Sources), source)
	}
	if len(rule.Targets) > 0 && !containsType(rule.Targets, target) {
		v.edgeError(prefix, id, "target", "%s target must be %s (got %s)", rel, joinTypes(rule.Targets), target)
	}
}

func joinTypes(ts []ResourceType) string {
	s := make([]string, len(ts))
	for i, t := range ts {
		s[i] = string(t)
	}
	return strings.Join(s, " or ")
}

// ─────────────────────────────────────────────────────────────────────────────
// CIDR VALIDATION
// ─────────────────────────────────────────────────────────────────────────────

// validateCIDR checks that a string is a valid CIDR block e.g. "10.0.0.0/16".
//
// Checks performed:
//  1. Syntactically valid CIDR
//  2. No host bits set ("10.0.1.5/16" is invalid - should be "10.0.0.0/16")
//  3. Prefix is not /31 or /32 - all three cloud providers (Azure, AWS, GCP)
//     reserve the first 4 and last 1 addresses in every subnet, meaning a /29
//     is the smallest practical subnet (8 addresses, 3 usable after reservations).
//     /31 and /32 leave zero usable addresses for cloud resources.
//  4. Not a provider-reserved range that cannot be used in a VNet/VPC:
//     - 169.254.0.0/16  link-local (Azure internal, AWS metadata service)
//     - 168.63.129.16   Azure platform DNS / health probe IP (single host)
//     - 100.64.0.0/10   AWS shared address space (used internally by AWS)
//
// Cloud provider reserved addresses within a valid subnet (informational, not
// validated here since they depend on the subnet's specific range):
//
//	Azure reserves: .0 (network), .1 (gateway), .2-.3 (DNS), .255 (broadcast)
//	AWS reserves:   .0 (network), .1 (gateway), .2 (DNS), .3 (future), .255 (broadcast)
//	GCP reserves:   .0 (network), .1 (gateway), .255 (broadcast)  [no .2/.3 reservation]
func validateCIDR(cidr string) error {
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("%q is not a valid CIDR block", cidr)
	}

	// Check 1: host bits must be zero
	if !ip.Equal(network.IP) {
		return fmt.Errorf(
			"%q has host bits set - did you mean %s?",
			cidr, network.String(),
		)
	}

	// Check 2: prefix length must leave usable addresses after provider reservations.
	// All three providers reserve 5 addresses (first 4 + last 1).
	// /29 = 8 addresses, 3 usable — smallest practical subnet.
	// /30 = 4 addresses, 0 usable after reservations (Azure/AWS reserve 5 of 4 - invalid).
	// /31 = 2 addresses, /32 = 1 address — both unusable.
	ones, _ := network.Mask.Size()
	if ones > 29 {
		return fmt.Errorf(
			"%q is too small to use - all three cloud providers reserve 5 addresses "+
				"per subnet (network, gateway, DNS x2, broadcast), "+
				"leaving zero usable IPs in a /%d. Minimum practical size is /29",
			cidr, ones,
		)
	}

	// Check 3: provider-reserved ranges that cannot be used in a VNet/VPC
	reservedRanges := []struct {
		cidr   string
		reason string
	}{
		{
			"169.254.0.0/16",
			"link-local range reserved by all cloud providers for internal platform use " +
				"(Azure internal services, AWS EC2 metadata service at 169.254.169.254)",
		},
		{
			"100.64.0.0/10",
			"shared address space (RFC 6598) reserved by AWS for internal use - " +
				"cannot be used in a VPC CIDR",
		},
		{
			"192.0.2.0/24",
			"TEST-NET-1 (RFC 5737) - documentation range, not routable",
		},
		{
			"198.51.100.0/24",
			"TEST-NET-2 (RFC 5737) - documentation range, not routable",
		},
		{
			"203.0.113.0/24",
			"TEST-NET-3 (RFC 5737) - documentation range, not routable",
		},
	}

	for _, reserved := range reservedRanges {
		_, reservedNet, _ := net.ParseCIDR(reserved.cidr)
		// Check if the proposed CIDR overlaps with the reserved range
		if reservedNet.Contains(network.IP) || network.Contains(reservedNet.IP) {
			return fmt.Errorf(
				"%q overlaps with reserved range %s: %s",
				cidr, reserved.cidr, reserved.reason,
			)
		}
	}

	return nil
}

// validateCIDRorIP accepts either a CIDR block or a plain IP address.
// Used for security group rule CIDRs which can be "0.0.0.0/0" or "10.0.0.1".
func validateCIDRorIP(s string) error {
	// Firewall/NSG rule sources may be any aligned CIDR, including 0.0.0.0/0
	// and /32 hosts. The size and reserved-range checks only apply to
	// network address spaces (validateCIDR).
	if strings.Contains(s, "/") {
		ip, network, err := net.ParseCIDR(s)
		if err != nil {
			return fmt.Errorf("%q is not a valid CIDR block", s)
		}
		if !ip.Equal(network.IP) {
			return fmt.Errorf("%q has host bits set - did you mean %s?", s, network.String())
		}
		return nil
	}
	// Try plain IP
	if net.ParseIP(s) == nil {
		return fmt.Errorf("%q is not a valid IP address or CIDR", s)
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ENUM HELPERS
// ─────────────────────────────────────────────────────────────────────────────

func isValidProvider(p Provider) bool {
	switch p {
	case ProviderAzure, ProviderAWS, ProviderGCP:
		return true
	}
	return false
}

func isValidResourceType(t ResourceType) bool {
	switch t {
	case TypeResourceGroup,
		TypeVirtualMachine,
		TypeScaleSet,
		TypeVPC,
		TypeSubnet,
		TypeSecurityGroup,
		TypeLoadBalancer,
		TypeNATGateway,
		TypeRouteTable,
		TypeFirewall,
		TypeBastion,
		TypePrivateEndpoint,
		TypePrivateDNSZone,
		TypeExistingVNet,
		TypeBlockStorage,
		TypeObjectStorage,
		TypeFileShare,
		TypeLustre,
		TypeManagedIdentity,
		TypeRoleDefinition,
		TypeEntraPrincipal,
		TypeKeyVault,
		TypeLogAnalytics:
		return true
	}
	return false
}

func isValidVMSize(s VMSize) bool {
	_, legacy := LegacyVMSizes[s]
	return legacy || IsAzureVMSize(string(s))
}

func isValidLBType(t LBType) bool {
	switch t {
	case LBTypeApplication, LBTypeNetwork:
		return true
	}
	return false
}

func isValidDiskType(t DiskType) bool {
	switch t {
	case DiskTypeSSD, DiskTypeHDD, DiskTypePremium, DiskTypeUltra, DiskTypeArchive:
		return true
	}
	return false
}

func isValidStorageClass(s StorageClass) bool {
	switch s {
	case StorageClassStandard, StorageClassInfrequent, StorageClassCold, StorageClassArchive:
		return true
	}
	return false
}

func isValidStorageReplication(r StorageReplication) bool {
	switch r {
	case StorageReplicationLRS,
		StorageReplicationGRS,
		StorageReplicationZRS,
		StorageReplicationGZRS,
		StorageReplicationRAGRS,
		StorageReplicationRAGZRS:
		return true
	}
	return false
}

func isValidFileShareProtocol(p FileShareProtocol) bool {
	switch p {
	case FileShareProtocolSMB, FileShareProtocolNFS:
		return true
	}
	return false
}

func isValidRelationship(r Relationship) bool {
	switch r {
	case RelBelongsTo,
		RelDeployedIn,
		RelProtectedBy,
		RelMounts,
		RelReadsFrom,
		RelWritesTo,
		RelUsesBlob,
		RelRoutesTo,
		RelEgressVia,
		RelPeeredWith,
		RelRoutedBy,
		RelUsesIdentity,
		RelHasRole,
		RelPrivateLinkTo,
		RelRegistersIn,
		RelLinkedTo:
		return true
	}
	return false
}

func containsType(slice []ResourceType, t ResourceType) bool {
	for _, s := range slice {
		if s == t {
			return true
		}
	}
	return false
}

// validatePasswords: a Windows VM or scale set keeps its admin password in a
// key vault in the diagram (Rubix generates it); a vault set on a Linux one is
// left unused, so it must still name a vault.
func (v *validator) validatePasswords() {
	vaults := map[string]bool{}
	for _, r := range v.diagram.Resources {
		if r.Type == TypeKeyVault {
			vaults[r.ID] = true
		}
	}
	for i, r := range v.diagram.Resources {
		if r.Type != TypeVirtualMachine && r.Type != TypeScaleSet {
			continue
		}
		p := r.Properties
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		switch {
		case p.CredentialVault != "" && !vaults[p.CredentialVault]:
			v.resError(prefix, r.ID, "properties.credential_vault", "the admin password vault %q isn't a key vault in this diagram", p.CredentialVault)
		case IsWindowsOS(p.OS) && p.CredentialVault == "" && p.AdminPassword == "":
			v.resError(prefix, r.ID, "properties.credential_vault", "a Windows %s needs a key vault for its admin password", strings.ToLower(TypeLabel(r.Type)))
		}
	}
}

// IsWindowsOS reports whether an image key (properties.os) is a Windows image.
func IsWindowsOS(os string) bool { return strings.HasPrefix(os, "windows") }

// objectIDRe matches an Entra object ID (a GUID).
var objectIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// tagProblem checks tags against Azure's limits: at most 50, names up to
// 512 characters without < > % & \ ? /, values up to 256. "" when fine.
func tagProblem(tags map[string]string) string {
	if len(tags) > 50 {
		return fmt.Sprintf("Azure allows 50 tags, not %d", len(tags))
	}
	for k, val := range tags {
		switch {
		case strings.TrimSpace(k) == "":
			return "a tag needs a name"
		case len(k) > 512:
			return fmt.Sprintf("tag %.20s…: names can be 512 characters at most", k)
		case strings.ContainsAny(k, `<>%&\?/`):
			return fmt.Sprintf("tag %s: names can't contain < > %% & \\ ? /", k)
		case len(val) > 256:
			return fmt.Sprintf("tag %s: values can be 256 characters at most", k)
		}
	}
	return ""
}

// nested follows belongs_to and deployed_in edges to a resource group: the
// oldest files say where a resource lives with edges alone.
func (v *validator) nested(id string) bool {
	for seen := 0; seen < 64; seen++ {
		if ResourceGroupOf(v.diagram, id) != "" {
			return true
		}
		next := ""
		for _, e := range v.diagram.Edges {
			if e.Source == id && (e.Relationship == RelBelongsTo || e.Relationship == RelDeployedIn) {
				next = e.Target
			}
		}
		if next == "" {
			return false
		}
		id = next
	}
	return false
}
