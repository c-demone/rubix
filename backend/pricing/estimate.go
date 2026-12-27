package pricing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
)

// HoursPerMonth is the month Azure prices hourly resources over.
const HoursPerMonth = 730

// Line is one resource's share of the estimate.
type Line struct {
	Resource string  `json:"resource"`
	Name     string  `json:"name"`
	Monthly  float64 `json:"monthly"`
	// Kind: "priced"; "usage" (billed by use, not counted: blob storage,
	// data processed); "free" (resource groups, VNets, subnets, NSGs, route tables);
	// "missing" (no price found, or the price list can't be reached).
	Kind   string `json:"kind"`
	Detail string `json:"detail,omitempty"` // "Standard_D8s_v5 · Linux · 30 GB P4 OS disk"
	Note   string `json:"note,omitempty"`
}

// Estimate is what POST /cost returns.
type Estimate struct {
	Currency string  `json:"currency"`
	Monthly  float64 `json:"monthly"` // sum of priced lines
	Lines    []Line  `json:"lines"`
	// AsOf is when the oldest price used was fetched from Azure.
	AsOf *time.Time `json:"as_of,omitempty"`
	// Stale: some prices came from an expired cache because Azure couldn't be reached.
	Stale bool `json:"stale,omitempty"`
	// Offline: Azure couldn't be reached and some prices weren't cached.
	Offline bool `json:"offline,omitempty"`
	Missing int  `json:"missing"` // lines without a price
}

// estimator prices one diagram, asking for each query once.
type estimator struct {
	ctx      context.Context
	c        *Client
	currency string
	seen     map[string][]Item
	est      *Estimate
}

// Run prices a diagram in a currency ("CAD" or "USD").
func Run(ctx context.Context, c *Client, d *ir.Diagram, currency string) Estimate {
	est := Estimate{Currency: currency, Lines: []Line{}}
	e := &estimator{ctx: ctx, c: c, currency: currency, seen: map[string][]Item{}, est: &est}
	for _, r := range d.Resources {
		region := r.Region
		if region == "" {
			region = d.Metadata.Region
		}
		l := e.line(r, region)
		if l.Kind == "priced" {
			est.Monthly += l.Monthly
		}
		if l.Kind == "missing" {
			est.Missing++
		}
		est.Lines = append(est.Lines, l)
	}
	est.Monthly = round2(est.Monthly)
	return est
}

