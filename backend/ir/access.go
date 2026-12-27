package ir

// Access: Azure role assignments in the diagram.
//
// A grant is who (a principal) gets which role on what (the scope). In the IR
// it's a has_role edge from the principal to the scope, with the role in its
// properties: a built-in role by name ({"role": "Storage Blob Data Reader"}),
// or a custom role by its resource id ({"role_definition": "role-1"}). A principal is a
// managed identity, or a VM, scale set or storage account with its
// system-assigned identity on.
//
// "reads from" connections grant too: a VM or scale set that reads from a
// storage account, or an SMB file share, gets the matching data role. Those
// grants are derived here, not stored, so removing the connection removes the
// grant and the two can never disagree.

// RoleKind groups built-in roles for the picker and the rules.
type RoleKind string

const (
	RoleData       RoleKind = "data"       // reads or writes data: blobs, files
	RoleControl    RoleKind = "control"    // manages one kind of resource
	RolePrivileged RoleKind = "privileged" // can change anything, or who has access
)

// Role is a built-in Azure role Rubix offers. Name is Azure's role name,
// which Terraform takes as role_definition_name.
type Role struct {
	Name        string         `json:"name"`
	Kind        RoleKind       `json:"kind"`
	Description string         `json:"description"`
	Scopes      []ResourceType `json:"scopes"` // what it can be granted on
}

var (
	scopeAll     = []ResourceType{TypeResourceGroup, TypeVirtualMachine, TypeScaleSet, TypeObjectStorage, TypeFileShare, TypeLustre, TypeManagedIdentity, TypeVPC, TypeKeyVault}
	scopeStorage = []ResourceType{TypeResourceGroup, TypeObjectStorage}
	scopeFiles   = []ResourceType{TypeResourceGroup, TypeObjectStorage, TypeFileShare}
	scopeVMs     = []ResourceType{TypeResourceGroup, TypeVirtualMachine, TypeScaleSet}
	scopeVault   = []ResourceType{TypeResourceGroup, TypeKeyVault}
)

// Roles is the built-in role catalog, data roles first. Custom roles join it
// as resources of their own.
var Roles = []Role{
	{Name: "Storage Blob Data Reader", Kind: RoleData, Scopes: scopeStorage, Description: "Read and list blobs"},
	{Name: "Storage Blob Data Contributor", Kind: RoleData, Scopes: scopeStorage, Description: "Read, write and delete blobs"},
	{Name: "Storage Blob Data Owner", Kind: RoleData, Scopes: scopeStorage, Description: "Full blob access, including setting POSIX ACLs"},
	{Name: "Storage File Data SMB Share Reader", Kind: RoleData, Scopes: scopeFiles, Description: "Read files in SMB shares"},
	{Name: "Storage File Data SMB Share Contributor", Kind: RoleData, Scopes: scopeFiles, Description: "Read, write and delete files in SMB shares"},
	{Name: "Storage File Data SMB Share Elevated Contributor", Kind: RoleData, Scopes: scopeFiles, Description: "As Contributor, and change file permissions"},
	{Name: "Key Vault Secrets User", Kind: RoleData, Scopes: scopeVault, Description: "Read secrets"},
	{Name: "Key Vault Secrets Officer", Kind: RoleData, Scopes: scopeVault, Description: "Create, change and delete secrets"},
	{Name: "Key Vault Crypto User", Kind: RoleData, Scopes: scopeVault, Description: "Encrypt, decrypt, sign and verify with keys"},
	{Name: "Key Vault Crypto Officer", Kind: RoleData, Scopes: scopeVault, Description: "Manage keys"},
	{Name: "Key Vault Certificate User", Kind: RoleData, Scopes: scopeVault, Description: "Read certificates, including their private keys"},
	{Name: "Key Vault Certificates Officer", Kind: RoleData, Scopes: scopeVault, Description: "Manage certificates"},
	{Name: "Key Vault Reader", Kind: RoleControl, Scopes: scopeVault, Description: "See vaults and the names of what's in them, not the values"},
	{Name: "Key Vault Administrator", Kind: RolePrivileged, Scopes: scopeVault, Description: "Everything in the vault: secrets, keys, certificates"},
	{Name: "Virtual Machine User Login", Kind: RoleData, Scopes: scopeVMs, Description: "Sign in to VMs as a regular user (Entra ID sign-in)"},
	{Name: "Virtual Machine Administrator Login", Kind: RoleData, Scopes: scopeVMs, Description: "Sign in to VMs as an administrator (Entra ID sign-in)"},
	{Name: "Reader", Kind: RoleControl, Scopes: scopeAll, Description: "See everything, change nothing"},
	{Name: "Storage Account Contributor", Kind: RoleControl, Scopes: scopeStorage, Description: "Manage storage accounts, including their keys"},
	{Name: "Virtual Machine Contributor", Kind: RoleControl, Scopes: scopeVMs, Description: "Manage VMs, not their network or sign-in"},
	{Name: "Network Contributor", Kind: RoleControl, Scopes: []ResourceType{TypeResourceGroup, TypeVPC}, Description: "Manage networks"},
	{Name: "Managed Identity Operator", Kind: RoleControl, Scopes: []ResourceType{TypeResourceGroup, TypeManagedIdentity}, Description: "Assign a managed identity to resources"},
	{Name: "Contributor", Kind: RolePrivileged, Scopes: scopeAll, Description: "Change anything, but not who has access"},
	{Name: "Owner", Kind: RolePrivileged, Scopes: scopeAll, Description: "Change anything, including who has access"},
	{Name: "User Access Administrator", Kind: RolePrivileged, Scopes: scopeAll, Description: "Decide who has access"},
}

