// Package netmodel works out, from a diagram alone, what Azure would do with
// network traffic: which NSG rule decides a flow, which routes apply, how a
// VM reaches the internet and what the internet can reach.
//
// It models what the Azure compiler deploys, not every Azure feature:
//   - VNets and subnets, with CIDR checks (subnet inside its VNet, no overlaps)
//   - each VM's network interface: its subnet, an optional public IP (Standard
//     by default, Basic if chosen) and the NSG it is protected by
//   - NSG rules exactly as the compiler emits them, plus Azure's default rules
//     and the service tags Internet, VirtualNetwork and AzureLoadBalancer
//   - Azure's system routes (VnetLocal, Internet, and None for private ranges
//     outside the VNet), plus VNetPeering routes to directly peered VNets.
//     Peering isn't transitive: a VNet reaches its own peers, not theirs
//   - public load balancers: one frontend, one rule (frontend port = backend
//     port), backends from routes_to edges
//
// A VM's private address is assigned at deploy time, so the model treats it
// as "somewhere in its subnet": a rule matches a VM only if it covers the
// whole subnet. Gaps (route tables, NAT gateways, private endpoints,
// subnet-level NSGs) are listed in docs/network-model.md and added as those
// resources arrive.
package netmodel

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
)

// Internet is the endpoint name for "anywhere on the internet".
const Internet = "internet"

// Model is the network view of one diagram.
type Model struct {
	ix      *graph.Index
	vnets   map[string]*vnet
	subnets map[string]*subnet
	hosts   map[string]*host
	lbs     map[string]*lb
	ids     []string // hosts in diagram order, for stable output
	peered  []peering
	pending []peering            // peerings with an existing VNet whose owner hasn't created their side
	byIP    map[netip.Addr]*host // VMs with a fixed private address, and Azure Firewalls
	fws     map[string]*host     // Azure Firewalls, by id (not in hosts: they aren't VMs)
	fwIDs   []string
}

type vnet struct {
	res      ir.Resource
	existing bool // someone else's network: an address space, nothing inside it is modelled
	spaces   []netip.Prefix
	peers    []*vnet // directly peered VNets, in edge order
}

// peering is one peered_with edge between two VNets.
type peering struct {
	edge string
	a, b *vnet
}

type subnet struct {
	res  ir.Resource
	net  netip.Prefix
	vnet *vnet         // nil if the subnet isn't in a VNet
	nsgs []ir.Resource // subnet NSGs (Azure allows one; more is reported)
	nats []ir.Resource // NAT gateways (Azure allows one; more is reported)
	rts  []ir.Resource // route tables (Azure allows one; more is reported)
}

// host is a VM's network interface.
type host struct {
	res      ir.Resource
	subnet   *subnet
	nsgs     []ir.Resource // NIC NSGs (Azure allows one; more is reported)
	publicIP bool
	basicIP  bool
	ip       netip.Addr // fixed private address, if set
	forwards bool       // IP forwarding: passes on traffic for others
	fw       bool       // an Azure Firewall: its rules filter instead of NSGs
}

type lb struct {
	res      ir.Resource
	basic    bool
	proto    string
	port     int
	backends []string
	// internal load balancers have a private frontend in their subnet: fe
	// stands for it in route lookups (no NSGs filter a load balancer).
	internal bool
	fe       *host
	subnet   *subnet // where the load balancer sits
}

