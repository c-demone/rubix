// Package docgen writes a diagram's design document. Code gathers every fact
// and number (resources, address ranges, NSG rules, flows from the network
// model, Review's findings, the cost estimate, what deploying needs); a model
// writes only the prose around them, and a check drops any sentence with a
// number that didn't come from these facts. The document renders as
// Markdown, Word (.docx) and HTML (which the app prints to PDF).
package docgen

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/review"
)

// Facts is everything the document states, all of it computed.
type Facts struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Region      string    `json:"region"`
	Environment string    `json:"environment"`
	Target      string    `json:"target,omitempty"` // the subscription's display name, never its id
	Generated   time.Time `json:"generated"`

	Resources  []Resource `json:"resources"`
	Categories []Count    `json:"categories"`
	Networks   []Network  `json:"networks"`
	Rules      []NSGRule  `json:"nsg_rules"`
	Inbound    []Inbound  `json:"inbound"`  // what the internet reaches
	Internal   []Link     `json:"internal"` // traffic between resources the diagram draws
	Egress     []Link     `json:"egress"`   // how subnets reach out

	Review  ReviewFacts `json:"review"`
	Posture []Fact      `json:"posture"`
	Cost    *Cost       `json:"cost,omitempty"`
	Operate []Fact      `json:"operate"`
	Inputs  []string    `json:"inputs,omitempty"` // what the person fills in before deploying
}

type Count struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Resource struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"` // the type's label: "Virtual machine"
	Category string `json:"category"`
	In       string `json:"in,omitempty"` // the container's name
	Detail   string `json:"detail,omitempty"`
}

type Network struct {
	Name    string   `json:"name"`
	CIDR    string   `json:"cidr"`
	Subnets []Subnet `json:"subnets"`
	Peered  []string `json:"peered,omitempty"`
}

type Subnet struct {
	Name      string   `json:"name"`
	CIDR      string   `json:"cidr"`
	NSG       string   `json:"nsg,omitempty"`
	Routes    string   `json:"routes,omitempty"`
	Egress    string   `json:"egress,omitempty"`
	Resources []string `json:"resources,omitempty"`
}

type NSGRule struct {
	NSG       string `json:"nsg"`
	Name      string `json:"name"`
	Direction string `json:"direction"`
	Protocol  string `json:"protocol"`
	Ports     string `json:"ports"`
	Source    string `json:"source"`
	Action    string `json:"action"`
	Note      string `json:"note,omitempty"`
}

type Inbound struct {
	To    string `json:"to"`
	Via   string `json:"via"`
	Ports string `json:"ports"`
	Rule  string `json:"rule,omitempty"`
}

type Link struct {
	From string `json:"from"`
	To   string `json:"to"`
	What string `json:"what"`
}

type ReviewFacts struct {
	Errors   int        `json:"errors"`
	Warnings int        `json:"warnings"`
	Notes    int        `json:"notes"`
	Findings []Finding  `json:"findings"`
	Pillars  []Count    `json:"pillars"`
	Valid    bool       `json:"valid"`
	Issues   []ir.Issue `json:"issues,omitempty"`
}

type Finding struct {
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Resource string `json:"resource,omitempty"`
	Message  string `json:"message"`
	Hint     string `json:"hint,omitempty"`
}

type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Cost struct {
	Currency string     `json:"currency"`
	Monthly  float64    `json:"monthly"`
	Lines    []CostLine `json:"lines"`
	Missing  int        `json:"missing"`
	Usage    int        `json:"usage_billed"` // lines billed by use, not counted
	Offline  bool       `json:"offline,omitempty"`
	Budget   float64    `json:"budget,omitempty"`
}

type CostLine struct {
	Name    string  `json:"name"`
	Monthly float64 `json:"monthly"`
	Detail  string  `json:"detail,omitempty"`
	Kind    string  `json:"kind"`
}

// Input is what Gather needs besides the diagram.
type Input struct {
	Review   func(d *ir.Diagram) review.Report
	Estimate *pricing.Estimate // nil: no cost section
	Now      time.Time
}

var structural = map[ir.Relationship]bool{ir.RelBelongsTo: true, ir.RelDeployedIn: true}

