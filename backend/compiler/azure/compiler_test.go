package azure

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	base "github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
)

var update = flag.Bool("update", false, "rewrite golden files")

func res(id string, t ir.ResourceType, name, container string, p ir.Properties) ir.Resource {
	return ir.Resource{ID: id, Type: t, Name: name, Provider: ir.ProviderAzure, ContainerID: container, Properties: p}
}

func edge(id, src, dst string, r ir.Relationship) ir.Edge {
	return ir.Edge{ID: id, Source: src, Target: dst, Relationship: r}
}

// fullDiagram exercises every resource type and every relationship.
func fullDiagram() *ir.Diagram {
	d := &ir.Diagram{
		Version: ir.Version,
		Metadata: ir.Metadata{ID: "d1", Name: "hpc-dev", Provider: ir.ProviderAzure, Region: "canadacentral",
			Budget: &ir.Budget{Monthly: 750, Currency: "CAD", Emails: []string{"ops@example.com"}, Forecast: true}},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-hpc-dev", "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "vnet-hub", "rg", ir.Properties{CIDRBlock: "10.0.0.0/16", AdditionalCIDRs: []string{"10.1.0.0/16"}}),
			res("snet", ir.TypeSubnet, "snet-compute", "vnet", ir.Properties{CIDRBlock: "10.0.1.0/24", ServiceEndpoints: []string{"Microsoft.KeyVault"}}),
			res("nsg", ir.TypeSecurityGroup, "nsg-compute", "rg", ir.Properties{SecurityGroupDescription: "compute subnet rules",
				IngressRules: []ir.SecurityRule{{Name: "ssh", Protocol: "tcp", ToPort: 22, CIDR: "10.0.0.0/8"}}}),
			res("nat", ir.TypeNATGateway, "nat-hub", "rg", ir.Properties{IdleTimeoutMinutes: 10}),
			res("lb", ir.TypeLoadBalancer, "lb-front", "snet", ir.Properties{LBType: ir.LBTypeApplication, Port: 80}),
			res("rt", ir.TypeRouteTable, "rt-compute", "rg", ir.Properties{Routes: []ir.RouteEntry{
				{Name: "to-firewall", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.0.1.4"},
				{Name: "drop-onprem", AddressPrefix: "192.168.0.0/16", NextHopType: ir.NextHopNone},
				{Name: "to-azfw", AddressPrefix: "10.50.0.0/16", NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "afw"},
			}}),
			res("afwsnet", ir.TypeSubnet, "AzureFirewallSubnet", "vnet", ir.Properties{CIDRBlock: "10.0.2.0/26"}),
			res("afw", ir.TypeFirewall, "afw-hub", "afwsnet", ir.Properties{FirewallTier: "standard", FirewallRules: []ir.FirewallRule{
				{Name: "ssh-in", Kind: ir.FirewallRuleDNAT, Protocol: "tcp", Source: "203.0.113.0/24", Ports: "2222",
					TranslatedAddress: "10.0.1.4", TranslatedPort: 22},
				{Name: "dns", Kind: ir.FirewallRuleNetwork, Protocol: "udp", Source: "10.0.0.0/16", Destination: "*", Ports: "53"},
				{Name: "updates", Kind: ir.FirewallRuleApplication, Protocol: "https", Source: "10.0.0.0/16",
					FQDNs: []string{"*.ubuntu.com", "packages.microsoft.com"}},
			}}),
			res("bassnet", ir.TypeSubnet, ir.BastionSubnetName, "vnet", ir.Properties{CIDRBlock: "10.0.3.0/26"}),
			res("bas", ir.TypeBastion, "bas-hub", "bassnet", ir.Properties{BastionSKU: ir.BastionStandard, BastionTunneling: true}),
			res("vm", ir.TypeVirtualMachine, "vm-login", "snet", ir.Properties{Size: ir.VMSizeSmall, OS: "ubuntu-22.04", SSHKey: testSSHKey,
				PrivateIP: "10.0.1.4", IPForwarding: true, IdentityType: ir.VMIdentitySystemAssigned, EntraLogin: true}),
			res("vmss", ir.TypeScaleSet, "vmss-compute", "snet", ir.Properties{Size: ir.VMSizeLarge, OS: "ubuntu-22.04", SSHKey: testSSHKey,
				Instances: 4, Spot: true, SpotMaxPrice: 0.25, AcceleratedNetworking: true}),
			// An existing Entra group, granted roles by its object ID.
			res("admins", ir.TypeEntraPrincipal, "HPC admins (ops)", "", ir.Properties{EntraKind: ir.EntraGroup, EntraObjectID: "0F9C3C4E-7D1A-4C55-9B0E-2A7D6C1E8F30"}),
			// Windows: Terraform generates the admin password and keeps it in kv-hpc-dev.
			res("win", ir.TypeVirtualMachine, "vm-win-tools", "snet", ir.Properties{Size: ir.VMSizeSmall, OS: "windows-2022", CredentialVault: "kv",
				IdentityType: ir.VMIdentitySystemAssigned, EntraLogin: true}),
			res("amlfs", ir.TypeLustre, "amlfs-scratch", "snet", ir.Properties{LustreThroughput: "250", LustreCapacityTiB: 16, AvailabilityZone: "2"}),
			res("disk", ir.TypeBlockStorage, "disk-scratch", "rg", ir.Properties{SizeGB: 512, DiskType: ir.DiskTypePremium}),
			res("st", ir.TypeObjectStorage, "stdatalake", "rg", ir.Properties{StorageNetwork: "private"}),
			res("pe", ir.TypePrivateEndpoint, "pe-stdatalake-blob", "snet", ir.Properties{PESubresource: "blob"}),
			res("zone", ir.TypePrivateDNSZone, ir.PrivateDNSZones["blob"], "rg", ir.Properties{}),
			res("fs", ir.TypeFileShare, "share-home", "rg", ir.Properties{FileShareSizeGB: 100, FileShareProtocol: ir.FileShareProtocolSMB}),
			res("id", ir.TypeManagedIdentity, "id-hpc-compute", "rg", ir.Properties{}),
			res("log", ir.TypeLogAnalytics, "log-hpc-dev", "rg", ir.Properties{LogRetentionDays: 60}),
			res("kv", ir.TypeKeyVault, "kv-hpc-dev", "rg", ir.Properties{KeyVaultNetwork: "selected", KeyVaultAllowedIPs: []string{"203.0.113.0/24"}}),
			res("role", ir.TypeRoleDefinition, "HPC job runner", "rg", ir.Properties{SecurityGroupDescription: "Start and stop compute nodes",
				RoleActions:    []string{"Microsoft.Compute/virtualMachineScaleSets/read", "Microsoft.Compute/virtualMachineScaleSets/start/action"},
				RoleNotActions: []string{"Microsoft.Compute/virtualMachineScaleSets/delete"}}),
		},
		Edges: []ir.Edge{
			edge("e1", "vnet", "rg", ir.RelBelongsTo), edge("e2", "snet", "vnet", ir.RelBelongsTo),
			edge("e3", "nsg", "rg", ir.RelBelongsTo), edge("e4", "disk", "rg", ir.RelBelongsTo),
			edge("e5", "st", "rg", ir.RelBelongsTo), edge("e6", "fs", "rg", ir.RelBelongsTo),
			edge("e7", "vm", "snet", ir.RelDeployedIn), edge("e8", "lb", "snet", ir.RelDeployedIn),
			edge("e9", "vm", "nsg", ir.RelProtectedBy), edge("e10", "lb", "vm", ir.RelRoutesTo),
			edge("e11", "vm", "disk", ir.RelMounts), edge("e12", "snet", "nsg", ir.RelProtectedBy),
			edge("e13", "nat", "rg", ir.RelBelongsTo), edge("e14", "snet", "nat", ir.RelEgressVia),
			edge("e15", "rt", "rg", ir.RelBelongsTo), edge("e16", "snet", "rt", ir.RelRoutedBy),
			edge("e17", "vmss", "nsg", ir.RelProtectedBy), edge("e18", "lb", "vmss", ir.RelRoutesTo),
			edge("e19", "vmss", "amlfs", ir.RelReadsFrom),
			edge("e20", "id", "rg", ir.RelBelongsTo),
			edge("e21", "vm", "id", ir.RelUsesIdentity), edge("e22", "vmss", "id", ir.RelUsesIdentity),
			edge("e23", "vm", "st", ir.RelReadsFrom),   // vm-login's system identity gets Blob Data Reader
			edge("e35", "amlfs", "st", ir.RelUsesBlob), // Lustre imports from and exports to stdatalake
			edge("e40", "pe", "st", ir.RelPrivateLinkTo),
			edge("e41", "pe", "zone", ir.RelRegistersIn),
			edge("e42", "zone", "vnet", ir.RelLinkedTo),
			edge("e34", "vm", "kv", ir.RelWritesTo), // vm-login's system identity gets Key Vault Secrets Officer
			{ID: "e24", Source: "id", Target: "st", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Storage Blob Data Contributor"}},
			{ID: "e25", Source: "id", Target: "fs", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Storage File Data SMB Share Reader"}},
			edge("e26", "role", "rg", ir.RelBelongsTo),
			edge("e28", "kv", "rg", ir.RelBelongsTo),
			edge("e29", "vmss", "kv", ir.RelReadsFrom), // id-hpc-compute gets Key Vault Secrets User
			edge("e30", "win", "snet", ir.RelDeployedIn),
			{ID: "e31", Source: "admins", Target: "vmss", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Virtual Machine Contributor"}},
			{ID: "e32", Source: "admins", Target: "vmss", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role_definition": "role"}},
			// Entra sign-in: the admin group signs in to the Windows VM as an administrator.
			{ID: "e33", Source: "admins", Target: "win", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Virtual Machine Administrator Login"}},
			{ID: "e27", Source: "vm", Target: "vmss", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role_definition": "role"}},
		},
	}
	// A Spot pool needs a size that can run as Spot (not B-series).
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].ProviderOverride = map[string]any{"size": "Standard_D4s_v5"}
		}
	}
	return d
}

func compile(t *testing.T, d *ir.Diagram) *base.Result {
	t.Helper()
	r, err := Compiler{}.Compile(d)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return r
}

func TestRegisteredWithFactory(t *testing.T) {
	c, err := base.New(ir.ProviderAzure)
	if err != nil || c == nil {
		t.Fatalf("azure compiler not registered: %v", err)
	}
	if _, err := base.New(ir.ProviderAWS); err == nil {
		t.Fatal("aws should report not implemented")
	}
}

func TestGoldenMainTF(t *testing.T) {
	files := compile(t, fullDiagram()).Files
	for file, path := range map[string]string{"main.tf": "testdata/full.main.tf", "providers.tf": "testdata/full.providers.tf"} {
		golden(t, files[file], path)
	}
}

func golden(t *testing.T, got, path string) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden file (run: go test ./compiler/azure -update): %v", err)
	}
	if got != string(want) {
		t.Fatalf("generated HCL differs from %s; review the diff and run with -update if intended", path)
	}
}

