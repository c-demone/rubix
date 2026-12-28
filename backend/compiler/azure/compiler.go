package azure

// Package azure compiles a Rubix IR Diagram into valid azurerm Terraform HCL.
//
// Entry point: Compiler.Compile(diagram) → files + address index
//
// The compiler walks the IR resource list and delegates each resource type
// to a dedicated generator function. Generators return HCL blocks as strings
// which are assembled into a single main.tf file alongside a providers.tf.
//
// Resources are written in dependency order, worked out by package graph:
// a resource comes after its container, after the targets of its structural
// edges (belongs_to, deployed_in), and after whatever its emitter declares it
// references (see each type's register call: a VM after its NSG, a load
// balancer after the VMs it routes to, a disk after the VM it attaches to).
// Terraform itself does not care about block order; the order keeps main.tf
// readable and stable, and the same graph drives later features.

import (
	"fmt"
	"strings"

	base "github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/versions"
)

func init() {
	base.Register(ir.ProviderAzure, func() base.Compiler { return Compiler{} })
}

// Compiler is the Azure implementation of compiler.Compiler.
type Compiler struct{}

// Check reports problems ir.Check cannot see because they depend on Azure:
// dependency loops in what the Azure code references, and network settings
// Azure would reject (subnets outside or overlapping, more than one NSG on
// a network interface, clashing rule priorities).
func (Compiler) Check(diagram *ir.Diagram) []ir.Issue {
	issues := netmodel.Build(diagram).Problems()
	issues = append(issues, spotSizes(diagram)...)
	if _, err := graph.Build(diagram, specs()).Order(); err != nil {
		if loop, ok := err.(*graph.CycleError); ok {
			issues = append(issues, loop.Issues()...)
		}
	}
	return issues
}

// ── Emitters ──────────────────────────────────────────────────────────────────

// emitter is what each resource type registers, next to its generator: the
// generator, its rank (where it sits in main.tf among resources that are
// ready at the same time) and what its generated code references beyond its
// container and structural edges.
type emitter struct {
	rank  int
	needs graph.Needs
	gen   func(c *compiler, r ir.Resource) (string, error)
}

var emitters = map[ir.ResourceType]emitter{}

// register adds a resource type's emitter. Called from each file's init.
func register(t ir.ResourceType, rank int, needs graph.Needs, gen func(c *compiler, r ir.Resource) (string, error)) {
	emitters[t] = emitter{rank: rank, needs: needs, gen: gen}
}

// plain adapts a generator that cannot fail.
func plain(f func(c *compiler, r ir.Resource) string) func(*compiler, ir.Resource) (string, error) {
	return func(c *compiler, r ir.Resource) (string, error) { return f(c, r), nil }
}

// specs gives package graph each type's rank and declared dependencies.
func specs() graph.Specs {
	out := graph.Specs{}
	for t, e := range emitters {
		out[t] = graph.Spec{Rank: e.rank, Needs: e.needs}
	}
	return out
}

// Compile validates the diagram and generates Terraform files plus an index
// from Terraform address to IR resource id. Credentials never appear in the
// output: the deploy pipeline supplies them as ARM_* environment variables.
func (Compiler) Compile(diagram *ir.Diagram) (*base.Result, error) {
	return Compiler{}.CompileProtected(diagram, base.Protection{})
}

// CompileProtected compiles with some production protections left out for
// one run (see base.Protection).
func (Compiler) CompileProtected(diagram *ir.Diagram, prot base.Protection) (*base.Result, error) {
	if err := ir.Validate(diagram); err != nil {
		return nil, fmt.Errorf("IR validation failed: %w", err)
	}
	order, err := graph.Build(diagram, specs()).Order()
	if err != nil {
		return nil, err
	}
	if problems := netmodel.Build(diagram).Problems(); len(problems) > 0 {
		msgs := make([]string, len(problems))
		for i, p := range problems {
			msgs[i] = p.Message
		}
		return nil, fmt.Errorf("network settings Azure would reject: %s", strings.Join(msgs, "; "))
	}
	c := &compiler{diagram: *diagram, edges: buildEdgeIndex(diagram.Edges), protection: prot}
	mainTF, err := c.generateMain(order)
	if err != nil {
		return nil, err
	}
	files := map[string]string{"main.tf": mainTF, "providers.tf": c.generateProviders()}
	res := &base.Result{Files: files, Index: c.addressIndex()}
	if v := c.generateVariables(); v != "" {
		files["variables.tf"] = v
		res.Inputs = []string{sshKeyVar}
	}
	return res, nil
}

