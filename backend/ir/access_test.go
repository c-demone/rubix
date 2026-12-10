package ir

import (
	"reflect"
	"testing"
)

// grantsDiagram: vm-1 (no identity) reads from a storage account, an SMB
// share and an NFS share, and uses id-1; id-1 also holds Reader on the RG.
func grantsDiagram() Diagram {
	d := withIdentity() // vm-1 uses id-1
	d.Resources = append(d.Resources,
		Resource{ID: "st", Type: TypeObjectStorage, Name: "stdata", Provider: ProviderAzure, ContainerID: "rg-1"},
		Resource{ID: "smb", Type: TypeFileShare, Name: "share-smb", Provider: ProviderAzure, ContainerID: "rg-1",
			Properties: Properties{FileShareSizeGB: 100, FileShareProtocol: FileShareProtocolSMB}},
		Resource{ID: "nfs", Type: TypeFileShare, Name: "share-nfs", Provider: ProviderAzure, ContainerID: "rg-1",
			Properties: Properties{FileShareSizeGB: 100, FileShareProtocol: FileShareProtocolNFS, FileShareSKU: FileShareSKUPremium}},
	)
	d.Edges = append(d.Edges,
		Edge{ID: "r1", Source: "vm-1", Target: "st", Relationship: RelReadsFrom},
		Edge{ID: "r2", Source: "vm-1", Target: "smb", Relationship: RelReadsFrom},
		Edge{ID: "r3", Source: "vm-1", Target: "nfs", Relationship: RelReadsFrom},
		Edge{ID: "g1", Source: "id-1", Target: "rg-1", Relationship: RelHasRole, Properties: EdgeProps{"role": "Reader"}},
	)
	return d
}

func TestGrantsFromReadsGoToTheIdentityUsed(t *testing.T) {
	d := grantsDiagram()
	assertValid(t, d)
	want := []Grant{
		{Principal: "id-1", Scope: "rg-1", Role: "Reader", Edge: "g1"},
		{Principal: "id-1", Scope: "st", Role: "Storage Blob Data Reader", From: "r1"},
		{Principal: "id-1", Scope: "smb", Role: "Storage File Data SMB Share Reader", From: "r2"},
	} // the NFS share is reached over the network, not with a role
	if got := Grants(&d); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestGrantsFromReadsPreferTheSystemIdentity(t *testing.T) {
	d := grantsDiagram()
	d.Resources[3].Properties.IdentityType = VMIdentitySystemAssigned
	got := Grants(&d)
	if got[1].Principal != "vm-1" || got[2].Principal != "vm-1" {
		t.Errorf("got %+v", got)
	}
}

func TestGrantsFromReadsNeedAnIdentity(t *testing.T) {
	d := grantsDiagram()
	d.Edges = d.Edges[:len(d.Edges)-1]
	var edges []Edge
	for _, e := range d.Edges {
		if e.Relationship != RelUsesIdentity {
			edges = append(edges, e)
		}
	}
	d.Edges = edges
	if got := Grants(&d); len(got) != 0 {
		t.Errorf("no identity, no grants: %+v", got)
	}
}

func TestGrantsAreNotRepeated(t *testing.T) {
	d := grantsDiagram()
	d.Edges = append(d.Edges, Edge{ID: "g2", Source: "id-1", Target: "st", Relationship: RelHasRole, Properties: EdgeProps{"role": "Storage Blob Data Reader"}})
	n := 0
	for _, g := range Grants(&d) {
		if g.Scope == "st" {
			n++
			if g.Edge != "g2" {
				t.Errorf("the drawn grant wins: %+v", g)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d grants on st", n)
	}
}

func TestGrantValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(d *Diagram)
		want string
	}{
		{"no role", func(d *Diagram) { d.Edges[len(d.Edges)-1].Properties = nil }, "needs a role"},
		{"unknown role", func(d *Diagram) { d.Edges[len(d.Edges)-1].Properties["role"] = "Wizard" }, "isn't a role Rubix knows"},
		{"wrong scope", func(d *Diagram) {
			d.Edges[len(d.Edges)-1].Target = "st"
			d.Edges[len(d.Edges)-1].Properties["role"] = "Virtual Machine User Login"
		}, "can't be granted on a storage account"},
		{"twice", func(d *Diagram) {
			d.Edges = append(d.Edges, Edge{ID: "g2", Source: "id-1", Target: "rg-1", Relationship: RelHasRole, Properties: EdgeProps{"role": "Reader"}})
		}, "already has Reader on test-rg"},
		{"subnet can't hold a role", func(d *Diagram) { d.Edges[len(d.Edges)-1].Source = "subnet-1" }, "has_role"},
		{"VM without identity", func(d *Diagram) { d.Edges[len(d.Edges)-1].Source = "vm-1" }, "no system-assigned identity"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := grantsDiagram()
			c.edit(&d)
			assertInvalid(t, d, c.want)
		})
	}
	d := grantsDiagram()
	d.Edges[len(d.Edges)-1].Source = "vm-1"
	d.Resources[3].Properties.IdentityType = VMIdentitySystemAssigned
	assertValid(t, d)
}

func TestRoleCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Roles {
		if seen[r.Name] || r.Description == "" || len(r.Scopes) == 0 {
			t.Errorf("role %+v", r)
		}
		seen[r.Name] = true
		for _, s := range r.Scopes {
			if !containsType(grantScopes, s) {
				t.Errorf("%s: %s isn't a scope roles can be granted on", r.Name, s)
			}
		}
	}
}

// withCustomRole adds "Job runner" to rg-1 and grants it to id-1 on vm-1.
func withCustomRole() Diagram {
	d := grantsDiagram()
	d.Resources = append(d.Resources, Resource{ID: "role", Type: TypeRoleDefinition, Name: "Job runner", Provider: ProviderAzure, ContainerID: "rg-1",
		Properties: Properties{RoleActions: []string{"Microsoft.Compute/virtualMachines/read", "Microsoft.Compute/virtualMachines/*/action"}}})
	d.Edges = append(d.Edges, Edge{ID: "g2", Source: "id-1", Target: "vm-1", Relationship: RelHasRole, Properties: EdgeProps{"role_definition": "role"}})
	return d
}

func TestCustomRoleGrants(t *testing.T) {
	d := withCustomRole()
	assertValid(t, d)
	got := Grants(&d)
	if g := got[1]; g.Role != "Job runner" || g.RoleDef != "role" || g.Scope != "vm-1" {
		t.Errorf("got %+v", got)
	}
}

func TestCustomRoleValidation(t *testing.T) {
	last := func(d *Diagram) *Resource { return &d.Resources[len(d.Resources)-1] }
	cases := []struct {
		name string
		edit func(d *Diagram)
		want string
	}{
		{"allows nothing", func(d *Diagram) { last(d).Properties.RoleActions = nil }, "allows nothing"},
		{"not a permission", func(d *Diagram) { last(d).Properties.RoleDataActions = []string{"read blobs"} }, `"read blobs" isn't a permission`},
		{"built-in name", func(d *Diagram) { last(d).Name = "Reader" }, "is a built-in role's name"},
		{"same name twice", func(d *Diagram) {
			c := *last(d)
			c.ID, c.Name = "role-2", "job RUNNER"
			d.Resources = append(d.Resources, c)
		}, "role names must be unique"},
		{"gone", func(d *Diagram) { d.Edges[len(d.Edges)-1].Properties["role_definition"] = "nope" }, "no longer exists"},
		{"both kinds", func(d *Diagram) { d.Edges[len(d.Edges)-1].Properties["role"] = "Reader" }, "both a built-in and a custom role"},
		{"outside its resource group", func(d *Diagram) {
			d.Resources = append(d.Resources, Resource{ID: "rg-2", Type: TypeResourceGroup, Name: "rg-other", Provider: ProviderAzure})
			d.Resources[len(d.Resources)-2].ContainerID = "rg-2" // the role moves to rg-other
		}, "can only be granted inside rg-other"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := withCustomRole()
			c.edit(&d)
			assertInvalid(t, d, c.want)
		})
	}
	// Grantable on the whole subscription: fine anywhere.
	d := withCustomRole()
	d.Resources = append(d.Resources, Resource{ID: "rg-2", Type: TypeResourceGroup, Name: "rg-other", Provider: ProviderAzure})
	d.Resources[len(d.Resources)-2].ContainerID = "rg-2"
	d.Resources[len(d.Resources)-2].Properties.RoleAssignableAt = RoleAssignableSubscription
	assertValid(t, d)
}

func TestPermissionForm(t *testing.T) {
	for _, ok := range []string{"*", "Microsoft.Storage/storageAccounts/read", "Microsoft.Compute/*/read",
		"Microsoft.Storage/storageAccounts/blobServices/containers/blobs/read", "Microsoft.Network/virtualNetworks/subnets/join/action"} {
		if !permission.MatchString(ok) {
			t.Errorf("%q should be accepted", ok)
		}
	}
	for _, bad := range []string{"", "read", "Microsoft.Storage", "Microsoft.Storage//read", "Microsoft Storage/accounts/read"} {
		if permission.MatchString(bad) {
			t.Errorf("%q should be refused", bad)
		}
	}
}

func withVault(name string) Diagram {
	d := grantsDiagram()
	d.Resources = append(d.Resources, Resource{ID: "kv", Type: TypeKeyVault, Name: name, Provider: ProviderAzure, ContainerID: "rg-1"})
	return d
}

func TestKeyVaultValidation(t *testing.T) {
	assertValid(t, withVault("kv-web-prod"))
	for _, bad := range []string{"kv", "1vault", "kv-", "kv--web", "kv_web", "kv-this-name-is-much-too-long"} {
		assertInvalid(t, withVault(bad), "a key vault's name is 3 to 24")
	}
	last := func(d *Diagram) *Properties { return &d.Resources[len(d.Resources)-1].Properties }
	for _, c := range []struct {
		edit func(p *Properties)
		want string
	}{
		{func(p *Properties) { p.KeyVaultSoftDeleteDays = 5 }, "7 to 90 days"},
		{func(p *Properties) { p.KeyVaultSKU = "gold" }, "kv_sku must be"},
		{func(p *Properties) { p.KeyVaultNetwork = "vpn" }, "kv_network must be"},
		{func(p *Properties) { p.KeyVaultAllowedIPs = []string{"office"} }, `"office" isn't an IP address`},
	} {
		d := withVault("kv-web")
		c.edit(last(&d))
		assertInvalid(t, d, c.want)
	}
}

