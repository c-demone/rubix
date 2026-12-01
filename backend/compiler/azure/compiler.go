package azure

// Package azure compiles a Rubix IR Diagram into valid azurerm Terraform HCL.
//
// Entry point: Compiler.Compile(diagram) → files + address index
//
// The compiler walks the IR resource list and delegates each resource type
// to a dedicated generator function. Generators return HCL blocks as strings
// which are assembled into a single main.tf file alongside a providers.tf.
//
// Compile order matters for Terraform references:
//  1. Resource Group   — everything else references this
//  2. VNet             — subnets reference this
//  3. Subnets          — VMs/LBs reference these
//  4. Security Groups  — VMs reference these via edges
//  5. Load Balancers
//  6. Virtual Machines
//  7. Block Storage    — disk attachments reference VM + disk
//  8. Object Storage
//  9. File Shares

import (
	"fmt"
	"strings"

	base "github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	base.Register(ir.ProviderAzure, func() base.Compiler { return Compiler{} })
}

// Compiler is the Azure implementation of compiler.Compiler.
type Compiler struct{}

// Compile validates the diagram and generates Terraform files plus an index
// from Terraform address to IR resource id. Credentials never appear in the
// output: the deploy pipeline supplies them as ARM_* environment variables.
func (Compiler) Compile(diagram *ir.Diagram) (*base.Result, error) {
	if err := ir.Validate(diagram); err != nil {
		return nil, fmt.Errorf("IR validation failed: %w", err)
	}
	c := &compiler{diagram: *diagram, edges: buildEdgeIndex(diagram.Edges)}
	mainTF, err := c.generateMain()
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
		case ir.TypeVPC:
			add("azurerm_virtual_network", n)
		case ir.TypeSubnet:
			add("azurerm_subnet", n)
		case ir.TypeSecurityGroup:
			add("azurerm_network_security_group", n)
		case ir.TypeLoadBalancer:
			add("azurerm_public_ip", n+"_pip")
			add("azurerm_lb", n)
			add("azurerm_lb_backend_address_pool", n+"_pool")
			add("azurerm_lb_probe", n+"_probe")
			add("azurerm_lb_rule", n+"_rule")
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
		case ir.TypeFileShare:
			add("azurerm_storage_account", n+"_sa")
			add("azurerm_storage_share", n)
		}
	}
	return idx
}

// ── Internal compiler ─────────────────────────────────────────────────────────

type compiler struct {
	diagram ir.Diagram
	edges   edgeIndex

	needsSSHKeyVar bool // a Linux VM's ssh_key was not key text; emit variables.tf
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

// generateMain generates the full main.tf content by iterating resources
// in dependency order.
func (c *compiler) generateMain() (string, error) {
	var b strings.Builder

	b.WriteString(hclHeader(c.diagram.Metadata.Name))

	// Process in dependency order
	order := []ir.ResourceType{
		ir.TypeResourceGroup,
		ir.TypeVPC,
		ir.TypeSubnet,
		ir.TypeSecurityGroup,
		ir.TypeLoadBalancer,
		ir.TypeVirtualMachine,
		ir.TypeBlockStorage,
		ir.TypeObjectStorage,
		ir.TypeFileShare,
	}

	for _, resourceType := range order {
		for _, resource := range c.diagram.Resources {
			if resource.Type != resourceType {
				continue
			}
			hcl, err := c.generateResource(resource)
			if err != nil {
				return "", fmt.Errorf("resource %s (%s): %w", resource.ID, resource.Name, err)
			}
			b.WriteString(hcl)
			b.WriteString("\n")
		}
	}

	return b.String(), nil
}

// generateResource dispatches to the correct generator for each resource type.
func (c *compiler) generateResource(r ir.Resource) (string, error) {
	switch r.Type {
	case ir.TypeResourceGroup:
		return c.genResourceGroup(r), nil
	case ir.TypeVPC:
		return c.genVNet(r), nil
	case ir.TypeSubnet:
		return c.genSubnet(r), nil
	case ir.TypeSecurityGroup:
		return c.genSecurityGroup(r), nil
	case ir.TypeLoadBalancer:
		return c.genLoadBalancer(r), nil
	case ir.TypeVirtualMachine:
		return c.genVirtualMachine(r)
	case ir.TypeBlockStorage:
		return c.genManagedDisk(r), nil
	case ir.TypeObjectStorage:
		return c.genStorageAccount(r), nil
	case ir.TypeFileShare:
		return c.genFileShare(r), nil
	default:
		return "", fmt.Errorf("unsupported resource type: %s", r.Type)
	}
}

// generateProviders generates providers.tf with azurerm + required_providers.
// Credentials are intentionally omitted — the Terraform runner injects them
// as ARM_* environment variables so they never touch the filesystem.
func (c *compiler) generateProviders() string {
	return `terraform {
  required_version = ">= 1.5.0"

  required_providers {
    azurerm = {
      source  = "hashicorp/azurerm"
      version = "~> 3.100"
    }
  }
}

provider "azurerm" {
  features {}
}
`
}

// hclHeader writes a comment block at the top of main.tf.
func hclHeader(diagramName string) string {
	return fmt.Sprintf(`# Generated by Rubix
# Diagram: %s
# Do not edit this file directly — changes will be overwritten on next compile.

`, diagramName)
}
