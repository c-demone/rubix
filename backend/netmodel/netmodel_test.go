package netmodel

import (
	"fmt"
	"math/rand"
	"net/netip"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

func res(id string, t ir.ResourceType, container string, p ir.Properties) ir.Resource {
	return ir.Resource{ID: id, Type: t, Name: id, Provider: ir.ProviderAzure, ContainerID: container, Properties: p}
}

func edge(src, dst string, rel ir.Relationship) ir.Edge {
	return ir.Edge{ID: src + "-" + dst, Source: src, Target: dst, Relationship: rel}
}

func rule(name, proto string, port int, cidr, action string) ir.SecurityRule {
	return ir.SecurityRule{Name: name, Protocol: proto, ToPort: port, CIDR: cidr, Action: action}
}

// net1: one VNet, two subnets, an NSG'd VM with a public IP, a plain VM, and
// a second VNet with no peering.
func net1() *ir.Diagram {
	return &ir.Diagram{
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "", ir.Properties{}),
			res("vnet", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("snet-a", ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: "10.0.1.0/24"}),
			res("snet-b", ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: "10.0.2.0/24"}),
			res("nsg", ir.TypeSecurityGroup, "rg", ir.Properties{
				IngressRules: []ir.SecurityRule{
					rule("ssh-office", "tcp", 22, "203.0.113.0/24", "allow"),
					rule("https", "tcp", 443, "0.0.0.0/0", "allow"),
					rule("no-b", "*", 0, "10.0.2.0/24", "deny"),
				},
				EgressRules: []ir.SecurityRule{rule("no-smtp", "tcp", 25, "0.0.0.0/0", "deny")},
			}),
			res("vm-a", ir.TypeVirtualMachine, "snet-a", ir.Properties{PublicIP: true}),
			res("vm-b", ir.TypeVirtualMachine, "snet-b", ir.Properties{}),
			res("vnet2", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.9.0.0/16"}),
			res("snet-x", ir.TypeSubnet, "vnet2", ir.Properties{CIDRBlock: "10.9.1.0/24"}),
			res("vm-x", ir.TypeVirtualMachine, "snet-x", ir.Properties{}),
		},
		Edges: []ir.Edge{edge("vm-a", "nsg", ir.RelProtectedBy)},
	}
}

func TestCustomRulesNumbering(t *testing.T) {
	nsg := res("n", ir.TypeSecurityGroup, "", ir.Properties{
		IngressRules: []ir.SecurityRule{
			{Protocol: "tcp", ToPort: 22, CIDR: "10.0.0.0/8"},
			{Protocol: "TCP", FromPort: 8000, ToPort: 8080, CIDR: "*", Priority: 300, Action: "Deny"},
			{Protocol: "*", CIDR: "*"},
		},
		EgressRules: []ir.SecurityRule{{Protocol: "udp", ToPort: 53, CIDR: "10.0.0.4"}},
	})
	var got []string
	for _, r := range CustomRules(nsg) {
		got = append(got, fmt.Sprintf("%s %d %s %v %s %s %s>%s", r.Name, r.Priority, r.Direction, r.Allow, r.Protocol, r.Ports(), r.Source, r.Dest))
	}
	want := []string{
		"inbound-100 100 Inbound true Tcp 22 10.0.0.0/8>*",
		"inbound-110 300 Inbound false Tcp 8000-8080 *>*",
		"inbound-310 310 Inbound true * * *>*",
		"outbound-100 100 Outbound true Udp 53 *>10.0.0.4",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestReachable(t *testing.T) {
	m := Build(net1())
	cases := []struct {
		src, dst string
		port     int
		proto    string
		allowed  bool
		reason   string // substring
	}{
		// From the internet through vm-a's Standard public IP.
		{Internet, "vm-a", 443, "tcp", true, "nsg rule https (110) allows it"},
		{Internet, "vm-a", 22, "tcp", false, "DenyAllInBound"}, // only the office range may SSH
		{Internet, "vm-b", 22, "tcp", false, "vm-b has no public IP, and no public load balancer or firewall DNAT rule"},
		// Inside the VNet: vm-a's NSG denies snet-b, the default rule allows the rest.
		{"vm-b", "vm-a", 8080, "tcp", false, "nsg rule no-b (120) blocks it arriving at vm-a"},
		// 0.0.0.0/0 covers private addresses too, so https (110) wins before no-b (120).
		{"vm-b", "vm-a", 443, "tcp", true, "nsg rule https (110) allows it"},
		{"vm-a", "vm-b", 8080, "tcp", true, "vm-b has no NSG"},
		// Outbound: SMTP blocked by vm-a's egress rule; HTTPS out allowed.
		{"vm-a", Internet, 25, "tcp", false, "nsg rule no-smtp (100) blocks it leaving vm-a"},
		{"vm-a", Internet, 443, "tcp", true, "own public IP"},
		{"vm-b", Internet, 443, "tcp", true, "default outbound"},
		// Different VNet, no peering: private route is None, and vm-x has no public side.
		{"vm-a", "vm-x", 22, "tcp", false, "different networks with no peering (route 10.0.0.0/8 → None)"},
		{"vm-x", "vm-a", 443, "tcp", true, "reached its public IP"},
	}
	for _, c := range cases {
		r := m.Reachable(c.src, c.dst, c.port, c.proto)
		if r.Allowed != c.allowed || !strings.Contains(r.Reason, c.reason) {
			t.Errorf("%s → %s %s/%d: allowed=%v %q; want allowed=%v containing %q", c.src, c.dst, c.proto, c.port, r.Allowed, r.Reason, c.allowed, c.reason)
		}
	}
}

func TestPathAndDecidingRule(t *testing.T) {
	r := Build(net1()).Reachable(Internet, "vm-a", 443, "tcp")
	if r.Decided == nil || r.Decided.Name != "https" || r.Decided.NSGName != "nsg" {
		t.Fatalf("decided: %+v", r.Decided)
	}
	var steps []string
	for _, s := range r.Path {
		steps = append(steps, s.Name)
	}
	if got := strings.Join(steps, " → "); got != "the internet → vm-a public IP → vm-a" {
		t.Fatalf("path %s", got)
	}
}

func TestPublicIPWithoutNSG(t *testing.T) {
	d := net1()
	d.Edges = nil // vm-a loses its NSG
	m := Build(d)
	if r := m.Reachable(Internet, "vm-a", 22, "tcp"); r.Allowed || !strings.Contains(r.Reason, "Standard public IPs and load balancers block inbound") {
		t.Fatalf("standard: %+v", r)
	}
	d.Resources[5].Properties.PublicIPSKU = ir.PublicIPSKUBasic
	m = Build(d)
	if r := m.Reachable(Internet, "vm-a", 22, "tcp"); !r.Allowed || !strings.Contains(r.Reason, "no NSG") {
		t.Fatalf("basic: %+v", r)
	}
	if ex := m.ExposedToInternet(); len(ex) != 1 || ex[0].String() != "vm-a */all ports via vm-a public IP" {
		t.Fatalf("exposure: %v", ex)
	}
}

func TestLoadBalancer(t *testing.T) {
	d := &ir.Diagram{
		Resources: []ir.Resource{
			res("vnet", ir.TypeVPC, "", ir.Properties{CIDRBlock: "10.30.0.0/16"}),
			res("snet", ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: "10.30.1.0/24"}),
			res("nsg", ir.TypeSecurityGroup, "", ir.Properties{IngressRules: []ir.SecurityRule{
				rule("http", "tcp", 80, "0.0.0.0/0", "allow"), rule("https", "tcp", 443, "0.0.0.0/0", "allow")}}),
			res("lb", ir.TypeLoadBalancer, "snet", ir.Properties{LBType: ir.LBTypeApplication, Port: 80}),
			res("web1", ir.TypeVirtualMachine, "snet", ir.Properties{}),
			res("web2", ir.TypeVirtualMachine, "snet", ir.Properties{}),
		},
		Edges: []ir.Edge{edge("web1", "nsg", ir.RelProtectedBy), edge("lb", "web1", ir.RelRoutesTo), edge("lb", "web2", ir.RelRoutesTo)},
	}
	m := Build(d)
	if r := m.Reachable(Internet, "lb", 80, "tcp"); !r.Allowed || !strings.Contains(r.Reason, "reached through lb") {
		t.Fatalf("lb 80: %+v", r)
	}
	if r := m.Reachable(Internet, "web1", 443, "tcp"); r.Allowed || !strings.Contains(r.Reason, "only forwards tcp/80") {
		t.Fatalf("443 isn't forwarded even though the NSG allows it: %+v", r)
	}
	// web2 has no NSG behind a Standard LB: closed.
	if r := m.Reachable(Internet, "web2", 80, "tcp"); r.Allowed {
		t.Fatalf("web2: %+v", r)
	}
	ex := m.ExposedToInternet()
	if len(ex) != 1 || ex[0].String() != "web1 tcp/80 via lb" || ex[0].Rule.Name != "http" {
		t.Fatalf("exposure: %v", ex)
	}
}

func TestExposureRanges(t *testing.T) {
	d := net1()
	d.Resources[4].Properties.IngressRules = []ir.SecurityRule{
		{Name: "deny-mgmt", Protocol: "tcp", FromPort: 8000, ToPort: 8100, CIDR: "*", Action: "deny"},
		{Name: "web", Protocol: "tcp", FromPort: 7000, ToPort: 9000, CIDR: "0.0.0.0/0", Action: "allow"},
		{Name: "dns", Protocol: "udp", ToPort: 53, CIDR: "Internet"},
	}
	var got []string
	for _, e := range Build(d).ExposedToInternet() {
		got = append(got, e.String()+" ("+e.Rule.Name+")")
	}
	want := "vm-a tcp/7000-7999 via vm-a public IP (web), vm-a tcp/8101-9000 via vm-a public IP (web), vm-a udp/53 via vm-a public IP (dns)"
	if strings.Join(got, ", ") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(got, ", "), want)
	}
}

