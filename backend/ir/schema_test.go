package ir

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// ─────────────────────────────────────────────────────────────────────────────
// TEST HELPERS
// ─────────────────────────────────────────────────────────────────────────────

// validDiagram returns a minimal valid Azure diagram for use as a test base.
// Modify a copy of this in individual tests to check specific failures.
func validDiagram() Diagram {
	return Diagram{
		Version: Version,
		Metadata: Metadata{
			ID:        "diag-001",
			Name:      "Test Diagram",
			Provider:  ProviderAzure,
			Region:    "uksouth",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Resources: []Resource{
			{
				ID:       "rg-1",
				Type:     TypeResourceGroup,
				Name:     "test-rg",
				Provider: ProviderAzure,
				Canvas:   CanvasPosition{X: 0, Y: 0},
			},
			{
				ID:          "vnet-1",
				Type:        TypeVPC,
				Name:        "test-vnet",
				Provider:    ProviderAzure,
				Canvas:      CanvasPosition{X: 100, Y: 100},
				ContainerID: "rg-1",
				Properties: Properties{
					CIDRBlock: "10.0.0.0/16",
				},
			},
			{
				ID:          "subnet-1",
				Type:        TypeSubnet,
				Name:        "test-subnet",
				Provider:    ProviderAzure,
				Canvas:      CanvasPosition{X: 150, Y: 150},
				ContainerID: "vnet-1",
				Properties: Properties{
					CIDRBlock: "10.0.1.0/24",
				},
			},
			{
				ID:          "vm-1",
				Type:        TypeVirtualMachine,
				Name:        "web-server",
				Provider:    ProviderAzure,
				Canvas:      CanvasPosition{X: 400, Y: 300},
				ContainerID: "subnet-1",
				Properties: Properties{
					Size:   VMSizeSmall,
					OS:     "ubuntu-22.04",
					SSHKey: "~/.ssh/id_rsa.pub",
				},
			},
		},
		Edges: []Edge{
			{
				ID:           "edge-1",
				Source:       "vnet-1",
				Target:       "rg-1",
				Relationship: RelBelongsTo,
			},
			{
				ID:           "edge-2",
				Source:       "subnet-1",
				Target:       "vnet-1",
				Relationship: RelBelongsTo,
			},
			{
				ID:           "edge-3",
				Source:       "vm-1",
				Target:       "subnet-1",
				Relationship: RelDeployedIn,
			},
		},
	}
}

func assertValid(t *testing.T, d Diagram) {
	t.Helper()
	if err := Validate(&d); err != nil {
		t.Errorf("expected valid diagram but got error:\n%v", err)
	}
}

func assertInvalid(t *testing.T, d Diagram, expectedMsg string) {
	t.Helper()
	err := Validate(&d)
	if err == nil {
		t.Errorf("expected validation error containing %q but got nil", expectedMsg)
		return
	}
	if expectedMsg != "" && !strings.Contains(err.Error(), expectedMsg) {
		t.Errorf("expected error containing %q\ngot:\n%s", expectedMsg, err.Error())
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// DIAGRAM LEVEL
// ─────────────────────────────────────────────────────────────────────────────

func TestValidDiagram(t *testing.T) {
	assertValid(t, validDiagram())
}

func TestDiagramSerialisation(t *testing.T) {
	d := validDiagram()
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("failed to marshal diagram: %v", err)
	}
	var d2 Diagram
	if err := json.Unmarshal(data, &d2); err != nil {
		t.Fatalf("failed to unmarshal diagram: %v", err)
	}
	if d2.Metadata.ID != d.Metadata.ID {
		t.Errorf("metadata.id: got %q want %q", d2.Metadata.ID, d.Metadata.ID)
	}
	if d2.Metadata.Provider != d.Metadata.Provider {
		t.Errorf("metadata.provider: got %q want %q", d2.Metadata.Provider, d.Metadata.Provider)
	}
	if len(d2.Resources) != len(d.Resources) {
		t.Errorf("resources length: got %d want %d", len(d2.Resources), len(d.Resources))
	}
	if len(d2.Edges) != len(d.Edges) {
		t.Errorf("edges length: got %d want %d", len(d2.Edges), len(d.Edges))
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// METADATA
// ─────────────────────────────────────────────────────────────────────────────

func TestMetadata_MissingID(t *testing.T) {
	d := validDiagram()
	d.Metadata.ID = ""
	assertInvalid(t, d, "metadata.id is required")
}

func TestMetadata_MissingName(t *testing.T) {
	d := validDiagram()
	d.Metadata.Name = ""
	assertInvalid(t, d, "metadata.name is required")
}

func TestMetadata_MissingProvider(t *testing.T) {
	d := validDiagram()
	d.Metadata.Provider = ""
	assertInvalid(t, d, "metadata.provider is required")
}

func TestMetadata_InvalidProvider(t *testing.T) {
	d := validDiagram()
	d.Metadata.Provider = "oracle"
	assertInvalid(t, d, "metadata.provider")
}

func TestMetadata_MissingRegion(t *testing.T) {
	d := validDiagram()
	d.Metadata.Region = ""
	assertInvalid(t, d, "metadata.region is required")
}

func TestMetadata_AllProviders(t *testing.T) {
	for _, p := range []Provider{ProviderAzure, ProviderAWS, ProviderGCP} {
		d := validDiagram()
		d.Metadata.Provider = p
		for i := range d.Resources {
			d.Resources[i].Provider = p
		}
		assertValid(t, d)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// RESOURCES - BASE FIELDS
// ─────────────────────────────────────────────────────────────────────────────

func TestResource_MissingID(t *testing.T) {
	d := validDiagram()
	d.Resources[0].ID = ""
	assertInvalid(t, d, "id is required")
}

func TestResource_DuplicateID(t *testing.T) {
	d := validDiagram()
	d.Resources[1].ID = d.Resources[0].ID
	assertInvalid(t, d, "duplicate id")
}

func TestResource_MissingType(t *testing.T) {
	d := validDiagram()
	d.Resources[0].Type = ""
	assertInvalid(t, d, "type is required")
}

func TestResource_InvalidType(t *testing.T) {
	d := validDiagram()
	d.Resources[0].Type = "compute.spaceship"
	assertInvalid(t, d, "not supported")
}

func TestResource_MissingName(t *testing.T) {
	d := validDiagram()
	d.Resources[0].Name = ""
	assertInvalid(t, d, "name is required")
}

func TestResource_MissingProvider(t *testing.T) {
	d := validDiagram()
	d.Resources[0].Provider = ""
	assertInvalid(t, d, "provider is required")
}

// ─────────────────────────────────────────────────────────────────────────────
// CONTAINER + CONTAINER_ID
// ─────────────────────────────────────────────────────────────────────────────

func TestIsContainer_True(t *testing.T) {
	for _, rt := range []ResourceType{TypeResourceGroup, TypeVPC, TypeSubnet} {
		if !IsContainer(rt) {
			t.Errorf("expected %s to be a container type", rt)
		}
	}
}

func TestIsContainer_False(t *testing.T) {
	for _, rt := range []ResourceType{
		TypeVirtualMachine, TypeSecurityGroup, TypeLoadBalancer,
		TypeBlockStorage, TypeObjectStorage, TypeFileShare,
	} {
		if IsContainer(rt) {
			t.Errorf("expected %s to NOT be a container type", rt)
		}
	}
}

func TestContainerID_ValidReference(t *testing.T) {
	d := validDiagram()
	// vm-1 already has ContainerID = "subnet-1" in validDiagram - should pass
	assertValid(t, d)
}

func TestContainerID_NonExistentReference(t *testing.T) {
	d := validDiagram()
	d.Resources[3].ContainerID = "ghost-container"
	assertInvalid(t, d, "non-existent resource")
}

func TestContainerID_MustBeContainerType(t *testing.T) {
	d := validDiagram()
	// Try to set a VM as the container of another VM - should fail
	d.Resources[3].ContainerID = "vm-1"
	assertInvalid(t, d, "not a container type")
}

// ─────────────────────────────────────────────────────────────────────────────
// VIRTUAL MACHINE
// ─────────────────────────────────────────────────────────────────────────────

func TestVM_MissingSize(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.Size = ""
	assertInvalid(t, d, "properties.azure.size")
}

func TestVM_InvalidSize(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.Size = "enormous"
	assertInvalid(t, d, "properties.azure.size")
}

func TestVM_AllValidSizes(t *testing.T) {
	for _, size := range []VMSize{VMSizeTiny, VMSizeSmall, VMSizeMedium, VMSizeLarge, VMSizeXLarge} {
		d := validDiagram()
		d.Resources[3].Properties.Size = size
		assertValid(t, d)
	}
}

func TestVM_MissingOS(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.OS = ""
	assertInvalid(t, d, "properties.os")
}

func TestVM_RequiresAuthMethod(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.SSHKey = ""
	d.Resources[3].Properties.AdminPassword = ""
	assertInvalid(t, d, "ssh_key or properties.admin_password")
}

func TestVM_AdminPasswordAuth(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.SSHKey = ""
	d.Resources[3].Properties.AdminPassword = "S3cur3P@ssw0rd!"
	assertValid(t, d)
}

func TestVM_AvailabilityZoneAndSetMutuallyExclusive(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.AvailabilityZone = "1"
	d.Resources[3].Properties.AvailabilitySet = "my-avset"
	assertInvalid(t, d, "mutually exclusive")
}

func TestVM_AvailabilityZoneOnly(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.AvailabilityZone = "1"
	assertValid(t, d)
}

func TestVM_AvailabilitySetOnly(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.AvailabilitySet = "my-avset"
	assertValid(t, d)
}

func TestVM_UltraSSDRequiresUltraDiskType(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.UltraSSDEnabled = true
	d.Resources[3].Properties.DiskType = DiskTypeSSD // wrong type
	assertInvalid(t, d, "ultra_ssd_enabled")
}

func TestVM_UltraSSDWithUltraDiskType(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.UltraSSDEnabled = true
	d.Resources[3].Properties.DiskType = DiskTypeUltra
	assertValid(t, d)
}

func TestVM_ProviderOverride(t *testing.T) {
	// Power user selects specific Azure VM size - stored in ProviderOverride
	d := validDiagram()
	d.Resources[3].ProviderOverride = map[string]any{
		"size": "Standard_D4s_v3",
	}
	assertValid(t, d)
}

func TestVM_WithExtensions(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.VMExtensions = []VMExtension{
		{
			Name:               "AzureMonitorLinuxAgent",
			Publisher:          "Microsoft.Azure.Monitor",
			Type:               "AzureMonitorLinuxAgent",
			TypeHandlerVersion: "1.0",
		},
	}
	assertValid(t, d)
}

func TestVM_SystemAssignedIdentity(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.IdentityType = VMIdentitySystemAssigned
	assertValid(t, d)
}

// ─────────────────────────────────────────────────────────────────────────────
// NETWORKING - VPC
// ─────────────────────────────────────────────────────────────────────────────

func TestVPC_MissingCIDR(t *testing.T) {
	d := validDiagram()
	d.Resources[1].Properties.CIDRBlock = ""
	assertInvalid(t, d, "cidr_block")
}

func TestVPC_InvalidCIDR(t *testing.T) {
	d := validDiagram()
	d.Resources[1].Properties.CIDRBlock = "999.999.999.999/16"
	assertInvalid(t, d, "cidr_block is invalid")
}

func TestVPC_CIDRWithHostBitsSet(t *testing.T) {
	d := validDiagram()
	// 10.0.1.5/16 - host bits are set, should be 10.0.0.0/16
	d.Resources[1].Properties.CIDRBlock = "10.0.1.5/16"
	assertInvalid(t, d, "host bits set")
}

func TestVPC_ValidCIDRs(t *testing.T) {
	cidrs := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "10.0.0.0/24"}
	for _, cidr := range cidrs {
		d := validDiagram()
		d.Resources[1].Properties.CIDRBlock = cidr
		// Fix subnet CIDR to be within the VPC
		d.Resources[2].Properties.CIDRBlock = "10.0.0.0/24"
		assertValid(t, d)
	}
}

func TestVPC_AdditionalCIDRs(t *testing.T) {
	d := validDiagram()
	d.Resources[1].Properties.AdditionalCIDRs = []string{"10.1.0.0/16", "10.2.0.0/16"}
	assertValid(t, d)
}

func TestVPC_InvalidAdditionalCIDR(t *testing.T) {
	d := validDiagram()
	d.Resources[1].Properties.AdditionalCIDRs = []string{"not-a-cidr"}
	assertInvalid(t, d, "additional_cidrs")
}

// ─────────────────────────────────────────────────────────────────────────────
// NETWORKING - SUBNET
// ─────────────────────────────────────────────────────────────────────────────

func TestSubnet_MissingCIDR(t *testing.T) {
	d := validDiagram()
	d.Resources[2].Properties.CIDRBlock = ""
	assertInvalid(t, d, "cidr_block")
}

func TestSubnet_InvalidCIDR(t *testing.T) {
	d := validDiagram()
	d.Resources[2].Properties.CIDRBlock = "not-a-cidr"
	assertInvalid(t, d, "cidr_block is invalid")
}

// ─────────────────────────────────────────────────────────────────────────────
// NETWORKING - SECURITY GROUP
// ─────────────────────────────────────────────────────────────────────────────

func newNSG() Resource {
	return Resource{
		ID:            "nsg-1",
		Type:          TypeSecurityGroup,
		ResourceGroup: "rg-1",
		Name:          "web-nsg",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{X: 500, Y: 400},
		Properties: Properties{
			SecurityGroupDescription: "Web tier NSG",
			IngressRules: []SecurityRule{
				{
					Protocol:    "tcp",
					FromPort:    443,
					ToPort:      443,
					CIDR:        "0.0.0.0/0",
					Description: "Allow HTTPS",
					Priority:    100,
					Direction:   "inbound",
					Action:      "allow",
				},
			},
		},
	}
}

func TestSecurityGroup_Valid(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newNSG())
	assertValid(t, d)
}

func TestSecurityGroup_MissingDescription(t *testing.T) {
	d := validDiagram()
	nsg := newNSG()
	nsg.Properties.SecurityGroupDescription = ""
	d.Resources = append(d.Resources, nsg)
	assertInvalid(t, d, "properties.description")
}

func TestSecurityGroup_InvalidRuleCIDR(t *testing.T) {
	d := validDiagram()
	nsg := newNSG()
	nsg.Properties.IngressRules[0].CIDR = "not-an-ip"
	d.Resources = append(d.Resources, nsg)
	assertInvalid(t, d, "cidr")
}

func TestSecurityGroup_InvalidPortRange(t *testing.T) {
	d := validDiagram()
	nsg := newNSG()
	nsg.Properties.IngressRules[0].FromPort = 443
	nsg.Properties.IngressRules[0].ToPort = 80 // to < from
	d.Resources = append(d.Resources, nsg)
	assertInvalid(t, d, "to_port must be >= from_port")
}

func TestSecurityGroup_PlainIPInRule(t *testing.T) {
	d := validDiagram()
	nsg := newNSG()
	nsg.Properties.IngressRules[0].CIDR = "10.0.0.1" // plain IP not CIDR - should be valid
	d.Resources = append(d.Resources, nsg)
	assertValid(t, d)
}

// ─────────────────────────────────────────────────────────────────────────────
// NETWORKING - LOAD BALANCER
// ─────────────────────────────────────────────────────────────────────────────

func newLB(lbType LBType) Resource {
	return Resource{
		ID:            "lb-1",
		Type:          TypeLoadBalancer,
		ResourceGroup: "rg-1",
		Name:          "web-lb",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{X: 600, Y: 200},
		Properties: Properties{
			LBType: lbType,
			LBSKU:  LBSKUStandard,
		},
	}
}

func TestLoadBalancer_Valid(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newLB(LBTypeApplication))
	assertValid(t, d)
}

// The type is optional: Rubix makes the same load balancer either way.
func TestLoadBalancer_NoType(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newLB(""))
	assertValid(t, d)
}

func TestLoadBalancer_InvalidType(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newLB("magic"))
	assertInvalid(t, d, "lb_type")
}

func TestLoadBalancer_BothTypes(t *testing.T) {
	for _, lt := range []LBType{LBTypeApplication, LBTypeNetwork} {
		d := validDiagram()
		d.Resources = append(d.Resources, newLB(lt))
		assertValid(t, d)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// STORAGE - BLOCK
// ─────────────────────────────────────────────────────────────────────────────

func newDisk(sizeGB int, diskType DiskType) Resource {
	return Resource{
		ID:            "disk-1",
		Type:          TypeBlockStorage,
		ResourceGroup: "rg-1",
		Name:          "data-disk",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{X: 700, Y: 300},
		Properties: Properties{
			SizeGB:   sizeGB,
			DiskType: diskType,
		},
	}
}

func TestBlockStorage_Valid(t *testing.T) {
	for _, dt := range []DiskType{DiskTypeSSD, DiskTypeHDD, DiskTypePremium, DiskTypeArchive} {
		d := validDiagram()
		d.Resources = append(d.Resources, newDisk(128, dt))
		assertValid(t, d)
	}
}

func TestBlockStorage_MissingSizeGB(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newDisk(0, DiskTypeSSD))
	assertInvalid(t, d, "size_gb")
}

func TestBlockStorage_MissingDiskType(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newDisk(128, ""))
	assertInvalid(t, d, "disk_type")
}

func TestBlockStorage_InvalidDiskType(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newDisk(128, "nvme"))
	assertInvalid(t, d, "disk_type")
}

