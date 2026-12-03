package azure

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

func init() {
	register(ir.TypeResourceGroup, 10, nil, plain((*compiler).genResourceGroup))
	register(ir.TypeVPC, 20, nil, plain((*compiler).genVNet))
	register(ir.TypeSubnet, 30, nil, plain((*compiler).genSubnet))
	register(ir.TypeSecurityGroup, 40, nil, plain((*compiler).genSecurityGroup))
	// The backend pool associations use the NICs of the VMs it routes to.
	register(ir.TypeLoadBalancer, 50, graph.Out(ir.RelRoutesTo), plain((*compiler).genLoadBalancer))
}

// genResourceGroup generates an azurerm_resource_group block. Its location
// falls back to the diagram region like every other resource.
func (c *compiler) genResourceGroup(r ir.Resource) string {
	name := tfName(r.Name)
	hcl := fmt.Sprintf(`resource "azurerm_resource_group" %q {
  name     = %q
  location = %q

  tags = local.common_tags
}
`, name, r.Name, c.resolveRegion(r))

	// Locals block for common tags — generated once alongside the first RG.
	// All other resources reference local.common_tags.
	locals := fmt.Sprintf(`
locals {
  common_tags = merge(
    {
      ManagedBy = "Rubix"
      Diagram   = %q
    },
    var.extra_tags,
  )
}

variable "extra_tags" {
  type    = map(string)
  default = {}
}
`, r.Name)

	return hcl + locals
}

// genVNet generates an azurerm_virtual_network block.
func (c *compiler) genVNet(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties
	rgName := c.resolveResourceGroup(r)

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_virtual_network" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  address_space       = [%s]
`, name, r.Name, rgName, c.resolveRegion(r), strings.Join(quoteAll(append([]string{p.CIDRBlock}, p.AdditionalCIDRs...)), ", "))

	if len(p.DNSServers) > 0 {
		servers := make([]string, len(p.DNSServers))
		for i, s := range p.DNSServers {
			servers[i] = fmt.Sprintf("%q", s)
		}
		fmt.Fprintf(&b, "  dns_servers = [%s]\n", strings.Join(servers, ", "))
	}

	if p.EnableDDOSProtection {
		fmt.Fprintf(&b, `
  ddos_protection_plan {
    id     = "" # TODO: supply DDoS protection plan ID
    enable = true
  }
`)
	}

	fmt.Fprintf(&b, "\n  tags = local.common_tags\n}\n")
	return b.String()
}

// genSubnet generates an azurerm_subnet block.
func (c *compiler) genSubnet(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties
	rgName := c.resolveResourceGroup(r)

	// Find parent VNet from belongs_to edge or container_id
	vnetRef := c.resolveVNetRef(r)

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_subnet" %q {
  name                 = %q
  resource_group_name  = %s
  virtual_network_name = %s
  address_prefixes     = [%q]
`, name, r.Name, rgName, vnetRef, p.CIDRBlock)

	if len(p.ServiceEndpoints) > 0 {
		eps := make([]string, len(p.ServiceEndpoints))
		for i, ep := range p.ServiceEndpoints {
			eps[i] = fmt.Sprintf("%q", ep)
		}
		fmt.Fprintf(&b, "  service_endpoints = [%s]\n", strings.Join(eps, ", "))
	}

	if p.PrivateEndpointNetworkPolicies != "" {
		fmt.Fprintf(&b, "  private_endpoint_network_policies_enabled = %s\n",
			boolStr(p.PrivateEndpointNetworkPolicies == "Enabled"))
	}

	b.WriteString("}\n")
	return b.String()
}