// Gather computes the facts for a diagram.
func Gather(d *ir.Diagram, in Input) Facts {
	f := Facts{Name: d.Metadata.Name, Description: d.Metadata.Description, Region: d.Metadata.Region,
		Environment: string(d.Metadata.Environment), Generated: in.Now.UTC()}
	if f.Environment == "" {
		f.Environment = "development"
	}
	if t := d.Metadata.Target; t != nil {
		f.Target = t.ScopeName
	}
	info := map[ir.ResourceType]ir.TypeInfo{}
	for _, t := range ir.EditorSchema().Types {
		info[t.Type] = t
	}
	rels := map[ir.Relationship]string{}
	for _, r := range ir.EditorSchema().Relationships {
		rels[r.Relationship] = r.Label
	}
	byID := map[string]*ir.Resource{}
	for i := range d.Resources {
		byID[d.Resources[i].ID] = &d.Resources[i]
	}
	name := func(id string) string {
		if r := byID[id]; r != nil {
			return r.Name
		}
		return id
	}

	// Resources, by category.
	cats := map[string]int{}
	for _, r := range d.Resources {
		ti := info[r.Type]
		label := ti.Label
		if label == "" {
			label = string(r.Type)
		}
		cat := ti.Category
		if cat == "" {
			cat = "other"
		}
		cats[cat]++
		in := ""
		if r.ContainerID != "" {
			in = name(r.ContainerID)
		}
		// Its resource group, unless the network it's in already says so.
		if g := ir.ResourceGroupOf(d, r.ID); g != "" && g != r.ID && (r.ContainerID == "" || g != ir.ResourceGroupOf(d, r.ContainerID)) {
			if in != "" {
				in += ", "
			}
			in += name(g)
		}
		f.Resources = append(f.Resources, Resource{ID: r.ID, Name: r.Name, Type: label, Category: cat, In: in, Detail: detail(r)})
	}
	for c, n := range cats {
		f.Categories = append(f.Categories, Count{c, n})
	}
	sort.Slice(f.Categories, func(i, j int) bool {
		return f.Categories[i].Count > f.Categories[j].Count || (f.Categories[i].Count == f.Categories[j].Count && f.Categories[i].Name < f.Categories[j].Name)
	})

	// Networks: VNets, their subnets, what each subnet is protected and routed by.
	type at struct{ n, s int }
	subnetAt := map[string]at{}
	netIdx := map[string]int{}
	for _, r := range d.Resources {
		if r.Type == ir.TypeVPC || r.Type == ir.TypeExistingVNet {
			netIdx[r.ID] = len(f.Networks)
			f.Networks = append(f.Networks, Network{Name: r.Name, CIDR: r.Properties.CIDRBlock})
		}
	}
	for _, r := range d.Resources {
		if i, ok := netIdx[r.ContainerID]; ok && r.Type == ir.TypeSubnet {
			subnetAt[r.ID] = at{i, len(f.Networks[i].Subnets)}
			f.Networks[i].Subnets = append(f.Networks[i].Subnets, Subnet{Name: r.Name, CIDR: r.Properties.CIDRBlock})
		}
	}
	subnetOf := func(id string) *Subnet {
		if a, ok := subnetAt[id]; ok {
			return &f.Networks[a.n].Subnets[a.s]
		}
		return nil
	}
	for _, r := range d.Resources {
		if s := subnetOf(r.ContainerID); s != nil {
			s.Resources = append(s.Resources, r.Name)
		}
	}
	for _, e := range d.Edges {
		src, tgt := byID[e.Source], byID[e.Target]
		if src == nil || tgt == nil {
			continue
		}
		switch e.Relationship {
		case ir.RelProtectedBy:
			if s := subnetOf(e.Source); s != nil {
				s.NSG = tgt.Name
			}
		case ir.RelRoutedBy:
			if s := subnetOf(e.Source); s != nil {
				s.Routes = tgt.Name
			}
		case ir.RelEgressVia:
			if s := subnetOf(e.Source); s != nil {
				s.Egress = tgt.Name
			}
			f.Egress = append(f.Egress, Link{From: src.Name, To: tgt.Name, What: label(rels, e.Relationship)})
		case ir.RelPeeredWith:
			if i, ok := netIdx[e.Source]; ok {
				f.Networks[i].Peered = append(f.Networks[i].Peered, tgt.Name)
			}
			if i, ok := netIdx[e.Target]; ok {
				f.Networks[i].Peered = append(f.Networks[i].Peered, src.Name)
			}
		case ir.RelRoutesTo, ir.RelReadsFrom, ir.RelWritesTo, ir.RelMounts, ir.RelUsesBlob, ir.RelPrivateLinkTo:
			what := label(rels, e.Relationship)
			if e.Relationship == ir.RelRoutesTo && src.Properties.Port > 0 {
				what = fmt.Sprintf("%s (tcp/%d)", what, src.Properties.Port)
			}
			f.Internal = append(f.Internal, Link{From: src.Name, To: tgt.Name, What: what})
		}
	}

	// NSG rules.
	for _, r := range d.Resources {
		if r.Type != ir.TypeSecurityGroup {
			continue
		}
		add := func(rules []ir.SecurityRule, dir string) {
			for _, x := range rules {
				act := x.Action
				if act == "" {
					act = "allow"
				}
				proto := x.Protocol
				if proto == "*" || proto == "" {
					proto = "any"
				}
				src := x.CIDR
				if src == "0.0.0.0/0" {
					src = "internet (0.0.0.0/0)"
				}
				f.Rules = append(f.Rules, NSGRule{NSG: r.Name, Name: x.Name, Direction: dir, Protocol: proto, Ports: ports(x.FromPort, x.ToPort), Source: src, Action: act, Note: x.Description})
			}
		}
		add(r.Properties.IngressRules, "in")
		add(r.Properties.EgressRules, "out")
	}

	// What the internet reaches, from the network model.
	issues := compiler.Issues(d)
	f.Review.Valid = len(issues) == 0
	f.Review.Issues = issues
	if f.Review.Valid {
		for _, e := range netmodel.Build(d).ExposedToInternet() {
			in := Inbound{To: e.VMName, Via: e.ViaName, Ports: strings.ToLower(e.Protocol) + "/" + ports(e.FromPort, e.ToPort)}
			if e.Rule != nil {
				in.Rule = e.Rule.String()
			}
			f.Inbound = append(f.Inbound, in)
		}
	}

	// Review.
	if in.Review != nil && f.Review.Valid {
		rep := in.Review(d)
		pil := map[string]int{}
		for _, x := range rep.Findings {
			switch x.Severity {
			case review.Error:
				f.Review.Errors++
			case review.Warning:
				f.Review.Warnings++
			default:
				f.Review.Notes++
			}
			if x.Pillar != "" {
				pil[string(x.Pillar)]++
			}
			f.Review.Findings = append(f.Review.Findings, Finding{Severity: string(x.Severity), Rule: x.Rule, Resource: name(x.Resource), Message: x.Message, Hint: x.Hint})
		}
		for p, n := range pil {
			f.Review.Pillars = append(f.Review.Pillars, Count{p, n})
		}
		sort.Slice(f.Review.Pillars, func(i, j int) bool { return f.Review.Pillars[i].Name < f.Review.Pillars[j].Name })
	}

	f.Posture = posture(d, f)
	if e := in.Estimate; e != nil {
		c := &Cost{Currency: e.Currency, Monthly: e.Monthly, Missing: e.Missing, Offline: e.Offline}
		for _, l := range e.Lines {
			switch l.Kind {
			case "priced":
				c.Lines = append(c.Lines, CostLine{Name: name(l.Resource), Monthly: l.Monthly, Detail: l.Detail, Kind: l.Kind})
			case "usage":
				c.Usage++
			}
		}
		sort.SliceStable(c.Lines, func(i, j int) bool { return c.Lines[i].Monthly > c.Lines[j].Monthly })
		if b := d.Metadata.Budget; b != nil && b.Monthly > 0 && strings.EqualFold(b.Currency, e.Currency) {
			c.Budget = b.Monthly
		}
		f.Cost = c
	}
	f.Operate = operate(d, f)
	if f.Review.Valid {
		if c, err := compiler.New(d.Metadata.Provider); err == nil {
			if res, err := c.Compile(d); err == nil {
				f.Inputs = res.Inputs
			}
		}
	}
	return f
}