// Build makes the model. Unknown references are skipped: the validator reports
// them.
func Build(d *ir.Diagram) *Model {
	ix := graph.NewIndex(d)
	m := &Model{ix: ix, vnets: map[string]*vnet{}, subnets: map[string]*subnet{}, hosts: map[string]*host{}, lbs: map[string]*lb{},
		byIP: map[netip.Addr]*host{}, fws: map[string]*host{}}

	for _, r := range d.Resources {
		if r.Type != ir.TypeVPC && r.Type != ir.TypeExistingVNet {
			continue
		}
		v := &vnet{res: r, existing: r.Type == ir.TypeExistingVNet}
		for _, c := range append([]string{r.Properties.CIDRBlock}, r.Properties.AdditionalCIDRs...) {
			if p, ok := parsePrefix(c); ok && strings.Contains(c, "/") {
				v.spaces = append(v.spaces, p)
			}
		}
		m.vnets[r.ID] = v
	}
	for _, e := range d.Edges {
		a, b := m.vnets[e.Source], m.vnets[e.Target]
		if e.Relationship != ir.RelPeeredWith || a == nil || b == nil || a == b || a.peeredWith(b) {
			continue // self and duplicate peerings are validation errors
		}
		if a.existing && b.existing {
			continue // a validation error: Rubix manages neither side
		}
		// Azure connects a peering only once both sides exist.
		if x := map[bool]*vnet{true: a, false: b}[a.existing]; x.existing && !ir.PeeringConnected(x.res.Properties) {
			m.pending = append(m.pending, peering{edge: e.ID, a: a, b: b})
			continue
		}
		a.peers = append(a.peers, b)
		b.peers = append(b.peers, a)
		m.peered = append(m.peered, peering{edge: e.ID, a: a, b: b})
	}
	for _, r := range d.Resources {
		if r.Type != ir.TypeSubnet {
			continue
		}
		s := &subnet{res: r}
		s.net, _ = parsePrefix(r.Properties.CIDRBlock)
		s.vnet = m.vnets[m.parent(r, ir.RelBelongsTo, ir.TypeVPC)]
		for _, e := range ix.Out(r.ID, ir.RelProtectedBy) {
			if nsg, ok := ix.Resource(e.Target); ok && nsg.Type == ir.TypeSecurityGroup {
				s.nsgs = append(s.nsgs, nsg)
			}
		}
		for _, e := range ix.Out(r.ID, ir.RelEgressVia) {
			if nat, ok := ix.Resource(e.Target); ok && nat.Type == ir.TypeNATGateway {
				s.nats = append(s.nats, nat)
			}
		}
		for _, e := range ix.Out(r.ID, ir.RelRoutedBy) {
			if rt, ok := ix.Resource(e.Target); ok && rt.Type == ir.TypeRouteTable {
				s.rts = append(s.rts, rt)
			}
		}
		m.subnets[r.ID] = s
	}
	for _, r := range d.Resources {
		switch r.Type {
		case ir.TypeVirtualMachine, ir.TypeScaleSet, ir.TypeLustre:
			// A scale set stands for all its instances, a Lustre file system for its
			// servers: same subnet, NSGs and routes.
			h := &host{res: r, publicIP: r.Properties.PublicIP, basicIP: r.Properties.PublicIPSKU == ir.PublicIPSKUBasic,
				forwards: r.Properties.IPForwarding}
			h.subnet = m.subnets[m.parent(r, ir.RelDeployedIn, ir.TypeSubnet)]
			if a, err := netip.ParseAddr(r.Properties.PrivateIP); err == nil && a.Is4() && h.subnet != nil && h.subnet.net.Contains(a) {
				h.ip = a
				if m.byIP[a] == nil { // a second VM with the same address is a validation error
					m.byIP[a] = h
				}
			}
			for _, e := range ix.Out(r.ID, ir.RelProtectedBy) {
				if nsg, ok := ix.Resource(e.Target); ok && nsg.Type == ir.TypeSecurityGroup {
					h.nsgs = append(h.nsgs, nsg)
				}
			}
			m.hosts[r.ID] = h
			m.ids = append(m.ids, r.ID)
		case ir.TypeFirewall:
			// Azure gives the firewall the first free address of its subnet:
			// the fifth, after the four Azure keeps.
			h := &host{res: r, forwards: true, fw: true, publicIP: true}
			h.subnet = m.subnets[m.parent(r, ir.RelDeployedIn, ir.TypeSubnet)]
			if h.subnet != nil && h.subnet.net.IsValid() {
				a := h.subnet.net.Masked().Addr()
				for i := 0; i < 4; i++ {
					a = a.Next()
				}
				h.ip = a
				if m.byIP[a] == nil {
					m.byIP[a] = h
				}
			}
			m.fws[r.ID] = h
			m.fwIDs = append(m.fwIDs, r.ID)
		case ir.TypeLoadBalancer:
			p := r.Properties
			l := &lb{res: r, basic: p.LBSKU == ir.LBSKUBasic, proto: "Tcp", port: p.Port}
			if p.Protocol != "" {
				l.proto = protocol(p.Protocol)
			}
			if l.port == 0 {
				l.port = 80
			}
			for _, e := range ix.Out(r.ID, ir.RelRoutesTo) {
				l.backends = append(l.backends, e.Target)
			}
			l.subnet = m.subnets[m.parent(r, ir.RelDeployedIn, ir.TypeSubnet)]
			if p.Internal {
				l.internal = true
				l.fe = &host{res: r, subnet: l.subnet}
				if a, err := netip.ParseAddr(p.PrivateIP); err == nil && l.fe.subnet != nil && l.fe.subnet.net.Contains(a) {
					l.fe.ip = a
				}
			}
			m.lbs[r.ID] = l
		}
	}
	return m
}

// parent finds the resource of type t that r sits in: through an edge of the
// given relationship first, then container_id. Same order as the compiler.
func (m *Model) parent(r ir.Resource, rel ir.Relationship, t ir.ResourceType) string {
	for _, e := range m.ix.Out(r.ID, rel) {
		if p, ok := m.ix.Resource(e.Target); ok && p.Type == t {
			return p.ID
		}
	}
	if p, ok := m.ix.Resource(r.ContainerID); ok && p.Type == t {
		return p.ID
	}
	return ""
}

func (m *Model) name(id string) string {
	if id == Internet {
		return "the internet"
	}
	if r, ok := m.ix.Resource(id); ok {
		return r.Name
	}
	return id
}

func (v *vnet) peeredWith(o *vnet) bool {
	for _, p := range v.peers {
		if p == o {
			return true
		}
	}
	return false
}

// space is the address space the VirtualNetwork tag covers for a host: its own
// VNet and the VNets peered with it directly.
func (h *host) space() []netip.Prefix {
	if h.subnet == nil || h.subnet.vnet == nil {
		return nil
	}
	out := append([]netip.Prefix{}, h.subnet.vnet.spaces...)
	for _, p := range h.subnet.vnet.peers {
		out = append(out, p.spaces...)
	}
	return out
}