func TestEveryReferenceResolves(t *testing.T) {
	// A reference like azurerm_subnet.x.id must point at a resource block that
	// exists. This catches the whole class of "references its own name" bugs.
	hcl := compile(t, fullDiagram()).Files["main.tf"]
	declared := map[string]bool{}
	for _, m := range regexp.MustCompile(`resource "(azurerm_\w+)" "(\w+)"`).FindAllStringSubmatch(hcl, -1) {
		declared[m[1]+"."+m[2]] = true
	}
	for _, m := range regexp.MustCompile(`\b(azurerm_\w+)\.(\w+)\.(?:id|name)\b`).FindAllStringSubmatch(hcl, -1) {
		if !declared[m[1]+"."+m[2]] {
			t.Errorf("reference to undeclared resource %s.%s", m[1], m[2])
		}
	}
}

func TestResourceGroupIsRealNotOwnName(t *testing.T) {
	hcl := compile(t, fullDiagram()).Files["main.tf"]
	if strings.Contains(hcl, "azurerm_resource_group.nsg_compute") || strings.Contains(hcl, "azurerm_resource_group.stdatalake") {
		t.Fatal("NSG/storage reference a resource group named after themselves")
	}
	if !strings.Contains(hcl, "azurerm_resource_group.rg_hpc_dev.name") {
		t.Fatal("expected references to the real resource group")
	}
}

func TestVNetAddressSpaceEmittedOnce(t *testing.T) {
	hcl := compile(t, fullDiagram()).Files["main.tf"]
	if n := strings.Count(hcl, "address_space"); n != 1 {
		t.Fatalf("address_space appears %d times, want exactly 1", n)
	}
	if !strings.Contains(hcl, `address_space       = ["10.0.0.0/16", "10.1.0.0/16"]`) {
		t.Fatal("additional CIDRs not merged into one address_space")
	}
}