// genSecurityGroup generates azurerm_network_security_group + rules.
func (c *compiler) genSecurityGroup(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_network_security_group" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
`, name, r.Name, c.resolveResourceGroup(r), c.resolveRegion(r))

	// Inline security rules
	priority := 100
	for _, rule := range p.IngressRules {
		ruleName := rule.Name
		if ruleName == "" {
			ruleName = fmt.Sprintf("inbound-%d", priority)
		}
		action := "Allow"
		if strings.EqualFold(rule.Action, "deny") {
			action = "Deny"
		}
		if rule.Priority > 0 {
			priority = rule.Priority
		}
		fmt.Fprintf(&b, `
  security_rule {
    name                       = %q
    priority                   = %d
    direction                  = "Inbound"
    access                     = %q
    protocol                   = %q
    source_port_range          = "*"
    destination_port_range     = %q
    source_address_prefix      = %q
    destination_address_prefix = "*"
  }
`, ruleName, priority, action, titleCase(rule.Protocol), portRange(rule.FromPort, rule.ToPort), rule.CIDR)
		priority += 10
	}

	priority = 100
	for _, rule := range p.EgressRules {
		ruleName := rule.Name
		if ruleName == "" {
			ruleName = fmt.Sprintf("outbound-%d", priority)
		}
		action := "Allow"
		if strings.EqualFold(rule.Action, "deny") {
			action = "Deny"
		}
		if rule.Priority > 0 {
			priority = rule.Priority
		}
		fmt.Fprintf(&b, `
  security_rule {
    name                       = %q
    priority                   = %d
    direction                  = "Outbound"
    access                     = %q
    protocol                   = %q
    source_port_range          = "*"
    destination_port_range     = %q
    source_address_prefix      = "*"
    destination_address_prefix = %q
  }
`, ruleName, priority, action, titleCase(rule.Protocol), portRange(rule.FromPort, rule.ToPort), rule.CIDR)
		priority += 10
	}

	fmt.Fprintf(&b, "\n  tags = local.common_tags\n}\n")
	return b.String()
}

// genLoadBalancer generates azurerm_lb + frontend config + backend pool.
func (c *compiler) genLoadBalancer(r ir.Resource) string {
	name := tfName(r.Name)
	p := r.Properties
	rgName := c.resolveResourceGroup(r)

	sku := "Standard"
	if p.LBSKU == ir.LBSKUBasic {
		sku = "Basic"
	}

	var b strings.Builder

	// Public IP for the LB frontend
	fmt.Fprintf(&b, `resource "azurerm_public_ip" "%s_pip" {
  name                = "%s-pip"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = %q

  tags = local.common_tags
}
`, name, r.Name, rgName, c.resolveRegion(r), sku)

	fmt.Fprintf(&b, `
resource "azurerm_lb" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  sku                 = %q

  frontend_ip_configuration {
    name                 = "frontend"
    public_ip_address_id = azurerm_public_ip.%s_pip.id
  }

  tags = local.common_tags
}
`, name, r.Name, rgName, c.resolveRegion(r), sku, name)

	// Backend address pool
	fmt.Fprintf(&b, `
resource "azurerm_lb_backend_address_pool" "%s_pool" {
  loadbalancer_id = azurerm_lb.%s.id
  name            = "%s-pool"
}
`, name, name, r.Name)

	// Health probe
	protocol := "Tcp"
	port := p.Port
	if port == 0 {
		port = 80
	}
	if p.HealthCheckPath != "" {
		protocol = "Http"
	}

	fmt.Fprintf(&b, `
resource "azurerm_lb_probe" "%s_probe" {
  loadbalancer_id = azurerm_lb.%s.id
  name            = "%s-probe"
  protocol        = %q
  port            = %d
`, name, name, r.Name, protocol, port)

	if p.HealthCheckPath != "" {
		fmt.Fprintf(&b, "  request_path    = %q\n", p.HealthCheckPath)
	}
	b.WriteString("}\n")

	// Load balancing rule
	lbProtocol := "Tcp"
	if p.Protocol != "" {
		lbProtocol = titleCase(p.Protocol)
	}
	fmt.Fprintf(&b, `
resource "azurerm_lb_rule" "%s_rule" {
  loadbalancer_id                = azurerm_lb.%s.id
  name                           = "%s-rule"
  protocol                       = %q
  frontend_port                  = %d
  backend_port                   = %d
  frontend_ip_configuration_name = "frontend"
  backend_address_pool_ids       = [azurerm_lb_backend_address_pool.%s_pool.id]
  probe_id                       = azurerm_lb_probe.%s_probe.id
}
`, name, name, r.Name, lbProtocol, port, port, name, name)

	// Associate NICs of all routes_to VMs with backend pool
	for _, edge := range c.edgesFrom(r.ID) {
		if edge.Relationship == ir.RelRoutesTo {
			vm := c.resourceByID(edge.Target)
			if vm != nil {
				vmName := tfName(vm.Name)
				fmt.Fprintf(&b, `
resource "azurerm_network_interface_backend_address_pool_association" "%s_%s" {
  network_interface_id    = azurerm_network_interface.%s_nic.id
  ip_configuration_name   = "internal"
  backend_address_pool_id = azurerm_lb_backend_address_pool.%s_pool.id
}
`, name, vmName, vmName, name)
			}
		}
	}

	return b.String()
}

// ── Network helpers ───────────────────────────────────────────────────────────

// resolveVNetRef returns the Terraform virtual_network_name reference for a subnet.
func (c *compiler) resolveVNetRef(r ir.Resource) string {
	edge := c.findEdge(r.ID, ir.RelBelongsTo)
	if edge != nil {
		vnet := c.resourceByID(edge.Target)
		if vnet != nil && vnet.Type == ir.TypeVPC {
			return fmt.Sprintf("azurerm_virtual_network.%s.name", tfName(vnet.Name))
		}
	}
	if r.ContainerID != "" {
		container := c.resourceByID(r.ContainerID)
		if container != nil && container.Type == ir.TypeVPC {
			return fmt.Sprintf("azurerm_virtual_network.%s.name", tfName(container.Name))
		}
	}
	return `"" # ERROR: no VNet found — add a belongs_to edge from subnet to VNet`
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func titleCase(s string) string {
	if s == "" || s == "*" {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func quoteAll(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

// portRange renders an NSG destination port range. from 0 (or equal to to)
// means the single port to; both 0 means any port.
func portRange(from, to int) string {
	switch {
	case from == 0 && to == 0:
		return "*"
	case from == 0 || from == to:
		return fmt.Sprint(to)
	default:
		return fmt.Sprintf("%d-%d", from, to)
	}
}