func (e *estimator) line(r ir.Resource, region string) Line {
	l := Line{Resource: r.ID, Name: r.Name, Kind: "free"}
	p := r.Properties
	switch r.Type {
	case ir.TypeResourceGroup, ir.TypeVPC, ir.TypeSubnet, ir.TypeSecurityGroup, ir.TypeRouteTable, ir.TypeManagedIdentity, ir.TypeRoleDefinition:
		return l
	case ir.TypeExistingVNet:
		l.Note = "someone else's network, billed to its owner; traffic over the peering is billed per GB each way"
		return l

	case ir.TypeVirtualMachine:
		size := azure.VMSize(r)
		os := "Linux"
		if azure.IsWindows(r) {
			os = "Windows"
		}
		hourly, err := e.vm(region, size, os == "Windows")
		if err != nil {
			return e.missing(l, err)
		}
		total := hourly * HoursPerMonth
		parts := []string{size, os}
		diskSKU, diskGB := azure.OSDisk(r)
		if m, tier, err := e.disk(region, diskSKU, diskGB); err == nil {
			total += m
			parts = append(parts, fmt.Sprintf("%d GB %s OS disk", diskGB, tier))
		} else {
			l.Note = "OS disk not priced: " + err.Error()
		}
		if p.PublicIP {
			if h, err := e.publicIP(region, p.PublicIPSKU == ir.PublicIPSKUBasic); err == nil {
				total += h * HoursPerMonth
				parts = append(parts, "public IP")
			} else {
				l.Note = strings.TrimPrefix(l.Note+"; public IP not priced: "+err.Error(), "; ")
			}
		}
		l.Kind, l.Monthly, l.Detail = "priced", round2(total), strings.Join(parts, " · ")
		return l

	case ir.TypeScaleSet:
		size := azure.VMSize(r)
		os := "Linux"
		if azure.IsWindows(r) {
			os = "Windows"
		}
		hourly, err := e.vmPrice(region, size, os == "Windows", p.Spot)
		if err != nil {
			return e.missing(l, err)
		}
		per := hourly * HoursPerMonth
		parts := []string{fmt.Sprintf("%d × %s", p.Instances, size), os}
		if p.Spot {
			parts = append(parts, "Spot")
			l.Note = "Spot price today; it moves with demand, and Azure can evict the VMs"
		}
		diskSKU, diskGB := azure.OSDisk(r)
		if m, tier, err := e.disk(region, diskSKU, diskGB); err == nil {
			per += m
			parts = append(parts, fmt.Sprintf("%d GB %s OS disk each", diskGB, tier))
		} else {
			l.Note = strings.TrimPrefix(l.Note+"; OS disk not priced: "+err.Error(), "; ")
		}
		l.Kind, l.Monthly, l.Detail = "priced", round2(per*float64(p.Instances)), strings.Join(parts, " · ")
		return l

	case ir.TypeLustre:
		tier := p.LustreThroughput
		if tier == "" {
			tier = "125"
		}
		// Listed under Storage: SKU AMLFS-Durable-Premium-<tier>, meter
		// "Provisioned Capacity", per GiB by the hour (checked Dec 5 with
		// make price-check).
		items, err := e.query(fmt.Sprintf("serviceName eq 'Storage' and productName eq 'Azure Managed Lustre' and armRegionName eq '%s' and priceType eq 'Consumption'", region))
		if err != nil {
			return e.missing(l, err)
		}
		it, found := pick(items, func(it Item) bool {
			return strings.HasSuffix(it.SkuName, "-"+tier) && strings.Contains(it.UnitOfMeasure, "GiB")
		})
		if !found {
			return e.missing(l, fmt.Errorf("no Azure Managed Lustre %s MB/s price in %s", tier, region))
		}
		gib := float64(p.LustreCapacityTiB) * 1024
		monthly := it.UnitPrice * gib
		if strings.Contains(it.UnitOfMeasure, "Hour") {
			monthly *= HoursPerMonth
		}
		l.Kind, l.Monthly = "priced", round2(monthly)
		l.Detail = fmt.Sprintf("%d TiB · %s MB/s per TiB", p.LustreCapacityTiB, tier)
		return l

	case ir.TypeBlockStorage:
		sku := azure.DiskSKU(r)
		m, tier, err := e.disk(region, sku, p.SizeGB)
		if err != nil {
			return e.missing(l, err)
		}
		l.Kind, l.Monthly, l.Detail = "priced", round2(m), fmt.Sprintf("%d GB %s (%s)", p.SizeGB, sku, tier)
		return l

	case ir.TypeLoadBalancer:
		if p.LBSKU == ir.LBSKUBasic {
			l.Detail, l.Note = "Basic", "Basic load balancers have no charge (Azure is retiring them)"
			return l
		}
		h, err := e.hourly(region, "lb",
			fmt.Sprintf("serviceName eq 'Load Balancer' and armRegionName eq '%s' and priceType eq 'Consumption'", NetworkRegion(region)),
			func(it Item) bool {
				return it.SkuName == "Standard" && strings.Contains(it.MeterName, "Included LB Rules")
			})
		if err != nil {
			return e.missing(l, err)
		}
		ip := 0.0
		l.Detail = "Standard · first 5 rules · internal"
		if !p.Internal {
			if ip, err = e.publicIP(region, false); err != nil {
				return e.missing(l, err)
			}
			l.Detail = "Standard · first 5 rules · public IP"
		}
		l.Kind, l.Monthly = "priced", round2((h+ip)*HoursPerMonth)
		l.Note = "plus data processed, billed by use"
		return l

	case ir.TypeNATGateway:
		h, err := e.hourly(region, "NAT gateway",
			fmt.Sprintf("serviceName eq 'NAT Gateway' and armRegionName eq '%s' and priceType eq 'Consumption'", NetworkRegion(region)),
			func(it Item) bool { return it.SkuName == "Standard" && strings.Contains(it.MeterName, "Gateway") })
		if err != nil {
			return e.missing(l, err)
		}
		ip, err := e.publicIP(region, false)
		if err != nil {
			return e.missing(l, err)
		}
		l.Kind, l.Monthly = "priced", round2((h+ip)*HoursPerMonth)
		l.Detail = "Standard · public IP"
		l.Note = "plus data processed, billed by use"
		return l

	case ir.TypeFirewall:
		tier := azure.FirewallTier(r)
		h, err := e.hourly(region, "Azure Firewall "+tier,
			fmt.Sprintf("serviceName eq 'Azure Firewall' and armRegionName eq '%s' and priceType eq 'Consumption'", region),
			func(it Item) bool {
				return it.SkuName == tier && strings.Contains(it.MeterName, "Deployment") && !strings.Contains(it.MeterName, "Hub")
			})
		if err != nil {
			return e.missing(l, err)
		}
		ip, err := e.publicIP(region, false)
		if err != nil {
			return e.missing(l, err)
		}
		ips := 1.0
		if tier == "Basic" {
			ips = 2 // Basic also needs a management IP
		}
		l.Kind, l.Monthly = "priced", round2((h+ips*ip)*HoursPerMonth)
		l.Detail = tier + " · public IP"
		if tier == "Basic" {
			l.Detail += "s"
		}
		l.Note = "plus data processed, billed by use"
		return l

	case ir.TypePrivateEndpoint:
		h, err := e.hourly(region, "Private endpoint",
			fmt.Sprintf("serviceName eq 'Virtual Network' and productName eq 'Virtual Network Private Link' and armRegionName eq '%s' and priceType eq 'Consumption'", region),
			func(it Item) bool {
				return strings.Contains(it.MeterName, "Private Endpoint") && strings.Contains(it.UnitOfMeasure, "Hour")
			})
		if err != nil {
			return e.missing(l, err)
		}
		l.Kind, l.Monthly, l.Detail = "priced", round2(h*HoursPerMonth), "endpoint"
		l.Note = "plus data processed, billed by use"
		return l

	case ir.TypePrivateDNSZone:
		if r.Properties.ZoneHub != "" {
			l.Kind, l.Detail, l.Note = "free", "your organisation's zone", "Rubix uses it; its owner pays for it"
			return l
		}
		l.Kind, l.Detail = "usage", "private DNS zone"
		l.Note = "billed per zone per month and per million queries; cents"
		return l

	case ir.TypeBastion:
		sku := ir.BastionSKUOf(r)
		if sku == ir.BastionDeveloper {
			l.Detail, l.Note = "Developer", "the Developer SKU has no charge"
			return l
		}
		name := strings.ToUpper(sku[:1]) + sku[1:]
		h, err := e.hourly(region, "Azure Bastion "+name,
			fmt.Sprintf("serviceName eq 'Azure Bastion' and armRegionName eq '%s' and priceType eq 'Consumption'", region),
			func(it Item) bool { return it.SkuName == name && strings.Contains(it.MeterName, "Gateway") })
		if err != nil {
			return e.missing(l, err)
		}
		ip, err := e.publicIP(region, false)
		if err != nil {
			return e.missing(l, err)
		}
		l.Kind, l.Monthly = "priced", round2((h+ip)*HoursPerMonth)
		l.Detail = name + " · public IP"
		l.Note = "plus outbound data, billed by use"
		return l

	case ir.TypeLogAnalytics:
		l.Kind, l.Detail = "usage", "Log Analytics workspace"
		l.Note = "billed per GB of logs collected (the first 5 GB a month are free per billing account) and for retention past 30 days"
		return l

	case ir.TypeKeyVault:
		l.Kind, l.Detail = "usage", "key vault"
		l.Note = "billed by operations (and HSM keys on Premium); no monthly fee"
		return l

	case ir.TypeObjectStorage:
		l.Kind, l.Detail = "usage", "storage account"
		l.Note = "billed by data stored and operations"
		return l

	case ir.TypeFileShare:
		if p.FileShareSKU != ir.FileShareSKUPremium {
			l.Kind, l.Detail = "usage", "standard file share"
			l.Note = "billed by data stored and operations"
			return l
		}
		size := p.FileShareSizeGB
		if size == 0 {
			size = 100
		}
		items, err := e.query(fmt.Sprintf("serviceName eq 'Storage' and armRegionName eq '%s' and productName eq 'Premium Files' and priceType eq 'Consumption'", region))
		if err != nil {
			return e.missing(l, err)
		}
		it, ok := pick(items, func(it Item) bool {
			return strings.Contains(it.MeterName, "Provisioned") && strings.Contains(it.UnitOfMeasure, "Month")
		})
		if !ok {
			return e.missing(l, fmt.Errorf("no premium file share price in %s", region))
		}
		l.Kind, l.Monthly, l.Detail = "priced", round2(it.UnitPrice*float64(size)), fmt.Sprintf("premium, %d GB provisioned", size)
		return l
	}
	l.Kind, l.Note = "missing", "Rubix can't price this resource type yet"
	return l
}

