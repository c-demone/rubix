package netmodel

import (
	"fmt"
	"net/netip"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// Direction is the way traffic crosses an NSG.
type Direction string

const (
	Inbound  Direction = "Inbound"
	Outbound Direction = "Outbound"
)

// Rule is one NSG security rule, as Azure sees it.
type Rule struct {
	NSG       string // NSG resource id ("" for nothing)
	NSGName   string
	Name      string
	Priority  int
	Direction Direction
	Allow     bool
	Protocol  string // "Tcp", "Udp", "Icmp" or "*", as emitted
	FromPort  int    // destination port range; 0-65535 for any
	ToPort    int
	Source    string // address prefix: CIDR, IP, "*" or a service tag
	Dest      string
	Default   bool // one of Azure's built-in rules
}

// Ports renders the destination port range the way Terraform gets it.
func (r Rule) Ports() string {
	switch {
	case r.FromPort == 0 && r.ToPort == 65535:
		return "*"
	case r.FromPort == r.ToPort:
		return fmt.Sprint(r.ToPort)
	default:
		return fmt.Sprintf("%d-%d", r.FromPort, r.ToPort)
	}
}

func (r Rule) String() string {
	if r.Default {
		return fmt.Sprintf("default rule %s (%d)", r.Name, r.Priority)
	}
	return fmt.Sprintf("%s rule %s (%d)", r.NSGName, r.Name, r.Priority)
}

// portSpan turns an IR rule's ports into a range: both 0 is any port; from 0
// (or equal to to) is the single port to.
func portSpan(from, to int) (int, int) {
	switch {
	case from == 0 && to == 0:
		return 0, 65535
	case from == 0 || from == to:
		return to, to
	default:
		return from, to
	}
}

func protocol(p string) string {
	if p == "" || p == "*" {
		return p
	}
	return strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
}

// CustomRules returns an NSG's own rules exactly as the compiler emits them:
// inbound rules first, then outbound, in list order. Priorities start at 100
// and go up by 10; a rule with its own priority resets the count from there.
// Inbound rules filter on the source address, outbound on the destination.
func CustomRules(nsg ir.Resource) []Rule {
	var out []Rule
	add := func(list []ir.SecurityRule, dir Direction, prefix string) {
		priority := 100
		for _, sr := range list {
			name := sr.Name
			if name == "" {
				name = fmt.Sprintf("%s-%d", prefix, priority)
			}
			if sr.Priority > 0 {
				priority = sr.Priority
			}
			from, to := portSpan(sr.FromPort, sr.ToPort)
			r := Rule{
				NSG: nsg.ID, NSGName: nsg.Name, Name: name, Priority: priority, Direction: dir,
				Allow: !strings.EqualFold(sr.Action, "deny"), Protocol: protocol(sr.Protocol),
				FromPort: from, ToPort: to, Source: "*", Dest: "*",
			}
			if dir == Inbound {
				r.Source = sr.CIDR
			} else {
				r.Dest = sr.CIDR
			}
			out = append(out, r)
			priority += 10
		}
	}
	add(nsg.Properties.IngressRules, Inbound, "inbound")
	add(nsg.Properties.EgressRules, Outbound, "outbound")
	return out
}

// DefaultRules are the rules Azure adds to every NSG, below any custom rule.
func DefaultRules(dir Direction) []Rule {
	any := func(name string, p int, allow bool, src, dst string) Rule {
		return Rule{Name: name, Priority: p, Direction: dir, Allow: allow, Protocol: "*",
			FromPort: 0, ToPort: 65535, Source: src, Dest: dst, Default: true}
	}
	if dir == Inbound {
		return []Rule{
			any("AllowVnetInBound", 65000, true, "VirtualNetwork", "VirtualNetwork"),
			any("AllowAzureLoadBalancerInBound", 65001, true, "AzureLoadBalancer", "*"),
			any("DenyAllInBound", 65500, false, "*", "*"),
		}
	}
	return []Rule{
		any("AllowVnetOutBound", 65000, true, "VirtualNetwork", "VirtualNetwork"),
		any("AllowInternetOutBound", 65001, true, "*", "Internet"),
		any("DenyAllOutBound", 65500, false, "*", "*"),
	}
}

// effective returns one direction of an NSG's rules in the order Azure
// evaluates them: custom rules by priority, then the defaults.
func effective(nsg ir.Resource, dir Direction) []Rule {
	var out []Rule
	for _, r := range CustomRules(nsg) {
		if r.Direction == dir {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority < out[j].Priority })
	return append(out, DefaultRules(dir)...)
}

// ─────────────────────────────────────────────────────────────────────────────
// ADDRESSES
// ─────────────────────────────────────────────────────────────────────────────

// addr is one end of a flow as an NSG sees it. A VM's private address is
// assigned by Azure at deploy time, so it is known only as "somewhere in its
// subnet"; the internet is any public address.
type addr struct {
	internet bool
	net      netip.Prefix // the subnet, for a private address
	vnet     []netip.Prefix
}

var publicAny = addr{internet: true}

// covers says whether a rule prefix matches every address the endpoint could
// have. vnet is the address space the VirtualNetwork tag stands for, from the
// point of view of the NIC being filtered.
func covers(prefix string, a addr, vnet []netip.Prefix) bool {
	switch strings.ToLower(prefix) {
	case "*", "any":
		return true
	case "internet":
		return a.internet
	case "virtualnetwork":
		return !a.internet && containedIn(a.net, vnet)
	case "azureloadbalancer":
		return false // health probes only; no flow Rubix asks about starts there
	case "":
		return false // invalid rule; the validator reports it
	}
	p, ok := parsePrefix(prefix)
	if !ok {
		return false
	}
	if a.internet {
		// "The internet" is every public address: only a rule for all
		// addresses covers it. A rule for one public range lets that range in
		// but doesn't open the address to the internet at large.
		return p.Bits() == 0
	}
	return p.Bits() <= a.net.Bits() && p.Contains(a.net.Addr())
}

func containedIn(p netip.Prefix, spaces []netip.Prefix) bool {
	for _, s := range spaces {
		if s.Bits() <= p.Bits() && s.Contains(p.Addr()) {
			return true
		}
	}
	return false
}

// parsePrefix accepts a CIDR or a single IP.
func parsePrefix(s string) (netip.Prefix, bool) {
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		return p.Masked(), err == nil
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, false
	}
	return netip.PrefixFrom(a, a.BitLen()), true
}

func protoMatches(rule, proto string) bool {
	return rule == "*" || strings.EqualFold(rule, proto)
}

func portMatches(r Rule, proto string, port int) bool {
	if strings.EqualFold(proto, "icmp") {
		return true // ICMP has no ports; Azure ignores the range
	}
	return port >= r.FromPort && port <= r.ToPort
}

// evaluate runs one direction of an NSG for a flow and returns the rule that
// decides it. Azure stops at the first matching rule in priority order.
func evaluate(nsg ir.Resource, dir Direction, src, dst addr, proto string, port int, vnet []netip.Prefix) Rule {
	for _, r := range effective(nsg, dir) {
		if protoMatches(r.Protocol, proto) && portMatches(r, proto, port) &&
			covers(r.Source, src, vnet) && covers(r.Dest, dst, vnet) {
			if r.Default {
				r.NSG, r.NSGName = nsg.ID, nsg.Name
			}
			return r
		}
	}
	panic("unreachable: DenyAll matches everything")
}