// chain is the NSGs that filter a host's traffic, in the order Azure checks
// them: inbound, the subnet's NSG then the network interface's; outbound, the
// other way round. Traffic must be allowed by each.
func (h *host) chain(dir Direction) []ir.Resource {
	var sub, nic []ir.Resource
	if h.subnet != nil && len(h.subnet.nsgs) > 0 {
		sub = h.subnet.nsgs[:1]
	}
	if len(h.nsgs) > 0 {
		nic = h.nsgs[:1]
	}
	if dir == Inbound {
		return append(append([]ir.Resource{}, sub...), nic...)
	}
	return append(append([]ir.Resource{}, nic...), sub...)
}

func (h *host) hasNSG() bool { return len(h.chain(Inbound)) > 0 }

// Protected says an NSG filters a resource's traffic: for a VM, one on its
// network interface or its subnet; for a subnet, one of its own.
func (m *Model) Protected(id string) bool {
	if h := m.hosts[id]; h != nil {
		return h.hasNSG()
	}
	if s := m.subnets[id]; s != nil {
		return len(s.nsgs) > 0
	}
	return false
}

// private is the host's private address: its fixed IP, or any address in its
// subnet when Azure assigns one.
func (h *host) private() addr {
	if h.subnet == nil {
		return addr{}
	}
	if h.ip.IsValid() {
		return addr{net: netip.PrefixFrom(h.ip, 32), vnet: h.space()}
	}
	return addr{net: h.subnet.net, vnet: h.space()}
}

// ─────────────────────────────────────────────────────────────────────────────
// ROUTES
// ─────────────────────────────────────────────────────────────────────────────

// Route is one entry of a subnet's effective route table.
type Route struct {
	Prefix  netip.Prefix
	NextHop string // "VnetLocal", "VNetPeering", "Internet", "VirtualAppliance",
	// "VirtualNetworkGateway" (learned from a Virtual WAN hub) or "None" (dropped)
	Source    string // "Default" for Azure's system routes, "User" for a route table's
	NextHopIP netip.Addr
	Table     string // the route table's name, for user routes
	Name      string // the route's name, for user routes
	Hub       *vnet  // the Virtual WAN hub a route was learned from
}

func (r Route) String() string {
	s := "route " + r.Prefix.String() + " → " + r.NextHop
	if r.NextHopIP.IsValid() {
		s += " " + r.NextHopIP.String()
	}
	if r.Source == "User" {
		s += " (" + r.Table + "/" + r.Name + ")"
	}
	return s
}

// anywhere is the destination of internet traffic in route lookups.
var anywhere = netip.MustParsePrefix("0.0.0.0/0")

// noneRanges are private ranges Azure drops unless they're in the VNet.
var noneRanges = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10"}

// EffectiveRoutes returns the routes a VM's network interface uses: Azure's
// system routes, with the subnet's route table on top. A user route for the
// same range as a system route replaces it.
func (m *Model) EffectiveRoutes(vmID string) []Route {
	h := m.anyHost(vmID)
	if h == nil {
		return nil
	}
	sys := m.systemRoutes(h)
	if h.subnet == nil || len(h.subnet.rts) == 0 {
		return sys
	}
	rt := h.subnet.rts[0]
	var user []Route
	mine := map[netip.Prefix]bool{}
	for _, r := range rt.Properties.Routes {
		p, err := netip.ParsePrefix(r.AddressPrefix)
		if err != nil {
			continue // a validation error
		}
		p = p.Masked()
		ur := Route{Prefix: p, NextHop: r.NextHopType, Source: "User", Table: rt.Name, Name: r.Name}
		ur.NextHopIP, _ = netip.ParseAddr(r.NextHopIP)
		if fw := m.fws[r.NextHopFirewall]; fw != nil {
			ur.NextHopIP = fw.ip
		} else if hub := m.vnets[r.NextHopFirewall]; hub != nil && hub.existing {
			ur.NextHopIP, _ = netip.ParseAddr(hub.res.Properties.HubFirewallIP)
		}
		user = append(user, ur)
		mine[p] = true
	}
	var out []Route
	for _, r := range sys {
		if !mine[r.Prefix] {
			out = append(out, r)
		}
	}
	return append(out, user...)
}

func (m *Model) systemRoutes(h *host) []Route {
	var out []Route
	if h.subnet != nil && h.subnet.vnet != nil {
		for _, s := range h.subnet.vnet.spaces {
			out = append(out, Route{Prefix: s, NextHop: "VnetLocal", Source: "Default"})
		}
		for _, p := range h.subnet.vnet.peers {
			for _, s := range p.spaces {
				out = append(out, Route{Prefix: s, NextHop: "VNetPeering", Source: "Default"})
			}
			if !p.existing || !ir.IsVirtualHub(p.res.Properties) {
				continue
			}
			// A Virtual WAN hub tells each network about the others on it, and a
			// secured one takes their internet traffic too. Azure documents what a
			// NAT gateway does beside a route table, not beside a learned default
			// route: the subnet is taken to go out its own way until it's removed.
			for _, q := range p.peers {
				if q == h.subnet.vnet {
					continue
				}
				for _, s := range q.spaces {
					out = append(out, Route{Prefix: s, NextHop: "VirtualNetworkGateway", Source: "Default", Hub: p})
				}
			}
			if p.res.Properties.HubSecured && len(h.subnet.nats) == 0 {
				// With this route Azure drops its own Internet and None routes.
				return append(out, Route{Prefix: anywhere, NextHop: "VirtualNetworkGateway", Source: "Default", Hub: p})
			}
		}
	}
	out = append(out, Route{Prefix: anywhere, NextHop: "Internet", Source: "Default"})
	for _, c := range noneRanges {
		out = append(out, Route{Prefix: netip.MustParsePrefix(c), NextHop: "None", Source: "Default"})
	}
	return out
}