func TestReadingAVaultGrantsSecretsUser(t *testing.T) {
	d := withVault("kv-web")
	d.Edges = append(d.Edges, Edge{ID: "r4", Source: "vm-1", Target: "kv", Relationship: RelReadsFrom})
	assertValid(t, d)
	found := false
	for _, g := range Grants(&d) {
		found = found || (g.Scope == "kv" && g.Role == "Key Vault Secrets User" && g.Principal == "id-1")
	}
	if !found {
		t.Errorf("%+v", Grants(&d))
	}
	if s := VaultClientSubnets(&d, "kv"); len(s) != 1 || s[0].ID != "subnet-1" {
		t.Errorf("client subnets: %+v", s)
	}
}

func TestCredentialVaultValidation(t *testing.T) {
	vm := func(d *Diagram) *Properties {
		for i := range d.Resources {
			if d.Resources[i].Type == TypeVirtualMachine {
				return &d.Resources[i].Properties
			}
		}
		t.Fatal("no VM")
		return nil
	}
	d := withVault("kv-web")
	vm(&d).OS = "windows-2022"
	assertInvalid(t, d, "a Windows virtual machine needs a key vault for its admin password")
	vm(&d).CredentialVault = "kv"
	assertValid(t, d)
	vm(&d).CredentialVault = "kv-gone"
	assertInvalid(t, d, `the admin password vault "kv-gone" isn't a key vault`)

	// Check puts the issue on the field, so the inspector shows it there.
	vm(&d).CredentialVault = ""
	var found bool
	for _, is := range Check(&d) {
		found = found || is.Field == "properties.credential_vault"
	}
	if !found {
		t.Error("want an issue on properties.credential_vault")
	}
}

func TestEntraPrincipalValidation(t *testing.T) {
	d := withVault("kv-web")
	d.Resources = append(d.Resources, Resource{ID: "ops", Type: TypeEntraPrincipal, Name: "HPC ops", Provider: ProviderAzure,
		Properties: Properties{EntraKind: EntraGroup, EntraObjectID: "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"}})
	d.Edges = append(d.Edges, Edge{ID: "g", Source: "ops", Target: "kv", Relationship: RelHasRole, Properties: EdgeProps{"role": "Key Vault Secrets Officer"}})
	assertValid(t, d) // no system identity needed: it's a person or group
	ops := &d.Resources[len(d.Resources)-1]
	ops.Properties.EntraObjectID = "ops-team"
	assertInvalid(t, d, "the object ID is a GUID")
	ops.Properties.EntraObjectID, ops.Properties.EntraKind = "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30", "robot"
	assertInvalid(t, d, "user, a group or an app")
	ops.Properties.EntraKind, ops.ContainerID = EntraUser, d.Resources[0].ID
	assertInvalid(t, d, "belongs to the directory, not a resource group")
}

// "Writes to" grants the role that reads and writes; a reader that also
// writes to the same target gets only that one.
func TestGrantsFromWrites(t *testing.T) {
	d := grantsDiagram()
	d.Resources = append(d.Resources, Resource{ID: "kv", Type: TypeKeyVault, Name: "kv-1", Provider: ProviderAzure, ContainerID: "rg-1"})
	d.Edges = append(d.Edges,
		Edge{ID: "w1", Source: "vm-1", Target: "st", Relationship: RelWritesTo},
		Edge{ID: "w2", Source: "vm-1", Target: "nfs", Relationship: RelWritesTo},
		Edge{ID: "w3", Source: "vm-1", Target: "kv", Relationship: RelWritesTo},
	)
	assertValid(t, d)
	want := []Grant{
		{Principal: "id-1", Scope: "rg-1", Role: "Reader", Edge: "g1"},
		{Principal: "id-1", Scope: "st", Role: "Storage Blob Data Contributor", From: "w1"},
		{Principal: "id-1", Scope: "kv", Role: "Key Vault Secrets Officer", From: "w3"},
		{Principal: "id-1", Scope: "smb", Role: "Storage File Data SMB Share Reader", From: "r2"},
	} // the Blob reader role is covered by Contributor; NFS is network only
	if got := Grants(&d); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got := VaultClientSubnets(&d, "kv"); len(got) != 1 {
		t.Errorf("a writer is a vault client: %v", got)
	}
}

// Writes to only starts at a VM or scale set, and only ends at data.
func TestWritesToEnds(t *testing.T) {
	d := grantsDiagram()
	d.Edges = append(d.Edges, Edge{ID: "bad", Source: "st", Target: "vm-1", Relationship: RelWritesTo})
	if Check(&d) == nil || len(Check(&d)) == 0 {
		t.Error("storage → VM writes_to accepted")
	}
}
