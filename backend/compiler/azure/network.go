package azure

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
)

func init() {
	register(ir.TypeResourceGroup, 10, nil, plain((*compiler).genResourceGroup))
	register(ir.TypeVPC, 20, nil, plain((*compiler).genVNet))
	// The NSG association uses the NSG the subnet is protected by.
	register(ir.TypeSubnet, 30, graph.Out(ir.RelProtectedBy), plain((*compiler).genSubnet))
	register(ir.TypeSecurityGroup, 40, nil, plain((*compiler).genSecurityGroup))
	// The subnet associations use the subnets that send traffic through it.
	register(ir.TypeNATGateway, 45, graph.In(ir.RelEgressVia, "serves"), plain((*compiler).genNATGateway))
	register(ir.TypeFirewall, 44, nil, plain((*compiler).genFirewall))
	register(ir.TypeBastion, 47, nil, plain((*compiler).genBastion))
	register(ir.TypeRouteTable, 46, graph.In(ir.RelRoutedBy, "routes"), plain((*compiler).genRouteTable))
	// The backend pool associations use the NICs of the VMs it routes to.
	register(ir.TypeLoadBalancer, 50, lbNeeds, plain((*compiler).genLoadBalancer))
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

	// Locals block for common tags, generated once, with the diagram's first
	// resource group (a second one used to repeat it, which the engine
	// rejects). All other resources reference local.common_tags.
	if !c.firstResourceGroup(r) {
		return hcl
	}
	locals := fmt.Sprintf(`
locals {
  common_tags = merge(
    {
      ManagedBy = "Rubix"
      Diagram   = %q
    },%s
    var.extra_tags,
  )
}

variable "extra_tags" {
  type    = map(string)
  default = {}
}
`, r.Name, diagramTags(c.diagram.Metadata.Tags))

	return hcl + locals
}

