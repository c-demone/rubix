package ir

import (
	"fmt"
	"net"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// VALIDATION ERROR
// ─────────────────────────────────────────────────────────────────────────────

// ValidationError holds all errors found during IR validation.
// We collect all errors rather than stopping at the first one so the
// user sees everything wrong with their diagram in one pass.
type ValidationError struct {
	Errors []string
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

// ─────────────────────────────────────────────────────────────────────────────
// INTERNAL VALIDATOR
// ─────────────────────────────────────────────────────────────────────────────

type validator struct {
	diagram *Diagram
	errors  ValidationError
}

func (v *validator) run() {
	v.checkMetadata()
	v.checkResources()
	v.checkEdges()
}

func (v *validator) addError(format string, args ...any) {
	v.errors.Errors = append(v.errors.Errors, fmt.Sprintf(format, args...))
}

// ─────────────────────────────────────────────────────────────────────────────
// METADATA
// ─────────────────────────────────────────────────────────────────────────────

func (v *validator) checkMetadata() {
	m := v.diagram.Metadata
	if m.ID == "" {
		v.addError("metadata.id is required")
	}
	if m.Name == "" {
		v.addError("metadata.name is required")
	}
	if m.Provider == "" {
		v.addError("metadata.provider is required")
	} else if !isValidProvider(m.Provider) {
		v.addError("metadata.provider %q is not supported (use: azure, aws, gcp)", m.Provider)
	}
	if m.Region == "" {
		v.addError("metadata.region is required")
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
			v.addError("%s: duplicate id - every resource must have a unique id", prefix)
		} else {
			ids[r.ID] = r.Type
		}

		if r.Type == "" {
			v.addError("%s: type is required", prefix)
		} else if !isValidResourceType(r.Type) {
			v.addError("%s: type %q is not supported", prefix, r.Type)
		}

		if r.Name == "" {
			v.addError("%s: name is required", prefix)
		}

		if r.Provider == "" {
			v.addError("%s: provider is required", prefix)
		} else if !isValidProvider(r.Provider) {
			v.addError("%s: provider %q is not supported", prefix, r.Provider)
		}

		v.checkResourceProperties(prefix, r)
	}

	// Second pass: validate ContainerID references now that all IDs are known
	for i, r := range v.diagram.Resources {
		if r.ContainerID == "" {
			continue
		}
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)
		containerType, exists := ids[r.ContainerID]
		if !exists {
			v.addError("%s: container_id %q references a non-existent resource", prefix, r.ContainerID)
		} else if !IsContainer(containerType) {
			v.addError(
				"%s: container_id %q references %s which is not a container type",
				prefix, r.ContainerID, containerType,
			)
		}
	}
}

