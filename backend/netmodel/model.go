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
}

type vnet struct {
	res    ir.Resource
	spaces []netip.Prefix
	peers  []*vnet // directly peered VNets, in edge order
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
}

// host is a VM's network interface.
type host struct {
	res      ir.Resource
	subnet   *subnet
	nsgs     []ir.Resource // NIC NSGs (Azure allows one; more is reported)
	publicIP bool
	basicIP  bool
}

type lb struct {
	res      ir.Resource
	basic    bool
	proto    string
	port     int
	backends []string
}

// Build makes the model. Unknown references are skipped: the validator reports
// them.
func Build(d *ir.Diagram) *Model {
	ix := graph.NewIndex(d)
	m := &Model{ix: ix, vnets: map[string]*vnet{}, subnets: map[string]*subnet{}, hosts: map[string]*host{}, lbs: map[string]*lb{}}

	for _, r := range d.Resources {
		if r.Type != ir.TypeVPC {
			continue
		}
		v := &vnet{res: r}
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
		m.subnets[r.ID] = s
	}
	for _, r := range d.Resources {
		switch r.Type {
		case ir.TypeVirtualMachine:
			h := &host{res: r, publicIP: r.Properties.PublicIP, basicIP: r.Properties.PublicIPSKU == ir.PublicIPSKUBasic}
			h.subnet = m.subnets[m.parent(r, ir.RelDeployedIn, ir.TypeSubnet)]
			for _, e := range ix.Out(r.ID, ir.RelProtectedBy) {
				if nsg, ok := ix.Resource(e.Target); ok && nsg.Type == ir.TypeSecurityGroup {
					h.nsgs = append(h.nsgs, nsg)
				}
			}
			m.hosts[r.ID] = h
			m.ids = append(m.ids, r.ID)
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

func (h *host) private() addr {
	if h.subnet == nil {
		return addr{}
	}
	return addr{net: h.subnet.net, vnet: h.space()}
}

// ─────────────────────────────────────────────────────────────────────────────
// ROUTES
// ─────────────────────────────────────────────────────────────────────────────

// Route is one entry of a subnet's effective route table.
type Route struct {
	Prefix  netip.Prefix
	NextHop string // "VnetLocal", "VNetPeering", "Internet" or "None" (dropped)
	Source  string // "Default" for Azure's system routes
}

// noneRanges are private ranges Azure drops unless they're in the VNet.
var noneRanges = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10"}

// EffectiveRoutes returns the routes a VM's network interface uses.
func (m *Model) EffectiveRoutes(vmID string) []Route {
	h := m.hosts[vmID]
	if h == nil {
		return nil
	}
	var out []Route
	if h.subnet != nil && h.subnet.vnet != nil {
		for _, s := range h.subnet.vnet.spaces {
			out = append(out, Route{s, "VnetLocal", "Default"})
		}
		for _, p := range h.subnet.vnet.peers {
			for _, s := range p.spaces {
				out = append(out, Route{s, "VNetPeering", "Default"})
			}
		}
	}
	out = append(out, Route{netip.MustParsePrefix("0.0.0.0/0"), "Internet", "Default"})
	for _, c := range noneRanges {
		out = append(out, Route{netip.MustParsePrefix(c), "None", "Default"})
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
	Kind string // "nat_gateway", "public_ip" or "default_outbound"
	Via  string // the NAT gateway, or the VM for its own public IP
	Note string
}

// EgressIP returns how a VM's traffic to the internet leaves Azure. A NAT
// gateway on its subnet takes precedence over the VM's own public IP (which
// still accepts inbound traffic); without either, Azure's default outbound
// access is used, which new virtual networks no longer get.
func (m *Model) EgressIP(vmID string) Egress {
	h := m.hosts[vmID]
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
		return m.viaInternet(h, proto, port, func() Result { return m.throughLB(l, port, proto, m.step(src, ""), "") })
	}
	d := m.hosts[dst]
	if d == nil || d.subnet == nil {
		return Result{Reason: fmt.Sprintf("%s isn't a virtual machine in a subnet", m.name(dst))}
	}

	// Private path: the route to the destination's subnet decides first.
	rt := m.route(src, d.subnet.net)
	if rt.NextHop == "VnetLocal" || rt.NextHop == "VNetPeering" {
		path := []Step{m.step(src, "")}
		if r, ok := m.filter(h, Outbound, h.private(), d.private(), proto, port); !ok {
			return m.denied(path, r, "%s blocks it leaving %s", h.res.Name)
		} else if r != nil {
			path[0].Note = "out: " + r.String()
		}
		path = append(path, Step{At: d.subnet.res.ID, Name: d.subnet.res.Name, Note: "route " + rt.Prefix.String() + " → " + rt.NextHop})
		return m.arrive(d, h.private(), proto, port, path, "")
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

// toInternet: outbound NSG, the Internet route, then the egress method.
func (m *Model) toInternet(h *host, port int, proto string) Result {
	path := []Step{m.step(h.res.ID, "")}
	r, ok := m.filter(h, Outbound, h.private(), publicAny, proto, port)
	if !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it leaving %s", r, h.res.Name), Path: path, Decided: r}
	}
	if r != nil {
		path[0].Note = "out: " + r.String()
	}
	eg := m.EgressIP(h.res.ID)
	path = append(path, Step{At: Internet, Name: "the internet", Note: "route 0.0.0.0/0 → Internet; " + eg.Note})
	return Result{Allowed: true, Reason: "it leaves " + eg.Note, Path: path, Decided: r}
}

// viaInternet runs a flow that leaves a VM for a public address: the VM's
// outbound NSG first, then whatever happens on the public side, where the
// destination sees the VM's egress address (an internet source).
func (m *Model) viaInternet(h *host, proto string, port int, public func() Result) Result {
	if r, ok := m.filter(h, Outbound, h.private(), publicAny, proto, port); !ok {
		return Result{Reason: fmt.Sprintf("%s blocks it leaving %s", r, h.res.Name), Path: []Step{m.step(h.res.ID, "")}, Decided: r}
	}
	return public()
}

// fromInternet: the destination must have a public way in.
func (m *Model) fromInternet(dst string, port int, proto string) Result {
	start := Step{At: Internet, Name: "the internet"}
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
		if !l.has(d.res.ID) {
			continue
		}
		r := m.throughLB(l, port, proto, start, d.res.ID)
		if try(r) {
			return r
		}
	}
	if first != nil {
		return *first
	}
	return Result{Reason: fmt.Sprintf("%s has no public IP and no public load balancer sends %s/%d to it", d.res.Name, strings.ToLower(proto), port),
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
