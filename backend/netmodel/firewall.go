package netmodel

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Azure Firewall, as the model sees it: a virtual appliance in its own subnet
// (AzureFirewallSubnet) whose private address is the subnet's fifth, which
// routes name directly or by that address. It denies everything no rule
// allows:
//
//   - network rules allow a protocol, source, destination and ports;
//   - application rules allow HTTP(S) to listed domain names; the model can't
//     resolve names, so for traffic to the internet on port 80/443 a matching
//     application rule counts as allowed (to those domains only);
//   - DNAT rules forward one port of the firewall's public IP to a private
//     address and port. Azure also translates the source to the firewall's own
//     private address on the way in, so the destination's NSGs see the
//     firewall, not the internet, and replies come back through it.
//
// Traffic the firewall sends to the internet leaves from its public IP.

// anyHost is a VM or an Azure Firewall.
func (m *Model) anyHost(id string) *host {
	if h := m.hosts[id]; h != nil {
		return h
	}
	return m.fws[id]
}

// firewallAllows runs a flow through a firewall's network and application
// rules, in that order, and names the rule that allows it.
func (m *Model) firewallAllows(fw *host, src, dst addr, proto string, port int) (string, bool) {
	space := fw.space()
	for _, r := range fw.res.Properties.FirewallRules {
		switch r.Kind {
		case ir.FirewallRuleNetwork:
			if !fwProtoMatches(r.Protocol, proto) || !covers(r.Source, src, space) || !covers(r.Destination, dst, space) {
				continue
			}
			from, to, err := ir.ParsePorts(r.Ports)
			if err != nil {
				continue
			}
			if r.Protocol == "icmp" || from == 0 || (port >= from && port <= to) {
				return fmt.Sprintf("%s network rule %s", fw.res.Name, r.Name), true
			}
		case ir.FirewallRuleApplication:
			want := 443
			if r.Protocol == "http" {
				want = 80
			}
			if dst.internet && (proto == "Tcp" || proto == "*") && port == want && covers(r.Source, src, space) {
				return fmt.Sprintf("%s application rule %s (to %s only)", fw.res.Name, r.Name, strings.Join(r.FQDNs, ", ")), true
			}
		}
	}
	return "", false
}

// fwProtoMatches says whether a firewall rule protocol (tcp, udp, icmp, any)
// covers a flow's protocol ("Tcp", "Udp", "Icmp" or "*").
func fwProtoMatches(rule, flow string) bool {
	if rule == "any" {
		return true
	}
	return flow != "*" && strings.EqualFold(rule, flow)
}

// dnatTo lists the ways a firewall's DNAT rules let the internet reach a VM on
// a port: rules open to every address (* or 0.0.0.0/0) that forward to the
// VM's fixed address and this port. The VM sees the firewall's address.
func (m *Model) dnatTo(fw *host, d *host, port int, proto string) []Result {
	if fw == nil || fw.subnet == nil || !d.ip.IsValid() {
		return nil
	}
	var out []Result
	for _, r := range fw.res.Properties.FirewallRules {
		if r.Kind != ir.FirewallRuleDNAT || r.TranslatedAddress != d.ip.String() || r.TranslatedPort != port ||
			!fwProtoMatches(r.Protocol, proto) || !covers(r.Source, publicAny, nil) {
			continue
		}
		public, _, _ := ir.ParsePorts(r.Ports)
		path := []Step{{At: Internet, Name: "the internet"},
			{At: fw.res.ID, Name: fw.res.Name + " public IP", Note: fmt.Sprintf("DNAT rule %s: port %d → %s:%d", r.Name, public, d.ip, port)}}
		res := m.deliver(fw, fw, d, proto, port, path, 0)
		res.Firewall, res.DNAT = fw.res.ID, r.Name
		if res.Allowed {
			res.Reason = fmt.Sprintf("%s's DNAT rule %s forwards public port %d to it; %s", fw.res.Name, r.Name, public, res.Reason)
		}
		out = append(out, res)
	}
	return out
}

// dnatExposures lists the ports firewall DNAT rules open to the internet on
// VMs, for ExposedToInternet.
func (m *Model) dnatExposures(h *host) []Exposure {
	var out []Exposure
	for _, id := range m.fwIDs {
		fw := m.fws[id]
		for _, r := range fw.res.Properties.FirewallRules {
			if r.Kind != ir.FirewallRuleDNAT || !h.ip.IsValid() || r.TranslatedAddress != h.ip.String() {
				continue
			}
			for _, res := range m.dnatTo(fw, h, r.TranslatedPort, protocol(r.Protocol)) {
				if res.Allowed && res.DNAT == r.Name {
					out = append(out, Exposure{VM: h.res.ID, VMName: h.res.Name, Via: fw.res.ID,
						ViaName: fmt.Sprintf("%s DNAT rule %s", fw.res.Name, r.Name), Protocol: protocol(r.Protocol),
						FromPort: r.TranslatedPort, ToPort: r.TranslatedPort, Rule: res.Decided})
				}
			}
		}
	}
	return out
}

func portText(port int) string {
	if port == 0 {
		return "any port"
	}
	return fmt.Sprint(port)
}

// FirewallBlocks says which of the given domain names a VM can't reach on
// HTTPS because its internet traffic goes through an Azure Firewall in the
// diagram whose rules don't allow them. fw is that firewall's id, or "" when
// the VM's traffic doesn't go through one (nothing is reported then: Rubix
// can't see into appliances or firewalls outside the diagram).
//
// A name counts as allowed by an HTTPS application rule whose source covers
// the VM and whose names match it (exactly, by a *.suffix wildcard, or *), or
// by a network rule allowing TCP 443 from the VM to every address.
func (m *Model) FirewallBlocks(vmID string, fqdns []string) (fw string, missing []string) {
	h := m.hosts[vmID]
	if h == nil {
		return "", nil
	}
	eg := m.EgressIP(vmID)
	f := m.fws[eg.Via]
	if eg.Kind != "virtual_appliance" || f == nil {
		return "", nil
	}
	src, space := h.private(), f.space()
	open := false // a network rule lets HTTPS out to anywhere
	var allowed []string
	for _, r := range f.res.Properties.FirewallRules {
		if !covers(r.Source, src, space) {
			continue
		}
		switch r.Kind {
		case ir.FirewallRuleNetwork:
			from, to, err := ir.ParsePorts(r.Ports)
			if err == nil && fwProtoMatches(r.Protocol, "Tcp") && covers(r.Destination, publicAny, space) &&
				(from == 0 || (443 >= from && 443 <= to)) {
				open = true
			}
		case ir.FirewallRuleApplication:
			if strings.EqualFold(r.Protocol, "https") {
				allowed = append(allowed, r.FQDNs...)
			}
		}
	}
	if open {
		return f.res.ID, nil
	}
	for _, want := range fqdns {
		ok := false
		for _, a := range allowed {
			if fqdnMatches(a, want) {
				ok = true
				break
			}
		}
		if !ok {
			missing = append(missing, want)
		}
	}
	return f.res.ID, missing
}

// fqdnMatches says whether a firewall rule's name (exact, *.suffix or *)
// matches a domain name, as Azure Firewall matches them.
func fqdnMatches(rule, name string) bool {
	rule, name = strings.ToLower(strings.TrimSpace(rule)), strings.ToLower(name)
	switch {
	case rule == "*":
		return true
	case strings.HasPrefix(rule, "*."):
		return strings.HasSuffix(name, rule[1:])
	}
	return rule == name
}