func TestRoutesAndEgress(t *testing.T) {
	m := Build(net1())
	var got []string
	for _, r := range m.EffectiveRoutes("vm-b") {
		got = append(got, r.Prefix.String()+"→"+r.NextHop)
	}
	if strings.Join(got, " ") != "10.0.0.0/16→VnetLocal 0.0.0.0/0→Internet 10.0.0.0/8→None 172.16.0.0/12→None 192.168.0.0/16→None 100.64.0.0/10→None" {
		t.Fatalf("routes: %v", got)
	}
	if e := m.EgressIP("vm-a"); e.Kind != "public_ip" {
		t.Fatalf("vm-a: %+v", e)
	}
	if e := m.EgressIP("vm-b"); e.Kind != "default_outbound" {
		t.Fatalf("vm-b: %+v", e)
	}
	rules := m.EffectiveRules("vm-a")
	if len(rules) != 3+3+1+3 || rules[3].Name != "AllowVnetInBound" || rules[3].NSGName != "nsg" {
		t.Fatalf("effective rules: %+v", rules)
	}
	if m.EffectiveRules("vm-b") != nil {
		t.Fatal("vm-b has no NSG")
	}
}

func TestProblems(t *testing.T) {
	d := net1()
	d.Resources = append(d.Resources,
		res("snet-c", ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: "10.0.2.128/25"}), // overlaps snet-b
		res("snet-d", ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: "10.1.0.0/24"}),   // outside the VNet
		res("nsg2", ir.TypeSecurityGroup, "rg", ir.Properties{IngressRules: []ir.SecurityRule{
			{Protocol: "tcp", ToPort: 1, CIDR: "*", Priority: 200}, {Protocol: "tcp", ToPort: 2, CIDR: "*", Priority: 200},
			{Protocol: "tcp", ToPort: 3, CIDR: "*", Priority: 5000}}}),
	)
	d.Edges = append(d.Edges, edge("vm-a", "nsg2", ir.RelProtectedBy))
	var got []string
	for _, p := range Build(d).Problems() {
		got = append(got, p.Resource+" "+p.Field+": "+p.Message)
	}
	want := []string{
		"snet-c properties.cidr_block: 10.0.2.128/25 overlaps snet-b (10.0.2.0/24) in the same network",
		"snet-d properties.cidr_block: 10.1.0.0/24 isn't inside vnet's address space (10.0.0.0/16)",
		"vm-a : A network interface can have only one NSG, but vm-a is protected by nsg and nsg2. Merge the rules into one NSG.",
		"nsg2 properties.ingress[1].priority: Priority 200 is already used by another inbound rule; each rule needs its own",
		"nsg2 properties.ingress[2].priority: Priority 5000 is outside 100-4096, the range Azure allows for NSG rules",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if p := Build(net1()).Problems(); len(p) != 0 {
		t.Fatalf("clean diagram: %v", p)
	}
}

// ── Property tests ────────────────────────────────────────────────────────────

// Subnets are reported as overlapping exactly when they share an address.
func TestPropertyOverlaps(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for trial := 0; trial < 300; trial++ {
		d := &ir.Diagram{Resources: []ir.Resource{res("vnet", ir.TypeVPC, "", ir.Properties{CIDRBlock: "10.0.0.0/16"})}}
		var nets []netip.Prefix
		for i := 0; i < 2+rng.Intn(5); i++ {
			bits := 20 + rng.Intn(9)
			p := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 0, byte(rng.Intn(256)), byte(rng.Intn(256))}), bits).Masked()
			nets = append(nets, p)
			d.Resources = append(d.Resources, res(fmt.Sprintf("s%d", i), ir.TypeSubnet, "vnet", ir.Properties{CIDRBlock: p.String()}))
		}
		want := 0
		for i := range nets {
			for j := 0; j < i; j++ {
				if nets[i].Overlaps(nets[j]) {
					want++
				}
			}
		}
		got := 0
		for _, p := range Build(d).Problems() {
			if strings.Contains(p.Message, "overlaps") {
				got++
			}
		}
		if got != want {
			t.Fatalf("trial %d: %d overlaps reported, %d real in %v", trial, got, want, nets)
		}
	}
}