func TestNoCredentialsInOutput(t *testing.T) {
	r := compile(t, fullDiagram())
	all := r.Files["main.tf"] + r.Files["providers.tf"]
	// A key vault names its tenant by reference to the signed-in session, not a value.
	all = strings.ReplaceAll(all, "tenant_id                     = data.azurerm_client_config.current.tenant_id", "")
	// Lustre Blob integration looks up Microsoft's HPC Cache service by its public app ID.
	all = strings.ReplaceAll(all, `client_id = "4392ab71-2ce2-4b0d-8770-b352745c73f5"`, "")
	for _, bad := range []string{"client_secret", "client_id", "tenant_id", "subscription_id", "ARM_"} {
		if strings.Contains(all, bad) {
			t.Errorf("generated Terraform mentions %q", bad)
		}
	}
}

func TestIndexMapsAddressesToDiagramIDs(t *testing.T) {
	idx := compile(t, fullDiagram()).Index
	for addr, id := range map[string]string{
		"azurerm_resource_group.rg_hpc_dev":                        "rg",
		"azurerm_storage_container.amlfs_scratch_blob":             "amlfs",
		"time_sleep.stdatalake_hpc_cache_role":                     "amlfs",
		"azurerm_role_assignment.stdatalake_hpc_cache_contributor": "amlfs",
		"azurerm_linux_virtual_machine.vm_login":                   "vm",
		"azurerm_network_interface.vm_login_nic":                   "vm",
		"azurerm_lb_rule.lb_front_rule":                            "lb",
		"azurerm_storage_share.share_home":                         "fs",
		"azurerm_managed_disk.disk_scratch":                        "disk",
		"azurerm_network_security_group.nsg_compute":               "nsg",
	} {
		if idx[addr] != id {
			t.Errorf("index[%s] = %q, want %q", addr, idx[addr], id)
		}
	}
}

func TestInvalidDiagramIsRejected(t *testing.T) {
	d := fullDiagram()
	d.Resources[1].Properties.CIDRBlock = "10.0.0.5/16"
	if _, err := (Compiler{}).Compile(d); err == nil {
		t.Fatal("host-bit CIDR compiled")
	}
}

func TestPublicIPOnlyWhenRequested(t *testing.T) {
	d := fullDiagram()
	hcl := compile(t, d).Files["main.tf"]
	if strings.Contains(hcl, `azurerm_public_ip" "vm_login_pip"`) {
		t.Fatal("VM got a public IP it did not ask for")
	}
}

func TestProtectedByAttachesNSGToNIC(t *testing.T) {
	hcl := compile(t, fullDiagram()).Files["main.tf"]
	if !strings.Contains(hcl, `azurerm_network_interface_security_group_association" "vm_login_nsg_compute"`) {
		t.Fatal("protected_by edge produced no NSG association")
	}
}

// testSSHKey is a throwaway RSA public key (private half discarded) so that
// terraform validate accepts the golden output.
const testSSHKey = "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQCX2bLRYPxka8KaqIq5bq/jcZX+pfN3IzMcuNCxaCGnpLrp6LxYOBvBkVnjg4hnWmUb0CxFvVK55c25z+L+5eBdgRVJMQF2vQHE4Wq2Vl1/l1Ays5EYQV5a7xmJM51izfA+day1wTDRJhJdLJiPGjwrOJaAAvH+8fsL0uwvkSYVtTiqISXWlpyfjHFQVT6ZXfByrwMCoQ/wv6yjFS1JOC0iZXhrTBudvpKr0tEjZclq9vKFgUAHEb/qreURiza6f5ypQ7n+CjOaymqFa0g1xFyAiNkymvMBkI4q4vLlvJFw0ji5SRzLGiqeF+N+6WuKzztvHFtosgilaERBCza9gHyj rubix-ci-test"

func TestSSHKeyTextIsInlined(t *testing.T) {
	res := compile(t, fullDiagram())
	if !strings.Contains(res.Files["main.tf"], "public_key = \""+testSSHKey+"\"") {
		t.Fatal("public key text should be written inline")
	}
	if strings.Contains(res.Files["main.tf"], "file(") {
		t.Fatal("ssh_key must not be wrapped in file()")
	}
	if _, ok := res.Files["variables.tf"]; ok {
		t.Fatal("no variables.tf expected when every key is inline")
	}
}

func TestSSHKeyPlaceholderUsesVariable(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].Type == ir.TypeVirtualMachine {
			d.Resources[i].Properties.SSHKey = "REPLACE_WITH_YOUR_SSH_PUBLIC_KEY"
		}
	}
	res := compile(t, d)
	if !strings.Contains(res.Files["main.tf"], "public_key = var.admin_ssh_public_key") {
		t.Fatal("placeholder key should defer to var.admin_ssh_public_key")
	}
	if !strings.Contains(res.Files["variables.tf"], `variable "admin_ssh_public_key"`) {
		t.Fatal("variables.tf should declare admin_ssh_public_key")
	}
}

func TestNSGPortRange(t *testing.T) {
	cases := map[[2]int]string{{0, 22}: `"22"`, {22, 22}: `"22"`, {8000, 8100}: `"8000-8100"`, {0, 0}: `"*"`}
	for ports, want := range cases {
		d := fullDiagram()
		for i := range d.Resources {
			if d.Resources[i].ID == "nsg" {
				d.Resources[i].Properties.IngressRules = []ir.SecurityRule{{Name: "r", Protocol: "tcp", FromPort: ports[0], ToPort: ports[1], CIDR: "10.0.0.0/8"}}
			}
		}
		if !strings.Contains(compile(t, d).Files["main.tf"], "destination_port_range     = "+want) {
			t.Errorf("ports %v: want destination_port_range %s", ports, want)
		}
	}
}