func label(rels map[ir.Relationship]string, r ir.Relationship) string {
	if l := rels[r]; l != "" {
		return l
	}
	return strings.ReplaceAll(string(r), "_", " ")
}

func ports(from, to int) string {
	switch {
	case from == 0 && to == 0, from == 0 && to == 65535:
		return "any"
	case to == 0 || to == from:
		return fmt.Sprint(from)
	}
	return fmt.Sprintf("%d-%d", from, to)
}

// detail is the one line a resource's table row shows.
func detail(r ir.Resource) string {
	p := r.Properties
	var parts []string
	add := func(s string) {
		if s != "" {
			parts = append(parts, s)
		}
	}
	add(p.CIDRBlock)
	add(string(p.Size))
	if r.Type == ir.TypeVirtualMachine || r.Type == ir.TypeScaleSet {
		add(p.OS)
		if p.AvailabilityZone != "" {
			add("zone " + p.AvailabilityZone)
		}
		if p.PublicIP {
			add("public IP")
		}
	}
	if r.Type == ir.TypeScaleSet && p.Instances > 0 {
		add(fmt.Sprintf("%d instances", p.Instances))
	}
	if p.LBType != "" {
		add(string(p.LBType))
	}
	if r.Type == ir.TypeLoadBalancer && p.Port > 0 {
		add(fmt.Sprintf("tcp/%d", p.Port))
	}
	if p.AccountReplication != "" {
		add(string(p.AccountReplication))
	}
	if p.StorageNetwork == "private" || p.KeyVaultNetwork == "private" {
		add("private only")
	}
	if p.SizeGB > 0 {
		add(fmt.Sprintf("%d GB", p.SizeGB))
	}
	return strings.Join(parts, " · ")
}

