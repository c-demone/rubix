package netmodel

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Exposure is a port range the internet can reach on a VM, and how.
type Exposure struct {
	VM       string
	VMName   string
	Via      string // the VM (its public IP) or a load balancer id
	ViaName  string // "vm-login public IP", "lb-front"
	Protocol string // "Tcp", "Udp", "Icmp" or "*"
	FromPort int
	ToPort   int
	Rule     *Rule // the rule that opens it; nil when there is no NSG (Basic SKU)
}

func (e Exposure) String() string {
	ports := fmt.Sprintf("%d-%d", e.FromPort, e.ToPort)
	if e.FromPort == e.ToPort {
		ports = fmt.Sprint(e.FromPort)
	}
	if e.FromPort == 0 && e.ToPort == 65535 {
		ports = "all ports"
	}
	return fmt.Sprintf("%s %s/%s via %s", e.VMName, strings.ToLower(e.Protocol), ports, e.ViaName)
}

// ExposedToInternet lists everything the internet can reach, VM by VM in
// diagram order.
func (m *Model) ExposedToInternet() []Exposure {
	var out []Exposure
	for _, id := range m.ids {
		h := m.hosts[id]
		if h.publicIP {
			out = append(out, m.exposedVia(h, h.basicIP, id, h.res.Name+" public IP")...)
		}
		out = append(out, m.dnatExposures(h)...)
		for _, lid := range m.lbIDs() {
			l := m.lbs[lid]
			if l.internal || !l.has(id) {
				continue
			}
			if r := m.publicArrive(h, l.basic, "", l.port, l.proto, nil); r.Allowed {
				out = append(out, Exposure{VM: id, VMName: h.res.Name, Via: lid, ViaName: l.res.Name,
					Protocol: l.proto, FromPort: l.port, ToPort: l.port, Rule: r.Decided})
			}
		}
	}
	return out
}

// exposedVia works out every port a public address opens on a VM. Each NSG
// is walked in priority order, keeping track of what is still undecided;
// with a subnet NSG and a NIC NSG, a port is open only where both allow it,
// and the NIC rule (the last one checked) is reported.
func (m *Model) exposedVia(h *host, basic bool, via, viaName string) []Exposure {
	mk := func(p string, from, to int, r *Rule) Exposure {
		return Exposure{VM: h.res.ID, VMName: h.res.Name, Via: via, ViaName: viaName, Protocol: p, FromPort: from, ToPort: to, Rule: r}
	}
	chain := h.chain(Inbound)
	if len(chain) == 0 {
		if !basic {
			return nil
		}
		return []Exposure{mk("*", 0, 65535, nil)}
	}
	open := allowedFromInternet(chain[0], h)
	for _, nsg := range chain[1:] {
		open = intersect(open, allowedFromInternet(nsg, h))
	}
	out := make([]Exposure, 0, len(open))
	for _, o := range open {
		out = append(out, mk(o.proto, o.from, o.to, o.rule))
	}
	return out
}

// opening is a port range one NSG lets in from the internet, and the rule that does.
type opening struct {
	proto    string
	from, to int
	rule     *Rule
}

func allowedFromInternet(nsg ir.Resource, h *host) []opening {
	open := map[string]spans{"Tcp": {{0, 65535}}, "Udp": {{0, 65535}}, "Icmp": {{0, 0}}}
	var out []opening
	for _, r := range effective(nsg, Inbound) {
		if !covers(r.Source, publicAny, h.space()) || !covers(r.Dest, h.private(), h.space()) {
			continue
		}
		if r.Default {
			r.NSG, r.NSGName = nsg.ID, nsg.Name
		}
		rule := r
		for _, p := range []string{"Tcp", "Udp", "Icmp"} {
			if !protoMatches(r.Protocol, p) {
				continue
			}
			from, to := r.FromPort, r.ToPort
			if p == "Icmp" {
				from, to = 0, 0
			}
			hit, rest := open[p].cut(from, to)
			open[p] = rest
			if r.Allow {
				for _, s := range hit {
					out = append(out, opening{p, s[0], s[1], &rule})
				}
			}
		}
	}
	return out
}

// intersect keeps the port ranges both lists open, with the rule from b.
func intersect(a, b []opening) []opening {
	var out []opening
	for _, x := range a {
		for _, y := range b {
			if x.proto != y.proto || y.to < x.from || y.from > x.to {
				continue
			}
			out = append(out, opening{x.proto, max(x.from, y.from), min(x.to, y.to), y.rule})
		}
	}
	return out
}

// spans is a sorted list of disjoint inclusive port ranges.
type spans [][2]int

