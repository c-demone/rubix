package azure

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// allowRule is one line of the firewall rules a spoke needs from the owner of
// the hub it sends its traffic through.
type allowRule struct {
	from, to, port, why string
}

// updateHosts are what each image's package manager uses, over HTTP: packages
// are signed, and the Azure images point at these mirrors.
// Windows uses Azure Firewall's WindowsUpdate FQDN tag and Azure's activation
// server.
var updateHosts = map[string]struct {
	name, port string
	hosts      []string
}{
	"ubuntu":  {"Ubuntu updates", "HTTP 80", []string{"azure.archive.ubuntu.com", "archive.ubuntu.com", "security.ubuntu.com"}},
	"debian":  {"Debian updates", "HTTP 80", []string{"debian-archive.trafficmanager.net", "deb.debian.org"}},
	"rhel":    {"Red Hat updates (Azure's own servers)", "HTTPS 443", []string{"rhui4-1.microsoft.com"}},
	"windows": {"Windows updates", "HTTP 80, HTTPS 443", []string{"FQDN tag: WindowsUpdate"}},
}

// routedToHub says whether a subnet's internet traffic goes to a firewall in
// the hub: its route table's 0.0.0.0/0 route names the hub, or an address in it.
// A secured Virtual WAN hub gives its networks that route, unless a route table
// overrides it.
func (c *compiler) routedToHub(subnet, hub ir.Resource) bool {
	learned := hub.Properties.HubSecured
	for _, e := range c.edgesFrom(subnet.ID) {
		rt := c.resourceByID(e.Target)
		if e.Relationship != ir.RelRoutedBy || rt == nil {
			continue
		}
		for _, r := range rt.Properties.Routes {
			if r.AddressPrefix != "0.0.0.0/0" {
				continue
			}
			learned = false
			if r.NextHopType != ir.NextHopVirtualAppliance {
				continue
			}
			if r.NextHopFirewall == hub.ID {
				return true
			}
			ip, err := netip.ParseAddr(r.NextHopIP)
			for _, s := range append([]string{hub.Properties.CIDRBlock}, hub.Properties.AdditionalCIDRs...) {
				if p, perr := netip.ParsePrefix(s); err == nil && perr == nil && p.Contains(ip) {
					return true
				}
			}
		}
	}
	return learned
}

// subnetOf is the subnet a VM, scale set or load balancer sits in.
func (c *compiler) subnetOf(r ir.Resource) *ir.Resource {
	for _, e := range c.edgesFrom(r.ID) {
		if s := c.resourceByID(e.Target); e.Relationship == ir.RelDeployedIn && s != nil && s.Type == ir.TypeSubnet {
			return s
		}
	}
	if s := c.resourceByID(r.ContainerID); s != nil && s.Type == ir.TypeSubnet {
		return s
	}
	return nil
}