func (e *estimator) missing(l Line, err error) Line {
	l.Kind, l.Monthly, l.Note = "missing", 0, err.Error()
	if errors.Is(err, ErrOffline) {
		e.est.Offline = true
		l.Note = "price list can't be reached"
		if _, why, ok := strings.Cut(err.Error(), " ("); ok {
			l.Note += " (" + why // what went wrong, e.g. "price list answered 429 Too Many Requests)"
		}
	}
	return l
}

// NetworkRegion is where the price list keeps load balancer and NAT gateway
// prices: one price for every public region ("Global"), and another for US
// Government regions ("US Gov"). Checked Dec 5 with make price-check.
func NetworkRegion(region string) string {
	if strings.HasPrefix(region, "usgov") || strings.HasPrefix(region, "usdod") {
		return "US Gov"
	}
	return "Global"
}

func (e *estimator) query(filter string) ([]Item, error) {
	if items, ok := e.seen[filter]; ok {
		return items, nil
	}
	items, asOf, stale, err := e.c.Query(e.ctx, e.currency, filter)
	if err != nil {
		return nil, err
	}
	e.seen[filter] = items
	if stale {
		e.est.Stale = true
	}
	if e.est.AsOf == nil || asOf.Before(*e.est.AsOf) {
		t := asOf
		e.est.AsOf = &t
	}
	return items, nil
}

