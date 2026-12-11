package pricing

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
)

// CheckDiagram is one of every resource variant Rubix prices, in a region:
// `make price-check` runs it against the live price list to find meter names
// that are wrong or have changed. Everything here is priced only, never deployed.
func CheckDiagram(region string) *ir.Diagram {
	vm := func(id, name string, p ir.Properties, size string) ir.Resource {
		r := ir.Resource{ID: id, Type: ir.TypeVirtualMachine, Name: name, Provider: ir.ProviderAzure, Properties: p}
		if size != "" {
			r.ProviderOverride = map[string]any{"size": size}
		}
		return r
	}
	r := func(id string, t ir.ResourceType, name string, p ir.Properties) ir.Resource {
		return ir.Resource{ID: id, Type: t, Name: name, Provider: ir.ProviderAzure, Properties: p}
	}
	res := []ir.Resource{
		vm("vm-linux", "vm-linux", ir.Properties{OS: "ubuntu-22.04", PublicIP: true}, "Standard_D8s_v5"),
		vm("vm-windows", "vm-windows", ir.Properties{OS: "windows-2022", Size: ir.VMSizeMedium, RootVolumeGB: 128}, ""),
		vm("vm-basic-ip", "vm-basic-ip", ir.Properties{OS: "ubuntu-22.04", Size: ir.VMSizeSmall, PublicIP: true,
			PublicIPSKU: ir.PublicIPSKUBasic, RootVolumeSKU: ir.DiskSKUAzureStandardSSDLRS}, ""),
		{ID: "vmss-spot", Type: ir.TypeScaleSet, Name: "vmss-spot", Provider: ir.ProviderAzure,
			ProviderOverride: map[string]any{"size": "Standard_D8s_v5"},
			Properties:       ir.Properties{OS: "ubuntu-22.04", Instances: 4, Spot: true}},
		r("disk-premium", ir.TypeBlockStorage, "disk-premium", ir.Properties{SizeGB: 1024, DiskType: ir.DiskTypePremium}),
		r("disk-premium-zrs", ir.TypeBlockStorage, "disk-premium-zrs", ir.Properties{SizeGB: 256, DiskSKU: ir.DiskSKUAzurePremiumZRS}),
		r("disk-ssd", ir.TypeBlockStorage, "disk-ssd", ir.Properties{SizeGB: 256, DiskSKU: ir.DiskSKUAzureStandardSSDLRS}),
		r("disk-hdd", ir.TypeBlockStorage, "disk-hdd", ir.Properties{SizeGB: 1024, DiskType: ir.DiskTypeHDD}),
		r("lb-public", ir.TypeLoadBalancer, "lb-public", ir.Properties{}),
		r("lb-internal", ir.TypeLoadBalancer, "lb-internal", ir.Properties{Internal: true}),
		r("nat", ir.TypeNATGateway, "nat", ir.Properties{}),
		r("afw-basic", ir.TypeFirewall, "afw-basic", ir.Properties{FirewallTier: "basic"}),
		r("afw-standard", ir.TypeFirewall, "afw-standard", ir.Properties{FirewallTier: "standard"}),
		r("afw-premium", ir.TypeFirewall, "afw-premium", ir.Properties{FirewallTier: "premium"}),
		r("bas-basic", ir.TypeBastion, "bas-basic", ir.Properties{BastionSKU: ir.BastionBasic}),
		r("bas-standard", ir.TypeBastion, "bas-standard", ir.Properties{BastionSKU: ir.BastionStandard}),
		r("bas-premium", ir.TypeBastion, "bas-premium", ir.Properties{BastionSKU: ir.BastionPremium}),
		r("pe", ir.TypePrivateEndpoint, "pe", ir.Properties{PESubresource: "blob"}),
		r("share-premium", ir.TypeFileShare, "share-premium", ir.Properties{FileShareSKU: ir.FileShareSKUPremium, FileShareSizeGB: 100}),
	}
	tiers := make([]string, 0, len(ir.LustreTiers))
	for t := range ir.LustreTiers {
		tiers = append(tiers, t)
	}
	sort.Slice(tiers, func(i, j int) bool {
		return len(tiers[i]) < len(tiers[j]) || len(tiers[i]) == len(tiers[j]) && tiers[i] < tiers[j]
	})
	for _, t := range tiers {
		res = append(res, r("amlfs-"+t, ir.TypeLustre, "amlfs-"+t,
			ir.Properties{LustreThroughput: t, LustreCapacityTiB: ir.LustreTiers[t].MinTiB}))
	}
	return &ir.Diagram{
		Metadata:  ir.Metadata{ID: "price-check", Name: "price check", Provider: ir.ProviderAzure, Region: region},
		Resources: res,
	}
}

// Problem says whether a line wasn't fully priced: no price at all, or a
// price with a part left out (an OS disk or public IP that wasn't found).
func Problem(l Line) bool {
	return l.Kind == "missing" || strings.Contains(l.Note, "not priced")
}

// Lookup is a broad price-list query that shows what Azure has for a
// resource, so a wrong meter or SKU name can be fixed. When Filter finds
// nothing, Keyword searches product names instead (the service name itself
// may be wrong).
type Lookup struct {
	What    string
	Filter  string
	Keyword string
}