// randomNSG builds rules over a small space of ports and sources, so random
// queries often hit them.
func randomRules(rng *rand.Rand, n int) []ir.SecurityRule {
	srcs := []string{"0.0.0.0/0", "*", "10.0.0.0/8", "10.0.2.0/24", "203.0.113.0/24", "Internet", "VirtualNetwork"}
	protos := []string{"tcp", "udp", "*"}
	var out []ir.SecurityRule
	for i := 0; i < n; i++ {
		from := rng.Intn(30)
		out = append(out, ir.SecurityRule{
			Name: fmt.Sprintf("r%d", i), Protocol: protos[rng.Intn(3)], FromPort: from, ToPort: from + rng.Intn(10),
			CIDR: srcs[rng.Intn(len(srcs))], Action: []string{"allow", "deny"}[rng.Intn(2)], Priority: 100 + 10*rng.Intn(40),
		})
	}
	return out
}

type query struct {
	src, dst string
	port     int
	proto    string
}

func randomQuery(rng *rand.Rand) query {
	srcs := []string{Internet, "vm-b", "vm-x"}
	return query{srcs[rng.Intn(3)], "vm-a", rng.Intn(40), []string{"tcp", "udp"}[rng.Intn(2)]}
}

// Removing an allow rule never lets more traffic through.
func TestPropertyRemovingAllowNeverOpens(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	for trial := 0; trial < 500; trial++ {
		d := net1()
		rules := randomRules(rng, 1+rng.Intn(8))
		d.Resources[4].Properties.IngressRules = rules
		before := Build(d)
		var allows []int
		for i, r := range rules {
			if r.Action == "allow" {
				allows = append(allows, i)
			}
		}
		if len(allows) == 0 {
			continue
		}
		k := allows[rng.Intn(len(allows))]
		d.Resources[4].Properties.IngressRules = append(append([]ir.SecurityRule{}, rules[:k]...), rules[k+1:]...)
		after := Build(d)
		for q := 0; q < 20; q++ {
			x := randomQuery(rng)
			if after.Reachable(x.src, x.dst, x.port, x.proto).Allowed && !before.Reachable(x.src, x.dst, x.port, x.proto).Allowed {
				t.Fatalf("trial %d: removing %+v opened %+v", trial, rules[k], x)
			}
		}
	}
}

// A deny at a lower priority number than a matching allow always wins.
func TestPropertyLowerPriorityDenyWins(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for trial := 0; trial < 300; trial++ {
		d := net1()
		rules := randomRules(rng, rng.Intn(6))
		port := rng.Intn(40)
		p := 100 + rng.Intn(3000)
		rules = append(rules,
			ir.SecurityRule{Name: "deny", Protocol: "*", ToPort: port, CIDR: "*", Action: "deny", Priority: p},
			ir.SecurityRule{Name: "allow", Protocol: "*", ToPort: port, CIDR: "*", Action: "allow", Priority: p + 1 + rng.Intn(500)},
		)
		d.Resources[4].Properties.IngressRules = rules
		m := Build(d)
		for _, src := range []string{Internet, "vm-b"} {
			r := m.Reachable(src, "vm-a", port, "tcp")
			if r.Allowed && r.Decided != nil && r.Decided.Name == "allow" {
				t.Fatalf("trial %d: allow at %d beat deny at %d", trial, r.Decided.Priority, p)
			}
		}
	}
}

// Every exposure ExposedToInternet reports is reachable, and a port it
// doesn't report isn't.
func TestPropertyExposureAgreesWithReachable(t *testing.T) {
	rng := rand.New(rand.NewSource(6))
	for trial := 0; trial < 300; trial++ {
		d := net1()
		d.Resources[4].Properties.IngressRules = randomRules(rng, 1+rng.Intn(8))
		m := Build(d)
		open := map[string]bool{}
		for _, e := range m.ExposedToInternet() {
			for port := e.FromPort; port <= min(e.ToPort, 45); port++ {
				for _, p := range []string{"Tcp", "Udp"} {
					if protoMatches(e.Protocol, p) {
						open[fmt.Sprintf("%s/%d", p, port)] = true
					}
				}
			}
		}
		for port := 0; port <= 45; port++ {
			for _, p := range []string{"tcp", "udp"} {
				got := m.Reachable(Internet, "vm-a", port, p).Allowed
				if got != open[fmt.Sprintf("%s/%d", protocol(p), port)] {
					t.Fatalf("trial %d: %s/%d reachable=%v exposure=%v", trial, p, port, got, !got)
				}
			}
		}
	}
}

// subnetNSG adds an NSG on snet-a (where vm-a lives) with the given inbound rules.
func subnetNSG(d *ir.Diagram, rules ...ir.SecurityRule) {
	d.Resources = append(d.Resources, res("nsg-sub", ir.TypeSecurityGroup, "rg", ir.Properties{IngressRules: rules}))
	d.Edges = append(d.Edges, edge("snet-a", "nsg-sub", ir.RelProtectedBy))
}

func TestSubnetNSG(t *testing.T) {
	d := net1()
	// The NIC NSG allows 443 from anywhere; the subnet NSG only allows 443 from the office.
	subnetNSG(d, rule("office-https", "tcp", 443, "203.0.113.0/24", "allow"), rule("no-web", "tcp", 443, "*", "deny"))
	m := Build(d)
	// Inbound: the subnet NSG is checked first and denies.
	if r := m.Reachable(Internet, "vm-a", 443, "tcp"); r.Allowed || r.Decided == nil || r.Decided.NSGName != "nsg-sub" || r.Decided.Name != "no-web" {
		t.Errorf("internet → vm-a:443: %+v", r)
	}
	// Both allow: allowed, and the NIC rule (checked last) is reported.
	d2 := net1()
	subnetNSG(d2, rule("https", "tcp", 443, "0.0.0.0/0", "allow"))
	if r := Build(d2).Reachable(Internet, "vm-a", 443, "tcp"); !r.Allowed || r.Decided.NSGName != "nsg" {
		t.Errorf("both allow: %+v", r)
	}
	// Traffic inside the VNet is filtered by the subnet NSG too.
	d3 := net1()
	subnetNSG(d3, rule("no-b", "*", 0, "10.0.2.0/24", "deny"))
	d3.Edges = d3.Edges[1:] // vm-a has only the subnet NSG now
	if r := Build(d3).Reachable("vm-b", "vm-a", 22, "tcp"); r.Allowed || r.Decided.NSGName != "nsg-sub" {
		t.Errorf("vm-b → vm-a: %+v", r)
	}
	// Effective rules: inbound subnet then NIC, outbound NIC then subnet.
	var order []string
	for _, r := range Build(d2).EffectiveRules("vm-a") {
		if order == nil || order[len(order)-1] != string(r.Direction)+":"+r.NSGName {
			order = append(order, string(r.Direction)+":"+r.NSGName)
		}
	}
	if got := strings.Join(order, " "); got != "Inbound:nsg-sub Inbound:nsg Outbound:nsg Outbound:nsg-sub" {
		t.Errorf("effective rule order: %s", got)
	}
}