func TestBlockStorage_ExplicitDiskSKU(t *testing.T) {
	// Power user picks explicit Azure SKU - disk_type not required
	d := validDiagram()
	d.Resources = append(d.Resources, Resource{
		ID:            "disk-1",
		Type:          TypeBlockStorage,
		ResourceGroup: "rg-1",
		Name:          "data-disk",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{},
		Properties: Properties{
			SizeGB:  128,
			DiskSKU: DiskSKUAzurePremiumLRS,
		},
	})
	assertValid(t, d)
}

func TestBlockStorage_UltraRequiresIOPS(t *testing.T) {
	// IOPS/throughput only valid for ultra - using them with ssd should fail
	d := validDiagram()
	d.Resources = append(d.Resources, Resource{
		ID:            "disk-1",
		Type:          TypeBlockStorage,
		ResourceGroup: "rg-1",
		Name:          "data-disk",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{},
		Properties: Properties{
			SizeGB:   128,
			DiskType: DiskTypeSSD,
			IOPS:     3000,
		},
	})
	assertInvalid(t, d, "iops")
}

func TestBlockStorage_UltraDiskWithIOPS(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, Resource{
		ID:            "disk-1",
		Type:          TypeBlockStorage,
		ResourceGroup: "rg-1",
		Name:          "ultra-disk",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{},
		Properties: Properties{
			SizeGB:         1024,
			DiskType:       DiskTypeUltra,
			IOPS:           10000,
			ThroughputMBps: 1000,
		},
	})
	assertValid(t, d)
}