// A loop must stop the compile with a readable error. Before the resource
// graph, a VNet that belonged to itself sent the resource group lookup round
// forever and crashed rubixd with a stack overflow.
func TestCompileRejectsDependencyLoop(t *testing.T) {
	self := fullDiagram()
	self.Edges[0] = edge("e1", "vnet", "vnet", ir.RelBelongsTo)
	if _, err := (Compiler{}).Compile(self); err == nil || err.Error() != "dependency loop: vnet-hub belongs to vnet-hub" {
		t.Fatalf("self loop: %v", err)
	}

	d := fullDiagram()
	d.Resources[0].ContainerID = "vnet" // rg inside vnet, vnet inside rg
	_, err := Compiler{}.Compile(d)
	if err == nil || err.Error() != "dependency loop: rg-hpc-dev is inside vnet-hub, which is inside rg-hpc-dev" {
		t.Fatalf("got %v", err)
	}
	issues := Compiler{}.Check(d)
	if len(issues) != 2 || issues[0].Resource != "rg" || issues[1].Resource != "vnet" {
		t.Fatalf("check: %+v", issues)
	}
	if issues := (Compiler{}).Check(fullDiagram()); len(issues) != 0 {
		t.Fatalf("valid diagram: %+v", issues)
	}
}

// Every resource type the IR knows has an emitter, so none is dropped from
// main.tf or reported as unsupported.
func TestEveryTypeRegistered(t *testing.T) {
	for _, ti := range ir.EditorSchema().Types {
		if _, ok := emitters[ti.Type]; !ok {
			t.Errorf("%s has no emitter", ti.Type)
		}
	}
}

// Network settings Azure would reject stop the compile and show up in Check,
// on the field to fix.
func TestCompileRejectsNetworkProblems(t *testing.T) {
	d := fullDiagram()
	d.Resources[2].Properties.CIDRBlock = "10.2.0.0/24" // snet-compute outside vnet-hub (10.0.0.0/16, 10.1.0.0/16)
	for i := range d.Resources {                        // vm-login's fixed IP would be outside the moved subnet too
		if d.Resources[i].ID == "vm" {
			d.Resources[i].Properties.PrivateIP = ""
		}
	}
	if _, err := (Compiler{}).Compile(d); err == nil || !strings.Contains(err.Error(), "isn't inside vnet-hub's address space") {
		t.Fatalf("compile: %v", err)
	}
	issues := Compiler{}.Check(d)
	if len(issues) != 1 || issues[0].Resource != "snet" || issues[0].Field != "properties.cidr_block" {
		t.Fatalf("check: %+v", issues)
	}
}

// hubSpoke: a hub peered with two spokes, and the spokes peered with each
// other, so the peerings form a ring.
func hubSpoke() *ir.Diagram {
	return &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d2", Name: "hub-spoke", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-net", "", ir.Properties{}),
			res("rg2", ir.TypeResourceGroup, "rg-spoke", "", ir.Properties{}),
			res("hub", ir.TypeVPC, "vnet-hub", "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("a", ir.TypeVPC, "vnet-a", "rg", ir.Properties{CIDRBlock: "10.1.0.0/16"}),
			res("b", ir.TypeVPC, "vnet-b", "rg2", ir.Properties{CIDRBlock: "10.2.0.0/16"}),
		},
		Edges: []ir.Edge{
			edge("p1", "hub", "a", ir.RelPeeredWith),
			edge("p2", "b", "hub", ir.RelPeeredWith),
			edge("p3", "a", "b", ir.RelPeeredWith),
		},
	}
}

func TestPeeringsEmittedBothWays(t *testing.T) {
	r := compile(t, hubSpoke())
	hcl := r.Files["main.tf"]
	got := regexp.MustCompile(`resource "azurerm_virtual_network_peering" "(\w+)"`).FindAllStringSubmatch(hcl, -1)
	var names []string
	for _, m := range got {
		names = append(names, m[1])
	}
	want := "vnet_hub_to_vnet_a vnet_a_to_vnet_hub vnet_b_to_vnet_hub vnet_hub_to_vnet_b vnet_a_to_vnet_b vnet_b_to_vnet_a"
	if strings.Join(names, " ") != want {
		t.Fatalf("peerings %v, want %s", names, want)
	}
	// Each side lives in its own VNet's resource group.
	if !strings.Contains(hcl, `name                         = "peer-vnet-b-to-vnet-hub"
  resource_group_name          = azurerm_resource_group.rg_spoke.name
  virtual_network_name         = azurerm_virtual_network.vnet_b.name
  remote_virtual_network_id    = azurerm_virtual_network.vnet_hub.id`) {
		t.Errorf("vnet-b → hub peering:\n%s", hcl)
	}
	// Peerings come after both VNets.
	if strings.Index(hcl, `"azurerm_virtual_network_peering"`) < strings.LastIndex(hcl, `"azurerm_virtual_network"`) {
		t.Error("a peering is written before a VNet")
	}
	if r.Index["azurerm_virtual_network_peering.vnet_b_to_vnet_a"] != "b" || r.Index["azurerm_virtual_network_peering.vnet_a_to_vnet_b"] != "a" {
		t.Errorf("index: %v", r.Index)
	}
	declared := map[string]bool{}
	for _, m := range regexp.MustCompile(`resource "(azurerm_\w+)" "(\w+)"`).FindAllStringSubmatch(hcl, -1) {
		declared[m[1]+"."+m[2]] = true
	}
	for _, m := range regexp.MustCompile(`\b(azurerm_\w+)\.(\w+)\.(?:id|name)\b`).FindAllStringSubmatch(hcl, -1) {
		if !declared[m[1]+"."+m[2]] {
			t.Errorf("reference to undeclared resource %s.%s", m[1], m[2])
		}
	}
}

// A Basic firewall needs a management subnet and its own management IP;
// the policy alerts on threat intelligence (Basic can't deny).
func TestBasicFirewall(t *testing.T) {
	d := &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d3", Name: "fw", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-net", "", ir.Properties{}),
			res("hub", ir.TypeVPC, "vnet-hub", "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("fws", ir.TypeSubnet, ir.FirewallSubnetName, "hub", ir.Properties{CIDRBlock: "10.0.0.0/26"}),
			res("mgs", ir.TypeSubnet, ir.FirewallManagementSubnetName, "hub", ir.Properties{CIDRBlock: "10.0.0.64/26"}),
			res("fw", ir.TypeFirewall, "afw-hub", "fws", ir.Properties{FirewallTier: "basic"}),
		},
	}
	r := compile(t, d)
	hcl := r.Files["main.tf"]
	for _, want := range []string{
		`sku_tier            = "Basic"`,
		`threat_intelligence_mode = "Alert"`,
		`resource "azurerm_public_ip" "afw_hub_mgmt_pip"`,
		"management_ip_configuration {\n    name                 = \"management\"\n    subnet_id            = azurerm_subnet.azurefirewallmanagementsubnet.id",
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q in:\n%s", want, hcl)
		}
	}
	if strings.Contains(hcl, "azurerm_firewall_policy_rule_collection_group") {
		t.Error("no rules, so no rule collection group")
	}
	if r.Index["azurerm_public_ip.afw_hub_mgmt_pip"] != "fw" {
		t.Errorf("index: %v", r.Index)
	}
}