// cut splits spans into the parts inside [from, to] and the rest.
func (s spans) cut(from, to int) (in, out spans) {
	for _, x := range s {
		if x[1] < from || x[0] > to {
			out = append(out, x)
			continue
		}
		lo, hi := max(x[0], from), min(x[1], to)
		in = append(in, [2]int{lo, hi})
		if x[0] < lo {
			out = append(out, [2]int{x[0], lo - 1})
		}
		if hi < x[1] {
			out = append(out, [2]int{hi + 1, x[1]})
		}
	}
	return in, out
}

// ─────────────────────────────────────────────────────────────────────────────
// CHECKS
// ─────────────────────────────────────────────────────────────────────────────

// Problems returns network settings Azure would reject, each on the resource
// and field to fix:
//   - a subnet outside its VNet's address space
//   - subnets in the same VNet that overlap
//   - a VM protected by more than one NSG (a network interface takes one)
//   - two rules in one NSG direction with the same priority
//   - peered VNets whose address spaces overlap
//   - a subnet with more than one route table
//   - a load balancer whose backends sit in another virtual network
func (m *Model) Problems() []ir.Issue {
	var out []ir.Issue
	// Subnets, in diagram order so the later one of a pair carries the message.
	var seen []*subnet
	for _, r := range m.ix.All() {
		s := m.subnets[r.ID]
		if s == nil || !s.net.IsValid() || s.vnet == nil {
			continue
		}
		if len(s.vnet.spaces) > 0 && !containedIn(s.net, s.vnet.spaces) {
			out = append(out, ir.Issue{Rule: "net.subnet-outside-vnet", Resource: r.ID, Field: "properties.cidr_block",
				Message: fmt.Sprintf("%s isn't inside %s's address space (%s)", s.net, s.vnet.res.Name, joinPrefixes(s.vnet.spaces))})
		}
		for _, o := range seen {
			if o.vnet == s.vnet && o.net.Overlaps(s.net) {
				out = append(out, ir.Issue{Rule: "net.subnet-overlap", Resource: r.ID, Field: "properties.cidr_block",
					Message: fmt.Sprintf("%s overlaps %s (%s) in the same network", s.net, o.res.Name, o.net)})
			}
		}
		seen = append(seen, s)
	}
	for _, r := range m.ix.All() {
		if s := m.subnets[r.ID]; s != nil && len(s.rts) > 1 {
			out = append(out, ir.Issue{Rule: "net.one-route-table", Resource: r.ID,
				Message: fmt.Sprintf("A subnet can use only one route table, but %s uses %s", r.Name, names(s.rts))})
		}
	}
	for _, r := range m.ix.All() {
		s := m.subnets[r.ID]
		if s == nil || len(s.nats) == 0 {
			continue
		}
		if len(s.nats) > 1 {
			out = append(out, ir.Issue{Rule: "net.one-nat", Resource: r.ID,
				Message: fmt.Sprintf("A subnet can use only one NAT gateway, but %s uses %s", r.Name, names(s.nats))})
		}
		// Azure refuses NAT gateways in subnets with Basic public IPs or Basic load balancers.
		for _, id := range m.ids {
			if h := m.hosts[id]; h.subnet == s && h.publicIP && h.basicIP {
				out = append(out, ir.Issue{Rule: "net.nat-basic", Resource: id, Field: "properties.azure.public_ip_sku",
					Message: fmt.Sprintf("%s has a Basic public IP, which Azure doesn't allow in a subnet with a NAT gateway (%s). Use Standard.", h.res.Name, r.Name)})
			}
		}
		for _, lid := range m.lbIDs() {
			l := m.lbs[lid]
			if !l.basic {
				continue
			}
			for _, b := range l.backends {
				if h := m.hosts[b]; h != nil && h.subnet == s {
					out = append(out, ir.Issue{Rule: "net.nat-basic", Resource: lid, Field: "properties.azure.lb_sku",
						Message: fmt.Sprintf("%s is a Basic load balancer, which Azure doesn't allow with a NAT gateway (%s). Use Standard.", l.res.Name, r.Name)})
					break
				}
			}
		}
	}
	for _, r := range m.ix.All() {
		if s := m.subnets[r.ID]; s != nil && len(s.nsgs) > 1 {
			names := make([]string, len(s.nsgs))
			for i, n := range s.nsgs {
				names[i] = n.Name
			}
			out = append(out, ir.Issue{Rule: "net.one-nsg", Resource: r.ID,
				Message: fmt.Sprintf("A subnet can have only one NSG, but %s is protected by %s. Merge the rules into one NSG.", r.Name, strings.Join(names, " and "))})
		}
	}
	for _, id := range m.ids {
		if h := m.hosts[id]; len(h.nsgs) > 1 {
			names := make([]string, len(h.nsgs))
			for i, n := range h.nsgs {
				names[i] = n.Name
			}
			out = append(out, ir.Issue{Rule: "net.one-nsg", Resource: id,
				Message: fmt.Sprintf("A network interface can have only one NSG, but %s is protected by %s. Merge the rules into one NSG.", h.res.Name, strings.Join(names, " and "))})
		}
	}
	for _, r := range m.ix.All() {
		if r.Type != ir.TypeSecurityGroup {
			continue
		}
		at := map[Direction]map[int]bool{Inbound: {}, Outbound: {}}
		idx := map[Direction]int{}
		for _, rule := range CustomRules(r) {
			i := idx[rule.Direction]
			idx[rule.Direction]++
			list := "ingress"
			if rule.Direction == Outbound {
				list = "egress"
			}
			if rule.Priority < 100 || rule.Priority > 4096 {
				out = append(out, ir.Issue{Rule: "net.rule-priority", Resource: r.ID, Field: fmt.Sprintf("properties.%s[%d].priority", list, i),
					Message: fmt.Sprintf("Priority %d is outside 100-4096, the range Azure allows for NSG rules", rule.Priority)})
			}
			if at[rule.Direction][rule.Priority] {
				out = append(out, ir.Issue{Rule: "net.rule-priority", Resource: r.ID, Field: fmt.Sprintf("properties.%s[%d].priority", list, i),
					Message: fmt.Sprintf("Priority %d is already used by another %s rule; each rule needs its own", rule.Priority, strings.ToLower(string(rule.Direction)))})
			}
			at[rule.Direction][rule.Priority] = true
		}
	}
	// A load balancer's backend pool holds network interfaces from its own VNet only.
	for _, lid := range m.lbIDs() {
		l := m.lbs[lid]
		if l.subnet == nil || l.subnet.vnet == nil {
			continue
		}
		for _, b := range l.backends {
			if h := m.hosts[b]; h != nil && h.subnet != nil && h.subnet.vnet != nil && h.subnet.vnet != l.subnet.vnet {
				out = append(out, ir.Issue{Rule: "net.lb-backend-vnet", Resource: lid,
					Message: fmt.Sprintf("%s can't send traffic to %s: a load balancer's backends must be in its own virtual network (%s), and %s is in %s",
						l.res.Name, h.res.Name, l.subnet.vnet.res.Name, h.res.Name, h.subnet.vnet.res.Name)})
			}
		}
	}
	// Overlaps are checked on pending peerings too: Azure refuses the peering.
	for _, p := range append(append([]peering{}, m.peered...), m.pending...) {
		for _, x := range p.a.spaces {
			for _, y := range p.b.spaces {
				if x.Overlaps(y) {
					out = append(out, ir.Issue{Rule: "net.peering-overlap", Resource: p.a.res.ID, Edge: p.edge,
						Message: fmt.Sprintf("%s and %s can't be peered: their address spaces overlap (%s and %s)", p.a.res.Name, p.b.res.Name, x, y)})
				}
			}
		}
	}
	return out
}