func TestBlockStorage_AllAzureSKUs(t *testing.T) {
	skus := []DiskSKU{
		DiskSKUAzurePremiumLRS,
		DiskSKUAzureStandardLRS,
		DiskSKUAzureStandardSSDLRS,
		DiskSKUAzureStandardSSDZRS,
		DiskSKUAzurePremiumZRS,
		DiskSKUAzureUltraSSDLRS,
	}
	for _, sku := range skus {
		d := validDiagram()
		d.Resources = append(d.Resources, Resource{
			ID:            "disk-1",
			Type:          TypeBlockStorage,
			ResourceGroup: "rg-1",
			Name:          "disk",
			Provider:      ProviderAzure,
			Canvas:        CanvasPosition{},
			Properties: Properties{
				SizeGB:  128,
				DiskSKU: sku,
			},
		})
		assertValid(t, d)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// STORAGE - OBJECT
// ─────────────────────────────────────────────────────────────────────────────

func newObjectStorage() Resource {
	return Resource{
		ID:            "storage-1",
		Type:          TypeObjectStorage,
		ResourceGroup: "rg-1",
		Name:          "assets-storage",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{X: 800, Y: 400},
		Properties: Properties{
			StorageClass:       StorageClassStandard,
			AccountKind:        StorageKindStorageV2,
			AccountReplication: StorageReplicationLRS,
			Versioning:         true,
			MinTLSVersion:      "TLS1_2",
		},
	}
}

func TestObjectStorage_Valid(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newObjectStorage())
	assertValid(t, d)
}

func TestObjectStorage_AllStorageClasses(t *testing.T) {
	for _, sc := range []StorageClass{
		StorageClassStandard, StorageClassInfrequent,
		StorageClassCold, StorageClassArchive,
	} {
		d := validDiagram()
		s := newObjectStorage()
		s.Properties.StorageClass = sc
		d.Resources = append(d.Resources, s)
		assertValid(t, d)
	}
}

func TestObjectStorage_InvalidStorageClass(t *testing.T) {
	d := validDiagram()
	s := newObjectStorage()
	s.Properties.StorageClass = "galactic"
	d.Resources = append(d.Resources, s)
	assertInvalid(t, d, "storage_class")
}

func TestObjectStorage_AllReplicationTypes(t *testing.T) {
	for _, rep := range []StorageReplication{
		StorageReplicationLRS, StorageReplicationGRS,
		StorageReplicationZRS, StorageReplicationGZRS,
		StorageReplicationRAGRS,
	} {
		d := validDiagram()
		s := newObjectStorage()
		s.Properties.AccountReplication = rep
		d.Resources = append(d.Resources, s)
		assertValid(t, d)
	}
}

func TestObjectStorage_InvalidReplication(t *testing.T) {
	d := validDiagram()
	s := newObjectStorage()
	s.Properties.AccountReplication = "MAGIC"
	d.Resources = append(d.Resources, s)
	assertInvalid(t, d, "account_replication")
}

func TestObjectStorage_StaticWebsite(t *testing.T) {
	d := validDiagram()
	s := newObjectStorage()
	s.Properties.StaticWebsite = true
	s.Properties.PublicAccess = true
	d.Resources = append(d.Resources, s)
	assertValid(t, d)
}

func TestObjectStorage_AllAccountKinds(t *testing.T) {
	for _, kind := range []StorageAccountKind{
		StorageKindStorageV2, StorageKindBlobStorage,
		StorageKindBlockBlobStorage, StorageKindFileStorage,
	} {
		d := validDiagram()
		s := newObjectStorage()
		s.Properties.AccountKind = kind
		d.Resources = append(d.Resources, s)
		assertValid(t, d)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// STORAGE - FILE SHARE
// ─────────────────────────────────────────────────────────────────────────────

func newFileShare(protocol FileShareProtocol, sku FileShareSKU) Resource {
	return Resource{
		ID:            "fs-1",
		Type:          TypeFileShare,
		ResourceGroup: "rg-1",
		Name:          "shared-files",
		Provider:      ProviderAzure,
		Canvas:        CanvasPosition{X: 800, Y: 500},
		Properties: Properties{
			FileShareSizeGB:   100,
			FileShareProtocol: protocol,
			FileShareSKU:      sku,
		},
	}
}

func TestFileShare_ValidSMBStandard(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newFileShare(FileShareProtocolSMB, FileShareSKUStandard))
	assertValid(t, d)
}

func TestFileShare_ValidNFSPremium(t *testing.T) {
	// NFS requires Premium SKU on Azure
	d := validDiagram()
	d.Resources = append(d.Resources, newFileShare(FileShareProtocolNFS, FileShareSKUPremium))
	assertValid(t, d)
}

func TestFileShare_NFSRequiresPremium(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newFileShare(FileShareProtocolNFS, FileShareSKUStandard))
	assertInvalid(t, d, "NFS protocol requires")
}

func TestFileShare_MissingSizeGB(t *testing.T) {
	d := validDiagram()
	fs := newFileShare(FileShareProtocolSMB, FileShareSKUStandard)
	fs.Properties.FileShareSizeGB = 0
	d.Resources = append(d.Resources, fs)
	assertInvalid(t, d, "file_share_size_gb")
}

func TestFileShare_MissingProtocol(t *testing.T) {
	d := validDiagram()
	fs := newFileShare("", FileShareSKUStandard)
	d.Resources = append(d.Resources, fs)
	assertInvalid(t, d, "file_share_protocol")
}

func TestFileShare_InvalidProtocol(t *testing.T) {
	d := validDiagram()
	fs := newFileShare("FTP", FileShareSKUStandard)
	d.Resources = append(d.Resources, fs)
	assertInvalid(t, d, "file_share_protocol")
}

func TestFileShare_AllSKUs(t *testing.T) {
	skus := []FileShareSKU{
		FileShareSKUStandard,
		FileShareSKUPremium,
		FileShareSKUAWSStandard,
		FileShareSKUAWSOneZone,
		FileShareSKUGCPBasic,
		FileShareSKUGCPEnterprise,
	}
	for _, sku := range skus {
		d := validDiagram()
		protocol := FileShareProtocolSMB
		if sku == FileShareSKUPremium {
			protocol = FileShareProtocolNFS
		}
		d.Resources = append(d.Resources, newFileShare(protocol, sku))
		assertValid(t, d)
	}
}

func TestFileShare_WithBackup(t *testing.T) {
	d := validDiagram()
	fs := newFileShare(FileShareProtocolSMB, FileShareSKUStandard)
	fs.Properties.BackupEnabled = true
	fs.Properties.BackupPolicyID = "/subscriptions/xxx/backupPolicies/daily"
	d.Resources = append(d.Resources, fs)
	assertValid(t, d)
}

func TestFileShare_AccessTiers(t *testing.T) {
	tiers := []FileShareAccessTier{
		FileShareAccessTierTransactionOptimized,
		FileShareAccessTierHot,
		FileShareAccessTierCool,
		FileShareAccessTierPremium,
	}
	for _, tier := range tiers {
		d := validDiagram()
		fs := newFileShare(FileShareProtocolSMB, FileShareSKUStandard)
		fs.Properties.FileShareAccessTier = tier
		d.Resources = append(d.Resources, fs)
		assertValid(t, d)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// EDGES
// ─────────────────────────────────────────────────────────────────────────────

func TestEdge_MissingID(t *testing.T) {
	d := validDiagram()
	d.Edges[0].ID = ""
	assertInvalid(t, d, "id is required")
}

func TestEdge_DuplicateID(t *testing.T) {
	d := validDiagram()
	d.Edges[1].ID = d.Edges[0].ID
	assertInvalid(t, d, "duplicate id")
}

func TestEdge_MissingSource(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Source = ""
	assertInvalid(t, d, "source is required")
}

func TestEdge_MissingTarget(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Target = ""
	assertInvalid(t, d, "target is required")
}

func TestEdge_NonExistentSource(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Source = "ghost-resource"
	assertInvalid(t, d, "non-existent resource")
}

func TestEdge_NonExistentTarget(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Target = "ghost-resource"
	assertInvalid(t, d, "non-existent resource")
}

func TestEdge_MissingRelationship(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Relationship = ""
	assertInvalid(t, d, "relationship is required")
}

func TestEdge_InvalidRelationship(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Relationship = "owns"
	assertInvalid(t, d, "not valid")
}

// ─────────────────────────────────────────────────────────────────────────────
// RELATIONSHIP SEMANTICS
// ─────────────────────────────────────────────────────────────────────────────

func TestRelationship_DeployedIn_MustTargetSubnet(t *testing.T) {
	d := validDiagram()
	d.Edges[2].Target = "vnet-1" // vm deployed_in vnet - wrong, must be subnet
	assertInvalid(t, d, "deployed_in target must be network.subnet")
}

func TestRelationship_BelongsTo_MustTargetVPCOrRG(t *testing.T) {
	d := validDiagram()
	d.Edges[0].Target = "vm-1" // vnet belongs_to vm - nonsensical
	assertInvalid(t, d, "belongs_to target must be")
}

func TestRelationship_Mounts_SourceMustBeVM(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newDisk(64, DiskTypeSSD))
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-bad",
		Source:       "subnet-1", // subnet trying to mount a disk
		Target:       "disk-1",
		Relationship: RelMounts,
	})
	assertInvalid(t, d, "mounts source must be compute.virtual_machine")
}