// A Developer Bastion has no subnet or public IP: it sits in the VNet and
// names it.
func TestDeveloperBastion(t *testing.T) {
	d := &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d4", Name: "bas", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-net", "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "vnet-dev", "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("bas", ir.TypeBastion, "bas-dev", "vnet", ir.Properties{BastionSKU: ir.BastionDeveloper}),
		},
	}
	r := compile(t, d)
	hcl := r.Files["main.tf"]
	for _, want := range []string{`sku                 = "Developer"`, `virtual_network_id  = azurerm_virtual_network.vnet_dev.id`} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q in:\n%s", want, hcl)
		}
	}
	if strings.Contains(hcl, "azurerm_public_ip") || strings.Contains(hcl, "ip_configuration") {
		t.Errorf("Developer Bastion has no public IP or subnet:\n%s", hcl)
	}
	if r.Index["azurerm_bastion_host.bas_dev"] != "bas" {
		t.Errorf("index: %v", r.Index)
	}
}

// An endpoint to a service outside the diagram names it by resource ID.
func TestPrivateEndpointOutside(t *testing.T) {
	id := "/subscriptions/0000/resourceGroups/rg-data/providers/Microsoft.KeyVault/vaults/kv-shared"
	d := &ir.Diagram{
		Version:  ir.Version,
		Metadata: ir.Metadata{ID: "d5", Name: "pe", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-app", "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "vnet-app", "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("snet", ir.TypeSubnet, "snet-pe", "vnet", ir.Properties{CIDRBlock: "10.0.0.0/24"}),
			res("pe", ir.TypePrivateEndpoint, "pe-kv-shared", "snet", ir.Properties{PESubresource: "vault", PETargetID: id}),
		},
	}
	hcl := compile(t, d).Files["main.tf"]
	if !strings.Contains(hcl, `private_connection_resource_id = "`+id+`"`) || !strings.Contains(hcl, `subresource_names              = ["vault"]`) {
		t.Errorf("endpoint:\n%s", hcl)
	}
	if strings.Contains(hcl, "private_dns_zone_group") {
		t.Error("no zone in the diagram, so no zone group")
	}
}

// Premium firewalls get intrusion detection in deny mode.
func TestPremiumFirewallIDPS(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "afw" {
			d.Resources[i].Properties.FirewallTier = "premium"
		}
	}
	hcl := compile(t, d).Files["main.tf"]
	if !strings.Contains(hcl, "intrusion_detection {\n    mode = \"Deny\"\n  }") || strings.Contains(hcl, "CKV_AZURE_220") {
		t.Errorf("premium policy:\n%s", hcl)
	}
}

// An internal load balancer has a private frontend in its subnet and no
// public IP.
func TestInternalLoadBalancer(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "lb" {
			d.Resources[i].Properties.Internal = true
			d.Resources[i].Properties.PrivateIP = "10.0.1.20"
		}
	}
	r := compile(t, d)
	hcl := r.Files["main.tf"]
	want := `  frontend_ip_configuration {
    name                          = "frontend"
    subnet_id                     = azurerm_subnet.snet_compute.id
    private_ip_address_allocation = "Static"
    private_ip_address            = "10.0.1.20"
  }`
	if !strings.Contains(hcl, want) || strings.Contains(hcl, "lb_front_pip") {
		t.Errorf("internal frontend:\n%s", hcl)
	}
	if _, ok := r.Index["azurerm_public_ip.lb_front_pip"]; ok {
		t.Error("index still has the public IP")
	}
}

// A Windows scale set gets a password and a computer name prefix short enough
// for Windows; a regular (not Spot) one has no priority settings.
func TestWindowsScaleSet(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].Name = "vmss-render-farm"
			d.Resources[i].Properties = ir.Properties{Size: ir.VMSizeMedium, OS: "windows-2022", AdminPassword: "${var.pw}", Instances: 2}
		}
	}
	hcl := compile(t, d).Files["main.tf"]
	for _, want := range []string{`resource "azurerm_windows_virtual_machine_scale_set" "vmss_render_farm"`, `computer_name_prefix = "vmssrende"`} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(hcl, `priority            = "Spot"`) {
		t.Error("not a Spot scale set")
	}
}

func TestSpotNeedsANonBurstableSize(t *testing.T) {
	d := fullDiagram()
	if is := (Compiler{}).Check(d); len(is) != 0 {
		t.Fatalf("D-series Spot pool: %+v", is)
	}
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].ProviderOverride = nil // large → Standard_B4ms
		}
	}
	is := (Compiler{}).Check(d)
	if len(is) != 1 || is[0].Rule != "compute.spot-burstable" || is[0].Resource != "vmss" || is[0].Field != "properties.azure.size" ||
		!strings.Contains(is[0].Message, "Standard_B4ms") {
		t.Fatalf("%+v", is)
	}
	// Spot off: B-series is fine.
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].Properties.Spot, d.Resources[i].Properties.SpotMaxPrice = false, 0
		}
	}
	if is := (Compiler{}).Check(d); len(is) != 0 {
		t.Fatalf("not Spot: %+v", is)
	}
}

func TestManagedIdentities(t *testing.T) {
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "st" {
			d.Resources[i].Properties.IdentityType = ir.VMIdentitySystemAssigned
		}
	}
	hcl := compile(t, d).Files["main.tf"]
	block := func(tfType, name string) string {
		start := strings.Index(hcl, fmt.Sprintf("resource %q %q {", tfType, name))
		if start < 0 {
			t.Fatalf("no %s.%s", tfType, name)
		}
		end := strings.Index(hcl[start:], "\n}\n")
		return hcl[start : start+end]
	}
	for _, c := range []struct{ tfType, name, want string }{
		{"azurerm_linux_virtual_machine", "vm_login", `type         = "SystemAssigned, UserAssigned"`},
		{"azurerm_linux_virtual_machine_scale_set", "vmss_compute", `type         = "UserAssigned"`},
		{"azurerm_storage_account", "stdatalake", `type = "SystemAssigned"`},
	} {
		if b := block(c.tfType, c.name); !strings.Contains(b, c.want) {
			t.Errorf("%s: want %s in\n%s", c.name, c.want, b)
		}
	}
	if b := block("azurerm_storage_account", "stdatalake"); strings.Contains(b, "identity_ids") {
		t.Error("storage account uses no user-assigned identity")
	}
	// The identity is written before what uses it.
	if strings.Index(hcl, `resource "azurerm_user_assigned_identity"`) > strings.Index(hcl, `resource "azurerm_linux_virtual_machine"`) {
		t.Error("identity after the VM that uses it")
	}
	// Nothing uses an identity: no identity block at all.
	for i := range d.Resources {
		d.Resources[i].Properties.IdentityType = ""
	}
	var edges []ir.Edge
	for _, e := range d.Edges {
		if e.Relationship != ir.RelUsesIdentity && e.Relationship != ir.RelHasRole {
			edges = append(edges, e)
		}
	}
	d.Edges = edges
	if strings.Contains(compile(t, d).Files["main.tf"], "identity {") {
		t.Error("identity block without an identity")
	}
}