func pick(items []Item, ok func(Item) bool) (Item, bool) {
	var best Item
	found := false
	for _, it := range items {
		if it.Type != "" && it.Type != "Consumption" {
			continue
		}
		// Some meters have a free twin ("… Rules - Free", price 0) for an
		// allowance; never pick it as the price.
		if strings.HasSuffix(strings.TrimSpace(it.MeterName), "Free") {
			continue
		}
		if ok(it) && (!found || it.UnitPrice < best.UnitPrice) {
			best, found = it, true
		}
	}
	return best, found
}

// hourly runs a query and picks an hourly price.
func (e *estimator) hourly(region, what, filter string, ok func(Item) bool) (float64, error) {
	items, err := e.query(filter)
	if err != nil {
		return 0, err
	}
	it, found := pick(items, func(it Item) bool { return it.UnitOfMeasure == "1 Hour" && ok(it) })
	if !found {
		return 0, fmt.Errorf("no %s price in %s", what, region)
	}
	return it.UnitPrice, nil
}

// vm is the pay-as-you-go hourly price of a VM size: not Spot, not low
// priority, Linux or Windows.
func (e *estimator) vm(region, size string, windows bool) (float64, error) {
	return e.vmPrice(region, size, windows, false)
}

// vmPrice is a VM size's hourly price: regular pay-as-you-go, or Azure's
// current Spot price (which moves with demand).
func (e *estimator) vmPrice(region, size string, windows, spot bool) (float64, error) {
	what := size
	if spot {
		what += " Spot"
	}
	return e.hourly(region, what,
		fmt.Sprintf("serviceName eq 'Virtual Machines' and armRegionName eq '%s' and armSkuName eq '%s' and priceType eq 'Consumption'", region, size),
		func(it Item) bool {
			return strings.Contains(it.SkuName, "Spot") == spot && !strings.Contains(it.SkuName, "Low Priority") &&
				strings.Contains(it.ProductName, "Windows") == windows
		})
}