func TestRelationship_Mounts_TargetMustBeBlockStorage(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newObjectStorage())
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-bad",
		Source:       "vm-1",
		Target:       "storage-1", // vm trying to mount object storage
		Relationship: RelMounts,
	})
	assertInvalid(t, d, "mounts target must be storage.block")
}

func TestRelationship_RoutesTo_SourceMustBeLB(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, Resource{
		ID: "vm-2", Type: TypeVirtualMachine, Name: "vm-2",
		Provider: ProviderAzure, Canvas: CanvasPosition{},
		Properties: Properties{Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: "~/.ssh/id_rsa.pub"},
	})
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-bad",
		Source:       "vm-1", // vm trying to route_to another vm
		Target:       "vm-2",
		Relationship: RelRoutesTo,
	})
	assertInvalid(t, d, "routes_to source must be network.load_balancer")
}

func TestRelationship_ReadsFrom_ValidTargets(t *testing.T) {
	// reads_from should work for both object storage and file share
	d := validDiagram()
	d.Resources = append(d.Resources, newObjectStorage())
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-reads",
		Source:       "vm-1",
		Target:       "storage-1",
		Relationship: RelReadsFrom,
	})
	assertValid(t, d)
}

func TestRelationship_ReadsFrom_FileShare(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources, newFileShare(FileShareProtocolSMB, FileShareSKUStandard))
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-reads",
		Source:       "vm-1",
		Target:       "fs-1",
		Relationship: RelReadsFrom,
	})
	assertValid(t, d)
}