// TypeLabel is a type's name as the editor shows it ("Storage account").
func TypeLabel(t ResourceType) string {
	for _, ti := range types {
		if ti.Type == t {
			return ti.Label
		}
	}
	return string(t)
}

// RoleByName finds a built-in role.
func RoleByName(name string) (Role, bool) {
	for _, r := range Roles {
		if r.Name == name {
			return r, true
		}
	}
	return Role{}, false
}

// principalTypes can hold a role: managed identities, and the types with a
// system-assigned identity.
var principalTypes = append([]ResourceType{TypeManagedIdentity, TypeEntraPrincipal}, identityUsers...)

// grantScopes are the types a role can be granted on.
var grantScopes = scopeAll

// Grant is one role assignment.
type Grant struct {
	Principal string `json:"principal"` // resource id
	Scope     string `json:"scope"`     // resource id
	Role      string `json:"role"`      // the role's name, built-in or custom
	// RoleDef is the custom role's resource id; empty for a built-in role.
	RoleDef string `json:"role_definition,omitempty"`
	// Edge is the has_role edge that holds it; empty for a derived grant.
	Edge string `json:"edge,omitempty"`
	// From is the reads_from or writes_to edge a derived grant comes from.
	From string `json:"from,omitempty"`
}

// EdgeRole is the built-in role a has_role edge grants ("" for a custom role).
func EdgeRole(e Edge) string {
	s, _ := e.Properties["role"].(string)
	return s
}

// EdgeRoleDef is the custom role (a role_definition resource id) a has_role
// edge grants, or "".
func EdgeRoleDef(e Edge) string {
	s, _ := e.Properties["role_definition"].(string)
	return s
}

// ResourceGroupOf is the id of the resource group a resource deploys into
// (itself for a resource group); "" when it has none.
func ResourceGroupOf(d *Diagram, id string) string {
	return GroupIn(id, func(id string) (Resource, bool) {
		for _, r := range d.Resources {
			if r.ID == id {
				return r, true
			}
		}
		return Resource{}, false
	})
}

// GroupIn is ResourceGroupOf for a caller with its own lookup by id: the group
// a resource names, else its container's, and so on up. A subnet is always in
// its network's group, whatever it says: Azure has no other way.
func GroupIn(id string, find func(string) (Resource, bool)) string {
	for seen := 0; id != "" && seen < 64; seen++ {
		r, ok := find(id)
		if !ok {
			return ""
		}
		if r.Type == TypeResourceGroup {
			return r.ID
		}
		if r.ResourceGroup != "" && r.Type != TypeSubnet {
			return r.ResourceGroup
		}
		next := r.ContainerID
		if next == "" { // nested by an edge only, as in the oldest files: see the compiler
			return ""
		}
		id = next
	}
	return ""
}

// HasGroup says whether a type deploys into a resource group it can choose:
// everything except groups themselves, subnets (in their network's), an
// existing network (someone else's) and Entra principals (in the directory).
func HasGroup(t ResourceType) bool {
	switch t {
	case TypeResourceGroup, TypeSubnet, TypeExistingVNet, TypeEntraPrincipal:
		return false
	}
	return true
}

// CanGrantOn says whether a custom role can be granted on a scope: anywhere
// for a subscription-wide role, otherwise inside the role's resource group.
func CanGrantOn(d *Diagram, role Resource, scope string) bool {
	if role.Properties.RoleAssignableAt == RoleAssignableSubscription {
		return true
	}
	rg := ResourceGroupOf(d, role.ID)
	return rg != "" && ResourceGroupOf(d, scope) == rg
}

// HasSystemIdentity says whether r has a system-assigned identity.
func HasSystemIdentity(r Resource) bool { return r.Properties.IdentityType == VMIdentitySystemAssigned }

// ReadRole is the role "reads from" grants on a target, or "" when the target
// is reached over the network, not with a role (NFS shares, Lustre).
func ReadRole(target Resource) string {
	switch target.Type {
	case TypeObjectStorage:
		return "Storage Blob Data Reader"
	case TypeFileShare:
		if target.Properties.FileShareProtocol != FileShareProtocolNFS {
			return "Storage File Data SMB Share Reader"
		}
	case TypeKeyVault:
		return "Key Vault Secrets User"
	}
	return ""
}