// route picks the longest matching prefix for a destination network.
func (m *Model) route(vmID string, dst netip.Prefix) Route {
	best := Route{NextHop: "None"}
	bits := -1
	for _, r := range m.EffectiveRoutes(vmID) {
		if r.Prefix.Bits() <= dst.Bits() && r.Prefix.Contains(dst.Addr()) && r.Prefix.Bits() > bits {
			best, bits = r, r.Prefix.Bits()
		}
	}
	return best
}

// ─────────────────────────────────────────────────────────────────────────────
// RULES AND EGRESS
// ─────────────────────────────────────────────────────────────────────────────

// EffectiveRules returns the rules filtering a VM's traffic, inbound first.
// Within a direction they come NSG by NSG in the order Azure checks them
// (subnet then network interface inbound, the reverse outbound), each NSG's
// rules by priority.
func (m *Model) EffectiveRules(vmID string) []Rule {
	h := m.hosts[vmID]
	if h == nil || !h.hasNSG() {
		return nil
	}
	var out []Rule
	for _, dir := range []Direction{Inbound, Outbound} {
		for _, nsg := range h.chain(dir) {
			for _, r := range effective(nsg, dir) {
				if r.Default {
					r.NSG, r.NSGName = nsg.ID, nsg.Name
				}
				out = append(out, r)
			}
		}
	}
	return out
}

// Egress says how a VM reaches the internet.
type Egress struct {
	// "virtual_appliance", "none", "nat_gateway", "public_ip" or "default_outbound"
	Kind string
	Via  string // the appliance or NAT gateway, or the VM for its own public IP
	Note string
}

// EgressIP returns how a VM's traffic to the internet leaves its subnet. A
// route table's 0.0.0.0/0 route comes first: to a virtual appliance (a
// firewall), or None (no internet at all). Otherwise a NAT gateway on its
// subnet takes precedence over the VM's own public IP (which still accepts
// inbound traffic); without either, Azure's default outbound access is used,
// which new virtual networks no longer get.
func (m *Model) EgressIP(vmID string) Egress {
	h := m.hosts[vmID]
	if h != nil {
		switch rt := m.route(vmID, anywhere); rt.NextHop {
		case "VirtualAppliance":
			eg := Egress{Kind: "virtual_appliance", Note: "through the virtual appliance at " + rt.NextHopIP.String()}
			if app := m.byIP[rt.NextHopIP]; app != nil {
				eg.Via, eg.Note = app.res.ID, "through the virtual appliance "+app.res.Name
				if app.fw {
					eg.Note = "through the firewall " + app.res.Name
				}
			} else if x := m.existingHolding(h, rt.NextHopIP); x != nil {
				eg.Note = "through " + x.appliance(rt.NextHopIP) + " (an existing network)"
			}
			return eg
		case "VirtualNetworkGateway":
			return Egress{Kind: "virtual_appliance", Note: "through the firewall in " + rt.Hub.res.Name + " (a Virtual WAN hub)"}
		case "None", "VnetLocal":
			return Egress{Kind: "none", Note: "nowhere: " + rt.String() + " keeps it off the internet"}
		}
	}
	if h != nil && h.subnet != nil && len(h.subnet.nats) > 0 {
		nat := h.subnet.nats[0]
		return Egress{Kind: "nat_gateway", Via: nat.ID, Note: "through " + nat.Name + "'s fixed public IP"}
	}
	if h != nil && h.publicIP {
		return Egress{Kind: "public_ip", Via: vmID, Note: "through " + h.res.Name + "'s own public IP"}
	}
	return Egress{Kind: "default_outbound",
		Note: "through Azure's default outbound access: a shared address that can change, and new virtual networks don't get it; a NAT gateway gives a fixed one"}
}

// ─────────────────────────────────────────────────────────────────────────────
// REACHABILITY
// ─────────────────────────────────────────────────────────────────────────────

// Step is one hop of a flow, for showing the path.
type Step struct {
	At   string // resource id, or Internet
	Name string
	Note string
}

// Result answers "can src reach dst on this port?".
type Result struct {
	Allowed bool
	Reason  string // one sentence a person can act on
	Path    []Step
	// Decided is the NSG rule that settled the flow, if a rule did (no rule
	// decides "no public IP", for example).
	Decided *Rule
	// Firewall and DNAT name the Azure Firewall a flow passed through and, for
	// traffic from the internet, the DNAT rule that let it in.
	Firewall string
	DNAT     string
	// LeavesTo is the existing network a flow goes into for a firewall or
	// router there to decide. Rubix can't see its rules, so Allowed is false
	// but the answer isn't "blocked".
	LeavesTo string
}