// firstResourceGroup reports whether r is the diagram's first resource group.
func (c *compiler) firstResourceGroup(r ir.Resource) bool {
	for _, x := range c.diagram.Resources {
		if x.Type == ir.TypeResourceGroup {
			return x.ID == r.ID
		}
	}
	return false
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

// peerings lists the peered VNet pairs in edge order, each pair once. The
// validator refuses self-peering and a second edge between the same pair.
//
// Peerings are edges, not resources, and a ring of peerings (hub and spokes
// peered to each other) is fine, so they aren't in the resource graph: they're
// written after every resource, when both VNets exist.
func (c *compiler) peerings() [][2]ir.Resource {
	var out [][2]ir.Resource
	for _, e := range c.diagram.Edges {
		if e.Relationship != ir.RelPeeredWith {
			continue
		}
		a, b := c.resourceByID(e.Source), c.resourceByID(e.Target)
		if a != nil && b != nil && a.Type == ir.TypeVPC && b.Type == ir.TypeVPC && a.ID != b.ID {
			out = append(out, [2]ir.Resource{*a, *b})
		}
	}
	return out
}

// genPeering writes one direction of a peering: Azure needs a peering on each
// VNet. Traffic between the two VNets is allowed, and so is traffic a virtual
// appliance forwards across it (a hub firewall routing spoke to spoke); NSGs
// still decide what gets through. Gateway transit stays off: Rubix has no
// VPN or ExpressRoute gateways yet.
func (c *compiler) genPeering(local, remote ir.Resource) string {
	l, r := tfName(local.Name), tfName(remote.Name)
	return fmt.Sprintf(`resource "azurerm_virtual_network_peering" "%s_to_%s" {
  name                         = %q
  resource_group_name          = %s
  virtual_network_name         = azurerm_virtual_network.%s.name
  remote_virtual_network_id    = azurerm_virtual_network.%s.id
  allow_virtual_network_access = true
  allow_forwarded_traffic      = true
  allow_gateway_transit        = false
  use_remote_gateways          = false
}
`, l, r, "peer-"+local.Name+"-to-"+remote.Name, c.resolveResourceGroup(local), l, r)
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
	// Azure Bastion is hardened by Azure, and an NSG on its subnet needs
	// Bastion's own rules; Rubix doesn't ask for one there.
	if r.Name == ir.BastionSubnetName && c.findEdge(r.ID, ir.RelProtectedBy) == nil {
		b.WriteString("  #checkov:skip=CKV2_AZURE_31:AzureBastionSubnet is hardened by Azure; an NSG there needs Bastion's own rules\n")
	}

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

	// protected_by edges attach the NSG to the subnet. Azure applies it to
	// every network interface in the subnet, alongside each NIC's own NSG.
	for _, e := range c.edgesFrom(r.ID) {
		if e.Relationship != ir.RelProtectedBy {
			continue
		}
		if nsg := c.resourceByID(e.Target); nsg != nil && nsg.Type == ir.TypeSecurityGroup {
			fmt.Fprintf(&b, `
resource "azurerm_subnet_network_security_group_association" "%s_%s" {
  subnet_id                 = azurerm_subnet.%s.id
  network_security_group_id = azurerm_network_security_group.%s.id
}
`, name, tfName(nsg.Name), name, tfName(nsg.Name))
		}
	}
	return b.String()
}

// genSecurityGroup generates azurerm_network_security_group + rules.
func (c *compiler) genSecurityGroup(r ir.Resource) string {
	name := tfName(r.Name)

	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_network_security_group" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
`, name, r.Name, c.resolveResourceGroup(r), c.resolveRegion(r))

	// Inline security rules. netmodel.CustomRules is the one place that
	// turns diagram rules into Azure rules (names, priorities, prefixes), so
	// what is deployed is exactly what the network model evaluates.
	for _, rule := range netmodel.CustomRules(r) {
		access := "Deny"
		if rule.Allow {
			access = "Allow"
		}
		fmt.Fprintf(&b, `
  security_rule {
    name                       = %q
    priority                   = %d
    direction                  = %q
    access                     = %q
    protocol                   = %q
    source_port_range          = "*"
    destination_port_range     = %q
    source_address_prefix      = %q
    destination_address_prefix = %q
  }
`, rule.Name, rule.Priority, rule.Direction, access, rule.Protocol, rule.Ports(), rule.Source, rule.Dest)
	}

	fmt.Fprintf(&b, "\n  tags = local.common_tags\n}\n")
	return b.String()
}

// genNATGateway generates a NAT gateway with its own static public IP, and
// associates every subnet that has an egress_via edge to it. Outbound
// traffic from those subnets leaves from that one fixed address, which
// takes precedence over VM public IPs and default outbound access.
func (c *compiler) genNATGateway(r ir.Resource) string {
	name := tfName(r.Name)
	rg, region := c.resolveResourceGroup(r), c.resolveRegion(r)
	idle := r.Properties.IdleTimeoutMinutes
	if idle == 0 {
		idle = 4
	}
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_public_ip" "%s_pip" {
  name                = "%s-pip"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = "Standard"

  tags = local.common_tags
}

resource "azurerm_nat_gateway" %q {
  name                    = %q
  resource_group_name     = %s
  location                = %q
  sku_name                = "Standard"
  idle_timeout_in_minutes = %d

  tags = local.common_tags
}

resource "azurerm_nat_gateway_public_ip_association" "%s_pip" {
  nat_gateway_id       = azurerm_nat_gateway.%s.id
  public_ip_address_id = azurerm_public_ip.%s_pip.id
}
`, name, r.Name, rg, region, name, r.Name, rg, region, idle, name, name, name)

	for _, e := range c.edgesTo(r.ID) {
		if e.Relationship != ir.RelEgressVia {
			continue
		}
		if sn := c.resourceByID(e.Source); sn != nil && sn.Type == ir.TypeSubnet {
			fmt.Fprintf(&b, `
resource "azurerm_subnet_nat_gateway_association" "%s_%s" {
  subnet_id      = azurerm_subnet.%s.id
  nat_gateway_id = azurerm_nat_gateway.%s.id
}
`, tfName(sn.Name), name, tfName(sn.Name), name)
		}
	}
	return b.String()
}

