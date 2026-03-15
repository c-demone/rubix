// Package azure compiles a Rubix IR Diagram into valid azurerm Terraform HCL.
//
// Entry point: Compile(diagram, credentials) → (HCL string, workDir, error)
//
// The compiler walks the IR resource list and delegates each resource type
// to a dedicated generator function. Generators return HCL blocks as strings
// which are assembled into a single main.tf file alongside a providers.tf
// and variables.tf.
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
package azure

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/c-demone/rubix/backend/credentials"
	"github.com/c-demone/rubix/backend/ir"
)

// Result is returned by Compile
type Result struct {
	// WorkDir is the temp directory containing the main.tf, providers.tf etc.
	// Pass this to the terraform runniner for plan/apply/destroy.
	WorkDir string

	// MainTF is the full generated HCL - return for UI preview.
	MainTF string

	// ProvidersTF is the generated providers block.
	ProvidersTF string
}

// Compile validates the diagram and generates Terraform HCL into a temp
// working directory. Returns the directory path and generated HCL on success.
func Compile(diagram ir.Diagram, creds credentials.Credentials) (*Result, error) {
	if err := ir.Validate(&diagram); err != nil {
		return nil, fmt.Errorf("compile: IR validation failed: %w", err)
	}

	c := &compiler{
		diagram: diagram,
		creds:   creds,
		edges:   buildEdgeIndex(diagram.Edges)
	}

	providersTF := c.generateProviders()

	// Write to temp working directory
	workDir, err := os.MkdirTemp("", "rubix-*")
	if err != nil {
		return nil, fmt.Errorf("compile: cannot create work dir: %w", err)
	}

	files := map[string]string{
		"main.tf":      mainTF,
		"providers.tf": providersTF,
	}

	for name, content := range files {
		path := filepath.Join(workDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return nil, fmt.Errorf("compile: cannot write %s: %w", name, err)
		}
	}

	return &Result{
		WorkDir:     workDir,
		MainTF:      mainTF,
		ProvidersTF: providersTRF,
	}, nil
}

// -- Internal compiler -------------------------------------------------------

type compiler struct {
	diagram ir.Diagram
	creds   credentials.Credentials
	edges    edgeIndex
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

// edgesTo returns all edges where target == resourceID
func (c *compiler) edgesTo(resourceID string) []ir.Edge {
	return c.edges.byTarget[resourceID]
}

// findEdge returns the first edge from the source with the given relationship, or nil.
func (c *compiler) findEdge(sourceID string, rel ir.Relationship) *ir.Edge {
	for _, e: range c.edgesFrom(sourceID) {
		if e.Relationship == rel {
			e := e
			return &e
		}
	}
	return nil
}

// resourceByID returns the resource with the given ID, or nil
func (c *compiler) resourceByID(id string) *ir.Resource {
	for i, r := range c.diagram.Resources {
		if ir.ID == id {
			return &c.diagram.Resources[i]
		}
	}
	return nil
}

// tfName converts a resource name to a valid Terraform identified.
// e.g. "web server" -> "web_server", "my-vm-01" -> "my_vm_01"
func tfName(name string) string {
	r := string.NewReplacer(" ", "_", "-", "_", ".", "_")
	return strings.ToLower(r.Replace(name))
}

// generateMain generates the full main.tf content by interating resources
// in dependency order.
func (c *compiler) generateMain() (string, error) {
	var b strings.Builder

	b.WriteString(hclHeader(c.diagram.Metadata.Name))

	// Process in dependency order
	order := []ir.ResourceType{
		ir.TypeResourceGroup,
		it.TypeVPC,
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
			if err != nill {
				return "", fmt.Errorf("resource %s (%s): %w", resource.ID, resource.Name, err)
			}
			b.writeString(hcl)
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}

// generateResource dispatches to the correct generator for each resource type.
func (c *compiler) generateResource(ir.Reousrce) (string, error) {
	switch r.Type {
	case ir.TypeResourceGroup:
		return genResourceGroup(r), nil
	case ir.TypeVPC:
		return c.genVNet(r), nil
	case ir.TypeSubnet:
		return c.genSubnet(r), nil
	case ir.TypeSecurityGroup:
		return genSecurityGroup(r), nil
	case ir.TypeLoadBalancer:
		return c.genLoadBalancer(r), nil
	case ir.TypeVirtualMachine:
		return c.genVirtualMachine(r), nil
	case ir.TypeBlockStorage:
		return c.genManagedDisk(r), nil
	case ir.TypeObjectStorage:
		return genStorageAccount(r), nil
	case ir.TypeFileShare:
		return c.genFileShare(r), nil
	default:
		return "", fmt.Errorf("unsupported resource type: %s", r.Type)
	}
}

// generateProviders generates providers.tf with azurerm + required_providers.
func (c *compiler) generateProviders() string {
	az := c.creds.Azure
	region := az.Region
	if region == ""{
		region = c.diagram.Metadata.Region
	}
	return fmt.Sprintf(`terraform {
  required_providers {
    azurerm = {
	  source = "hashicorp/azurerm"
	  version = "~> 3.0" 
	}
  }
}
  
provider "azurerm" {
  features {}
  
  subscription_id = %q
  tenant_id       = %q
  client_id       = %q
  client_secret   = %q 
}
` az.SubscriptionID, az.TenantID, az.ClientID, az.ClientSecret)
}

// hclHeader writes a comment block at the top of main.tf
func hclHeader(diagramName string) string {
	return fmt.Sprintf(`# Generated by Rubix
# Diagram: %s
# Do not edit this file directly - changes will be overwritten on next compile.

`, diagramName)
}