// Reachable says whether traffic from src can reach dst on a port. src is a
// VM id or Internet; dst is a VM id, a load balancer id or Internet. proto is
// "tcp", "udp", "icmp" or "*".
func (m *Model) Reachable(src, dst string, port int, proto string) Result {
	proto = protocol(proto)
	switch {
	case src == Internet && dst == Internet:
		return Result{Allowed: true, Reason: "both ends are on the internet"}
	case src == Internet:
		return m.fromInternet(dst, port, proto)
	}
	h := m.hosts[src]
	if h == nil {
		return Result{Reason: fmt.Sprintf("%s isn't a virtual machine", m.name(src))}
	}
	if h.subnet == nil {
		return Result{Reason: fmt.Sprintf("%s isn't in a subnet", h.res.Name)}
	}
	if dst == src {
		return Result{Allowed: true, Reason: "same machine", Path: []Step{m.step(src, "")}}
	}
	if dst == Internet {
		return m.toInternet(h, port, proto)
	}
	if l := m.lbs[dst]; l != nil {
		if l.internal {
			return m.toInternalLB(h, l, port, proto)
		}
		return m.viaInternet(h, proto, port, func() Result { return m.throughLB(l, port, proto, m.step(src, ""), "") })
	}
	d := m.hosts[dst]
	if d == nil || d.subnet == nil {
		return Result{Reason: fmt.Sprintf("%s isn't a virtual machine in a subnet", m.name(dst))}
	}

	// Private path: the route to the destination decides first. Azure's own
	// routes either deliver it (same or peered VNet) or drop it; then the only
	// way is the destination's public side.
	rt := m.route(src, d.private().net)
	if rt.Source == "User" || rt.NextHop == "VnetLocal" || rt.NextHop == "VNetPeering" || rt.Hub != nil {
		path := []Step{m.step(src, "")}
		r, ok := m.filter(h, Outbound, h.private(), d.private(), proto, port)
		if !ok {
			return m.denied(path, r, "%s blocks it leaving %s", h.res.Name)
		} else if r != nil {
			path[0].Note = "out: " + r.String()
		}
		res := m.deliver(h, h, d, proto, port, path, 0)
		if res.Decided == nil && res.Allowed {
			res.Decided = r
		}
		return res
	}
	// Different VNet without peering: only the destination's public side is reachable.
	res := m.viaInternet(h, proto, port, func() Result { return m.fromInternetPath(d, port, proto, m.step(src, "")) })
	if !res.Allowed && res.Decided == nil {
		why := "different networks with no peering"
		if via := commonPeer(h.subnet.vnet, d.subnet.vnet); via != nil {
			why = fmt.Sprintf("networks that aren't peered with each other: both are peered with %s, but peering isn't transitive", via.res.Name)
		}
		res.Reason = fmt.Sprintf("%s and %s are in %s (route %s → %s), and %s",
			h.res.Name, d.res.Name, why, rt.Prefix, rt.NextHop, lowerFirst(res.Reason))
	}
	return res
}

// maxHops bounds how many virtual appliances a flow may pass through, so a
// routing loop ends.
const maxHops = 4

// deliver follows a private flow from at (the origin VM, or an appliance
// forwarding for it) to d, by at's subnet routes. Forwarded traffic keeps the
// origin's address, so d's NSGs see the origin.
func (m *Model) deliver(at, origin, d *host, proto string, port int, path []Step, hops int) Result {
	return m.deliverTo(at, origin, d, proto, port, path, hops,
		func(path []Step) Result { return m.arrive(d, origin.private(), proto, port, path, "") })
}

// deliverTo follows the routes from at towards d's address; land finishes the
// flow once the traffic reaches d's network (d's NSGs for a VM, the load
// balancing rule for an internal load balancer).
func (m *Model) deliverTo(at, origin, d *host, proto string, port int, path []Step, hops int, land func([]Step) Result) Result {
	rt := m.route(at.res.ID, d.private().net)
	hop := Step{At: at.subnet.res.ID, Name: at.subnet.res.Name, Note: rt.String()}
	switch rt.NextHop {
	case "VnetLocal":
		if at.subnet.vnet == nil || d.subnet.vnet != at.subnet.vnet {
			return Result{Reason: fmt.Sprintf("%s keeps it inside %s's network, but %s is elsewhere", rt, at.subnet.res.Name, d.res.Name),
				Path: append(path, hop)}
		}
		return land(append(path, hop))
	case "VNetPeering":
		return land(append(path, hop))
	case "VirtualAppliance":
		return m.viaAppliance(at, origin, rt, d.private(), proto, port, append(path, hop), hops,
			func(app *host, path []Step) Result {
				return m.deliverTo(app, origin, d, proto, port, path, hops+1, land)
			})
	case "VirtualNetworkGateway":
		return Result{LeavesTo: rt.Hub.res.ID, Path: append(path, hop, m.step(rt.Hub.res.ID, "the hub's routing decides")),
			Reason: fmt.Sprintf("it goes to %s, a Virtual WAN hub. It passes traffic between its networks unless its routing or firewall says otherwise, which Rubix can't see", rt.Hub.res.Name)}
	case "Internet":
		return Result{Reason: fmt.Sprintf("%s sends it to the internet, where %s's private address can't be reached", rt, d.res.Name),
			Path: append(path, hop)}
	}
	return Result{Reason: fmt.Sprintf("%s drops it", rt), Path: append(path, hop)}
}