// firewallRequest works out what a spoke needs the hub's firewall to allow:
// out, for the machines in subnets that send their traffic to it; and in, for
// the internal load balancers in the spoke. It says only what the diagram
// shows, plus what the author typed in firewall_allow.
func (c *compiler) firewallRequest(spoke, hub ir.Resource) (out, in []allowRule) {
	seen := map[allowRule]bool{}
	add := func(list *[]allowRule, r allowRule) {
		if !seen[r] {
			seen[r] = true
			*list = append(*list, r)
		}
	}
	private := map[string]bool{} // reached through a private endpoint, so not through the firewall
	for _, e := range c.diagram.Edges {
		if e.Relationship == ir.RelPrivateLinkTo {
			private[e.Target] = true
		}
	}
	inSpoke := func(s *ir.Resource) bool { return s != nil && c.subnetInVNet(*s, spoke.ID) }
	routed := []string{} // address ranges of the subnets that use the firewall
	for _, s := range c.diagram.Resources {
		if s.Type == ir.TypeSubnet && inSpoke(&s) && c.routedToHub(s, hub) {
			routed = append(routed, s.Properties.CIDRBlock)
		}
	}
	for _, r := range c.diagram.Resources {
		s := c.subnetOf(r)
		if !inSpoke(s) {
			continue
		}
		p := r.Properties
		if r.Type == ir.TypeLoadBalancer && p.Internal && c.routedToHub(*s, hub) {
			to, port, proto := p.PrivateIP, p.Port, strings.ToUpper(p.Protocol)
			if to == "" {
				to = s.Properties.CIDRBlock
			}
			if port == 0 {
				port = 80
			}
			if proto == "" {
				proto = "TCP"
			}
			add(&in, allowRule{"whoever uses it", to, fmt.Sprintf("%s %d", proto, port), r.Name})
		}
		if (r.Type != ir.TypeVirtualMachine && r.Type != ir.TypeScaleSet) || !c.routedToHub(*s, hub) {
			continue
		}
		from := s.Properties.CIDRBlock
		windows := strings.HasPrefix(p.OS, "windows")
		if u, ok := updateHosts[strings.SplitN(p.OS, "-", 2)[0]]; ok && p.ImageID == "" && p.ImageURN == "" {
			for _, h := range u.hosts {
				add(&out, allowRule{from, h, u.port, u.name})
			}
		}
		if windows {
			add(&out, allowRule{from, "azkms.core.windows.net", "TCP 1688", "Windows activation"})
		}
		if p.EntraLogin {
			hosts := []string{"packages.microsoft.com", "login.microsoftonline.com", "pas.windows.net"}
			if windows {
				hosts = []string{"enterpriseregistration.windows.net", "login.microsoftonline.com", "pas.windows.net"}
			}
			for _, h := range hosts {
				add(&out, allowRule{from, h, "HTTPS 443", "Sign in with Microsoft Entra ID"})
			}
		}
		for _, e := range c.edgesFrom(r.ID) {
			t := c.resourceByID(e.Target)
			if t == nil || private[t.ID] || (e.Relationship != ir.RelReadsFrom && e.Relationship != ir.RelWritesTo) {
				continue
			}
			host, service := "", ""
			switch t.Type {
			case ir.TypeObjectStorage:
				host, service = storageAccountName(t.Name)+".blob.core.windows.net", "Microsoft.Storage"
			case ir.TypeKeyVault:
				host, service = t.Name+".vault.azure.net", "Microsoft.KeyVault"
			}
			// A service endpoint takes the subnet's traffic there directly.
			if host == "" || contains(s.Properties.ServiceEndpoints, service) {
				continue
			}
			add(&out, allowRule{from, host, "HTTPS 443", t.Name})
		}
	}
	if len(routed) > 0 {
		for _, x := range hub.Properties.FirewallAllow {
			host, port, err := ir.ParseAllow(x)
			if err != nil {
				continue // a validation error
			}
			how := fmt.Sprintf("TCP %d", port)
			if port == 443 {
				how = "HTTPS 443"
			}
			add(&out, allowRule{strings.Join(routed, ", "), host, how, "Asked for by the application"})
		}
	}
	return out, in
}

func (c *compiler) subnetInVNet(s ir.Resource, vnet string) bool {
	if s.ContainerID == vnet {
		return true
	}
	for _, e := range c.edgesFrom(s.ID) {
		if e.Relationship == ir.RelBelongsTo && e.Target == vnet {
			return true
		}
	}
	return false
}

func contains(list []string, x string) bool {
	for _, s := range list {
		if s == x {
			return true
		}
	}
	return false
}

// firewallMarkdown is the firewall part of a request, "" when there is none.
func firewallMarkdown(hub ir.Resource, hubName string, out, in []allowRule) string {
	if len(out)+len(in) == 0 {
		return ""
	}
	at := ""
	if ip := hub.Properties.HubFirewallIP; ip != "" {
		at = " (`" + ip + "`)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Firewall rules\n\nThe spoke sends its internet traffic through the firewall in **%s**%s.\n", hubName, at)
	table := func(title string, rules []allowRule) {
		if len(rules) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s\n\n| From | To | Port | For |\n|---|---|---|---|\n", title)
		for _, r := range rules {
			from := "`" + r.from + "`"
			if strings.Contains(r.from, " uses ") {
				from = r.from
			}
			to := "`" + r.to + "`"
			if tag, ok := strings.CutPrefix(r.to, "FQDN tag: "); ok {
				to = "FQDN tag `" + tag + "`"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", from, to, r.port, r.why)
		}
	}
	table("Please allow out of the spoke:", out)
	table("If other networks use these through the firewall, please also allow in:", in)
	return b.String()
}