func count(d *ir.Diagram, ok func(ir.Resource) bool) int {
	n := 0
	for _, r := range d.Resources {
		if ok(r) {
			n++
		}
	}
	return n
}

func of(t ir.ResourceType) func(ir.Resource) bool {
	return func(r ir.Resource) bool { return r.Type == t }
}

// posture is the security summary: what's public, what's private, how
// identities and secrets are handled.
func posture(d *ir.Diagram, f Facts) []Fact {
	var out []Fact
	yesNo := func(b bool, yes, no string) string {
		if b {
			return yes
		}
		return no
	}
	pubVMs := count(d, func(r ir.Resource) bool { return r.Type == ir.TypeVirtualMachine && r.Properties.PublicIP })
	out = append(out, Fact{"Reachable from the internet", yesNo(len(f.Inbound) > 0, fmt.Sprintf("%d entry points (see Network flows)", len(f.Inbound)), "nothing")})
	out = append(out, Fact{"VMs with their own public IP", fmt.Sprint(pubVMs)})
	subnets, guarded := 0, 0
	for _, n := range f.Networks {
		for _, s := range n.Subnets {
			if s.Name == "AzureBastionSubnet" || s.Name == "AzureFirewallSubnet" || strings.HasPrefix(s.Name, "GatewaySubnet") {
				continue
			}
			subnets++
			if s.NSG != "" {
				guarded++
			}
		}
	}
	if subnets > 0 {
		out = append(out, Fact{"Subnets with an NSG", fmt.Sprintf("%d of %d", guarded, subnets)})
	}
	out = append(out, Fact{"Admin access", yesNo(count(d, of(ir.TypeBastion)) > 0, "Azure Bastion", "no Bastion in the design")})
	if n := count(d, of(ir.TypeFirewall)); n > 0 {
		out = append(out, Fact{"Outbound filtering", "Azure Firewall"})
	}
	out = append(out, Fact{"Private endpoints", fmt.Sprint(count(d, of(ir.TypePrivateEndpoint)))})
	out = append(out, Fact{"Managed identities", fmt.Sprint(count(d, of(ir.TypeManagedIdentity)))})
	kv := count(d, of(ir.TypeKeyVault))
	if kv > 0 {
		out = append(out, Fact{"Key Vaults with purge protection", fmt.Sprintf("%d of %d", count(d, func(r ir.Resource) bool { return r.Type == ir.TypeKeyVault && !r.Properties.KeyVaultPurgeProtectionOff }), kv)})
	}
	st := count(d, of(ir.TypeObjectStorage))
	if st > 0 {
		out = append(out, Fact{"Storage accounts with keys off", fmt.Sprintf("%d of %d", count(d, func(r ir.Resource) bool { return r.Type == ir.TypeObjectStorage && !r.Properties.SharedKeyAccess }), st)})
	}
	return out
}

// operate is what deploying and running it involves.
func operate(d *ir.Diagram, f Facts) []Fact {
	out := []Fact{{"Deployed with", "Rubix: Plan, then Deploy, with OpenTofu"}}
	if s := d.Metadata.State; s != nil && s.Store == ir.StateStoreAzure {
		out = append(out, Fact{"State", fmt.Sprintf("encrypted, in Azure Storage (%s / %s), shared with everyone who deploys it", s.Account, s.Container)})
	} else {
		out = append(out, Fact{"State", "encrypted, on the deploying computer"})
	}
	if f.Environment == string(ir.EnvProduction) {
		out = append(out, Fact{"Production", "delete locks on resource groups; changes go through a change window; Destroy is refused"})
	}
	if f.Target != "" {
		out = append(out, Fact{"Subscription", f.Target})
	}
	if b := d.Metadata.Budget; b != nil && b.Monthly > 0 {
		v := fmt.Sprintf("%s %.0f a month", b.Currency, b.Monthly)
		if len(b.Emails) > 0 {
			v += fmt.Sprintf(", Azure alerts at 80%% and 100%% to %d addresses", len(b.Emails))
		} else {
			v += ", warned on in Rubix"
		}
		out = append(out, Fact{"Budget", v})
	}
	if n := count(d, of(ir.TypeLogAnalytics)); n > 0 {
		out = append(out, Fact{"Logs", "Log Analytics workspace"})
	}
	if len(d.Metadata.RequiredTags) > 0 {
		var names []string
		for _, t := range d.Metadata.RequiredTags {
			names = append(names, t.Name)
		}
		out = append(out, Fact{"Required tags", strings.Join(names, ", ")})
	}
	return out
}