func TestRoleAssignments(t *testing.T) {
	d := fullDiagram()
	d.Edges = append(d.Edges,
		ir.Edge{ID: "g1", Source: "vmss", Target: "amlfs", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Reader"}},
		ir.Edge{ID: "g2", Source: "id", Target: "rg", Relationship: ir.RelHasRole, Properties: ir.EdgeProps{"role": "Reader"}})
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].Properties.IdentityType = ir.VMIdentitySystemAssigned
		}
	}
	res := compile(t, d)
	hcl := res.Files["main.tf"]
	for _, want := range []string{
		"scope                = azurerm_managed_lustre_file_system.amlfs_scratch.id\n  role_definition_name = \"Reader\"\n  principal_id         = azurerm_linux_virtual_machine_scale_set.vmss_compute.identity[0].principal_id",
		"scope                = azurerm_resource_group.rg_hpc_dev.id",
		`resource "azurerm_role_assignment" "vm_login_stdatalake_sbdr"`,
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q", want)
		}
	}
	// Each role assignment belongs to the box it grants access to.
	if res.Index["azurerm_role_assignment.vmss_compute_amlfs_scratch_r"] != "amlfs" ||
		res.Index["azurerm_role_assignment.vm_login_stdatalake_sbdr"] != "st" {
		t.Errorf("index: %v", res.Index)
	}
}

func TestCustomRoles(t *testing.T) {
	d := fullDiagram()
	res := compile(t, d)
	hcl := res.Files["main.tf"]
	for _, want := range []string{
		`resource "azurerm_role_definition" "role_hpc_job_runner" {`,
		"  scope       = azurerm_resource_group.rg_hpc_dev.id",
		`    not_actions      = ["Microsoft.Compute/virtualMachineScaleSets/delete"]`,
		"  assignable_scopes = [azurerm_resource_group.rg_hpc_dev.id]",
		"  role_definition_id = azurerm_role_definition.role_hpc_job_runner.role_definition_resource_id",
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(hcl, "azurerm_subscription") {
		t.Error("a resource-group role needs no subscription data block")
	}
	if strings.Index(hcl, `resource "azurerm_role_definition"`) > strings.Index(hcl, `resource "azurerm_role_assignment"`) {
		t.Error("role assignment written before its role")
	}
	if res.Index["azurerm_role_definition.role_hpc_job_runner"] != "role" {
		t.Errorf("index: %v", res.Index)
	}

	// Grantable on the whole subscription: defined there, once.
	for i := range d.Resources {
		if d.Resources[i].ID == "role" {
			d.Resources[i].Properties.RoleAssignableAt = ir.RoleAssignableSubscription
		}
	}
	hcl = compile(t, d).Files["main.tf"]
	if strings.Count(hcl, `data "azurerm_subscription" "current" {}`) != 1 ||
		!strings.Contains(hcl, "  assignable_scopes = [data.azurerm_subscription.current.id]") {
		t.Errorf("subscription role:\n%s", hcl[strings.Index(hcl, "data \"azurerm_subscription\""):])
	}
}

func TestKeyVault(t *testing.T) {
	d := fullDiagram()
	hcl := compile(t, d).Files["main.tf"]
	block := func() string {
		i := strings.Index(hcl, `resource "azurerm_key_vault" "kv_hpc_dev" {`)
		if i < 0 {
			t.Fatalf("no key vault in\n%s", hcl)
		}
		return hcl[i : i+strings.Index(hcl[i:], "\n}\n")]
	}
	for _, want := range []string{
		"tenant_id                     = data.azurerm_client_config.current.tenant_id",
		"purge_protection_enabled      = true",
		"rbac_authorization_enabled    = true",
		"default_action             = \"Deny\"",
		`ip_rules                   = ["203.0.113.0/24"]`,
		"virtual_network_subnet_ids = [azurerm_subnet.snet_compute.id]",
	} {
		if !strings.Contains(block(), want) {
			t.Errorf("missing %q in\n%s", want, block())
		}
	}
	if strings.Count(hcl, `data "azurerm_client_config" "current" {}`) != 1 {
		t.Error("want one client config data block")
	}
	if !strings.Contains(hcl, `role_definition_name = "Key Vault Secrets User"`) ||
		!strings.Contains(hcl, "scope                = azurerm_key_vault.kv_hpc_dev.id") {
		t.Error("reads from the vault should grant Key Vault Secrets User")
	}

	// The subnet loses its endpoint: the vault doesn't list it (Review says why).
	for i := range d.Resources {
		switch d.Resources[i].ID {
		case "snet":
			d.Resources[i].Properties.ServiceEndpoints = nil
		case "kv":
			d.Resources[i].Properties.KeyVaultPurgeProtectionOff = true
		}
	}
	hcl = compile(t, d).Files["main.tf"]
	if b := block(); !strings.Contains(b, "virtual_network_subnet_ids = []") || !strings.Contains(b, "purge_protection_enabled      = false") {
		t.Errorf("got\n%s", b)
	}

	// All networks, then private only.
	for i := range d.Resources {
		if d.Resources[i].ID == "kv" {
			d.Resources[i].Properties.KeyVaultNetwork = ""
		}
	}
	hcl = compile(t, d).Files["main.tf"]
	if b := block(); !strings.Contains(b, `default_action = "Allow"`) || !strings.Contains(b, "public_network_access_enabled = true") {
		t.Errorf("all networks:\n%s", b)
	}
	for i := range d.Resources {
		if d.Resources[i].ID == "kv" {
			d.Resources[i].Properties.KeyVaultNetwork = "private"
		}
	}
	hcl = compile(t, d).Files["main.tf"]
	if b := block(); !strings.Contains(b, "public_network_access_enabled = false") || !strings.Contains(b, "ip_rules                   = []") {
		t.Errorf("private:\n%s", b)
	}
}

func TestDiskEncryptionVault(t *testing.T) {
	c := &compiler{diagram: *fullDiagram()}
	if got := c.vaultForSecret("https://KV-hpc-dev.vault.azure.net/secrets/disk/abc"); got != "azurerm_key_vault.kv_hpc_dev.id" {
		t.Errorf("in the diagram: %s", got)
	}
	if got := c.vaultForSecret("https://elsewhere.vault.azure.net/secrets/disk"); !strings.HasPrefix(got, `""`) {
		t.Errorf("not in the diagram: %s", got)
	}
}

// A Windows VM with a password vault gets a generated password kept in the
// vault; nothing secret is written into main.tf.
func TestGeneratedAdminPassword(t *testing.T) {
	r := compile(t, fullDiagram())
	hcl, prov := r.Files["main.tf"], r.Files["providers.tf"]
	for _, want := range []string{
		`admin_password = random_password.vm_win_tools_admin.result`,
		`resource "random_password" "vm_win_tools_admin"`,
		`name         = "vm-win-tools-admin-password"`,
		`key_vault_id = azurerm_key_vault.kv_hpc_dev.id`,
		`role_definition_name = "Key Vault Secrets Officer"`,
		`principal_id         = data.azurerm_client_config.current.object_id`,
		`depends_on = [time_sleep.kv_hpc_dev_deployer_role]`,
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("main.tf missing %q", want)
		}
	}
	for _, want := range []string{`source  = "hashicorp/random"`, `source  = "hashicorp/time"`} {
		if !strings.Contains(prov, want) {
			t.Errorf("providers.tf missing %q", want)
		}
	}
	for addr, id := range map[string]string{
		"random_password.vm_win_tools_admin":                   "win",
		"azurerm_key_vault_secret.vm_win_tools_admin_password": "win",
		"azurerm_role_assignment.kv_hpc_dev_deployer_secrets":  "kv",
		"time_sleep.kv_hpc_dev_deployer_role":                  "kv",
	} {
		if r.Index[addr] != id {
			t.Errorf("index[%s] = %q, want %q", addr, r.Index[addr], id)
		}
	}

	// A vault set on a Linux VM is unused: no password, no extra providers.
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "win" {
			d.Resources[i].Properties.OS, d.Resources[i].Properties.SSHKey = "ubuntu-22.04", testSSHKey
		}
	}
	r = compile(t, d)
	if strings.Contains(r.Files["main.tf"], "random_password") || strings.Contains(r.Files["main.tf"], "deployer_secrets") ||
		strings.Contains(r.Files["providers.tf"], "hashicorp/random") {
		t.Error("a Linux VM doesn't get a generated password")
	}

	// A Windows scale set keeps its password the same way.
	d = fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].ID == "vmss" {
			d.Resources[i].Properties = ir.Properties{Size: ir.VMSizeMedium, OS: "windows-2022", CredentialVault: "kv", Instances: 2}
		}
	}
	if hcl := compile(t, d).Files["main.tf"]; !strings.Contains(hcl, `admin_password       = random_password.vmss_compute_admin.result`) ||
		!strings.Contains(hcl, `name         = "vmss-compute-admin-password"`) {
		t.Error("the Windows scale set should use a generated password")
	}
}