// A Standard public IP needs an NSG to let anything in; a subnet NSG counts.
func TestSubnetNSGOpensStandardPublicIP(t *testing.T) {
	d := net1()
	d.Edges = nil // no NIC NSG
	subnetNSG(d, rule("https", "tcp", 443, "Internet", "allow"))
	m := Build(d)
	if r := m.Reachable(Internet, "vm-a", 443, "tcp"); !r.Allowed || r.Decided.NSGName != "nsg-sub" {
		t.Errorf("443: %+v", r)
	}
	if ex := m.ExposedToInternet(); len(ex) != 1 || ex[0].String() != "vm-a tcp/443 via vm-a public IP" {
		t.Errorf("exposure: %v", ex)
	}
}

// With both NSGs, only ports both open are exposed.
func TestExposureNeedsBothNSGs(t *testing.T) {
	d := net1()
	d.Resources[4].Properties.IngressRules = []ir.SecurityRule{rule("https", "tcp", 443, "*", "allow"), rule("ssh", "tcp", 22, "*", "allow")}
	subnetNSG(d, rule("web", "tcp", 80, "*", "allow"), rule("https", "tcp", 443, "*", "allow"))
	var got []string
	for _, e := range Build(d).ExposedToInternet() {
		got = append(got, e.String()+" ("+e.Rule.NSGName+")")
	}
	if strings.Join(got, ", ") != "vm-a tcp/443 via vm-a public IP (nsg)" {
		t.Errorf("got %v", got)
	}
}

func TestSubnetWithTwoNSGs(t *testing.T) {
	d := net1()
	subnetNSG(d)
	d.Edges = append(d.Edges, edge("snet-a", "nsg", ir.RelProtectedBy))
	var got []string
	for _, p := range Build(d).Problems() {
		got = append(got, p.Rule+" "+p.Resource)
	}
	if strings.Join(got, ", ") != "net.one-nsg snet-a" {
		t.Errorf("got %v", got)
	}
}

// ExposedToInternet agrees with Reachable port by port when a subnet NSG and
// a NIC NSG both filter.
func TestPropertyExposureWithSubnetNSG(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for trial := 0; trial < 300; trial++ {
		d := net1()
		d.Resources[4].Properties.IngressRules = randomRules(rng, 1+rng.Intn(6))
		subnetNSG(d, randomRules(rng, 1+rng.Intn(6))...)
		if rng.Intn(3) == 0 {
			d.Edges = d.Edges[1:] // sometimes only the subnet NSG
		}
		m := Build(d)
		open := map[string]bool{}
		for _, e := range m.ExposedToInternet() {
			for port := e.FromPort; port <= min(e.ToPort, 45); port++ {
				for _, p := range []string{"Tcp", "Udp"} {
					if protoMatches(e.Protocol, p) {
						open[fmt.Sprintf("%s/%d", p, port)] = true
					}
				}
			}
		}
		for port := 0; port <= 45; port++ {
			for _, p := range []string{"tcp", "udp"} {
				if got := m.Reachable(Internet, "vm-a", port, p).Allowed; got != open[fmt.Sprintf("%s/%d", protocol(p), port)] {
					t.Fatalf("trial %d: %s/%d reachable=%v exposure=%v", trial, p, port, got, !got)
				}
			}
		}
	}
}

// nat gives snet-a (vm-a's subnet) a NAT gateway.
func nat(d *ir.Diagram, id string) {
	d.Resources = append(d.Resources, res(id, ir.TypeNATGateway, "rg", ir.Properties{}))
	d.Edges = append(d.Edges, edge("snet-a", id, ir.RelEgressVia))
}

func TestNATGatewayEgress(t *testing.T) {
	d := net1()
	nat(d, "nat-a")
	m := Build(d)
	// vm-a has its own public IP, but the NAT gateway takes outbound traffic.
	if e := m.EgressIP("vm-a"); e.Kind != "nat_gateway" || e.Via != "nat-a" {
		t.Errorf("vm-a egress: %+v", e)
	}
	if r := m.Reachable("vm-a", Internet, 443, "tcp"); !r.Allowed || !strings.Contains(r.Reason, "nat-a's fixed public IP") {
		t.Errorf("vm-a → internet: %+v", r)
	}
	// The public IP still accepts inbound traffic.
	if r := m.Reachable(Internet, "vm-a", 443, "tcp"); !r.Allowed {
		t.Errorf("internet → vm-a:443: %+v", r)
	}
	// vm-b's subnet has no NAT gateway: default outbound.
	if e := m.EgressIP("vm-b"); e.Kind != "default_outbound" {
		t.Errorf("vm-b egress: %+v", e)
	}
}

func TestNATGatewayProblems(t *testing.T) {
	d := net1()
	nat(d, "nat-a")
	nat(d, "nat-b")
	d.Resources[5].Properties.PublicIPSKU = ir.PublicIPSKUBasic // vm-a
	d.Resources = append(d.Resources, res("lb", ir.TypeLoadBalancer, "snet-a", ir.Properties{LBSKU: ir.LBSKUBasic}))
	d.Edges = append(d.Edges, edge("lb", "vm-a", ir.RelRoutesTo))
	var got []string
	for _, p := range Build(d).Problems() {
		got = append(got, p.Rule+" "+p.Resource+" "+p.Field)
	}
	want := "net.one-nat snet-a , net.nat-basic vm-a properties.azure.public_ip_sku, net.nat-basic lb properties.azure.lb_sku"
	if strings.Join(got, ", ") != want {
		t.Errorf("got  %s\nwant %s", strings.Join(got, ", "), want)
	}
}