// genRouteTable writes the route table with its routes, and one association
// per subnet that uses it.
func (c *compiler) genRouteTable(r ir.Resource) string {
	name := tfName(r.Name)
	var b strings.Builder
	fmt.Fprintf(&b, `resource "azurerm_route_table" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
`, name, r.Name, c.resolveResourceGroup(r), c.resolveRegion(r))
	for _, rt := range r.Properties.Routes {
		// Aligned the way terraform fmt would.
		w := len("address_prefix")
		if rt.NextHopType == ir.NextHopVirtualAppliance {
			w = len("next_hop_in_ip_address")
		}
		fmt.Fprintf(&b, "\n  route {\n    %-*s = %q\n    %-*s = %q\n    %-*s = %q\n",
			w, "name", rt.Name, w, "address_prefix", rt.AddressPrefix, w, "next_hop_type", rt.NextHopType)
		if rt.NextHopType == ir.NextHopVirtualAppliance {
			if fw := c.resourceByID(rt.NextHopFirewall); fw != nil && fw.Type == ir.TypeFirewall {
				fmt.Fprintf(&b, "    next_hop_in_ip_address = azurerm_firewall.%s.ip_configuration[0].private_ip_address\n", tfName(fw.Name))
			} else if fw != nil && fw.Type == ir.TypeExistingVNet {
				fmt.Fprintf(&b, "    next_hop_in_ip_address = %q\n", fw.Properties.HubFirewallIP)
			} else {
				fmt.Fprintf(&b, "    next_hop_in_ip_address = %q\n", rt.NextHopIP)
			}
		}
		b.WriteString("  }\n")
	}
	b.WriteString(`
  tags = local.common_tags
}
`)
	for _, e := range c.edgesTo(r.ID) {
		if e.Relationship != ir.RelRoutedBy {
			continue
		}
		if sn := c.resourceByID(e.Source); sn != nil && sn.Type == ir.TypeSubnet {
			fmt.Fprintf(&b, `
resource "azurerm_subnet_route_table_association" "%s_%s" {
  subnet_id      = azurerm_subnet.%s.id
  route_table_id = azurerm_route_table.%s.id
}
`, tfName(sn.Name), name, tfName(sn.Name), name)
		}
	}
	return b.String()
}

// FirewallTier is an Azure Firewall's tier as Azure names it (Basic,
// Standard, Premium), for the compiler and the price lookup.
func FirewallTier(r ir.Resource) string { return firewallTier(r.Properties) }

// firewallTier maps the IR tier to Azure's name.
func firewallTier(p ir.Properties) string {
	switch p.FirewallTier {
	case "basic":
		return "Basic"
	case "premium":
		return "Premium"
	}
	return "Standard"
}

// threatIntel is the policy's threat intelligence mode: alert and deny by
// default, alert only on Basic (which can't deny).
func threatIntel(p ir.Properties) string {
	if p.ThreatIntelMode != "" {
		return p.ThreatIntelMode
	}
	if p.FirewallTier == "basic" {
		return "Alert"
	}
	return "Deny"
}

// firewallMgmtSubnet finds the AzureFirewallManagementSubnet next to a
// firewall's subnet, which a Basic firewall needs.
func (c *compiler) firewallMgmtSubnet(fw ir.Resource) *ir.Resource {
	sn := c.resourceByID(fw.ContainerID)
	if sn == nil {
		return nil
	}
	for i, r := range c.diagram.Resources {
		if r.Type == ir.TypeSubnet && r.Name == ir.FirewallManagementSubnetName && c.resolveVNetRef(r) == c.resolveVNetRef(*sn) {
			return &c.diagram.Resources[i]
		}
	}
	return nil
}