// viaAppliance passes a flow through the virtual appliance a route points at:
// the appliance must be a VM in the diagram with that fixed address, in the
// same or a peered network, its NSGs must let the flow in and out, and it must
// have IP forwarding on. Then next carries on from the appliance.
func (m *Model) viaAppliance(at, origin *host, rt Route, dst addr, proto string, port int, path []Step, hops int,
	next func(app *host, path []Step) Result) Result {
	app := m.byIP[rt.NextHopIP]
	switch {
	case app == nil:
		if x := m.existingHolding(at, rt.NextHopIP); x != nil {
			return Result{LeavesTo: x.res.ID, Path: append(path, m.step(x.res.ID, x.appliance(rt.NextHopIP)+" decides")),
				Reason: fmt.Sprintf("it goes to %s. That network is someone else's: Rubix can't see its rules, so it can't say whether they allow %s/%s",
					x.appliance(rt.NextHopIP), strings.ToLower(proto), portText(port))}
		}
		return Result{Reason: fmt.Sprintf("%s: no VM in the diagram has the fixed address %s, so Rubix can't follow it", rt, rt.NextHopIP), Path: path}
	case app == at || hops >= maxHops:
		return Result{Reason: fmt.Sprintf("routing loop: %s sends it back to %s", rt, app.res.Name), Path: path}
	case at.subnet.vnet == nil || app.subnet.vnet == nil ||
		(at.subnet.vnet != app.subnet.vnet && !at.subnet.vnet.peeredWith(app.subnet.vnet)):
		return Result{Reason: fmt.Sprintf("%s: %s isn't in %s's network or one peered with it", rt, app.res.Name, at.subnet.res.Name), Path: path}
	}
	if app.fw {
		rule, ok := m.firewallAllows(app, origin.private(), dst, proto, port)
		if !ok {
			return Result{Reason: fmt.Sprintf("%s blocks it: no firewall rule allows %s/%s (Azure Firewall denies by default)", app.res.Name, strings.ToLower(proto), portText(port)),
				Path: append(path, m.step(app.res.ID, "no rule allows it")), Firewall: app.res.ID}
		}
		return next(app, append(path, m.step(app.res.ID, "allowed by "+rule)))
	}
	if r, ok := m.filter(app, Inbound, origin.private(), dst, proto, port); !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it arriving at %s", r, app.res.Name), Path: append(path, m.step(app.res.ID, "")), Decided: r}
	}
	if !app.forwards {
		return Result{Reason: fmt.Sprintf("%s drops it: IP forwarding is off, so it only accepts traffic addressed to itself", app.res.Name),
			Path: append(path, m.step(app.res.ID, "IP forwarding off"))}
	}
	if r, ok := m.filter(app, Outbound, origin.private(), dst, proto, port); !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it leaving %s", r, app.res.Name), Path: append(path, m.step(app.res.ID, "")), Decided: r}
	}
	return next(app, append(path, m.step(app.res.ID, "forwards it")))
}

// exit follows traffic for the internet out of at's subnet by its 0.0.0.0/0
// route: Internet leaves; a virtual appliance forwards it and the walk
// continues from there; None (or anything else) drops it. done gets the VM
// whose egress the internet sees.
func (m *Model) exit(at, origin *host, proto string, port int, path []Step, hops int, done func(exit *host, path []Step) Result) Result {
	rt := m.route(at.res.ID, anywhere)
	switch rt.NextHop {
	case "Internet":
		return done(at, path)
	case "VirtualNetworkGateway":
		hub := rt.Hub.res
		return Result{LeavesTo: hub.ID, Path: append(path, Step{At: at.subnet.res.ID, Name: at.subnet.res.Name, Note: rt.String() + " (learned from " + hub.Name + ")"}, m.step(hub.ID, "its firewall decides")),
			Reason: fmt.Sprintf("it goes to the firewall in %s. That hub is someone else's: Rubix can't see its rules, so it can't say whether they allow %s/%s", hub.Name, strings.ToLower(proto), portText(port))}
	case "VirtualAppliance":
		hop := Step{At: at.subnet.res.ID, Name: at.subnet.res.Name, Note: rt.String()}
		return m.viaAppliance(at, origin, rt, publicAny, proto, port, append(path, hop), hops,
			func(app *host, path []Step) Result { return m.exit(app, origin, proto, port, path, hops+1, done) })
	}
	return Result{Reason: fmt.Sprintf("%s in %s keeps it off the internet", rt, at.subnet.res.Name), Path: path}
}

// commonPeer is a VNet both a and b are peered with, if any.
func commonPeer(a, b *vnet) *vnet {
	if a == nil || b == nil {
		return nil
	}
	for _, p := range a.peers {
		if b.peeredWith(p) {
			return p
		}
	}
	return nil
}

func (m *Model) step(id, note string) Step { return Step{At: id, Name: m.name(id), Note: note} }

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// filter runs a host's NSGs for one direction, in Azure's order. The first
// that denies decides; if all allow, the last one checked is reported. With
// no NSG, Azure doesn't filter at all: allowed, no rule.
func (m *Model) filter(h *host, dir Direction, src, dst addr, proto string, port int) (*Rule, bool) {
	var last *Rule
	for _, nsg := range h.chain(dir) {
		r := evaluate(nsg, dir, src, dst, proto, port, h.space())
		if !r.Allow {
			return &r, false
		}
		last = &r
	}
	return last, true
}