func TestRelationship_ProtectedBy_MustTargetNSG(t *testing.T) {
	d := validDiagram()
	d.Edges = append(d.Edges, Edge{
		ID:           "edge-bad",
		Source:       "vm-1",
		Target:       "vnet-1", // wrong target
		Relationship: RelProtectedBy,
	})
	assertInvalid(t, d, "protected_by target must be network.security_group")
}

// ─────────────────────────────────────────────────────────────────────────────
// CIDR VALIDATION
// ─────────────────────────────────────────────────────────────────────────────

func TestCIDR_Valid(t *testing.T) {
	valid := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"10.0.0.0/24",
		"10.0.0.0/29",
	}
	for _, cidr := range valid {
		if err := validateCIDR(cidr); err != nil {
			t.Errorf("expected %q to be valid CIDR, got: %v", cidr, err)
		}
	}
}

func TestCIDR_Invalid(t *testing.T) {
	invalid := []string{
		"not-a-cidr",
		"999.999.999.999/16",
		"10.0.0.0",    // no prefix
		"10.0.0.0/33", // prefix too large
	}
	for _, cidr := range invalid {
		if err := validateCIDR(cidr); err == nil {
			t.Errorf("expected %q to be invalid CIDR but got nil error", cidr)
		}
	}
}

func TestCIDR_HostBitsSet(t *testing.T) {
	// These have host bits set - valid IPs but not valid network addresses
	hostBitCIDRs := []string{
		"10.0.1.5/16",
		"192.168.1.1/24",
	}
	for _, cidr := range hostBitCIDRs {
		if err := validateCIDR(cidr); err == nil {
			t.Errorf("expected %q to fail (host bits set) but got nil error", cidr)
		}
	}
}

func TestCIDRorIP_ValidIP(t *testing.T) {
	ips := []string{"10.0.0.1", "192.168.1.100", "0.0.0.0"}
	for _, ip := range ips {
		if err := validateCIDRorIP(ip); err != nil {
			t.Errorf("expected %q to be valid IP, got: %v", ip, err)
		}
	}
}

func TestCIDRorIP_ValidCIDR(t *testing.T) {
	if err := validateCIDRorIP("0.0.0.0/0"); err != nil {
		t.Errorf("expected 0.0.0.0/0 to be valid, got: %v", err)
	}
}

func TestCIDR_TooSmall(t *testing.T) {
	// /30, /31, /32 all leave zero usable IPs after provider reservations
	tooSmall := []string{
		"10.0.0.0/30",
		"10.0.0.0/31",
		"10.0.0.0/32",
	}
	for _, cidr := range tooSmall {
		if err := validateCIDR(cidr); err == nil {
			t.Errorf("expected %q to fail (too small) but got nil error", cidr)
		}
	}
}

func TestCIDR_SmallestValid(t *testing.T) {
	// /29 = 8 addresses, 3 usable after provider reservations - minimum practical
	if err := validateCIDR("10.0.0.0/29"); err != nil {
		t.Errorf("expected /29 to be valid minimum size, got: %v", err)
	}
}

func TestCIDR_ReservedLinkLocal(t *testing.T) {
	// 169.254.0.0/16 reserved by all providers for internal platform use
	reserved := []string{
		"169.254.0.0/16",
		"169.254.0.0/24",
	}
	for _, cidr := range reserved {
		if err := validateCIDR(cidr); err == nil {
			t.Errorf("expected %q to fail (link-local reserved) but got nil error", cidr)
		}
	}
}

func TestCIDR_ReservedAWSSharedSpace(t *testing.T) {
	// 100.64.0.0/10 reserved by AWS internally
	if err := validateCIDR("100.64.0.0/10"); err == nil {
		t.Errorf("expected 100.64.0.0/10 to fail (AWS reserved) but got nil error")
	}
	if err := validateCIDR("100.64.0.0/16"); err == nil {
		t.Errorf("expected 100.64.0.0/16 to fail (overlaps AWS reserved) but got nil error")
	}
}

func TestCIDR_ReservedDocumentationRanges(t *testing.T) {
	// RFC 5737 documentation ranges - not routable
	for _, cidr := range []string{"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24"} {
		if err := validateCIDR(cidr); err == nil {
			t.Errorf("expected %q to fail (RFC 5737 doc range) but got nil error", cidr)
		}
	}
}

