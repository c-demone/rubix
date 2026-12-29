package ir

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// jsonFields lists the JSON names of a struct's fields.
func jsonFields(t reflect.Type) map[string]bool {
	out := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			out[name] = true
		}
	}
	return out
}

// Every schema path must be a real place in the resource JSON, so the editor
// can never write a field the backend silently drops.
func TestSchemaPathsExist(t *testing.T) {
	props := jsonFields(reflect.TypeOf(Properties{}))
	for k := range jsonFields(reflect.TypeOf(AzureProperties{})) {
		if props[k] {
			t.Errorf("%s is both shared and Azure's", k)
		}
		props["azure."+k] = true
	}
	top := jsonFields(reflect.TypeOf(Resource{}))
	for _, ti := range EditorSchema().Types {
		seen := map[string]bool{}
		for _, f := range ti.Fields {
			if seen[f.Path] {
				t.Errorf("%s: duplicate field %s", ti.Type, f.Path)
			}
			seen[f.Path] = true
			switch {
			case strings.HasPrefix(f.Path, "properties."):
				if !props[strings.TrimPrefix(f.Path, "properties.")] {
					t.Errorf("%s: %s is not a Properties field", ti.Type, f.Path)
				}
			case f.Path == "provider_override.size":
			default:
				if !top[f.Path] {
					t.Errorf("%s: %s is not a Resource field", ti.Type, f.Path)
				}
			}
			if f.Kind == KindEnum && len(f.Options) == 0 {
				t.Errorf("%s: enum %s has no options", ti.Type, f.Path)
			}
			if strings.Contains(f.Path, "password") || strings.Contains(f.Path, "secret") {
				t.Errorf("%s: %s looks like a secret; diagrams must not hold secrets", ti.Type, f.Path)
			}
		}
	}
}

// Every resource type the validator accepts has an entry, and vice versa.
func TestSchemaCoversEveryType(t *testing.T) {
	got := map[ResourceType]bool{}
	for _, ti := range EditorSchema().Types {
		if !isValidResourceType(ti.Type) {
			t.Errorf("schema lists unsupported type %s", ti.Type)
		}
		if ti.Container != IsContainer(ti.Type) {
			t.Errorf("%s: container flag disagrees with IsContainer", ti.Type)
		}
		got[ti.Type] = true
	}
	for _, rt := range []ResourceType{TypeResourceGroup, TypeVPC, TypeSubnet, TypeSecurityGroup, TypeLoadBalancer,
		TypeVirtualMachine, TypeBlockStorage, TypeObjectStorage, TypeFileShare, TypeManagedIdentity} {
		if !got[rt] {
			t.Errorf("schema is missing %s", rt)
		}
	}
	for _, rel := range Relationships {
		if !isValidRelationship(rel.Relationship) {
			t.Errorf("table lists unknown relationship %s", rel.Relationship)
		}
	}
}

// Every enum option the editor offers is accepted by the validator.
func TestEnumOptionsValidate(t *testing.T) {
	check := map[string]func(string) bool{
		"properties.azure.size":                func(s string) bool { return isValidVMSize(VMSize(s)) },
		"properties.lb_type":                   func(s string) bool { return isValidLBType(LBType(s)) },
		"properties.disk_type":                 func(s string) bool { return isValidDiskType(DiskType(s)) },
		"properties.storage_class":             func(s string) bool { return isValidStorageClass(StorageClass(s)) },
		"properties.azure.account_replication": func(s string) bool { return isValidStorageReplication(StorageReplication(s)) },
		"properties.file_share_protocol":       func(s string) bool { return isValidFileShareProtocol(FileShareProtocol(s)) },
	}
	for _, ti := range EditorSchema().Types {
		for _, f := range ti.Fields {
			if ok := check[f.Path]; ok != nil {
				for _, o := range f.Options {
					if !ok(o.Value) {
						t.Errorf("%s: option %q for %s is rejected by the validator", ti.Type, o.Value, f.Path)
					}
				}
			}
		}
	}
}