// Lookups are the queries to show for a resource that wasn't fully priced:
// its own service, plus its OS disk and public IP where it has them.
func Lookups(r ir.Resource, region string) []Lookup {
	in := fmt.Sprintf("armRegionName eq '%s' and ", region)
	vm := func(spot string) Lookup {
		return Lookup{What: azure.VMSize(r) + spot, Filter: in + fmt.Sprintf("serviceName eq 'Virtual Machines' and armSkuName eq '%s'", azure.VMSize(r))}
	}
	disk := func(sku string, gb int) []Lookup {
		family, redundancy, ok := diskFamily(sku)
		if !ok {
			return nil
		}
		name := diskTier(family, gb) + " " + redundancy
		return []Lookup{{What: name + " disk", Filter: in + fmt.Sprintf("serviceName eq 'Storage' and skuName eq '%s'", name)}}
	}
	ip := Lookup{What: "public IP", Filter: in + "serviceName eq 'Virtual Network' and productName eq 'IP Addresses'"}
	p := r.Properties
	switch r.Type {
	case ir.TypeVirtualMachine, ir.TypeScaleSet:
		spot := ""
		if p.Spot {
			spot = " (Spot)"
		}
		out := append([]Lookup{vm(spot)}, disk(azure.OSDisk(r))...)
		if p.PublicIP {
			out = append(out, ip)
		}
		return out
	case ir.TypeBlockStorage:
		return disk(azure.DiskSKU(r), p.SizeGB)
	case ir.TypeLoadBalancer:
		out := []Lookup{{What: "Load Balancer", Filter: fmt.Sprintf("armRegionName eq '%s' and serviceName eq 'Load Balancer'", NetworkRegion(region)), Keyword: "Load Balancer"}}
		if !p.Internal {
			out = append(out, ip)
		}
		return out
	case ir.TypeNATGateway:
		return []Lookup{{What: "NAT gateway", Filter: fmt.Sprintf("armRegionName eq '%s' and serviceName eq 'NAT Gateway'", NetworkRegion(region)), Keyword: "NAT Gateway"}, ip}
	case ir.TypeFirewall:
		return []Lookup{{What: "Azure Firewall", Filter: in + "serviceName eq 'Azure Firewall'", Keyword: "Firewall"}, ip}
	case ir.TypePrivateEndpoint:
		return []Lookup{{What: "Private endpoint", Filter: in + "serviceName eq 'Virtual Network' and productName eq 'Virtual Network Private Link'", Keyword: "Endpoint"}}
	case ir.TypeBastion:
		return []Lookup{{What: "Azure Bastion", Filter: in + "serviceName eq 'Azure Bastion'", Keyword: "Gateway"}, ip}
	case ir.TypeFileShare:
		return []Lookup{{What: "Premium Files", Filter: in + "serviceName eq 'Storage' and productName eq 'Premium Files'", Keyword: "Files"}}
	case ir.TypeLustre:
		return []Lookup{{What: "Azure Managed Lustre", Filter: in + "serviceName eq 'Storage' and productName eq 'Azure Managed Lustre'", Keyword: "Lustre"}}
	}
	return nil
}

// Candidate is one distinct price the price list has, as a hint for fixing a name.
type Candidate struct {
	ServiceName, ProductName, SkuName, MeterName, Unit string
	UnitPrice                                          float64
	Region                                             string // armRegionName: "Global" for some network services
}

// Find runs a lookup and returns its distinct prices, sorted, at most limit.
// It reports the filter that answered (the keyword search when the filter
// found nothing).
func Find(ctx context.Context, c *Client, currency, region string, l Lookup, limit int) (cands []Candidate, used string, err error) {
	used = l.Filter
	items, _, _, err := c.Query(ctx, currency, l.Filter)
	if err == nil && len(items) == 0 && l.Keyword != "" {
		used = fmt.Sprintf("armRegionName eq '%s' and contains(productName, '%s')", region, l.Keyword)
		items, _, _, err = c.Query(ctx, currency, used)
	}
	// Some services aren't priced per region (load balancers and NAT gateways
	// are under "Global"): search every region, and show which one.
	if err == nil && len(items) == 0 && l.Keyword != "" {
		used = fmt.Sprintf("contains(productName, '%s')", l.Keyword)
		items, _, _, err = c.Query(ctx, currency, used)
	}
	if err != nil {
		return nil, used, err
	}
	seen := map[Candidate]bool{}
	for _, it := range items {
		if it.Type != "" && it.Type != "Consumption" {
			continue
		}
		k := Candidate{it.ServiceName, it.ProductName, it.SkuName, it.MeterName, it.UnitOfMeasure, it.UnitPrice, it.ArmRegionName}
		if !seen[k] {
			seen[k] = true
			cands = append(cands, k)
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.ProductName != b.ProductName {
			return a.ProductName < b.ProductName
		}
		if a.SkuName != b.SkuName {
			return a.SkuName < b.SkuName
		}
		return a.MeterName < b.MeterName
	})
	if limit > 0 && len(cands) > limit {
		cands = cands[:limit]
	}
	return cands, used, nil
}