// An Entra principal is granted roles by its object ID (lower-cased), with its
// principal type, and adds no resource of its own.
func TestEntraPrincipalGrants(t *testing.T) {
	r := compile(t, fullDiagram())
	hcl := r.Files["main.tf"]
	for _, want := range []string{
		"# Entra group HPC admins (ops) → vmss-compute\n" +
			`resource "azurerm_role_assignment" "hpc_admins_ops_vmss_compute_vmc" {`,
		`  principal_id         = "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"
  principal_type       = "Group"`,
		`  principal_id       = "0f9c3c4e-7d1a-4c55-9b0e-2a7d6c1e8f30"
  principal_type     = "Group"`,
	} {
		if !strings.Contains(hcl, want) {
			t.Errorf("main.tf missing:\n%s", want)
		}
	}
	for addr, id := range r.Index {
		if id == "admins" && !strings.HasPrefix(addr, "azurerm_role_assignment.") {
			t.Errorf("an Entra principal writes no resource, got %s", addr)
		}
	}
	for _, p := range []struct{ name, want string }{
		{"jane.doe@contoso.com", "jane_doe_contoso_com"}, {"2024 interns", "entra_2024_interns"}, {"!!", "entra_"},
	} {
		if got := principalName(ir.Resource{Type: ir.TypeEntraPrincipal, Name: p.name}); got != p.want {
			t.Errorf("principalName(%q) = %q, want %q", p.name, got, p.want)
		}
	}
}

// Production diagrams lock their resource groups against deletion and keep
// Terraform from destroying what holds data; other diagrams get neither.
func TestProductionLocksAndPreventDestroy(t *testing.T) {
	dev := compile(t, fullDiagram()).Files["main.tf"]
	if strings.Contains(dev, "prevent_destroy") || strings.Contains(dev, "azurerm_management_lock") {
		t.Fatal("a development diagram must have no locks and no prevent_destroy")
	}
	for _, typ := range DataTypes {
		for _, blk := range strings.Split(dev, `resource "`+typ+`"`)[1:] {
			if strings.Contains(strings.SplitN(blk, "\n}\n", 2)[0], "lifecycle") {
				t.Fatalf("%s writes its own lifecycle block; production adds one", typ)
			}
		}
	}
	d := fullDiagram()
	d.Metadata.Environment = ir.EnvProduction
	res := compile(t, d)
	prod := res.Files["main.tf"]
	golden(t, prod, "testdata/production.main.tf")
	if n := strings.Count(prod, `resource "azurerm_management_lock"`); n != strings.Count(prod, `resource "azurerm_resource_group"`) || n == 0 {
		t.Errorf("%d locks for %d resource groups", n, strings.Count(prod, `resource "azurerm_resource_group"`))
	}
	for _, typ := range []string{"azurerm_storage_account", "azurerm_managed_disk", "azurerm_key_vault"} {
		blocks := strings.Split(prod, `resource "`+typ+`"`)[1:]
		if len(blocks) == 0 {
			t.Fatalf("full diagram has no %s", typ)
		}
		for _, b := range blocks {
			if !strings.Contains(strings.SplitN(b, "\n}\n", 2)[0], "prevent_destroy = true") {
				t.Errorf("%s without prevent_destroy", typ)
			}
		}
	}
	if strings.Contains(strings.SplitN(strings.Split(prod, `resource "azurerm_linux_virtual_machine"`)[1], "\n}\n", 2)[0], "prevent_destroy") {
		t.Error("VMs hold no data of their own: no prevent_destroy")
	}
	for addr, id := range res.Index {
		if strings.HasPrefix(addr, "azurerm_management_lock.") && id == "" {
			t.Errorf("%s maps to no box", addr)
		}
	}
}