func TestSchemaJSON(t *testing.T) {
	b, err := json.Marshal(EditorSchema())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"path":"properties.cidr_block"`) || !strings.Contains(string(b), `"structural":true`) {
		t.Fatalf("unexpected JSON: %.200s", b)
	}
}

// Check locates problems precisely enough to put them next to a field.
func TestCheckLocatesIssues(t *testing.T) {
	d := Diagram{
		Version:  Version,
		Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "canadacentral"},
		Resources: []Resource{
			{ID: "vnet", Type: TypeVPC, Name: "vnet", Provider: ProviderAzure, Properties: Properties{CIDRBlock: "10.0.0.5/16"}},
			{ID: "nsg", Type: TypeSecurityGroup, Name: "nsg", Provider: ProviderAzure, Properties: Properties{
				SecurityGroupDescription: "x",
				IngressRules:             []SecurityRule{{Protocol: "tcp", FromPort: 30, ToPort: 20, CIDR: "10.0.0.0/8"}},
			}},
			{ID: "vm", Type: TypeVirtualMachine, Name: "", Provider: ProviderAzure, Properties: Properties{Size: "huge", OS: "ubuntu-22.04", SSHKey: "k"}},
		},
		Edges: []Edge{{ID: "e1", Source: "vm", Target: "vnet", Relationship: RelProtectedBy}},
	}
	want := map[string]bool{
		"vnet properties.cidr_block":        false,
		"nsg properties.ingress[0].to_port": false,
		"vm name":                           false,
		"vm properties.azure.size":          false,
		"e1 target":                         false,
	}
	for _, is := range Check(&d) {
		key := is.Resource + is.Edge + " " + is.Field
		if _, ok := want[key]; ok {
			want[key] = true
		}
		if is.Message == "" || strings.HasPrefix(is.Message, "resources[") {
			t.Errorf("message should be short and unprefixed: %q", is.Message)
		}
	}
	for k, found := range want {
		if !found {
			t.Errorf("no issue for %s", k)
		}
	}
	// The long form keeps its location prefix for logs.
	err := Validate(&d).(*ValidationError)
	if len(err.Errors) != len(err.Issues) || !strings.HasPrefix(err.Errors[0], "resources[0] (vnet): ") {
		t.Fatalf("errors: %q", err.Errors)
	}
	if got := Check(&Diagram{Version: Version, Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "x"}}); got == nil || len(got) != 0 {
		t.Fatalf("valid diagram: %v", got)
	}
}

// protected_by and reads_from start at a VM: that is all the compiler uses.
// protected_by starts at a VM or a subnet; reads_from only at a VM.
func TestRelationshipSources(t *testing.T) {
	d := Diagram{Version: Version, Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "r"},
		Resources: []Resource{
			{ID: "snet", Type: TypeSubnet, Name: "s", Provider: ProviderAzure, Properties: Properties{CIDRBlock: "10.0.0.0/24"}},
			{ID: "nsg", Type: TypeSecurityGroup, Name: "n", Provider: ProviderAzure, Properties: Properties{SecurityGroupDescription: "x"}},
			{ID: "st", Type: TypeObjectStorage, Name: "st", Provider: ProviderAzure},
		},
		Edges: []Edge{
			{ID: "e1", Source: "snet", Target: "nsg", Relationship: RelProtectedBy},
			{ID: "e2", Source: "nsg", Target: "st", Relationship: RelReadsFrom},
			{ID: "e3", Source: "st", Target: "nsg", Relationship: RelProtectedBy},
		}}
	got := map[string]bool{}
	for _, is := range Check(&d) {
		if is.Field == "source" {
			got[is.Edge] = true
		}
	}
	if got["e1"] || !got["e2"] || !got["e3"] {
		t.Fatalf("want source errors on e2 and e3 only, got %v", Check(&d))
	}
}

// Every type says where it lives (in a network box, a resource group, or both), and every parent is a container.
func TestParentsAreContainers(t *testing.T) {
	for _, ti := range EditorSchema().Types {
		// Entra principals belong to the directory, not a resource group.
		if ti.Type != TypeResourceGroup && ti.Type != TypeExistingVNet && ti.Type != TypeEntraPrincipal && len(ti.Parents) == 0 && !ti.Grouped {
			t.Errorf("%s has nowhere to go", ti.Type)
		}
		for _, p := range ti.Parents {
			if !IsContainer(p) {
				t.Errorf("%s: parent %s is not a container", ti.Type, p)
			}
		}
	}
}

// A new resource built from the schema's defaults passes validation, once the
// editor has filled in an address range (VNet and subnet only). An existing
// VNet also needs the ID and address space the user types in.
func TestDefaultsValidate(t *testing.T) {
	for _, ti := range EditorSchema().Types {
		r := Resource{ID: "x", Type: ti.Type, Name: ti.NamePrefix + "-1", Provider: ProviderAzure, Properties: ti.Defaults}
		if ti.Type == TypeVPC || ti.Type == TypeSubnet {
			r.Properties.CIDRBlock = "10.0.0.0/24"
		}
		if ti.Type == TypeExistingVNet {
			r.Properties.CIDRBlock = "10.0.0.0/16"
			r.Properties.ExistingID = "/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-connectivity/providers/Microsoft.Network/virtualNetworks/vnet-hub"
		}
		// An endpoint needs its target, and a zone its DNS name, which the
		// editor fills in when it makes them.
		if ti.Type == TypePrivateEndpoint {
			r.Properties.PETargetID = "/subscriptions/00000000-0000-0000-0000-000000000001/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/stshared"
		}
		if ti.Type == TypePrivateDNSZone {
			r.Name = PrivateDNSZones["blob"]
		}
		if ti.Type == TypeEntraPrincipal {
			r.Properties.EntraObjectID = "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"
		}
		if ti.NamePrefix == "" {
			t.Errorf("%s has no name prefix", ti.Type)
		}
		// The editor puts it in a group, unless the box it lands in has one.
		if ti.Grouped {
			r.ResourceGroup = "rg"
		}
		d := Diagram{Version: Version, Metadata: Metadata{ID: "d", Name: "d", Provider: ProviderAzure, Region: "r"},
			Resources: []Resource{{ID: "rg", Type: TypeResourceGroup, Name: "rg", Provider: ProviderAzure}, r}}
		for _, is := range Check(&d) {
			t.Errorf("%s defaults: %s %s", ti.Type, is.Field, is.Message)
		}
	}
}

func TestLustreCapacityStepsByTier(t *testing.T) {
	var f *Field
	for _, ti := range EditorSchema().Types {
		for i := range ti.Fields {
			if ti.Fields[i].Path == "properties.azure.lustre_capacity_tib" {
				f = &ti.Fields[i]
			}
		}
	}
	if f == nil || f.StepsBy == nil || f.StepsBy.On != "properties.azure.lustre_throughput" {
		t.Fatalf("%+v", f)
	}
	for k, tier := range LustreTiers {
		got := f.StepsBy.Ranges[k]
		if got.Min != float64(tier.MinTiB) || got.Step != float64(tier.StepTiB) || got.Max != float64(tier.MaxTiB) {
			t.Errorf("tier %s: %+v", k, got)
		}
	}
	if r := f.StepsBy.Ranges["500"]; r.Step != 4 {
		t.Errorf("500 MB/s steps by 4 TiB: %+v", r)
	}
}