func (m *Model) denied(path []Step, r *Rule, format string, who string) Result {
	return Result{Reason: fmt.Sprintf(format, r.String(), who), Path: path, Decided: r}
}

// arrive applies the destination's inbound NSG.
func (m *Model) arrive(d *host, from addr, proto string, port int, path []Step, via string) Result {
	r, ok := m.filter(d, Inbound, from, d.private(), proto, port)
	last := m.step(d.res.ID, "")
	if r != nil {
		last.Note = "in: " + r.String()
	}
	path = append(path, last)
	if !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it arriving at %s", r.String(), d.res.Name), Path: path, Decided: r}
	}
	why := fmt.Sprintf("%s allows it", r)
	if r == nil {
		why = d.res.Name + " has no NSG, so nothing filters it"
	}
	if via != "" {
		why = via + "; " + why
	}
	return Result{Allowed: true, Reason: why, Path: path, Decided: r}
}

// toInternet: outbound NSG, the 0.0.0.0/0 route (through any appliances),
// then the egress method of the VM that finally leaves.
func (m *Model) toInternet(h *host, port int, proto string) Result {
	path := []Step{m.step(h.res.ID, "")}
	r, ok := m.filter(h, Outbound, h.private(), publicAny, proto, port)
	if !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it leaving %s", r, h.res.Name), Path: path, Decided: r}
	}
	if r != nil {
		path[0].Note = "out: " + r.String()
	}
	return m.exit(h, h, proto, port, path, 0, func(exit *host, path []Step) Result {
		eg := m.EgressIP(exit.res.ID)
		if exit.fw {
			eg = Egress{Kind: "firewall", Via: exit.res.ID, Note: "through " + exit.res.Name + "'s public IP (the firewall translates outgoing addresses to its own)"}
		}
		path = append(path, Step{At: Internet, Name: "the internet", Note: "route 0.0.0.0/0 → Internet; " + eg.Note})
		reason := "it leaves " + eg.Note
		if exit != h {
			reason = "it leaves through " + exit.res.Name + ", then " + eg.Note
		}
		return Result{Allowed: true, Reason: reason, Path: path, Decided: r}
	})
}

// viaInternet runs a flow that leaves a VM for a public address: the VM's
// outbound NSG and its way out first, then whatever happens on the public
// side, where the destination sees an internet source.
func (m *Model) viaInternet(h *host, proto string, port int, public func() Result) Result {
	if r, ok := m.filter(h, Outbound, h.private(), publicAny, proto, port); !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it leaving %s", r, h.res.Name), Path: []Step{m.step(h.res.ID, "")}, Decided: r}
	}
	return m.exit(h, h, proto, port, []Step{m.step(h.res.ID, "")}, 0, func(*host, []Step) Result { return public() })
}

// fromInternet: the destination must have a public way in.
func (m *Model) fromInternet(dst string, port int, proto string) Result {
	start := Step{At: Internet, Name: "the internet"}
	if l := m.lbs[dst]; l != nil && l.internal {
		return Result{Reason: fmt.Sprintf("%s is internal: it has only a private address", l.res.Name), Path: []Step{start}}
	}
	if l := m.lbs[dst]; l != nil {
		return m.throughLB(l, port, proto, start, "")
	}
	d := m.hosts[dst]
	if d == nil {
		return Result{Reason: fmt.Sprintf("%s can't be reached from the internet: only virtual machines and load balancers can", m.name(dst))}
	}
	return m.fromInternetPath(d, port, proto, start)
}

// fromInternetPath tries every public way into a VM: its own public IP, then
// each public load balancer that forwards this port to it. The first that
// allows the flow wins; otherwise the first refusal is reported.
func (m *Model) fromInternetPath(d *host, port int, proto string, start Step) Result {
	var first *Result
	try := func(r Result) bool {
		if r.Allowed {
			return true
		}
		if first == nil {
			first = &r
		}
		return false
	}
	if d.publicIP {
		r := m.publicArrive(d, d.basicIP, "its public IP", port, proto, []Step{start, {At: d.res.ID, Name: d.res.Name + " public IP"}})
		if try(r) {
			return r
		}
	}
	for _, id := range m.lbIDs() {
		l := m.lbs[id]
		if l.internal || !l.has(d.res.ID) {
			continue
		}
		r := m.throughLB(l, port, proto, start, d.res.ID)
		if try(r) {
			return r
		}
	}
	for _, id := range m.fwIDs {
		for _, r := range m.dnatTo(m.fws[id], d, port, proto) {
			if try(r) {
				return r
			}
		}
	}
	if first != nil {
		return *first
	}
	return Result{Reason: fmt.Sprintf("%s has no public IP, and no public load balancer or firewall DNAT rule sends %s/%d to it", d.res.Name, strings.ToLower(proto), port),
		Path: []Step{start}}
}