// WriteRole is the role "writes to" grants on a target: the data role that
// reads and writes, or "" when the target is reached over the network only.
func WriteRole(target Resource) string {
	switch target.Type {
	case TypeObjectStorage:
		return "Storage Blob Data Contributor"
	case TypeFileShare:
		if target.Properties.FileShareProtocol != FileShareProtocolNFS {
			return "Storage File Data SMB Share Contributor"
		}
	case TypeKeyVault:
		return "Key Vault Secrets Officer"
	}
	return ""
}

// ReadPrincipals are who a "reads from" grant goes to for a reader: its own
// system-assigned identity if it has one, otherwise each managed identity it
// uses. None means it has no identity, so the read can't be granted.
func ReadPrincipals(d *Diagram, reader Resource) []string {
	if HasSystemIdentity(reader) {
		return []string{reader.ID}
	}
	var out []string
	for _, e := range d.Edges {
		if e.Source == reader.ID && e.Relationship == RelUsesIdentity {
			out = append(out, e.Target)
		}
	}
	return out
}

// Grants lists every role assignment in the diagram: the has_role edges, then
// the ones "writes to" and "reads from" connections derive (skipping any
// already granted). A reader that also writes to the same target gets only
// the writing role, which includes reading.
func Grants(d *Diagram) []Grant {
	byID := map[string]Resource{}
	for _, r := range d.Resources {
		byID[r.ID] = r
	}
	var out []Grant
	seen := map[[3]string]bool{}
	add := func(g Grant) {
		k := [3]string{g.Principal, g.Scope, g.Role}
		if !seen[k] {
			seen[k] = true
			out = append(out, g)
		}
	}
	for _, e := range d.Edges {
		if e.Relationship != RelHasRole {
			continue
		}
		if def := EdgeRoleDef(e); def != "" {
			add(Grant{Principal: e.Source, Scope: e.Target, Role: byID[def].Name, RoleDef: def, Edge: e.ID})
		} else {
			add(Grant{Principal: e.Source, Scope: e.Target, Role: EdgeRole(e), Edge: e.ID})
		}
	}
	writes := map[[2]string]bool{}
	for _, e := range d.Edges {
		if e.Relationship == RelWritesTo {
			writes[[2]string{e.Source, e.Target}] = true
		}
	}
	for _, rel := range []Relationship{RelWritesTo, RelReadsFrom} {
		for _, e := range d.Edges {
			client, ok1 := byID[e.Source]
			target, ok2 := byID[e.Target]
			if e.Relationship != rel || !ok1 || !ok2 {
				continue
			}
			role := WriteRole(target)
			if rel == RelReadsFrom {
				if writes[[2]string{e.Source, e.Target}] {
					continue // the writing role covers it
				}
				role = ReadRole(target)
			}
			if role == "" {
				continue
			}
			for _, p := range ReadPrincipals(d, client) {
				add(Grant{Principal: p, Scope: target.ID, Role: role, From: e.ID})
			}
		}
	}
	return out
}

// KeyVaultEndpoint is the service endpoint a subnet needs to reach a vault
// that only lets in selected networks.
const KeyVaultEndpoint = "Microsoft.KeyVault"

// VaultClientSubnets are the subnets of the VMs and scale sets that use a key
// vault: ones that read from it, write to it, or hold a role on it. With "selected
// networks" these are the subnets the vault lets in. In diagram order.
func VaultClientSubnets(d *Diagram, vault string) []Resource {
	byID := map[string]Resource{}
	for _, r := range d.Resources {
		byID[r.ID] = r
	}
	var out []Resource
	seen := map[string]bool{}
	for _, e := range d.Edges {
		if e.Target != vault || (e.Relationship != RelReadsFrom && e.Relationship != RelWritesTo && e.Relationship != RelHasRole) {
			continue
		}
		client, ok := byID[e.Source]
		if !ok || (client.Type != TypeVirtualMachine && client.Type != TypeScaleSet) {
			continue
		}
		subnet, ok := byID[client.ContainerID]
		if ok && subnet.Type == TypeSubnet && !seen[subnet.ID] {
			seen[subnet.ID] = true
			out = append(out, subnet)
		}
	}
	return out
}

// HasEndpoint says whether a subnet has a service endpoint.
func HasEndpoint(subnet Resource, endpoint string) bool {
	for _, s := range subnet.Properties.ServiceEndpoints {
		if s == endpoint {
			return true
		}
	}
	return false
}

// Roles that let people sign in to a VM with Microsoft Entra ID.
const (
	RoleVMUserLogin  = "Virtual Machine User Login"
	RoleVMAdminLogin = "Virtual Machine Administrator Login"
)

// EntraSignInNames are the domain names a VM must reach over HTTPS for
// Microsoft Entra ID sign-in: the extension's package source (Linux) or
// device registration (Windows), Entra's sign-in endpoints, and the service
// that issues the short-lived credentials. The instance metadata service
// (169.254.169.254) is reached inside Azure, never through a firewall.
func EntraSignInNames(r Resource) []string {
	if IsWindowsOS(r.Properties.OS) {
		return []string{"enterpriseregistration.windows.net", "login.microsoftonline.com",
			"device.login.microsoftonline.com", "pas.windows.net"}
	}
	return []string{"packages.microsoft.com", "login.microsoftonline.com", "pas.windows.net"}
}