func TestCIDR_ValidPrivateRanges(t *testing.T) {
	// RFC 1918 private ranges should all be valid
	private := []string{
		"10.0.0.0/8",
		"10.0.0.0/16",
		"10.0.0.0/24",
		"172.16.0.0/12",
		"172.16.0.0/16",
		"192.168.0.0/16",
		"192.168.1.0/24",
	}
	for _, cidr := range private {
		if err := validateCIDR(cidr); err != nil {
			t.Errorf("expected private range %q to be valid, got: %v", cidr, err)
		}
	}
}

func withSecondVNet(d Diagram) Diagram {
	d.Resources = append(d.Resources, Resource{
		ID: "vnet-2", Type: TypeVPC, Name: "vnet-2", Provider: ProviderAzure, ContainerID: "rg-1",
		Properties: Properties{CIDRBlock: "10.9.0.0/16"},
	})
	return d
}

func TestRelationship_PeeredWith(t *testing.T) {
	d := withSecondVNet(validDiagram())
	d.Edges = append(d.Edges, Edge{ID: "peer", Source: "vnet-1", Target: "vnet-2", Relationship: RelPeeredWith})
	assertValid(t, d)

	// The reverse direction is the same peering.
	dup := withSecondVNet(validDiagram())
	dup.Edges = append(dup.Edges,
		Edge{ID: "peer", Source: "vnet-1", Target: "vnet-2", Relationship: RelPeeredWith},
		Edge{ID: "peer-back", Source: "vnet-2", Target: "vnet-1", Relationship: RelPeeredWith})
	assertInvalid(t, dup, "already peered by peer")

	self := validDiagram()
	self.Edges = append(self.Edges, Edge{ID: "peer", Source: "vnet-1", Target: "vnet-1", Relationship: RelPeeredWith})
	assertInvalid(t, self, "peered with itself")

	sub := validDiagram()
	sub.Edges = append(sub.Edges, Edge{ID: "peer", Source: "subnet-1", Target: "vnet-1", Relationship: RelPeeredWith})
	assertInvalid(t, sub, "peered_with source must be network.vpc")
}

func withRouteTable(d Diagram, routes ...RouteEntry) Diagram {
	d.Resources = append(d.Resources, Resource{ID: "rt-1", Type: TypeRouteTable, Name: "rt-1", Provider: ProviderAzure,
		ContainerID: "rg-1", Properties: Properties{Routes: routes}})
	d.Edges = append(d.Edges, Edge{ID: "rt", Source: "subnet-1", Target: "rt-1", Relationship: RelRoutedBy})
	return d
}

func TestRouteTable(t *testing.T) {
	fw := RouteEntry{Name: "fw", AddressPrefix: "0.0.0.0/0", NextHopType: NextHopVirtualAppliance, NextHopIP: "10.0.1.4"}
	drop := RouteEntry{Name: "drop", AddressPrefix: "192.168.0.0/16", NextHopType: NextHopNone}
	assertValid(t, withRouteTable(validDiagram(), fw, drop))

	cases := map[string]RouteEntry{
		"isn't an IPv4 address range":            {Name: "x", AddressPrefix: "10.0.0.1/8", NextHopType: NextHopNone},
		"needs its private IPv4 address":         {Name: "x", AddressPrefix: "10.9.0.0/16", NextHopType: NextHopVirtualAppliance},
		"only a virtual appliance next hop":      {Name: "x", AddressPrefix: "10.9.0.0/16", NextHopType: NextHopNone, NextHopIP: "10.0.1.4"},
		"next hop must be VirtualAppliance":      {Name: "x", AddressPrefix: "10.9.0.0/16", NextHopType: "Firewall"},
		"route fw: another route already covers": {Name: "fw", AddressPrefix: "0.0.0.0/0", NextHopType: NextHopNone},
	}
	for want, extra := range cases {
		if want == "route fw: another route already covers" {
			extra.Name = "fw2"
			want = "route fw2: another route already covers 0.0.0.0/0"
		}
		assertInvalid(t, withRouteTable(validDiagram(), fw, extra), want)
	}
	assertInvalid(t, withRouteTable(validDiagram(), fw, fw), `route name "fw" is used twice`)
}

func TestPrivateIP(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.PrivateIP = "10.0.1.10"
	assertValid(t, d)
	for ip, want := range map[string]string{
		"10.0.2.10":  "10.0.2.10 isn't in",
		"10.0.1.2":   "Azure keeps 10.0.1.2",
		"10.0.1.255": "Azure keeps 10.0.1.255",
		"fe80::1":    "isn't an IPv4 address",
	} {
		d := validDiagram()
		d.Resources[3].Properties.PrivateIP = ip
		assertInvalid(t, d, want)
	}
}

func TestPrivateIPTakenTwice(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.PrivateIP = "10.0.1.10"
	vm2 := d.Resources[3]
	vm2.ID, vm2.Name = "vm-2", "web-2"
	d.Resources = append(d.Resources, vm2)
	assertInvalid(t, d, "10.0.1.10 is already web-server's address")
}

// withFirewall adds AzureFirewallSubnet (10.0.2.0/26) and a firewall in it.
func withFirewall(d Diagram, p Properties) Diagram {
	d.Resources = append(d.Resources,
		Resource{ID: "afwsnet", Type: TypeSubnet, Name: FirewallSubnetName, Provider: ProviderAzure, ContainerID: "vnet-1",
			Properties: Properties{CIDRBlock: "10.0.2.0/26"}},
		Resource{ID: "afw", Type: TypeFirewall, Name: "afw-hub", Provider: ProviderAzure, ContainerID: "afwsnet", Properties: p})
	return d
}