func joinPrefixes(ps []netip.Prefix) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = p.String()
	}
	return strings.Join(s, ", ")
}

func names(rs []ir.Resource) string {
	n := make([]string, len(rs))
	for i, r := range rs {
		n[i] = r.Name
	}
	return strings.Join(n, " and ")
}

// Asymmetry is a direct way in from the internet whose replies don't go back
// the same way.
type Asymmetry struct {
	In  Exposure // the way in: the VM's public IP or a public load balancer
	Out Egress   // where the VM's 0.0.0.0/0 route sends the replies
}

// Asymmetric reports a VM or scale set that the internet reaches directly
// (its own public IP or a public load balancer) while its 0.0.0.0/0 route
// sends traffic through an appliance or firewall, or nowhere. Azure applies
// that route to the replies too, so they leave through a device that never saw
// the request (which drops them) or are dropped outright. A firewall DNAT rule
// isn't affected: the firewall translates the source, so replies come back to it.
//
// ExposedToInternet still lists the way in: the NSGs allow it, and whether the
// replies make it back depends on the appliance.
func (m *Model) Asymmetric(id string) (Asymmetry, bool) {
	if m.hosts[id] == nil {
		return Asymmetry{}, false
	}
	out := m.EgressIP(id)
	if out.Kind != "virtual_appliance" && out.Kind != "none" {
		return Asymmetry{}, false
	}
	for _, e := range m.ExposedToInternet() {
		if e.VM == id && m.fws[e.Via] == nil {
			return Asymmetry{In: e, Out: out}, true
		}
	}
	return Asymmetry{}, false
}