func (m *Model) lbIDs() []string {
	ids := make([]string, 0, len(m.lbs))
	for id := range m.lbs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// toInternalLB: a VM reaches an internal load balancer's private frontend by
// its routes, then the load balancing rule passes the flow to a backend.
// Internal load balancers keep the client's address, so the backend's NSGs
// see the VM that sent it.
func (m *Model) toInternalLB(h *host, l *lb, port int, proto string) Result {
	if l.fe.subnet == nil {
		return Result{Reason: fmt.Sprintf("%s isn't in a subnet", l.res.Name)}
	}
	path := []Step{m.step(h.res.ID, "")}
	r, ok := m.filter(h, Outbound, h.private(), l.fe.private(), proto, port)
	if !ok {
		return m.denied(path, r, "%s blocks it leaving %s", h.res.Name)
	} else if r != nil {
		path[0].Note = "out: " + r.String()
	}
	return m.deliverTo(h, h, l.fe, proto, port, path, 0, func(path []Step) Result {
		at := Step{At: l.res.ID, Name: l.res.Name, Note: fmt.Sprintf("forwards %s/%d", strings.ToLower(l.proto), l.port)}
		path = append(path, at)
		if !protoMatches(l.proto, proto) || l.port != port {
			return Result{Reason: fmt.Sprintf("%s only forwards %s/%d", l.res.Name, strings.ToLower(l.proto), l.port), Path: path}
		}
		var first *Result
		for _, b := range l.backends {
			d := m.hosts[b]
			if d == nil {
				continue
			}
			res := m.arrive(d, h.private(), proto, port, append([]Step{}, path...), "reached through "+l.res.Name)
			if res.Allowed {
				return res
			}
			if first == nil {
				first = &res
			}
		}
		if first != nil {
			return *first
		}
		return Result{Reason: l.res.Name + " has no backend VMs", Path: path}
	})
}

func (l *lb) has(vm string) bool {
	for _, b := range l.backends {
		if b == vm {
			return true
		}
	}
	return false
}

// throughLB sends a flow to a load balancer's frontend. It only forwards its
// one rule's protocol and port. only, if set, limits it to one backend.
func (m *Model) throughLB(l *lb, port int, proto string, start Step, only string) Result {
	at := Step{At: l.res.ID, Name: l.res.Name, Note: fmt.Sprintf("forwards %s/%d", strings.ToLower(l.proto), l.port)}
	if !protoMatches(l.proto, proto) || l.port != port {
		return Result{Reason: fmt.Sprintf("%s only forwards %s/%d", l.res.Name, strings.ToLower(l.proto), l.port), Path: []Step{start, at}}
	}
	var first *Result
	for _, b := range l.backends {
		if only != "" && b != only {
			continue
		}
		d := m.hosts[b]
		if d == nil {
			continue
		}
		r := m.publicArrive(d, l.basic, "through "+l.res.Name, port, proto, []Step{start, at})
		if r.Allowed {
			return r
		}
		if first == nil {
			first = &r
		}
	}
	if first != nil {
		return *first
	}
	return Result{Reason: l.res.Name + " has no backend VMs", Path: []Step{start, at}}
}

// publicArrive is the last hop from the internet: the VM's inbound NSG sees an
// internet source. With no NSG, a Standard public IP or load balancer still
// blocks inbound traffic (secure by default); a Basic one lets it all in.
func (m *Model) publicArrive(d *host, basic bool, via string, port int, proto string, path []Step) Result {
	if !d.hasNSG() && !basic {
		path = append(path, m.step(d.res.ID, "no NSG"))
		return Result{Reason: fmt.Sprintf("%s has no NSG, and Standard public IPs and load balancers block inbound traffic unless an NSG allows it", d.res.Name), Path: path}
	}
	return m.arrive(d, publicAny, proto, port, path, "reached "+via)
}

// NextHop reports whether a route table sends traffic to this VM's fixed
// address as a virtual appliance.
func (m *Model) NextHop(vmID string) bool {
	h := m.hosts[vmID]
	if h == nil || !h.ip.IsValid() {
		return false
	}
	for _, r := range m.ix.All() {
		if r.Type != ir.TypeRouteTable {
			continue
		}
		for _, rt := range r.Properties.Routes {
			if rt.NextHopType == ir.NextHopVirtualAppliance && rt.NextHopIP == h.ip.String() {
				return true
			}
		}
	}
	return false
}

// SubnetBits is the prefix length of the subnet a VM, scale set or Lustre file
// system sits in (24 for a /24), or 0 when it isn't in one.
func (m *Model) SubnetBits(id string) int {
	if h := m.anyHost(id); h != nil && h.subnet != nil && h.subnet.net.IsValid() {
		return h.subnet.net.Bits()
	}
	return 0
}

// existingHolding is the existing VNet, peered and connected with at's VNet,
// whose address space holds ip: typically the organisation's hub firewall.
func (m *Model) existingHolding(at *host, ip netip.Addr) *vnet {
	if at == nil || at.subnet == nil || at.subnet.vnet == nil {
		return nil
	}
	for _, p := range at.subnet.vnet.peers {
		if !p.existing {
			continue
		}
		for _, sp := range p.spaces {
			if sp.Contains(ip) {
				return p
			}
		}
	}
	return nil
}

// appliance names what an existing network has at an address: its firewall, if
// that's the address given for it.
func (v *vnet) appliance(ip netip.Addr) string {
	if v.res.Properties.HubFirewallIP == ip.String() {
		return fmt.Sprintf("the firewall in %s (%s)", v.res.Name, ip)
	}
	return fmt.Sprintf("the appliance at %s in %s", ip, v.res.Name)
}