func (e *estimator) publicIP(region string, basic bool) (float64, error) {
	meter := "Standard IPv4 Static Public IP"
	if basic {
		meter = "Basic IPv4 Static Public IP"
	}
	return e.hourly(region, "public IP",
		fmt.Sprintf("serviceName eq 'Virtual Network' and armRegionName eq '%s' and productName eq 'IP Addresses' and priceType eq 'Consumption'", region),
		func(it Item) bool { return it.MeterName == meter })
}

// disk prices a managed disk by its tier: Azure bills the smallest tier the
// size fits in (a 200 GB Premium SSD is billed as P15, 256 GB).
func (e *estimator) disk(region, sku string, sizeGB int) (monthly float64, tier string, err error) {
	family, redundancy, ok := diskFamily(sku)
	if !ok {
		return 0, "", fmt.Errorf("%s disks are priced by provisioned performance; not estimated yet", sku)
	}
	tier = diskTier(family, sizeGB)
	if tier == "" {
		return 0, "", fmt.Errorf("%d GB is larger than the largest %s disk", sizeGB, sku)
	}
	skuName := tier + " " + redundancy
	items, err := e.query(fmt.Sprintf("serviceName eq 'Storage' and armRegionName eq '%s' and skuName eq '%s' and priceType eq 'Consumption'", region, skuName))
	if err != nil {
		return 0, "", err
	}
	it, found := pick(items, func(it Item) bool {
		return it.MeterName == skuName+" Disk" && strings.Contains(it.UnitOfMeasure, "Month")
	})
	if !found {
		return 0, "", fmt.Errorf("no %s disk price in %s", skuName, region)
	}
	return it.UnitPrice, tier, nil
}

// diskFamily maps a storage SKU to its tier letter and redundancy.
func diskFamily(sku string) (family, redundancy string, ok bool) {
	switch sku {
	case "Premium_LRS":
		return "P", "LRS", true
	case "Premium_ZRS":
		return "P", "ZRS", true
	case "StandardSSD_LRS":
		return "E", "LRS", true
	case "StandardSSD_ZRS":
		return "E", "ZRS", true
	case "Standard_LRS":
		return "S", "LRS", true
	}
	return "", "", false
}

// Disk tiers by maximum size in GiB. Standard HDD starts at S4 (32 GiB).
var tierSizes = []struct {
	gb  int
	num string
}{{4, "1"}, {8, "2"}, {16, "3"}, {32, "4"}, {64, "6"}, {128, "10"}, {256, "15"}, {512, "20"},
	{1024, "30"}, {2048, "40"}, {4096, "50"}, {8192, "60"}, {16384, "70"}, {32767, "80"}}

func diskTier(family string, sizeGB int) string {
	for _, t := range tierSizes {
		if family == "S" && t.gb < 32 {
			continue
		}
		if sizeGB <= t.gb {
			return family + t.num
		}
	}
	return ""
}

func round2(f float64) float64 { return math.Round(f*100) / 100 }

// VMHourly is the regular Linux pay-as-you-go hourly price of every VM size
// sold in a region, by ARM size name (Standard_D8s_v5). It's one long query
// (a few thousand prices), cached like any other.
func VMHourly(ctx context.Context, c *Client, region, currency string) (map[string]float64, time.Time, error) {
	items, asOf, _, err := c.QueryPages(ctx, currency,
		fmt.Sprintf("serviceName eq 'Virtual Machines' and armRegionName eq '%s' and priceType eq 'Consumption'", region), 100)
	if err != nil {
		return nil, time.Time{}, err
	}
	out := map[string]float64{}
	for _, it := range items {
		if it.ArmSkuName == "" || it.UnitOfMeasure != "1 Hour" || it.UnitPrice <= 0 || strings.Contains(it.ProductName, "Windows") ||
			strings.Contains(it.SkuName, "Spot") || strings.Contains(it.SkuName, "Low Priority") {
			continue
		}
		if p, ok := out[it.ArmSkuName]; !ok || it.UnitPrice < p {
			out[it.ArmSkuName] = it.UnitPrice
		}
	}
	return out, asOf, nil
}