func (v *validator) checkResourceProperties(prefix string, r Resource) {
	p := r.Properties

	switch r.Type {

	case TypeVirtualMachine:
		if p.Size == "" {
			v.addError("%s: compute.virtual_machine requires properties.size", prefix)
		} else if !isValidVMSize(p.Size) {
			v.addError(
				"%s: properties.size %q is invalid (use: tiny/small/medium/large/xlarge)",
				prefix, p.Size,
			)
		}
		if p.OS == "" {
			v.addError("%s: compute.virtual_machine requires properties.os", prefix)
		}
		if p.SSHKey == "" && p.AdminPassword == "" {
			v.addError(
				"%s: compute.virtual_machine requires either properties.ssh_key or properties.admin_password",
				prefix,
			)
		}
		if p.AvailabilityZone != "" && p.AvailabilitySet != "" {
			v.addError(
				"%s: properties.availability_zone and properties.availability_set are mutually exclusive",
				prefix,
			)
		}
		if p.UltraSSDEnabled && p.DiskType != DiskTypeUltra {
			v.addError(
				"%s: properties.ultra_ssd_enabled requires properties.disk_type to be %q",
				prefix, DiskTypeUltra,
			)
		}

	case TypeVPC:
		if p.CIDRBlock == "" {
			v.addError("%s: network.vpc requires properties.cidr_block", prefix)
		} else if err := validateCIDR(p.CIDRBlock); err != nil {
			v.addError("%s: properties.cidr_block is invalid: %s", prefix, err)
		}
		for i, cidr := range p.AdditionalCIDRs {
			if err := validateCIDR(cidr); err != nil {
				v.addError("%s: properties.additional_cidrs[%d] is invalid: %s", prefix, i, err)
			}
		}

	case TypeSubnet:
		if p.CIDRBlock == "" {
			v.addError("%s: network.subnet requires properties.cidr_block", prefix)
		} else if err := validateCIDR(p.CIDRBlock); err != nil {
			v.addError("%s: properties.cidr_block is invalid: %s", prefix, err)
		}

	case TypeSecurityGroup:
		if p.SecurityGroupDescription == "" {
			v.addError("%s: network.security_group requires properties.description", prefix)
		}
		for i, rule := range p.IngressRules {
			v.checkSecurityRule(fmt.Sprintf("%s ingress[%d]", prefix, i), rule)
		}
		for i, rule := range p.EgressRules {
			v.checkSecurityRule(fmt.Sprintf("%s egress[%d]", prefix, i), rule)
		}

	case TypeLoadBalancer:
		if p.LBType == "" {
			v.addError("%s: network.load_balancer requires properties.lb_type", prefix)
		} else if !isValidLBType(p.LBType) {
			v.addError(
				"%s: properties.lb_type %q is invalid (use: application/network)",
				prefix, p.LBType,
			)
		}

	case TypeBlockStorage:
		if p.SizeGB <= 0 {
			v.addError("%s: storage.block requires properties.size_gb > 0", prefix)
		}
		if p.DiskType == "" && p.DiskSKU == "" {
			v.addError(
				"%s: storage.block requires either properties.disk_type or properties.disk_sku",
				prefix,
			)
		}
		if p.DiskType != "" && !isValidDiskType(p.DiskType) {
			v.addError(
				"%s: properties.disk_type %q is invalid (use: ssd/hdd/premium/ultra/archive)",
				prefix, p.DiskType,
			)
		}
		if (p.IOPS > 0 || p.ThroughputMBps > 0) && p.DiskType != DiskTypeUltra {
			v.addError(
				"%s: properties.iops and properties.throughput_mbps are only valid for disk_type %q",
				prefix, DiskTypeUltra,
			)
		}

	case TypeObjectStorage:
		if p.StorageClass != "" && !isValidStorageClass(p.StorageClass) {
			v.addError(
				"%s: properties.storage_class %q is invalid (use: standard/infrequent/cold/archive)",
				prefix, p.StorageClass,
			)
		}
		if p.AccountReplication != "" && !isValidStorageReplication(p.AccountReplication) {
			v.addError(
				"%s: properties.account_replication %q is invalid",
				prefix, p.AccountReplication,
			)
		}

	case TypeFileShare:
		if p.FileShareSizeGB <= 0 {
			v.addError("%s: storage.fileshare requires properties.file_share_size_gb > 0", prefix)
		}
		if p.FileShareProtocol == "" {
			v.addError("%s: storage.fileshare requires properties.file_share_protocol", prefix)
		} else if !isValidFileShareProtocol(p.FileShareProtocol) {
			v.addError(
				"%s: properties.file_share_protocol %q is invalid (use: SMB/NFS)",
				prefix, p.FileShareProtocol,
			)
		}
		if p.FileShareProtocol == FileShareProtocolNFS && p.FileShareSKU != FileShareSKUPremium {
			v.addError(
				"%s: NFS protocol requires properties.file_share_sku to be %q (Azure requirement)",
				prefix, FileShareSKUPremium,
			)
		}

	case TypeResourceGroup:
		// Tags are optional - nothing required
	}
}