// A change window leaves the locks out, and prevent_destroy only on what it
// releases; a review plan leaves prevent_destroy out everywhere.
func TestProductionProtectionOptions(t *testing.T) {
	d := fullDiagram()
	d.Metadata.Environment = ir.EnvProduction
	cw, err := Compiler{}.CompileProtected(d, base.Protection{NoLocks: true, Release: map[string]bool{"azurerm_storage_account.stdatalake": true}})
	if err != nil {
		t.Fatal(err)
	}
	main := cw.Files["main.tf"]
	if strings.Contains(main, `resource "azurerm_management_lock"`) {
		t.Error("change window still writes locks")
	}
	sa := strings.SplitN(strings.Split(main, `resource "azurerm_storage_account" "stdatalake"`)[1], "\n}\n", 2)[0]
	if strings.Contains(sa, "prevent_destroy") || !strings.Contains(main, "prevent_destroy = true") {
		t.Error("only the released account loses prevent_destroy")
	}
	rv, _ := Compiler{}.CompileProtected(d, base.Protection{NoPreventDestroy: true})
	if strings.Contains(rv.Files["main.tf"], "prevent_destroy") || !strings.Contains(rv.Files["main.tf"], `resource "azurerm_management_lock"`) {
		t.Error("review plan: locks yes, prevent_destroy no")
	}
}

// A budget with an email becomes an Azure budget: on the only resource
// group, or on the subscription filtered to the diagram's resource groups.
// Without an email it stays in Rubix.
func TestBudget(t *testing.T) {
	main := compile(t, fullDiagram()).Files["main.tf"]
	for _, want := range []string{`resource "azurerm_consumption_budget_resource_group" "budget"`, `name              = "rubix-hpc-dev"`,
		"resource_group_id = azurerm_resource_group.rg_hpc_dev.id", "amount     = 750", `threshold_type = "Forecasted"`,
		`contact_emails = ["ops@example.com"]`, "ignore_changes = [time_period]"} {
		if !strings.Contains(main, want) {
			t.Errorf("missing %q", want)
		}
	}
	if n := strings.Count(main, "notification {"); n != 3 {
		t.Errorf("%d alerts", n)
	}
	d := fullDiagram()
	d.Resources = append(d.Resources, res("rg2", ir.TypeResourceGroup, "rg-two", "", ir.Properties{}))
	d.Metadata.Budget.Forecast = false
	two := compile(t, d).Files["main.tf"]
	if !strings.Contains(two, `resource "azurerm_consumption_budget_subscription" "budget"`) ||
		!strings.Contains(two, "values = [azurerm_resource_group.rg_hpc_dev.name, azurerm_resource_group.rg_two.name]") ||
		strings.Count(two, `data "azurerm_subscription" "current" {}`) != 1 || strings.Count(two, "notification {") != 2 {
		t.Error("two resource groups: one subscription budget filtered to both")
	}
	d.Metadata.Budget.Emails = nil
	if strings.Contains(compile(t, d).Files["main.tf"], "consumption_budget") {
		t.Error("no email: no Azure budget")
	}
}

// Access keys are off unless asked for (or a static website); SMB shares keep
// theirs, NFS shares don't; Terraform then uses Entra ID for storage.
func TestStorageAccessKeys(t *testing.T) {
	d := fullDiagram()
	main := compile(t, d).Files["main.tf"]
	if !strings.Contains(main, "shared_access_key_enabled = false") || !strings.Contains(main, "#checkov:skip=CKV2_AZURE_40:SMB mounts") {
		t.Error("blob account keys off, SMB share account keys on")
	}
	if !strings.Contains(compile(t, d).Files["providers.tf"], "storage_use_azuread = true") {
		t.Error("provider must use Entra ID for storage")
	}
	for i, r := range d.Resources {
		if r.Type == ir.TypeObjectStorage {
			d.Resources[i].Properties.SharedKeyAccess = true
		}
	}
	main = compile(t, d).Files["main.tf"]
	if strings.Contains(main, "shared_access_key_enabled = false") || !strings.Contains(main, "access keys turned on for this account") {
		t.Error("keys asked for: on, with the checkov note")
	}
}

// The workspace collects every resource's logs (one diagnostic setting each,
// mapped to its box), unless set not to.
func TestLogAnalytics(t *testing.T) {
	res := compile(t, fullDiagram())
	main := res.Files["main.tf"]
	for _, want := range []string{`resource "azurerm_log_analytics_workspace" "log_hpc_dev"`, "retention_in_days   = 60",
		`category = "StorageRead"`, `category_group = "audit"`, `category_group = "allLogs"`, `category = "Transaction"`,
		"log_analytics_workspace_id = azurerm_log_analytics_workspace.log_hpc_dev.id"} {
		if !strings.Contains(main, want) {
			t.Errorf("missing %q", want)
		}
	}
	n := 0
	for addr, box := range res.Index {
		if strings.HasPrefix(addr, "azurerm_monitor_diagnostic_setting.") {
			n++
			if box == "" || box == "log" {
				t.Errorf("%s maps to %q", addr, box)
			}
		}
	}
	if n == 0 || n != strings.Count(main, `resource "azurerm_monitor_diagnostic_setting"`) {
		t.Errorf("%d settings indexed", n)
	}
	d := fullDiagram()
	for i := range d.Resources {
		if d.Resources[i].Type == ir.TypeLogAnalytics {
			d.Resources[i].Properties.LogCollect = "none"
		}
	}
	if strings.Contains(compile(t, d).Files["main.tf"], "azurerm_monitor_diagnostic_setting") {
		t.Error("not collecting: no diagnostic settings")
	}
}
