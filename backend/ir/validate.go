package ir

import (
	"fmt"
	"strings"
)

// ----------------------------------------------------------------------------
// Validation Error
// ----------------------------------------------------------------------------

/* ValidationError holds all errors found during IR validation.
   We collect all errors rather than stopping at the first one so the
   user sees everything wrong with their diagram in one pass.
*/
type ValidationError struct {
	Errors []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf(
		"IR validation failed with %d error(s):\n - %s",
		len(e.Errors),
		strings.Join(e.Errors, "\n - "),
	)
}

func (e *ValidationError) HasErrors() bool {
	return len(e.Errors) > 0
}

// ----------------------------------------------------------------------------
// Public API
// ----------------------------------------------------------------------------

// Validate checks a Daigram for structural correctness before compilation.
// Returns a *ValidationError listing all problems, or nil if valid.
func Validate(d *Diagram) error {
	v := &validator{diagram: d}
	v.run()

	if v.err.HasErrors() {
		return &v.errors
	}
	return nil
}

// ----------------------------------------------------------------------------
// Internal Validator
// ----------------------------------------------------------------------------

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
	v.errors.Errors = append(
		v.errors.Errors, 
		fmt.Sprintf(format, args...)
	)
}

// ----------------------------------------------------------------------------
// Metadata
// ----------------------------------------------------------------------------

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
		v.addError("metadata.provider %q is not supported (use azure, aws, gcp)", m.Provider)
	}
	if m.Region == "" {
		v.addError("metadata.region is required")
	}
}

// ----------------------------------------------------------------------------
// Resources
// ----------------------------------------------------------------------------

func (v *validator) checkResources() {
	ids := make(map[string]ResourceType)

	for i, r := range v.diagram.Resources {
		prefix := fmt.Sprintf("resources[%d] (%s)", i, r.ID)

		// Required fields
		if r.ID == "" {
			v.addError("resources[%d] is missing required field: id", i)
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

		if r.ContainerID != "" {
			containerType, exists := ids[r.ContainerID]
			if !exists {
				v.addError("%s: container_id %q references a non-existent resource", prefix, r.ContainerID)
			} else if !isContainer(containerType) {
				v.addError(
					"%s: container_id %q references %s which is not a container type" , 
					prefix, r.ContainerID
				)
			}
		}
	}
}

func (v *validator) checkResourceProperties(prefix string, r Resource) {
	p := r.Properties

	switch r.Type {

	case TypeVirtualMachine:
		if p.size == "" {
			v.addError("%s: compute.virtual_machine requires properties.size", prefix)
		} else if !isValidVMSize(p.size) {
			v.addError(
				"%s: properties.size %q is invalid (use: tiny/small/medium/large/xlarge)",
				prefix, p.Size
			)
		}
		if p.OS == "" {
			v.addError("%s: compute.virtual_machine requires properties.os", prefix)
		}

	case TypeVPC:
		if p.CIDRBlock == "" {
			v.addError("%s: networking.vpc requires properties.cidr_block", prefix)
		}

	case TypeSubnet:
		if p.CIDRBlock == "" {
			v.addError("%s: networking.subnet requires properties.cidr_block", prefix)
		}

	case TypeSecurityGroup:
		if p.SecurityGroupDescription == "" {
			v.addError("%s: networking.security_group requires properties.security_group_description", prefix)
		}

	case TypeLoadBalancer:
		if p.LBType == "" {
			v.addError("%s: networking.load_balancer requires properties.lb_type", prefix)
		} else if !isValidLBType(p.LBType) {
			v.addError(
				"%s: properties.lb_type %q is not supported (use: application/network)", 
				prefix, p.LBType
			)
		}

	case TypeBlockStorage:
		if p.SizeGB <= 0 {
			v.addError("%s: storage.block requires properties.size_gb > 0", prefix)
		}
		if p.DiskType == "" {
			v.addError("%s: storage.block requires properties.disk_type", prefix)
		} else if !isValidDiskType(p.DiskType) {
			v.addError(
				"%s: properties.disk_type %q is not supported (use: ssd/hdd/archive)", 
				prefix, p.DiskType
			)
		}

	case TypeObjectStorage
		// StorageClass defaults to standard if empty - not an error
		// The compiler will default to Hot tier

	case TypeResourceGroup:
		// Tags are optional - nothing required for resource groups
	}
}

// ----------------------------------------------------------------------------
// Edges
// ----------------------------------------------------------------------------

func (v *validator) checkEdges() {
	// Build lookup of resource IDs -> types for reference checking
	resourceIDs := make(map[string]ResourceType)
	for _, r := range v.diagram.Resources {
		resourceIDs[r.ID] = r.Type
	}

	edgeIDs := make(map[string]bool)

	for i, e := range v.diagram.Edges {
		prefix := fmt.Sprintf("edges[%d] (%s)", i, e.ID)

		if e.ID == "" {
			v.addError("edges[%d].id is required", i)
		} else if edges.IDs[e.ID] {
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
		} else if !isValidRelationshipType(e.Relationship) {
			v.addError("%s: relationship %q is not supported", prefix, e.Relationship)
		}

		// Semantic check - does this relationship make sense between these types?
		if e.Source != "" && e.Target != "" {
			sourceType := resourceIDs[e.Source]
			targetType := resourceIDs[e.Target]
			v.checkRelationshipSemantics(prefix, e.Relationship, sourceType, targetType)
		}
	}
}

func (v *validator) checkRelationshipSemantics(
	prefix string, 
	rel Relationship, 
	source, target ResourceType,
	) {
		switch rel {

		case RelBelongsto:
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
					"%s: deployed_in target must be networking.subnet (got %s)",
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
			if target != TypeObjectStorage {
				v.addError(
					"%s: reads_from target must be storage.object (got %s)",
					prefix, target,
				)
			}

		case RelRoutesTo:
			if target != TypeLoadBalancer {
				v.addError(
					"%s: routes_to target must be network.load_balancer (got %s)",
					prefix, target,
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
}

//-----------------------------------------------------------------------------
// Helpers
//-----------------------------------------------------------------------------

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
		TypeSubnet,
		TypeSecurityGroup,
		TypeLoadBalancer,
		TypeBlockStorage,
		TypeObjectStorage:
		return true
	}
	return false
}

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

func is ValidDiskType(t DiskType) bool {
	switch t {
	case DiskTypeSSD, DiskTypeHDD, DiskTypeArchive:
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