// addressIndex maps every Terraform address a resource produces to its IR id.
// Helper resources (NICs, public IPs, pools) map to the box that owns them.
func (c *compiler) addressIndex() map[string]string {
	idx := map[string]string{}
	for _, r := range c.diagram.Resources {
		n := tfName(r.Name)
		add := func(tfType, name string) { idx[tfType+"."+name] = r.ID }
		switch r.Type {
		case ir.TypeResourceGroup:
			add("azurerm_resource_group", n)
			add("azurerm_management_lock", lockAddr(r))
		case ir.TypeFirewall:
			add("azurerm_public_ip", n+"_pip")
			if firewallTier(r.Properties) == "Basic" && c.firewallMgmtSubnet(r) != nil {
				add("azurerm_public_ip", n+"_mgmt_pip")
			}
			add("azurerm_firewall_policy", n+"_policy")
			add("azurerm_firewall", n)
			add("azurerm_firewall_policy_rule_collection_group", n+"_rules")
		case ir.TypePrivateEndpoint:
			add("azurerm_private_endpoint", n)
		case ir.TypePrivateDNSZone:
			if r.Properties.ZoneHub != "" {
				break
			}
			add("azurerm_private_dns_zone", n)
			for _, e := range c.edgesFrom(r.ID) {
				if e.Relationship == ir.RelLinkedTo {
					if v := c.resourceByID(e.Target); v != nil {
						add("azurerm_private_dns_zone_virtual_network_link", n+"_"+tfName(v.Name))
					}
				}
			}
		case ir.TypeBastion:
			if ir.BastionSKUOf(r) != ir.BastionDeveloper {
				add("azurerm_public_ip", n+"_pip")
			}
			add("azurerm_bastion_host", n)
		case ir.TypeManagedIdentity:
			add("azurerm_user_assigned_identity", n)
		case ir.TypeLogAnalytics:
			add("azurerm_log_analytics_workspace", n)
		case ir.TypeLustre:
			add("azurerm_managed_lustre_file_system", n)
			if st := c.lustreBlobAccount(r); st != nil {
				add("azurerm_storage_container", n+"_blob")
				add("azurerm_storage_container", n+"_logs")
				sn := tfName(st.Name)
				for _, role := range hpcCacheRoles {
					idx["azurerm_role_assignment."+sn+"_"+role.suffix] = r.ID
				}
				idx["time_sleep."+sn+"_hpc_cache_role"] = r.ID
			}
		case ir.TypeKeyVault:
			add("azurerm_key_vault", n)
			if c.holdsPasswords(r.ID) || len(r.Properties.KeyVaultKeys) > 0 {
				add("time_sleep", n+"_deployer_role")
			}
			if c.holdsPasswords(r.ID) {
				add("azurerm_role_assignment", n+"_deployer_secrets")
			}
			if len(r.Properties.KeyVaultKeys) > 0 {
				add("azurerm_role_assignment", n+"_deployer_keys")
				for _, k := range r.Properties.KeyVaultKeys {
					add("azurerm_key_vault_key", vaultKeyAddr(n, k))
				}
			}
		case ir.TypeRoleDefinition:
			idx["azurerm_role_definition."+roleDefName(r)] = r.ID
		case ir.TypeRouteTable:
			add("azurerm_route_table", n)
			for _, e := range c.edgesTo(r.ID) {
				if s := c.resourceByID(e.Source); e.Relationship == ir.RelRoutedBy && s != nil {
					add("azurerm_subnet_route_table_association", tfName(s.Name)+"_"+n)
				}
			}
		case ir.TypeExistingVNet:
			if !c.readsExisting(r) {
				break
			}
			if ir.IsVirtualHub(r.Properties) {
				add("data.azurerm_virtual_hub", n)
				for _, p := range c.hubPeerings() {
					if p[1].ID == r.ID {
						add("azurerm_virtual_hub_connection", n+"_to_"+tfName(p[0].Name))
					}
				}
				break
			}
			add("data.azurerm_virtual_network", n)
			for _, p := range c.hubPeerings() {
				if p[1].ID == r.ID && ir.HubPeering(r.Properties) == ir.PeeringBoth {
					add("azurerm_virtual_network_peering", n+"_to_"+tfName(p[0].Name))
				}
			}
		case ir.TypeVPC:
			add("azurerm_virtual_network", n)
			for _, p := range c.hubPeerings() {
				if p[0].ID == r.ID && ir.HubPeering(p[1].Properties) != ir.PeeringManagedElsewhere && !ir.IsVirtualHub(p[1].Properties) {
					add("azurerm_virtual_network_peering", n+"_to_"+tfName(p[1].Name))
				}
			}
			for _, p := range c.peerings() {
				if p[0].ID == r.ID {
					add("azurerm_virtual_network_peering", n+"_to_"+tfName(p[1].Name))
				} else if p[1].ID == r.ID {
					add("azurerm_virtual_network_peering", n+"_to_"+tfName(p[0].Name))
				}
			}
		case ir.TypeSubnet:
			add("azurerm_subnet", n)
			for _, e := range c.edgesFrom(r.ID) {
				if nsg := c.resourceByID(e.Target); e.Relationship == ir.RelProtectedBy && nsg != nil {
					add("azurerm_subnet_network_security_group_association", n+"_"+tfName(nsg.Name))
				}
			}
		case ir.TypeSecurityGroup:
			add("azurerm_network_security_group", n)
		case ir.TypeNATGateway:
			add("azurerm_public_ip", n+"_pip")
			add("azurerm_nat_gateway", n)
			add("azurerm_nat_gateway_public_ip_association", n+"_pip")
			for _, e := range c.edgesTo(r.ID) {
				if sn := c.resourceByID(e.Source); e.Relationship == ir.RelEgressVia && sn != nil {
					add("azurerm_subnet_nat_gateway_association", tfName(sn.Name)+"_"+n)
				}
			}
		case ir.TypeLoadBalancer:
			if !r.Properties.Internal {
				add("azurerm_public_ip", n+"_pip")
			}
			add("azurerm_lb", n)
			add("azurerm_lb_backend_address_pool", n+"_pool")
			add("azurerm_lb_probe", n+"_probe")
			add("azurerm_lb_rule", n+"_rule")
		case ir.TypeScaleSet:
			if IsWindows(r) {
				add("azurerm_windows_virtual_machine_scale_set", n)
			} else {
				add("azurerm_linux_virtual_machine_scale_set", n)
			}
		case ir.TypeVirtualMachine:
			add("azurerm_linux_virtual_machine", n)
			add("azurerm_windows_virtual_machine", n)
			add("azurerm_network_interface", n+"_nic")
			for _, e := range c.edgesFrom(r.ID) {
				if nsg := c.resourceByID(e.Target); e.Relationship == ir.RelProtectedBy && nsg != nil {
					add("azurerm_network_interface_security_group_association", n+"_"+tfName(nsg.Name))
				}
			}
			add("azurerm_public_ip", n+"_pip")
		case ir.TypeBlockStorage:
			add("azurerm_managed_disk", n)
		case ir.TypeObjectStorage:
			add("azurerm_storage_account", n)
			for _, ct := range r.Properties.BlobContainers {
				add("azurerm_storage_container", containerAddr(n, ct))
			}
		case ir.TypeFileShare:
			add("azurerm_storage_account", n+"_sa")
			add("azurerm_storage_share", n)
		}
		if c.passwordVault(r) != nil {
			add("random_password", n+"_admin")
			add("azurerm_key_vault_secret", n+"_admin_password")
		}
	}
	// A role assignment belongs to the box it grants access to.
	for _, g := range c.grants() {
		idx["azurerm_role_assignment."+g.name] = g.scope.ID
	}
	// A diagnostic setting belongs to the box whose logs it sends.
	if c.logWorkspace() != nil {
		for _, d := range c.diagnostics() {
			idx["azurerm_monitor_diagnostic_setting."+d.addr+"_diag"] = d.box
		}
	}
	return idx
}