// genFirewall writes an Azure Firewall: its public IP, a firewall policy
// (where the rules live), the firewall, and one rule collection group with a
// collection per kind of rule. Basic firewalls also get a management IP.
func (c *compiler) genFirewall(r ir.Resource) string {
	n := tfName(r.Name)
	p := r.Properties
	rg, region := c.resolveResourceGroup(r), c.resolveRegion(r)
	tier := firewallTier(p)
	pip := func(suffix string) string {
		return fmt.Sprintf(`resource "azurerm_public_ip" "%s%s" {
  name                = "%s%s"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = "Standard"

  tags = local.common_tags
}

`, n, strings.ReplaceAll(suffix, "-", "_"), r.Name, suffix, rg, region)
	}
	var b strings.Builder
	b.WriteString(pip("-pip"))
	mgmt := c.firewallMgmtSubnet(r)
	if tier == "Basic" && mgmt != nil {
		b.WriteString(pip("-mgmt-pip"))
	}
	// Intrusion detection (IDPS) is Premium-only; Premium gets it in deny mode.
	idps := "  #checkov:skip=CKV_AZURE_220:IDPS needs the Premium tier\n"
	if tier == "Premium" {
		idps = "\n  intrusion_detection {\n    mode = \"Deny\"\n  }\n"
	}
	fmt.Fprintf(&b, `resource "azurerm_firewall_policy" "%s_policy" {
  name                     = "%s-policy"
  resource_group_name      = %s
  location                 = %q
  sku                      = %q
  threat_intelligence_mode = %q
%s
  tags = local.common_tags
}

resource "azurerm_firewall" %q {
  #checkov:skip=CKV_AZURE_216:threat intelligence is set in the firewall policy, which overrides the firewall's own setting
  name                = %q
  resource_group_name = %s
  location            = %q
  sku_name            = "AZFW_VNet"
  sku_tier            = %q
  firewall_policy_id  = azurerm_firewall_policy.%s_policy.id

  ip_configuration {
    name                 = "configuration"
    subnet_id            = %s
    public_ip_address_id = azurerm_public_ip.%s_pip.id
  }
`, n, r.Name, rg, region, tier, threatIntel(p), idps, n, r.Name, rg, region, tier, n, c.resolveSubnetRef(r), n)
	if tier == "Basic" && mgmt != nil {
		fmt.Fprintf(&b, `
  management_ip_configuration {
    name                 = "management"
    subnet_id            = azurerm_subnet.%s.id
    public_ip_address_id = azurerm_public_ip.%s_mgmt_pip.id
  }
`, tfName(mgmt.Name), n)
	}
	b.WriteString(`
  tags = local.common_tags
}
`)
	if len(p.FirewallRules) == 0 {
		return b.String()
	}

	list := func(xs ...string) string {
		q := make([]string, len(xs))
		for i, x := range xs {
			q[i] = fmt.Sprintf("%q", x)
		}
		return "[" + strings.Join(q, ", ") + "]"
	}
	byKind := func(kind string) []ir.FirewallRule {
		var out []ir.FirewallRule
		for _, fr := range p.FirewallRules {
			if fr.Kind == kind {
				out = append(out, fr)
			}
		}
		return out
	}
	ports := func(s string) string {
		from, to, err := ir.ParsePorts(s)
		switch {
		case err != nil || from == 0:
			return "*"
		case from == to:
			return fmt.Sprint(from)
		}
		return fmt.Sprintf("%d-%d", from, to)
	}
	fmt.Fprintf(&b, `
resource "azurerm_firewall_policy_rule_collection_group" "%s_rules" {
  name               = "%s-rules"
  firewall_policy_id = azurerm_firewall_policy.%s_policy.id
  priority           = 100
`, n, r.Name, n)
	if rules := byKind(ir.FirewallRuleDNAT); len(rules) > 0 {
		b.WriteString(`
  nat_rule_collection {
    name     = "dnat"
    priority = 100
    action   = "Dnat"
`)
		for _, fr := range rules {
			fmt.Fprintf(&b, `
    rule {
      name                = %q
      protocols           = %s
      source_addresses    = %s
      destination_address = azurerm_public_ip.%s_pip.ip_address
      destination_ports   = %s
      translated_address  = %q
      translated_port     = %d
    }
`, fr.Name, list(strings.ToUpper(fr.Protocol)), list(fr.Source), n, list(ports(fr.Ports)), fr.TranslatedAddress, fr.TranslatedPort)
		}
		b.WriteString("  }\n")
	}
	if rules := byKind(ir.FirewallRuleNetwork); len(rules) > 0 {
		b.WriteString(`
  network_rule_collection {
    name     = "network"
    priority = 200
    action   = "Allow"
`)
		for _, fr := range rules {
			proto := strings.ToUpper(fr.Protocol)
			if proto == "ANY" {
				proto = "Any"
			}
			fmt.Fprintf(&b, `
    rule {
      name                  = %q
      protocols             = %s
      source_addresses      = %s
      destination_addresses = %s
      destination_ports     = %s
    }
`, fr.Name, list(proto), list(fr.Source), list(fr.Destination), list(ports(fr.Ports)))
		}
		b.WriteString("  }\n")
	}
	if rules := byKind(ir.FirewallRuleApplication); len(rules) > 0 {
		b.WriteString(`
  application_rule_collection {
    name     = "application"
    priority = 300
    action   = "Allow"
`)
		for _, fr := range rules {
			typ, port := "Https", 443
			if fr.Protocol == "http" {
				typ, port = "Http", 80
			}
			fmt.Fprintf(&b, `
    rule {
      name              = %q
      source_addresses  = %s
      destination_fqdns = %s

      protocols {
        type = %q
        port = %d
      }
    }
`, fr.Name, list(fr.Source), list(fr.FQDNs...), typ, port)
		}
		b.WriteString("  }\n")
	}
	b.WriteString("}\n")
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

	// The frontend: a public IP, or for an internal load balancer a private
	// address in its subnet (fixed when private_ip is set).
	frontend := fmt.Sprintf("    public_ip_address_id = azurerm_public_ip.%s_pip.id\n", name)
	if p.Internal {
		alloc := "\"Dynamic\""
		if p.PrivateIP != "" {
			alloc = fmt.Sprintf("\"Static\"\n    private_ip_address            = %q", p.PrivateIP)
		}
		frontend = fmt.Sprintf("    subnet_id                     = %s\n    private_ip_address_allocation = %s\n", c.resolveSubnetRef(r), alloc)
	} else {
		fmt.Fprintf(&b, `resource "azurerm_public_ip" "%s_pip" {
  name                = "%s-pip"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = %q

  tags = local.common_tags
}

`, name, r.Name, rgName, c.resolveRegion(r), sku)
	}
	// Align "name" with the frontend's other attributes, as terraform fmt would.
	nameAlign := "name                 "
	if p.Internal {
		nameAlign = "name                          "
	}

	fmt.Fprintf(&b, `resource "azurerm_lb" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  sku                 = %q

  frontend_ip_configuration {
    %s= "frontend"
%s  }

  tags = local.common_tags
}
`, name, r.Name, rgName, c.resolveRegion(r), sku, nameAlign, frontend)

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
			if vm != nil && vm.Type == ir.TypeVirtualMachine { // scale sets join the pool themselves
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

// bastionVNet is the virtual network a Bastion serves: its own container, or
// its subnet's.
func (c *compiler) bastionVNet(r ir.Resource) *ir.Resource {
	cont := c.resourceByID(r.ContainerID)
	if cont != nil && cont.Type == ir.TypeSubnet {
		if e := c.findEdge(cont.ID, ir.RelBelongsTo); e != nil {
			cont = c.resourceByID(e.Target)
		} else {
			cont = c.resourceByID(cont.ContainerID)
		}
	}
	if cont == nil || cont.Type != ir.TypeVPC {
		return nil
	}
	return cont
}

// genBastion writes an Azure Bastion host and, except for the Developer SKU,
// its Standard public IP. Developer has no subnet or IP: it names the VNet.
func (c *compiler) genBastion(r ir.Resource) string {
	n := tfName(r.Name)
	p := r.Properties
	rg, region := c.resolveResourceGroup(r), c.resolveRegion(r)
	sku := ir.BastionSKUOf(r)
	var b strings.Builder
	if sku == ir.BastionDeveloper {
		vnet := `"" # ERROR: no virtual network found`
		if v := c.bastionVNet(r); v != nil {
			vnet = fmt.Sprintf("azurerm_virtual_network.%s.id", tfName(v.Name))
		}
		fmt.Fprintf(&b, `resource "azurerm_bastion_host" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  sku                 = "Developer"
  virtual_network_id  = %s

  tags = local.common_tags
}
`, n, r.Name, rg, region, vnet)
		return b.String()
	}
	fmt.Fprintf(&b, `resource "azurerm_public_ip" "%s_pip" {
  name                = "%s-pip"
  resource_group_name = %s
  location            = %q
  allocation_method   = "Static"
  sku                 = "Standard"

  tags = local.common_tags
}

resource "azurerm_bastion_host" %q {
  name                = %q
  resource_group_name = %s
  location            = %q
  sku                 = %q
`, n, r.Name, rg, region, n, r.Name, rg, region, titleCase(sku))
	if p.BastionTunneling && ir.BastionTunnels(sku) {
		b.WriteString("  tunneling_enabled   = true\n")
	}
	fmt.Fprintf(&b, `
  ip_configuration {
    name                 = "configuration"
    subnet_id            = %s
    public_ip_address_id = azurerm_public_ip.%s_pip.id
  }

  tags = local.common_tags
}
`, c.resolveSubnetRef(r), n)
	return b.String()
}

// diagramTags writes the diagram's own tags as a map literal for
// local.common_tags, or nothing.
func diagramTags(tags map[string]string) string {
	if len(tags) == 0 {
		return ""
	}
	return "\n    " + tagMap(tags, "    ") + ","
}

// tagMap is an HCL object of tags, keys quoted and sorted.
func tagMap(tags map[string]string, indent string) string {
	keys := make([]string, 0, len(tags))
	for k := range tags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("{\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "%s  %q = %q\n", indent, k, tags[k])
	}
	b.WriteString(indent + "}")
	return b.String()
}

var tagsLine = regexp.MustCompile(`(?m)^[ \t]*tags = local\.common_tags$`)

// withTags adds a resource's own tags, and those of the resource group it
// sits in, to the tags lines of its blocks.
func (c *compiler) withTags(r ir.Resource, hcl string) string {
	extra := map[string]string{}
	if rg := c.resourceGroupOf(r); rg != nil && rg.ID != r.ID {
		for k, v := range rg.Properties.Tags {
			extra[k] = v
		}
	}
	for k, v := range r.Properties.Tags {
		extra[k] = v
	}
	if len(extra) == 0 {
		return hcl
	}
	return tagsLine.ReplaceAllStringFunc(hcl, func(line string) string {
		indent := line[:strings.Index(line, "tags")]
		return indent + "tags = merge(local.common_tags, " + tagMap(extra, indent) + ")"
	})
}

// resourceGroupOf is the resource group r deploys into (r itself for a group).
func (c *compiler) resourceGroupOf(r ir.Resource) *ir.Resource {
	return c.resourceByID(ir.GroupIn(r.ID, func(id string) (ir.Resource, bool) {
		if x := c.resourceByID(id); x != nil {
			return *x, true
		}
		return ir.Resource{}, false
	}))
}