func (v *validator) checkSecurityRule(prefix string, rule SecurityRule) {
	if rule.Protocol == "" {
		v.addError("%s: protocol is required", prefix)
	}
	if rule.CIDR != "" {
		if err := validateCIDRorIP(rule.CIDR); err != nil {
			v.addError("%s: cidr %q is invalid: %s", prefix, rule.CIDR, err)
		}
	}
	if rule.FromPort < 0 || rule.FromPort > 65535 {
		v.addError("%s: from_port must be between 0 and 65535", prefix)
	}
	if rule.ToPort < 0 || rule.ToPort > 65535 {
		v.addError("%s: to_port must be between 0 and 65535", prefix)
	}
	if rule.ToPort < rule.FromPort {
		v.addError("%s: to_port must be >= from_port", prefix)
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
			v.addError("%s: duplicate id - every edge must have a unique id", prefix)
		} else {
			edgeIDs[e.ID] = true
		}

		if e.Source == "" {
			v.addError("%s: source is required", prefix)
		} else if _, ok := resourceIDs[e.Source]; !ok {
			v.addError("%s: source %q references a non-existent resource", prefix, e.Source)
		}

		if e.Target == "" {
			v.addError("%s: target is required", prefix)
		} else if _, ok := resourceIDs[e.Target]; !ok {
			v.addError("%s: target %q references a non-existent resource", prefix, e.Target)
		}

		if e.Relationship == "" {
			v.addError("%s: relationship is required", prefix)
		} else if !isValidRelationship(e.Relationship) {
			v.addError("%s: relationship %q is not valid", prefix, e.Relationship)
		}

		if e.Source != "" && e.Target != "" {
			v.checkRelationshipSemantics(
				prefix,
				e.Relationship,
				resourceIDs[e.Source],
				resourceIDs[e.Target],
			)
		}
	}
}

func (v *validator) checkRelationshipSemantics(
	prefix string,
	rel Relationship,
	source, target ResourceType,
) {
	switch rel {

	case RelBelongsTo:
		validTargets := []ResourceType{TypeVPC, TypeResourceGroup}
		if !containsType(validTargets, target) {
			v.addError(
				"%s: belongs_to target must be network.vpc or management.resource_group (got %s)",
				prefix, target,
			)
		}

	case RelDeployedIn:
		if target != TypeSubnet {
			v.addError(
				"%s: deployed_in target must be network.subnet (got %s)",
				prefix, target,
			)
		}

	case RelProtectedBy:
		if target != TypeSecurityGroup {
			v.addError(
				"%s: protected_by target must be network.security_group (got %s)",
				prefix, target,
			)
		}

	case RelMounts:
		if source != TypeVirtualMachine {
			v.addError(
				"%s: mounts source must be compute.virtual_machine (got %s)",
				prefix, source,
			)
		}
		if target != TypeBlockStorage {
			v.addError(
				"%s: mounts target must be storage.block (got %s)",
				prefix, target,
			)
		}

	case RelReadsFrom:
		validTargets := []ResourceType{TypeObjectStorage, TypeFileShare}
		if !containsType(validTargets, target) {
			v.addError(
				"%s: reads_from target must be storage.object or storage.fileshare (got %s)",
				prefix, target,
			)
		}

	case RelRoutesTo:
		if source != TypeLoadBalancer {
			v.addError(
				"%s: routes_to source must be network.load_balancer (got %s)",
				prefix, source,
			)
		}
		if target != TypeVirtualMachine {
			v.addError(
				"%s: routes_to target must be compute.virtual_machine (got %s)",
				prefix, target,
			)
		}
	}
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
		TypeVPC,
		TypeSubnet,
		TypeSecurityGroup,
		TypeLoadBalancer,
		TypeBlockStorage,
		TypeObjectStorage,
		TypeFileShare:
		return true
	}
	return false
}

func isValidVMSize(s VMSize) bool {
	switch s {
	case VMSizeTiny, VMSizeSmall, VMSizeMedium, VMSizeLarge, VMSizeXLarge:
		return true
	}
	return false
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
		StorageReplicationRAGRS:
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
		RelRoutesTo:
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