func TestFirewall(t *testing.T) {
	good := []FirewallRule{
		{Name: "dns", Kind: FirewallRuleNetwork, Protocol: "udp", Source: "10.0.0.0/16", Destination: "*", Ports: "53"},
		{Name: "ping", Kind: FirewallRuleNetwork, Protocol: "icmp", Source: "10.0.0.0/16", Destination: "10.1.0.0/16", Ports: "*"},
		{Name: "updates", Kind: FirewallRuleApplication, Protocol: "https", Source: "10.0.0.0/16", FQDNs: []string{"*.ubuntu.com"}},
		{Name: "ssh-in", Kind: FirewallRuleDNAT, Protocol: "tcp", Source: "203.0.113.0/24", Ports: "2222", TranslatedAddress: "10.0.1.10", TranslatedPort: 22},
	}
	d := withFirewall(validDiagram(), Properties{FirewallTier: "standard", FirewallRules: good})
	d = withRouteTable(d, RouteEntry{Name: "fw", AddressPrefix: "0.0.0.0/0", NextHopType: NextHopVirtualAppliance, NextHopFirewall: "afw"})
	assertValid(t, d)

	bad := map[string]FirewallRule{
		"protocol must be tcp, udp, icmp or any":       {Name: "x", Kind: FirewallRuleNetwork, Protocol: "gre", Source: "*", Destination: "*"},
		"needs an address range":                       {Name: "x", Kind: FirewallRuleNetwork, Protocol: "tcp", Source: "*", Ports: "22"},
		"ICMP has no ports":                            {Name: "x", Kind: FirewallRuleNetwork, Protocol: "icmp", Source: "*", Destination: "*", Ports: "22"},
		"needs at least one domain name":               {Name: "x", Kind: FirewallRuleApplication, Protocol: "https", Source: "*"},
		`"not a domain" isn't a domain name`:           {Name: "x", Kind: FirewallRuleApplication, Protocol: "https", Source: "*", FQDNs: []string{"not a domain"}},
		"a DNAT rule forwards one public port":         {Name: "x", Kind: FirewallRuleDNAT, Protocol: "tcp", Source: "*", Ports: "80-90", TranslatedAddress: "10.0.1.10", TranslatedPort: 80},
		"needs the private IPv4 address to forward to": {Name: "x", Kind: FirewallRuleDNAT, Protocol: "tcp", Source: "*", Ports: "80", TranslatedPort: 80},
		"kind must be network, application or dnat":    {Name: "x", Kind: "nat", Protocol: "tcp", Source: "*"},
	}
	for want, r := range bad {
		assertInvalid(t, withFirewall(validDiagram(), Properties{FirewallRules: []FirewallRule{r}}), want)
	}

	// Where it sits.
	wrong := withFirewall(validDiagram(), Properties{})
	wrong.Resources[4].Name = "snet-fw"
	assertInvalid(t, wrong, "must sit in a subnet named AzureFirewallSubnet")
	small := withFirewall(validDiagram(), Properties{})
	small.Resources[4].Properties.CIDRBlock = "10.0.2.0/27"
	assertInvalid(t, small, "AzureFirewallSubnet must be at least a /26")
	assertInvalid(t, withFirewall(validDiagram(), Properties{FirewallTier: "basic"}), "a Basic firewall also needs a subnet named AzureFirewallManagementSubnet")
	assertInvalid(t, withFirewall(validDiagram(), Properties{FirewallTier: "basic", ThreatIntelMode: "Deny"}), "Basic firewalls can only alert")

	crowded := withFirewall(validDiagram(), Properties{})
	crowded.Resources[3].ContainerID = "afwsnet"
	assertInvalid(t, crowded, "AzureFirewallSubnet is reserved for the firewall")

	nsg := withFirewall(validDiagram(), Properties{})
	nsg.Resources = append(nsg.Resources, Resource{ID: "nsg", Type: TypeSecurityGroup, Name: "nsg-fw", Provider: ProviderAzure,
		ContainerID: "rg-1", Properties: Properties{SecurityGroupDescription: "x"}})
	nsg.Edges = append(nsg.Edges, Edge{ID: "p", Source: "afwsnet", Target: "nsg", Relationship: RelProtectedBy})
	assertInvalid(t, nsg, "Azure doesn't allow an NSG on AzureFirewallSubnet")

	assertInvalid(t, withRouteTable(validDiagram(), RouteEntry{Name: "fw", AddressPrefix: "0.0.0.0/0", NextHopType: NextHopVirtualAppliance, NextHopFirewall: "nope"}),
		`next_hop_firewall "nope" isn't an Azure Firewall`)
}

func TestBasicFirewallWithManagementSubnet(t *testing.T) {
	d := withFirewall(validDiagram(), Properties{FirewallTier: "basic"})
	d.Resources = append(d.Resources, Resource{ID: "mgmt", Type: TypeSubnet, Name: FirewallManagementSubnetName, Provider: ProviderAzure,
		ContainerID: "vnet-1", Properties: Properties{CIDRBlock: "10.0.3.0/26"}})
	assertValid(t, d)
}

func TestInternalLoadBalancerIP(t *testing.T) {
	lb := Resource{ID: "lb", Type: TypeLoadBalancer, Name: "lb-1", Provider: ProviderAzure, ContainerID: "subnet-1",
		Properties: Properties{LBType: LBTypeNetwork, Internal: true, PrivateIP: "10.0.1.20"}}
	d := validDiagram()
	d.Resources = append(d.Resources, lb)
	assertValid(t, d)

	public := validDiagram()
	lb.Properties.Internal = false
	public.Resources = append(public.Resources, lb)
	assertInvalid(t, public, "only an internal load balancer has a private frontend address")

	clash := validDiagram()
	lb.Properties.Internal = true
	clash.Resources[3].Properties.PrivateIP = "10.0.1.20"
	clash.Resources = append(clash.Resources, lb)
	assertInvalid(t, clash, "10.0.1.20 is already web-server's address")
}

func TestScaleSet(t *testing.T) {
	ss := func(p Properties) Diagram {
		d := validDiagram()
		d.Resources = append(d.Resources, Resource{ID: "vmss", Type: TypeScaleSet, Name: "vmss-hpc", Provider: ProviderAzure,
			ContainerID: "subnet-1", Properties: p})
		return d
	}
	base := Properties{Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: SSHKeyFromConnection, Instances: 4}
	assertValid(t, ss(base))
	spot := base
	spot.Spot, spot.SpotEviction, spot.SpotMaxPrice = true, "Deallocate", 0.5
	assertValid(t, ss(spot))

	for want, p := range map[string]Properties{
		"0 to 1000 instances":                      {Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: "k", Instances: 1001},
		"doesn't give scale set instances public":  {Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: "k", PublicIP: true},
		"Spot settings only apply":                 {Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: "k", SpotEviction: "Delete"},
		"eviction must be Delete or Deallocate":    {Size: VMSizeSmall, OS: "ubuntu-22.04", SSHKey: "k", Spot: true, SpotEviction: "Stop"},
		"compute.scale_set requires properties.os": {Size: VMSizeSmall, SSHKey: "k"},
	} {
		assertInvalid(t, ss(p), want)
	}
}

func TestLustre(t *testing.T) {
	fs := func(p Properties) Diagram {
		d := validDiagram()
		d.Resources = append(d.Resources, Resource{ID: "amlfs", Type: TypeLustre, Name: "amlfs-1", Provider: ProviderAzure,
			ContainerID: "subnet-1", Properties: p})
		return d
	}
	assertValid(t, fs(Properties{LustreThroughput: "125", LustreCapacityTiB: 32}))
	assertValid(t, fs(Properties{LustreThroughput: "500", LustreCapacityTiB: 4, MaintenanceDay: "Sunday", MaintenanceTimeUTC: "03:30", AvailabilityZone: "3"}))
	for want, p := range map[string]Properties{
		"throughput must be 40, 125, 250 or 500":              {LustreThroughput: "100", LustreCapacityTiB: 16},
		"the 125 MB/s tier comes in steps of 16 TiB, from 16": {LustreThroughput: "125", LustreCapacityTiB: 20},
		"comes in steps of 48 TiB, from 48 TiB":               {LustreThroughput: "40", LustreCapacityTiB: 16},
		"maintenance day must be a day of the week":           {LustreThroughput: "250", LustreCapacityTiB: 8, MaintenanceDay: "Funday"},
		"maintenance time must be HH:MM":                      {LustreThroughput: "250", LustreCapacityTiB: 8, MaintenanceTimeUTC: "25:00"},
	} {
		assertInvalid(t, fs(p), want)
	}
}

