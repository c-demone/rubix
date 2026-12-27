package spend

import (
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
)

// armID is the part of an Azure resource ID needed to find its box.
type armID struct{ group, kind, name string }

func (a armID) label() string {
	if a.name == "" {
		return "Not tied to a resource"
	}
	return a.name
}

// parseARM reads /subscriptions/…/resourceGroups/<group>/providers/<kind>/<name>.
// Everything is lower-cased except the name: Cost Management changes the case
// of IDs as it likes.
func parseARM(id string) armID {
	var a armID
	parts := strings.Split(strings.Trim(id, "/"), "/")
	for i := 0; i+1 < len(parts); i++ {
		switch strings.ToLower(parts[i]) {
		case "resourcegroups":
			a.group = strings.ToLower(parts[i+1])
		case "providers":
			if i+3 < len(parts) {
				a.kind = strings.ToLower(parts[i+1] + "/" + parts[i+2])
				a.name = parts[i+3]
			}
		}
	}
	return a
}

// kinds are the Azure types a box is billed as.
var kinds = map[ir.ResourceType]string{
	ir.TypeVirtualMachine:  "microsoft.compute/virtualmachines",
	ir.TypeScaleSet:        "microsoft.compute/virtualmachinescalesets",
	ir.TypeBlockStorage:    "microsoft.compute/disks",
	ir.TypeObjectStorage:   "microsoft.storage/storageaccounts",
	ir.TypeFileShare:       "microsoft.storage/storageaccounts",
	ir.TypeLustre:          "microsoft.storagecache/amlfilesystems",
	ir.TypeKeyVault:        "microsoft.keyvault/vaults",
	ir.TypeLogAnalytics:    "microsoft.operationalinsights/workspaces",
	ir.TypeLoadBalancer:    "microsoft.network/loadbalancers",
	ir.TypeNATGateway:      "microsoft.network/natgateways",
	ir.TypeFirewall:        "microsoft.network/azurefirewalls",
	ir.TypeBastion:         "microsoft.network/bastionhosts",
	ir.TypePrivateEndpoint: "microsoft.network/privateendpoints",
	ir.TypePrivateDNSZone:  "microsoft.network/privatednszones",
	ir.TypeVPC:             "microsoft.network/virtualnetworks",
}

// azureName is the name a box is billed under. Storage accounts allow fewer
// characters, and a file share is billed as the account made for it.
func azureName(r ir.Resource) string {
	switch r.Type {
	case ir.TypeObjectStorage:
		return azure.StorageAccountName(r.Name)
	case ir.TypeFileShare:
		return azure.StorageAccountName(r.Name + "sa")
	}
	return r.Name
}

type box struct{ id, name, kind string }

// matcher finds the box a charge belongs to, by resource group and name.
type matcher map[string][]box

func newMatcher(d *ir.Diagram) matcher {
	m := matcher{}
	byID := map[string]ir.Resource{}
	for _, r := range d.Resources {
		byID[r.ID] = r
	}
	for _, r := range d.Resources {
		kind, billed := kinds[r.Type]
		if !billed {
			continue
		}
		name := azureName(r)
		g := groupOf(r, byID)
		m[g] = append(m[g], box{id: r.ID, name: strings.ToLower(name), kind: kind})
	}
	for _, l := range m { // longest first, so vm-web-2's disk isn't given to vm-web
		sort.SliceStable(l, func(i, j int) bool { return len(l[i].name) > len(l[j].name) })
	}
	return m
}

// groupOf is the name of the resource group a resource sits in, however deep.
func groupOf(r ir.Resource, byID map[string]ir.Resource) string {
	for i := 0; i < 10; i++ { // containers nest a few levels; never loop on a bad file
		up, ok := byID[r.ContainerID]
		if !ok {
			return ""
		}
		if up.Type == ir.TypeResourceGroup {
			return strings.ToLower(up.Name)
		}
		r = up
	}
	return ""
}

// match returns the ID of the box a charge belongs to, or "". Things Rubix or
// Azure create for a box carry its name and a suffix: vm-login-pip,
// vm-login-nic, vm-login_OsDisk_1_ab12.
func (m matcher) match(a armID) string {
	name := strings.ToLower(a.name)
	if name == "" {
		return ""
	}
	l := m[a.group]
	for _, b := range l {
		if b.name == name && b.kind == a.kind {
			return b.id
		}
	}
	switch a.kind {
	case "microsoft.compute/disks", "microsoft.network/publicipaddresses", "microsoft.network/networkinterfaces", "microsoft.network/firewallpolicies":
		for _, b := range l {
			if b.kind == "microsoft.network/virtualnetworks" {
				continue
			}
			if rest, ok := strings.CutPrefix(name, b.name); ok && rest != "" && (rest[0] == '-' || rest[0] == '_') {
				return b.id
			}
		}
	}
	return ""
}

// resourceGroups are the names of the groups the diagram makes.
func resourceGroups(d *ir.Diagram) []string {
	var out []string
	if d == nil {
		return nil
	}
	for _, r := range d.Resources {
		if r.Type == ir.TypeResourceGroup && r.Name != "" {
			out = append(out, r.Name)
		}
	}
	sort.Strings(out)
	return out
}