// hubSpoke: spokes a and b peered with the hub, not with each other. The hub
// VM's NSG allows SSH only from the VirtualNetwork tag.
func hubSpoke() *ir.Diagram {
	return &ir.Diagram{
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "", ir.Properties{}),
			res("hub", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.0.0.0/16"}),
			res("snet-hub", ir.TypeSubnet, "hub", ir.Properties{CIDRBlock: "10.0.1.0/24"}),
			res("a", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.1.0.0/16"}),
			res("snet-a", ir.TypeSubnet, "a", ir.Properties{CIDRBlock: "10.1.1.0/24"}),
			res("b", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.2.0.0/16"}),
			res("snet-b", ir.TypeSubnet, "b", ir.Properties{CIDRBlock: "10.2.1.0/24"}),
			res("nsg-hub", ir.TypeSecurityGroup, "rg", ir.Properties{IngressRules: []ir.SecurityRule{
				rule("ssh-vnet", "tcp", 22, "VirtualNetwork", "allow"),
				rule("deny-rest", "*", 0, "*", "deny"),
			}}),
			res("vm-hub", ir.TypeVirtualMachine, "snet-hub", ir.Properties{}),
			res("vm-a", ir.TypeVirtualMachine, "snet-a", ir.Properties{}),
			res("vm-b", ir.TypeVirtualMachine, "snet-b", ir.Properties{}),
		},
		Edges: []ir.Edge{
			edge("hub", "a", ir.RelPeeredWith),
			edge("b", "hub", ir.RelPeeredWith), // direction doesn't matter
			edge("snet-hub", "nsg-hub", ir.RelProtectedBy),
		},
	}
}

func TestPeering(t *testing.T) {
	m := Build(hubSpoke())
	cases := []struct {
		src, dst string
		port     int
		allowed  bool
		reason   string
	}{
		// The peered VNets are in the hub's VirtualNetwork tag.
		{"vm-a", "vm-hub", 22, true, "nsg-hub rule ssh-vnet (100) allows it"},
		{"vm-b", "vm-hub", 22, true, "nsg-hub rule ssh-vnet (100) allows it"},
		{"vm-a", "vm-hub", 443, false, "nsg-hub rule deny-rest (110) blocks it"},
		{"vm-hub", "vm-b", 8080, true, "vm-b has no NSG"},
		// Not transitive: a and b both peer with the hub, not with each other.
		{"vm-a", "vm-b", 22, false, "both are peered with hub, but peering isn't transitive"},
	}
	for _, c := range cases {
		r := m.Reachable(c.src, c.dst, c.port, "tcp")
		if r.Allowed != c.allowed || !strings.Contains(r.Reason, c.reason) {
			t.Errorf("%s → %s:%d: allowed=%v %q; want %v containing %q", c.src, c.dst, c.port, r.Allowed, r.Reason, c.allowed, c.reason)
		}
	}
	r := m.Reachable("vm-a", "vm-hub", 22, "tcp")
	if len(r.Path) < 2 || r.Path[1].Note != "route 10.0.0.0/16 → VNetPeering" {
		t.Errorf("path: %+v", r.Path)
	}

	var routes []string
	for _, rt := range m.EffectiveRoutes("vm-hub") {
		routes = append(routes, rt.Prefix.String()+" "+rt.NextHop)
	}
	want := "10.0.0.0/16 VnetLocal, 10.1.0.0/16 VNetPeering, 10.2.0.0/16 VNetPeering, 0.0.0.0/0 Internet"
	if got := strings.Join(routes[:4], ", "); got != want {
		t.Errorf("hub routes: %s", got)
	}
	for _, rt := range m.EffectiveRoutes("vm-a") {
		if rt.Prefix.String() == "10.2.0.0/16" {
			t.Error("spoke a has a route to spoke b")
		}
	}
	if p := m.Problems(); len(p) != 0 {
		t.Errorf("problems: %+v", p)
	}
}

func TestPeeringOverlap(t *testing.T) {
	d := hubSpoke()
	d.Resources[3].Properties.CIDRBlock = "10.0.0.0/8" // a now covers the hub
	d.Resources[4].Properties.CIDRBlock = "10.200.1.0/24"
	p := Build(d).Problems()
	if len(p) != 1 || p[0].Rule != "net.peering-overlap" || p[0].Edge != "hub-a" ||
		p[0].Message != "hub and a can't be peered: their address spaces overlap (10.0.0.0/16 and 10.0.0.0/8)" {
		t.Fatalf("problems: %+v", p)
	}
}

// withFirewall makes vm-hub a firewall at 10.0.1.4 and routes both spokes'
// internet and spoke-to-spoke traffic through it.
func withFirewall(d *ir.Diagram, forwards bool) *ir.Diagram {
	d.Resources[8].Properties.PrivateIP = "10.0.1.4"
	d.Resources[8].Properties.IPForwarding = forwards
	d.Resources = append(d.Resources, res("rt-spokes", ir.TypeRouteTable, "rg", ir.Properties{Routes: []ir.RouteEntry{
		{Name: "internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.0.1.4"},
		{Name: "spokes", AddressPrefix: "10.0.0.0/8", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.0.1.4"},
	}}))
	d.Edges = append(d.Edges, edge("snet-a", "rt-spokes", ir.RelRoutedBy), edge("snet-b", "rt-spokes", ir.RelRoutedBy))
	return d
}

func TestRouteTableThroughFirewall(t *testing.T) {
	m := Build(withFirewall(hubSpoke(), true))

	// Spoke to spoke goes through the hub firewall, which keeps vm-a's address.
	r := m.Reachable("vm-a", "vm-b", 22, "tcp")
	if !r.Allowed {
		t.Fatalf("vm-a → vm-b:22: %+v", r)
	}
	var notes []string
	for _, s := range r.Path {
		notes = append(notes, s.Name+": "+s.Note)
	}
	want := "vm-a: , snet-a: route 10.0.0.0/8 → VirtualAppliance 10.0.1.4 (rt-spokes/spokes), vm-hub: forwards it, " +
		"snet-hub: route 10.2.0.0/16 → VNetPeering, vm-b: "
	if got := strings.Join(notes, ", "); got != want {
		t.Errorf("path:\n got %s\nwant %s", got, want)
	}
	// The firewall's subnet NSG allows only SSH from the VirtualNetwork tag.
	if r := m.Reachable("vm-a", "vm-b", 8080, "tcp"); r.Allowed || r.Reason != "nsg-hub rule deny-rest (110) blocks it arriving at vm-hub" {
		t.Errorf("vm-a → vm-b:8080: %+v", r)
	}
	// The firewall itself is reached directly over the peering.
	if r := m.Reachable("vm-a", "vm-hub", 22, "tcp"); !r.Allowed || r.Path[1].Note != "route 10.0.0.0/16 → VNetPeering" {
		t.Errorf("vm-a → vm-hub: %+v", r)
	}

	// Internet traffic leaves through the firewall and its way out.
	if e := m.EgressIP("vm-a"); e.Kind != "virtual_appliance" || e.Via != "vm-hub" {
		t.Errorf("egress: %+v", e)
	}
	r = m.Reachable("vm-b", Internet, 22, "tcp")
	if !r.Allowed || !strings.HasPrefix(r.Reason, "it leaves through vm-hub, then through Azure's default outbound access") {
		t.Errorf("vm-b → internet: %+v", r)
	}

	var routes []string
	for _, rt := range m.EffectiveRoutes("vm-a") {
		routes = append(routes, rt.String())
	}
	if got := strings.Join(routes, "; "); !strings.Contains(got, "route 0.0.0.0/0 → VirtualAppliance 10.0.1.4 (rt-spokes/internet)") ||
		strings.Contains(got, "0.0.0.0/0 → Internet") {
		t.Errorf("the user route should replace Azure's 0.0.0.0/0: %s", got)
	}
}

func TestRouteTableFailures(t *testing.T) {
	// No IP forwarding: the firewall drops traffic that isn't for it.
	m := Build(withFirewall(hubSpoke(), false))
	if r := m.Reachable("vm-a", "vm-b", 22, "tcp"); r.Allowed || !strings.Contains(r.Reason, "vm-hub drops it: IP forwarding is off") {
		t.Errorf("no forwarding: %+v", r)
	}

	// The next hop isn't any VM in the diagram.
	d := withFirewall(hubSpoke(), true)
	d.Resources[11].Properties.Routes[1].NextHopIP = "10.0.1.9"
	if r := Build(d).Reachable("vm-a", "vm-b", 22, "tcp"); r.Allowed || !strings.Contains(r.Reason, "no VM in the diagram has the fixed address 10.0.1.9") {
		t.Errorf("missing appliance: %+v", r)
	}

	// The firewall's own subnet sends spoke b's traffic back to it: a loop. The
	// user route replaces Azure's peering route for the same range.
	d = withFirewall(hubSpoke(), true)
	d.Resources = append(d.Resources, res("rt-hub", ir.TypeRouteTable, "rg", ir.Properties{Routes: []ir.RouteEntry{
		{Name: "spoke-b", AddressPrefix: "10.2.0.0/16", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.0.1.4"}}}))
	d.Edges = append(d.Edges, edge("snet-hub", "rt-hub", ir.RelRoutedBy))
	if r := Build(d).Reachable("vm-a", "vm-b", 22, "tcp"); r.Allowed || !strings.Contains(r.Reason, "routing loop") {
		t.Errorf("loop: %+v", r)
	}

	// 0.0.0.0/0 → None: no internet at all.
	d = hubSpoke()
	d.Resources = append(d.Resources, res("rt-none", ir.TypeRouteTable, "rg", ir.Properties{Routes: []ir.RouteEntry{
		{Name: "no-internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopNone}}}))
	d.Edges = append(d.Edges, edge("snet-a", "rt-none", ir.RelRoutedBy))
	m = Build(d)
	if r := m.Reachable("vm-a", Internet, 443, "tcp"); r.Allowed || !strings.Contains(r.Reason, "route 0.0.0.0/0 → None (rt-none/no-internet) in snet-a keeps it off the internet") {
		t.Errorf("none: %+v", r)
	}
	if e := m.EgressIP("vm-a"); e.Kind != "none" {
		t.Errorf("egress: %+v", e)
	}

	// Two route tables on one subnet.
	d.Resources = append(d.Resources, res("rt-two", ir.TypeRouteTable, "rg", ir.Properties{}))
	d.Edges = append(d.Edges, edge("snet-a", "rt-two", ir.RelRoutedBy))
	if p := Build(d).Problems(); len(p) != 1 || p[0].Rule != "net.one-route-table" || p[0].Resource != "snet-a" {
		t.Errorf("problems: %+v", p)
	}
}

// withAzureFirewall puts an Azure Firewall (10.0.3.4) in the hub and routes
// both spokes' internet and private traffic through it by name.
func withAzureFirewall(rules ...ir.FirewallRule) *ir.Diagram {
	d := hubSpoke()
	d.Resources[10].Properties.PrivateIP = "10.2.1.10" // vm-b
	d.Resources = append(d.Resources,
		res("afwsnet", ir.TypeSubnet, "hub", ir.Properties{CIDRBlock: "10.0.3.0/26"}),
		res("afw", ir.TypeFirewall, "afwsnet", ir.Properties{FirewallTier: "standard", FirewallRules: rules}),
		res("rt-spokes", ir.TypeRouteTable, "rg", ir.Properties{Routes: []ir.RouteEntry{
			{Name: "internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "afw"},
			{Name: "private", AddressPrefix: "10.0.0.0/8", NextHopType: ir.NextHopVirtualAppliance, NextHopFirewall: "afw"},
		}}))
	d.Edges = append(d.Edges, edge("snet-a", "rt-spokes", ir.RelRoutedBy), edge("snet-b", "rt-spokes", ir.RelRoutedBy))
	return d
}

var fwRules = []ir.FirewallRule{
	{Name: "ssh-a-to-b", Kind: ir.FirewallRuleNetwork, Protocol: "tcp", Source: "10.1.0.0/16", Destination: "10.2.0.0/16", Ports: "22"},
	{Name: "updates", Kind: ir.FirewallRuleApplication, Protocol: "https", Source: "10.0.0.0/8", FQDNs: []string{"*.ubuntu.com"}},
	{Name: "ssh-b", Kind: ir.FirewallRuleDNAT, Protocol: "tcp", Source: "*", Ports: "2222", TranslatedAddress: "10.2.1.10", TranslatedPort: 22},
}

func TestAzureFirewall(t *testing.T) {
	m := Build(withAzureFirewall(fwRules...))
	cases := []struct {
		src, dst string
		port     int
		allowed  bool
		reason   string
	}{
		{"vm-a", "vm-b", 22, true, "vm-b has no NSG"},
		{"vm-a", "vm-b", 80, false, "afw blocks it: no firewall rule allows tcp/80 (Azure Firewall denies by default)"},
		{"vm-b", "vm-a", 22, false, "afw blocks it"},
		{"vm-a", Internet, 443, true, "it leaves through afw, then through afw's public IP"},
		{"vm-a", Internet, 80, false, "afw blocks it"},
		// DNAT: public port 2222 reaches vm-b:22, which sees the firewall's address.
		{Internet, "vm-b", 22, true, "afw's DNAT rule ssh-b forwards public port 2222 to it"},
		{Internet, "vm-a", 22, false, "no public load balancer or firewall DNAT rule"},
	}
	for _, c := range cases {
		r := m.Reachable(c.src, c.dst, c.port, "tcp")
		if r.Allowed != c.allowed || !strings.Contains(r.Reason, c.reason) {
			t.Errorf("%s → %s:%d: allowed=%v %q; want %v containing %q", c.src, c.dst, c.port, r.Allowed, r.Reason, c.allowed, c.reason)
		}
	}
	r := m.Reachable("vm-a", "vm-b", 22, "tcp")
	if r.Path[2].Note != "allowed by afw network rule ssh-a-to-b" || r.Path[1].Note != "route 10.0.0.0/8 → VirtualAppliance 10.0.3.4 (rt-spokes/private)" {
		t.Errorf("path: %+v", r.Path)
	}
	if r := m.Reachable("vm-a", Internet, 443, "tcp"); !strings.Contains(r.Path[2].Note, "application rule updates (to *.ubuntu.com only)") {
		t.Errorf("path: %+v", r.Path)
	}
	if e := m.EgressIP("vm-a"); e.Kind != "virtual_appliance" || e.Via != "afw" || e.Note != "through the firewall afw" {
		t.Errorf("egress: %+v", e)
	}
	var exp []string
	for _, e := range m.ExposedToInternet() {
		exp = append(exp, e.String())
	}
	if strings.Join(exp, "; ") != "vm-b tcp/22 via afw DNAT rule ssh-b" {
		t.Errorf("exposed: %v", exp)
	}
}

// A DNAT rule for one public range isn't internet exposure, like an NSG rule
// for one range.
func TestAzureFirewallDNATSource(t *testing.T) {
	rules := append([]ir.FirewallRule{}, fwRules...)
	rules[2].Source = "203.0.113.0/24"
	m := Build(withAzureFirewall(rules...))
	if r := m.Reachable(Internet, "vm-b", 22, "tcp"); r.Allowed {
		t.Errorf("internet → vm-b: %+v", r)
	}
	if e := m.ExposedToInternet(); len(e) != 0 {
		t.Errorf("exposed: %v", e)
	}
}

// withILB puts an internal load balancer (10.2.1.20, tcp/5432) in spoke b in
// front of vm-b, whose NSG allows 5432 from the hub only.
func withILB(d *ir.Diagram) *ir.Diagram {
	d.Resources = append(d.Resources,
		res("ilb", ir.TypeLoadBalancer, "snet-b", ir.Properties{Internal: true, PrivateIP: "10.2.1.20", Protocol: "tcp", Port: 5432}),
		res("nsg-b", ir.TypeSecurityGroup, "rg", ir.Properties{IngressRules: []ir.SecurityRule{
			rule("pg-hub", "tcp", 5432, "10.0.0.0/16", "allow"),
			rule("deny-rest", "*", 0, "*", "deny"),
		}}))
	d.Edges = append(d.Edges, edge("ilb", "vm-b", ir.RelRoutesTo), edge("vm-b", "nsg-b", ir.RelProtectedBy))
	return d
}

func TestInternalLoadBalancer(t *testing.T) {
	m := Build(withILB(hubSpoke()))
	cases := []struct {
		src, dst string
		port     int
		allowed  bool
		reason   string
	}{
		{"vm-hub", "ilb", 5432, true, "reached through ilb; nsg-b rule pg-hub (100) allows it"},
		{"vm-hub", "ilb", 22, false, "ilb only forwards tcp/5432"},
		// Spokes aren't peered with each other.
		{"vm-a", "ilb", 5432, false, "drops it"},
		{Internet, "ilb", 5432, false, "ilb is internal: it has only a private address"},
	}
	for _, c := range cases {
		r := m.Reachable(c.src, c.dst, c.port, "tcp")
		if r.Allowed != c.allowed || !strings.Contains(r.Reason, c.reason) {
			t.Errorf("%s → %s:%d: allowed=%v %q; want %v containing %q", c.src, c.dst, c.port, r.Allowed, r.Reason, c.allowed, c.reason)
		}
	}
	if r := m.Reachable("vm-hub", "ilb", 5432, "tcp"); r.Path[1].Note != "route 10.2.0.0/16 → VNetPeering" || r.Path[2].Name != "ilb" {
		t.Errorf("path: %+v", r.Path)
	}
	if e := m.ExposedToInternet(); len(e) != 0 {
		t.Errorf("an internal load balancer exposes nothing: %v", e)
	}
	if p := m.Problems(); len(p) != 0 {
		t.Errorf("problems: %+v", p)
	}

	// Through the hub firewall the load balancer keeps vm-a's address, so
	// nsg-b (hub only) still blocks it.
	d := withILB(withAzureFirewall(ir.FirewallRule{Name: "pg", Kind: ir.FirewallRuleNetwork, Protocol: "tcp",
		Source: "10.1.0.0/16", Destination: "10.2.0.0/16", Ports: "5432"}))
	if r := Build(d).Reachable("vm-a", "ilb", 5432, "tcp"); r.Allowed || r.Reason != "nsg-b rule deny-rest (110) blocks it arriving at vm-b" {
		t.Errorf("vm-a → ilb via firewall: %+v", r)
	}
	d.Resources[len(d.Resources)-1].Properties.IngressRules[0].CIDR = "10.0.0.0/8"
	if r := Build(d).Reachable("vm-a", "ilb", 5432, "tcp"); !r.Allowed {
		t.Errorf("vm-a → ilb via firewall, NSG opened: %+v", r)
	}
}

func TestLoadBalancerBackendVNet(t *testing.T) {
	d := withILB(hubSpoke())
	d.Edges = append(d.Edges, edge("ilb", "vm-a", ir.RelRoutesTo))
	p := Build(d).Problems()
	if len(p) != 1 || p[0].Rule != "net.lb-backend-vnet" || !strings.Contains(p[0].Message, "vm-a is in a") {
		t.Errorf("problems: %+v", p)
	}
}

// A scale set behaves like one VM standing for all its instances: its subnet's
// NSG and routes, its own NSG, load balancers that route to it.
func TestScaleSet(t *testing.T) {
	d := withILB(hubSpoke())
	d.Resources = append(d.Resources, res("vmss-b", ir.TypeScaleSet, "snet-b", ir.Properties{Instances: 4, Spot: true}))
	d.Edges = append(d.Edges, edge("vmss-b", "nsg-b", ir.RelProtectedBy), edge("ilb", "vmss-b", ir.RelRoutesTo))
	m := Build(d)
	if r := m.Reachable("vm-hub", "vmss-b", 5432, "tcp"); !r.Allowed || !strings.Contains(r.Reason, "nsg-b rule pg-hub") {
		t.Errorf("vm-hub → vmss-b: %+v", r)
	}
	if r := m.Reachable("vmss-b", "vm-hub", 22, "tcp"); !r.Allowed {
		t.Errorf("vmss-b → vm-hub: %+v", r)
	}
	if e := m.EgressIP("vmss-b"); e.Kind != "default_outbound" {
		t.Errorf("egress: %+v", e)
	}
	// Backends in another VNet are refused for scale sets too.
	d.Edges = append(d.Edges, edge("ilb", "vm-a", ir.RelRoutesTo))
	if p := Build(d).Problems(); len(p) != 1 || p[0].Rule != "net.lb-backend-vnet" {
		t.Errorf("problems: %+v", p)
	}
}

// A public IP on a VM whose 0.0.0.0/0 route goes through an appliance:
// replies leave through the appliance, which never saw the request.
func TestAsymmetricRouting(t *testing.T) {
	open := func(d *ir.Diagram, vm string) *ir.Diagram {
		d.Resources = append(d.Resources, res("nsg-web", ir.TypeSecurityGroup, "rg", ir.Properties{IngressRules: []ir.SecurityRule{
			rule("https", "tcp", 443, "0.0.0.0/0", "allow")}}))
		d.Edges = append(d.Edges, edge(vm, "nsg-web", ir.RelProtectedBy))
		return d
	}

	d := open(withFirewall(hubSpoke(), true), "vm-a")
	d.Resources[9].Properties.PublicIP = true // vm-a
	m := Build(d)
	a, ok := m.Asymmetric("vm-a")
	if !ok || a.In.String() != "vm-a tcp/443 via vm-a public IP" || a.Out.Kind != "virtual_appliance" || a.Out.Via != "vm-hub" {
		t.Fatalf("vm-a: %v %+v", ok, a)
	}
	// The exposure finding stays: the NSG lets it in.
	if len(m.ExposedToInternet()) != 1 {
		t.Errorf("exposure: %v", m.ExposedToInternet())
	}
	// Not exposed (vm-b), or exposed with a normal way out (vm-hub): nothing.
	for _, id := range []string{"vm-b", "vm-hub", "nsg-web", "nope"} {
		if _, ok := m.Asymmetric(id); ok {
			t.Errorf("%s shouldn't be asymmetric", id)
		}
	}

	// A None route drops the replies.
	d.Resources[len(d.Resources)-2].Properties.Routes[0] = ir.RouteEntry{Name: "internet", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopNone}
	if a, ok := Build(d).Asymmetric("vm-a"); !ok || a.Out.Kind != "none" {
		t.Errorf("None route: %v %+v", ok, a)
	}

	// A public load balancer in front of a routed VM is the same.
	d = open(withFirewall(hubSpoke(), true), "vm-b")
	d.Resources = append(d.Resources, res("lb", ir.TypeLoadBalancer, "snet-b", ir.Properties{LBType: ir.LBTypeApplication, Port: 443}))
	d.Edges = append(d.Edges, edge("lb", "vm-b", ir.RelRoutesTo))
	if a, ok := Build(d).Asymmetric("vm-b"); !ok || a.In.Via != "lb" {
		t.Errorf("load balancer: %v %+v", ok, a)
	}

	// Through a firewall DNAT rule the firewall translates the source, so replies come back to it.
	if _, ok := Build(withAzureFirewall(fwRules...)).Asymmetric("vm-b"); ok {
		t.Error("DNAT isn't asymmetric")
	}
}

// spokeToExisting: a spoke whose internet traffic goes to the organisation's
// hub firewall, in an existing network Rubix doesn't model.
func spokeToExisting(p ir.Properties) *ir.Diagram {
	p.ExistingID = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-hub/providers/Microsoft.Network/virtualNetworks/vnet-hub"
	p.CIDRBlock = "10.0.0.0/16"
	return &ir.Diagram{
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "", ir.Properties{}),
			res("spoke", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.20.0.0/16"}),
			res("snet", ir.TypeSubnet, "spoke", ir.Properties{CIDRBlock: "10.20.1.0/24"}),
			res("vm", ir.TypeVirtualMachine, "snet", ir.Properties{}),
			res("hub", ir.TypeExistingVNet, "", p),
			res("rt", ir.TypeRouteTable, "rg", ir.Properties{Routes: []ir.RouteEntry{
				{Name: "to-hub-fw", AddressPrefix: "0.0.0.0/0", NextHopType: ir.NextHopVirtualAppliance, NextHopIP: "10.0.1.4"}}}),
		},
		Edges: []ir.Edge{edge("spoke", "hub", ir.RelPeeredWith), edge("snet", "rt", ir.RelRoutedBy)},
	}
}

func TestExistingHub(t *testing.T) {
	routes := func(m *Model) string {
		var out []string
		for _, r := range m.EffectiveRoutes("vm") {
			out = append(out, r.String())
		}
		return strings.Join(out, "; ")
	}

	// Spoke side only, the owner hasn't created theirs: not connected yet.
	m := Build(spokeToExisting(ir.Properties{}))
	if got := routes(m); strings.Contains(got, "VNetPeering") {
		t.Errorf("pending peering shouldn't route: %s", got)
	}
	if e := m.EgressIP("vm"); e.Kind != "virtual_appliance" || strings.Contains(e.Note, "existing") {
		t.Errorf("pending egress: %+v", e)
	}

	// Once the hub side exists (or someone else manages the peering), it routes.
	for _, p := range []ir.Properties{{HubSideReady: true}, {HubPeering: ir.PeeringManagedElsewhere}, {HubPeering: ir.PeeringBoth}} {
		m := Build(spokeToExisting(p))
		if got := routes(m); !strings.Contains(got, "10.0.0.0/16 → VNetPeering") {
			t.Errorf("%+v: %s", p, got)
		}
		if e := m.EgressIP("vm"); e.Note != "through the appliance at 10.0.1.4 in hub (an existing network)" {
			t.Errorf("%+v egress: %+v", p, e)
		}
		if r := m.Reachable("vm", Internet, 443, "tcp"); r.Allowed || !strings.Contains(r.Reason, "it goes to the appliance at 10.0.1.4 in hub") || r.LeavesTo != "hub" {
			t.Errorf("%+v internet: %+v", p, r)
		}
	}

	// With the firewall's address filled in, a route can name the hub, and the answer says who decides.
	fw := spokeToExisting(ir.Properties{HubSideReady: true, HubFirewallIP: "10.0.1.4"})
	hop := &fw.Resources[5].Properties.Routes[0]
	hop.NextHopIP, hop.NextHopFirewall = "", "hub"
	r := Build(fw).Reachable("vm", Internet, 443, "tcp")
	if r.Allowed || r.LeavesTo != "hub" || !strings.Contains(r.Reason, "the firewall in hub (10.0.1.4)") || r.Path[len(r.Path)-1].At != "hub" {
		t.Errorf("through the hub firewall: %+v", r)
	}

	// An overlap is a problem even before the hub side exists: Azure refuses the peering.
	d := spokeToExisting(ir.Properties{})
	d.Resources[1].Properties.CIDRBlock = "10.0.0.0/8"
	d.Resources[2].Properties.CIDRBlock = "10.20.1.0/24"
	var rules []string
	for _, p := range Build(d).Problems() {
		rules = append(rules, p.Rule)
	}
	if !strings.Contains(strings.Join(rules, " "), "net.peering-overlap") {
		t.Errorf("problems: %v", rules)
	}
}

// A Virtual WAN hub: a secured one takes the internet traffic of its networks
// with no route table, and passes traffic between them.
func TestVirtualHub(t *testing.T) {
	d := spokeToExisting(ir.Properties{HubSideReady: true, HubSecured: true})
	d.Resources[4].Properties.ExistingID = strings.Replace(d.Resources[4].Properties.ExistingID, "virtualNetworks", "virtualHubs", 1)
	d.Resources = append(d.Resources[:5:5], res("spoke2", ir.TypeVPC, "rg", ir.Properties{CIDRBlock: "10.21.0.0/16"}),
		res("snet2", ir.TypeSubnet, "spoke2", ir.Properties{CIDRBlock: "10.21.1.0/24"}), res("vm2", ir.TypeVirtualMachine, "snet2", ir.Properties{}))
	d.Edges = []ir.Edge{edge("spoke", "hub", ir.RelPeeredWith), edge("spoke2", "hub", ir.RelPeeredWith)}

	m := Build(d)
	if r := m.Reachable("vm", Internet, 443, "tcp"); r.LeavesTo != "hub" || !strings.Contains(r.Reason, "the firewall in hub") {
		t.Errorf("internet: %+v", r)
	}
	if e := m.EgressIP("vm"); e.Kind != "virtual_appliance" {
		t.Errorf("egress: %+v", e)
	}
	if r := m.Reachable("vm", "vm2", 22, "tcp"); r.LeavesTo != "hub" || !strings.Contains(r.Reason, "Virtual WAN hub") {
		t.Errorf("between its networks: %+v", r)
	}

	// Not secured: the internet is reached as usual.
	d.Resources[4].Properties.HubSecured = false
	if r := Build(d).Reachable("vm", Internet, 443, "tcp"); !r.Allowed {
		t.Errorf("unsecured: %+v", r)
	}
	// Not connected yet: nothing is learned.
	d.Resources[4].Properties.HubSecured, d.Resources[4].Properties.HubSideReady = true, false
	if r := Build(d).Reachable("vm", Internet, 443, "tcp"); r.LeavesTo != "" {
		t.Errorf("pending: %+v", r)
	}
}