// ── Internal compiler ─────────────────────────────────────────────────────────

type compiler struct {
	diagram ir.Diagram
	edges   edgeIndex

	needsSSHKeyVar bool            // a Linux VM's ssh_key was not key text; emit variables.tf
	agreements     map[string]bool // Marketplace terms agreements already written
	// blobAccess: storage accounts whose Lustre Blob roles are already written.
	blobAccess map[string]bool
	// protection: production protections left out for this run.
	protection base.Protection
}

// edgeIndex provides fast lookup of edges by source or target resource ID.
type edgeIndex struct {
	bySource map[string][]ir.Edge
	byTarget map[string][]ir.Edge
}

func buildEdgeIndex(edges []ir.Edge) edgeIndex {
	idx := edgeIndex{
		bySource: make(map[string][]ir.Edge),
		byTarget: make(map[string][]ir.Edge),
	}
	for _, e := range edges {
		idx.bySource[e.Source] = append(idx.bySource[e.Source], e)
		idx.byTarget[e.Target] = append(idx.byTarget[e.Target], e)
	}
	return idx
}

// edgesFrom returns all edges where source == resourceID.
func (c *compiler) edgesFrom(resourceID string) []ir.Edge {
	return c.edges.bySource[resourceID]
}

// edgesTo returns all edges where target == resourceID.
func (c *compiler) edgesTo(resourceID string) []ir.Edge {
	return c.edges.byTarget[resourceID]
}