// Blob integration: one storage account per file system, valid container
// names, and a prefix that's a path.
func TestLustreBlob(t *testing.T) {
	d := validDiagram()
	d.Resources = append(d.Resources,
		Resource{ID: "amlfs", Type: TypeLustre, Name: "amlfs-1", Provider: ProviderAzure, ContainerID: "subnet-1",
			Properties: Properties{LustreThroughput: "125", LustreCapacityTiB: 16}},
		Resource{ID: "st", Type: TypeObjectStorage, Name: "stdata", Provider: ProviderAzure, ContainerID: "rg-1"},
		Resource{ID: "st2", Type: TypeObjectStorage, Name: "stmore", Provider: ProviderAzure, ContainerID: "rg-1"},
	)
	d.Edges = append(d.Edges, Edge{ID: "b1", Source: "amlfs", Target: "st", Relationship: RelUsesBlob})
	assertValid(t, d)
	if c, l, p := LustreBlob(d.Resources[len(d.Resources)-3].Properties); c != "lustre" || l != "lustre-logs" || p != "/" {
		t.Errorf("defaults: %s %s %s", c, l, p)
	}

	two := d
	two.Edges = append(append([]Edge{}, d.Edges...), Edge{ID: "b2", Source: "amlfs", Target: "st2", Relationship: RelUsesBlob})
	assertInvalid(t, two, "already uses a storage account for Blob integration")

	wrong := d
	wrong.Edges = append(append([]Edge{}, d.Edges...), Edge{ID: "b3", Source: "st", Target: "amlfs", Relationship: RelUsesBlob})
	assertInvalid(t, wrong, "uses_blob")

	for want, p := range map[string]Properties{
		"a container name is 3 to 63 lowercase":     {LustreBlobContainer: "Lustre_Data"},
		"the logs need their own container":         {LustreBlobContainer: "data", LustreLogsContainer: "data"},
		"the import prefix is a path starting with": {LustreImportPrefix: "projects"},
	} {
		bad := d
		bad.Resources = append([]Resource{}, d.Resources...)
		i := len(bad.Resources) - 3
		p.LustreThroughput, p.LustreCapacityTiB = "125", 16
		bad.Resources[i].Properties = p
		assertInvalid(t, bad, want)
	}
}

// ── Managed identities ──────────────────────────────────────────────────────

func withIdentity() Diagram {
	d := validDiagram()
	d.Resources = append(d.Resources, Resource{ID: "id-1", Type: TypeManagedIdentity, Name: "id-web", Provider: ProviderAzure, ContainerID: "rg-1"})
	d.Edges = append(d.Edges, Edge{ID: "uses-1", Source: "vm-1", Target: "id-1", Relationship: RelUsesIdentity})
	return d
}

func TestIdentity_UsedByVM(t *testing.T) {
	d := withIdentity()
	d.Resources[3].Properties.IdentityType = VMIdentitySystemAssigned // both kinds at once
	assertValid(t, d)
}

func TestIdentity_OnlyComputeAndStorageUseOne(t *testing.T) {
	d := withIdentity()
	d.Edges = append(d.Edges, Edge{ID: "uses-2", Source: "subnet-1", Target: "id-1", Relationship: RelUsesIdentity})
	assertInvalid(t, d, "uses_identity")
}

func TestIdentity_UsedOnce(t *testing.T) {
	d := withIdentity()
	d.Edges = append(d.Edges, Edge{ID: "uses-2", Source: "vm-1", Target: "id-1", Relationship: RelUsesIdentity})
	assertInvalid(t, d, "already uses this identity")
}

func TestIdentity_UserAssignedNeedsAConnection(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.IdentityType = VMIdentityUserAssigned
	assertInvalid(t, d, "isn't connected to one")
	d = withIdentity()
	d.Resources[3].Properties.IdentityType = VMIdentityUserAssigned
	assertValid(t, d)
}

func TestIdentity_TypeValues(t *testing.T) {
	d := validDiagram()
	d.Resources[3].Properties.IdentityType = "both"
	assertInvalid(t, d, "identity_type must be system_assigned or blank")
}

func TestEnvironment(t *testing.T) {
	for _, e := range []Environment{"", EnvDevelopment, EnvTest, EnvProduction} {
		d := validDiagram()
		d.Metadata.Environment = e
		if err := Validate(&d); err != nil {
			t.Errorf("%q: %v", e, err)
		}
	}
	d := validDiagram()
	d.Metadata.Environment = "prod"
	assertInvalid(t, d, "must be development, test or production")
	if !(Metadata{Environment: EnvProduction}).IsProduction() || (Metadata{}).IsProduction() {
		t.Error("IsProduction")
	}
}

func TestPromotesTo(t *testing.T) {
	d := validDiagram()
	d.Metadata.PromotesTo = &PromotesTo{ID: "prod-1", Name: "hpc"}
	if err := Validate(&d); err != nil {
		t.Fatal(err)
	}
	d.Metadata.PromotesTo = &PromotesTo{}
	assertInvalid(t, d, "needs the production diagram's id")
	d.Metadata.PromotesTo = &PromotesTo{ID: d.Metadata.ID}
	assertInvalid(t, d, "can't promote into itself")
	d.Metadata.PromotesTo = &PromotesTo{ID: "prod-1"}
	d.Metadata.Environment = EnvProduction
	assertInvalid(t, d, "can't be production")
}

func TestBudgetValidation(t *testing.T) {
	d := validDiagram()
	d.Metadata.Budget = &Budget{Monthly: 100, Currency: "CAD", Emails: []string{"a@b.ca"}}
	if err := Validate(&d); err != nil {
		t.Fatal(err)
	}
	d.Metadata.Budget = &Budget{Monthly: 0, Currency: "EUR", Emails: []string{"nope"}}
	assertInvalid(t, d, "more than 0")
	assertInvalid(t, d, "CAD or USD")
	assertInvalid(t, d, "isn't an email address")
}

func TestOneWorkspaceCollects(t *testing.T) {
	d := validDiagram()
	ws := func(id string, collect string) Resource {
		return Resource{ID: id, Type: TypeLogAnalytics, Provider: ProviderAzure, Name: "log-" + id, ContainerID: d.Resources[0].ID,
			Properties: Properties{LogCollect: collect}}
	}
	d.Resources = append(d.Resources, ws("a", ""), ws("b", "none"))
	if err := Validate(&d); err != nil {
		t.Fatal(err)
	}
	d.Resources = append(d.Resources, ws("c", ""))
	assertInvalid(t, d, "already collects")
	d.Resources = d.Resources[:len(d.Resources)-1]
	d.Resources[len(d.Resources)-1].Properties.LogRetentionDays = 10
	assertInvalid(t, d, "30 to 730 days")
}
