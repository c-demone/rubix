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