// findEdge returns the first edge from source with the given relationship, or nil.
func (c *compiler) findEdge(sourceID string, rel ir.Relationship) *ir.Edge {
	for _, e := range c.edgesFrom(sourceID) {
		if e.Relationship == rel {
			e := e
			return &e
		}
	}
	return nil
}

// resourceByID returns the resource with the given ID, or nil.
func (c *compiler) resourceByID(id string) *ir.Resource {
	for i, r := range c.diagram.Resources {
		if r.ID == id {
			return &c.diagram.Resources[i]
		}
	}
	return nil
}

// tfName converts a resource name to a valid Terraform identifier.
// e.g. "web server" → "web_server", "my-vm-01" → "my_vm_01"
func tfName(name string) string {
	r := strings.NewReplacer(" ", "_", "-", "_", ".", "_")
	return strings.ToLower(r.Replace(name))
}

// generateMain writes main.tf with resources in dependency order.
func (c *compiler) generateMain(order []ir.Resource) (string, error) {
	var b strings.Builder
	b.WriteString(hclHeader(c.diagram.Metadata.Name))
	b.WriteString(c.dataSources())
	for _, resource := range order {
		e, ok := emitters[resource.Type]
		if !ok {
			return "", fmt.Errorf("resource %s (%s): unsupported resource type: %s", resource.ID, resource.Name, resource.Type)
		}
		hcl, err := e.gen(c, resource)
		if err != nil {
			return "", fmt.Errorf("resource %s (%s): %w", resource.ID, resource.Name, err)
		}
		if hcl == "" {
			continue // nothing of its own to write (an Entra principal)
		}
		b.WriteString(c.withTags(resource, hcl))
		b.WriteString("\n")
	}
	for _, p := range c.peerings() {
		b.WriteString(c.genPeering(p[0], p[1]))
		b.WriteString("\n")
		b.WriteString(c.genPeering(p[1], p[0]))
		b.WriteString("\n")
	}
	for _, p := range c.hubPeerings() {
		if hcl := c.genHubPeering(p[0], p[1]); hcl != "" {
			b.WriteString(hcl)
			b.WriteString("\n")
		}
	}
	b.WriteString(c.genGrants())
	b.WriteString(c.genDiagnostics())
	b.WriteString(c.genBudget())
	b.WriteString(c.genLocks())
	return c.preventDestroy(b.String()), nil
}

// generateProviders generates providers.tf with azurerm + required_providers.
// Credentials are intentionally omitted — the Terraform runner injects them
// as ARM_* environment variables so they never touch the filesystem.
func (c *compiler) generateProviders() string {
	return `terraform {
  required_version = ">= ` + versions.EngineMin + `"

  required_providers {` + providerBlock("azurerm") + c.extraProviders() + `
  }
}

provider "azurerm" {
  features {}` + c.storageAuth() + `
}
` + c.subscriptionProviders()
}

// hclHeader writes a comment block at the top of main.tf.
func hclHeader(diagramName string) string {
	return fmt.Sprintf(`# Generated by Rubix
# Diagram: %s
# Do not edit this file directly — changes will be overwritten on next compile.

`, diagramName)
}

// extraProviders are the providers only some diagrams need: random and time
// for generated passwords, time and azuread for Lustre Blob integration.
func (c *compiler) extraProviders() string {
	pw, blob, keys := c.generatesPasswords(), c.usesLustreBlob(), c.createsVaultKeys()
	var b strings.Builder
	if pw {
		b.WriteString(providerBlock("random"))
	}
	if pw || blob || keys {
		b.WriteString(providerBlock("time"))
	}
	if blob {
		b.WriteString(providerBlock("azuread"))
	}
	return b.String()
}

// providerBlock is one required_providers entry, from the versions package.
func providerBlock(name string) string {
	p := versions.Get(name)
	return "\n    " + p.Name + " = {\n      source  = \"" + p.Source + "\"\n      version = \"" + p.Constraint + "\"\n    }"
}
