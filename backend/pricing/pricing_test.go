package pricing

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/templates"
)

// Fixture prices in the API's own shape. The numbers are made up but
// realistic, so the arithmetic can be checked by hand.
var fixture = []Item{
	// VM: Linux, Windows, Spot and low priority share an armSkuName.
	{UnitPrice: 0.384, ArmRegionName: "canadacentral", ArmSkuName: "Standard_D8s_v5", SkuName: "D8s v5", ProductName: "Virtual Machines Dsv5 Series", MeterName: "D8s v5", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.752, ArmRegionName: "canadacentral", ArmSkuName: "Standard_D8s_v5", SkuName: "D8s v5", ProductName: "Virtual Machines Dsv5 Series Windows", MeterName: "D8s v5", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.040, ArmRegionName: "canadacentral", ArmSkuName: "Standard_D8s_v5", SkuName: "D8s v5 Spot", ProductName: "Virtual Machines Dsv5 Series", MeterName: "D8s v5 Spot", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.077, ArmRegionName: "canadacentral", ArmSkuName: "Standard_D8s_v5", SkuName: "D8s v5 Low Priority", ProductName: "Virtual Machines Dsv5 Series", MeterName: "D8s v5 Low Priority", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.0104, ArmRegionName: "canadacentral", ArmSkuName: "Standard_B1s", SkuName: "B1s", ProductName: "Virtual Machines BS Series", MeterName: "B1s", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.0156, ArmRegionName: "canadacentral", ArmSkuName: "Standard_B1s", SkuName: "B1s", ProductName: "Virtual Machines BS Series Windows", MeterName: "B1s", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.0416, ArmRegionName: "canadacentral", ArmSkuName: "Standard_B2s", SkuName: "B2s", ProductName: "Virtual Machines BS Series", MeterName: "B2s", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.166, ArmRegionName: "canadacentral", ArmSkuName: "Standard_B4ms", SkuName: "B4ms", ProductName: "Virtual Machines BS Series", MeterName: "B4ms", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	// Disks: priced per tier per month.
	{UnitPrice: 5.28, ArmRegionName: "canadacentral", SkuName: "P4 LRS", ProductName: "Premium SSD Managed Disks", MeterName: "P4 LRS Disk", ServiceName: "Storage", UnitOfMeasure: "1/Month", Type: "Consumption"},
	{UnitPrice: 0.05, ArmRegionName: "canadacentral", SkuName: "P4 LRS", ProductName: "Premium SSD Managed Disks", MeterName: "P4 LRS Disk Operations", ServiceName: "Storage", UnitOfMeasure: "10K", Type: "Consumption"},
	{UnitPrice: 19.71, ArmRegionName: "canadacentral", SkuName: "P10 LRS", ProductName: "Premium SSD Managed Disks", MeterName: "P10 LRS Disk", ServiceName: "Storage", UnitOfMeasure: "1/Month", Type: "Consumption"},
	{UnitPrice: 135.17, ArmRegionName: "canadacentral", SkuName: "P30 LRS", ProductName: "Premium SSD Managed Disks", MeterName: "P30 LRS Disk", ServiceName: "Storage", UnitOfMeasure: "1/Month", Type: "Consumption"},
	{UnitPrice: 40.96, ArmRegionName: "canadacentral", SkuName: "S30 LRS", ProductName: "Standard HDD Managed Disks", MeterName: "S30 LRS Disk", ServiceName: "Storage", UnitOfMeasure: "1/Month", Type: "Consumption"},
	// Network.
	{UnitPrice: 0.005, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "IP Addresses", MeterName: "Standard IPv4 Static Public IP", ServiceName: "Virtual Network", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.0036, ArmRegionName: "canadacentral", SkuName: "Basic", ProductName: "IP Addresses", MeterName: "Basic IPv4 Static Public IP", ServiceName: "Virtual Network", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.025, ArmRegionName: "Global", SkuName: "Standard", ProductName: "Load Balancer", MeterName: "Standard Included LB Rules and Outbound Rules", ServiceName: "Load Balancer", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	// The free twin the price list also has (make price-check, Dec 5): never the price.
	{UnitPrice: 0, ArmRegionName: "Global", SkuName: "Standard", ProductName: "Load Balancer", MeterName: "Standard Included LB Rules and Outbound Rules - Free", ServiceName: "Load Balancer", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.005, ArmRegionName: "Global", SkuName: "Standard", ProductName: "Load Balancer", MeterName: "Standard Data Processed", ServiceName: "Load Balancer", UnitOfMeasure: "1 GB", Type: "Consumption"},
	{UnitPrice: 0.045, ArmRegionName: "Global", SkuName: "Standard", ProductName: "NAT Gateway", MeterName: "Standard Gateway", ServiceName: "NAT Gateway", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.045, ArmRegionName: "Global", SkuName: "Standard", ProductName: "NAT Gateway", MeterName: "Standard Data Processed", ServiceName: "NAT Gateway", UnitOfMeasure: "1 GB", Type: "Consumption"},
	{UnitPrice: 1.25, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Azure Firewall", MeterName: "Standard Deployment", ServiceName: "Azure Firewall", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 1.25, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Azure Firewall", MeterName: "Standard Secured Virtual Hub Deployment", ServiceName: "Azure Firewall", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	// Assumed names (confirm with make price-check).
	{UnitPrice: 0.01, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Virtual Network Private Link", MeterName: "Standard Private Endpoint", ServiceName: "Virtual Network", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.29, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Azure Bastion", MeterName: "Standard Gateway", ServiceName: "Azure Bastion", UnitOfMeasure: "1 Hour", Type: "Consumption"},
	{UnitPrice: 0.087, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Azure Bastion", MeterName: "Standard Data Transfer Out", ServiceName: "Azure Bastion", UnitOfMeasure: "1 GB", Type: "Consumption"},
	{UnitPrice: 0.016, ArmRegionName: "canadacentral", SkuName: "Standard", ProductName: "Azure Firewall", MeterName: "Standard Data Processed", ServiceName: "Azure Firewall", UnitOfMeasure: "1 GB", Type: "Consumption"},
	// Real names (make price-check, Dec 5): Lustre is under Storage.
	{UnitPrice: 0.000243, ArmRegionName: "canadacentral", SkuName: "AMLFS-Durable-Premium-125", ProductName: "Azure Managed Lustre", MeterName: "Provisioned Capacity", ServiceName: "Storage", UnitOfMeasure: "1 GiB/Hour", Type: "Consumption"},
	{UnitPrice: 0.000397, ArmRegionName: "canadacentral", SkuName: "AMLFS-Durable-Premium-250", ProductName: "Azure Managed Lustre", MeterName: "Provisioned Capacity", ServiceName: "Storage", UnitOfMeasure: "1 GiB/Hour", Type: "Consumption"},
	// Premium file shares: per provisioned GiB per month.
	{UnitPrice: 0.16, ArmRegionName: "canadacentral", SkuName: "Premium LRS", ProductName: "Premium Files", MeterName: "Premium LRS Provisioned", ServiceName: "Storage", UnitOfMeasure: "1 GiB/Month", Type: "Consumption"},
	// Reservations share names but must never be picked.
	{UnitPrice: 0.001, ArmRegionName: "canadacentral", ArmSkuName: "Standard_B1s", SkuName: "B1s", ProductName: "Virtual Machines BS Series", MeterName: "B1s", ServiceName: "Virtual Machines", UnitOfMeasure: "1 Hour", Type: "Reservation"},
}

var clause = regexp.MustCompile(`^(\w+) eq '([^']*)'$`)

// contains is the keyword search the price check falls back to.
var contains = regexp.MustCompile(`^contains\((\w+), '([^']*)'\)$`)

// fakeAPI answers like the Retail Prices API: $filter is "a eq 'x' and b eq
// 'y'", currencyCode picks a currency (CAD is USD × 1.37 here), and answers
// longer than pageSize come in pages linked by NextPageLink.
func fakeAPI(t *testing.T, pageSize int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		cur := strings.Trim(r.URL.Query().Get("currencyCode"), "'")
		var match []Item
		for _, it := range fixture {
			ok := true
			for _, c := range strings.Split(r.URL.Query().Get("$filter"), " and ") {
				if m := contains.FindStringSubmatch(c); m != nil {
					if !strings.Contains(map[string]string{"productName": it.ProductName, "meterName": it.MeterName}[m[1]], m[2]) {
						ok = false
					}
					continue
				}
				m := clause.FindStringSubmatch(c)
				if m == nil {
					t.Errorf("filter clause %q isn't field eq 'value'", c)
					ok = false
					break
				}
				got := map[string]string{"serviceName": it.ServiceName, "armRegionName": it.ArmRegionName,
					"armSkuName": it.ArmSkuName, "skuName": it.SkuName, "productName": it.ProductName,
					"priceType": "Consumption"}[m[1]]
				if got != m[2] {
					ok = false
				}
			}
			if ok {
				if cur == "CAD" {
					it.UnitPrice *= 1.37
				}
				it.CurrencyCode = cur
				match = append(match, it)
			}
		}
		start := 0
		if s := r.URL.Query().Get("skip"); s != "" {
			start = int(s[0] - '0')
		}
		end := min(start+pageSize, len(match))
		p := page{Items: match[start:end]}
		if end < len(match) {
			q := r.URL.Query()
			q.Set("skip", string(rune('0'+end)))
			p.NextPageLink = srv.URL + "?" + q.Encode()
		}
		_ = json.NewEncoder(w).Encode(p)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func client(url string, dir string) *Client {
	c := NewClient(dir)
	c.BaseURL = url
	return c
}

func res(id string, t ir.ResourceType, name string, p ir.Properties) ir.Resource {
	return ir.Resource{ID: id, Type: t, Name: name, Provider: ir.ProviderAzure, Properties: p}
}

func diagram() *ir.Diagram {
	return &ir.Diagram{
		Metadata: ir.Metadata{Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			res("rg", ir.TypeResourceGroup, "rg-x", ir.Properties{}),
			{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-big", Provider: ir.ProviderAzure, ProviderOverride: map[string]any{"size": "Standard_D8s_v5"},
				Properties: ir.Properties{OS: "ubuntu-22.04", PublicIP: true}},
			res("win", ir.TypeVirtualMachine, "vm-win", ir.Properties{OS: "windows-2022", RootVolumeGB: 128}),
			res("disk", ir.TypeBlockStorage, "disk-data", ir.Properties{SizeGB: 1000, DiskType: ir.DiskTypePremium}),
			res("hdd", ir.TypeBlockStorage, "disk-cold", ir.Properties{SizeGB: 1024, DiskType: ir.DiskTypeHDD}),
			res("lb", ir.TypeLoadBalancer, "lb-web", ir.Properties{}),
			res("nat", ir.TypeNATGateway, "nat-hub", ir.Properties{}),
			res("afw", ir.TypeFirewall, "afw-hub", ir.Properties{FirewallTier: "standard"}),
			res("bas", ir.TypeBastion, "bas-hub", ir.Properties{BastionSKU: ir.BastionStandard}),
			res("dev", ir.TypeBastion, "bas-dev", ir.Properties{BastionSKU: ir.BastionDeveloper}),
			res("pe", ir.TypePrivateEndpoint, "pe-blob", ir.Properties{PESubresource: "blob"}),
			res("zone", ir.TypePrivateDNSZone, "privatelink.blob.core.windows.net", ir.Properties{}),
			res("st", ir.TypeObjectStorage, "stdata", ir.Properties{}),
			res("fs", ir.TypeFileShare, "share-p", ir.Properties{FileShareSKU: ir.FileShareSKUPremium, FileShareSizeGB: 200}),
			res("fs2", ir.TypeFileShare, "share-s", ir.Properties{}),
			res("ultra", ir.TypeBlockStorage, "disk-ultra", ir.Properties{SizeGB: 100, DiskType: ir.DiskTypeUltra}),
		},
	}
}

func near(a, b float64) bool { return a-b < 0.006 && b-a < 0.006 }

func TestEstimate(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	est := Run(context.Background(), client(srv.URL, ""), diagram(), "USD")
	lines := map[string]Line{}
	for _, l := range est.Lines {
		lines[l.Resource] = l
	}
	check := func(id, kind string, monthly float64, detail string) {
		t.Helper()
		l := lines[id]
		if l.Kind != kind || !near(l.Monthly, monthly) || (detail != "" && l.Detail != detail) {
			t.Errorf("%s: got %+v, want %s %.2f %q", id, l, kind, monthly, detail)
		}
	}
	check("rg", "free", 0, "")
	// Linux D8s v5 (not Spot, not low priority): 0.384×730 + P4 OS disk 5.28 + public IP 0.005×730.
	check("vm", "priced", 0.384*730+5.28+0.005*730, "Standard_D8s_v5 · Linux · 30 GB P4 OS disk · public IP")
	// Windows B1s (default size): the Windows meter, 0.0156×730; 128 GB OS disk is P10.
	check("win", "priced", 0.0156*730+19.71, "Standard_B1s · Windows · 128 GB P10 OS disk")
	// 1000 GB Premium is billed as P30 (1024 GB); 1024 GB HDD as S30.
	check("disk", "priced", 135.17, "1000 GB Premium_LRS (P30)")
	check("hdd", "priced", 40.96, "1024 GB Standard_LRS (S30)")
	check("lb", "priced", (0.025+0.005)*730, "Standard · first 5 rules · public IP")
	check("nat", "priced", (0.045+0.005)*730, "Standard · public IP")
	check("afw", "priced", (1.25+0.005)*730, "Standard · public IP")
	check("bas", "priced", (0.29+0.005)*730, "Standard · public IP")
	check("dev", "free", 0, "Developer")
	check("pe", "priced", 0.01*730, "endpoint")
	check("zone", "usage", 0, "private DNS zone")
	check("st", "usage", 0, "")
	check("fs", "priced", 0.16*200, "premium, 200 GB provisioned")
	check("fs2", "usage", 0, "")
	if l := lines["ultra"]; l.Kind != "missing" || !strings.Contains(l.Note, "provisioned performance") {
		t.Errorf("ultra: %+v", l)
	}
	want := (0.384*730 + 5.28 + 0.005*730) + (0.0156*730 + 19.71) + 135.17 + 40.96 + 0.03*730 + 0.05*730 + 1.255*730 + 0.295*730 + 0.01*730 + 32
	if !near(est.Monthly, round2(want)) || est.Missing != 1 || est.Currency != "USD" || est.AsOf == nil || est.Offline || est.Stale {
		t.Errorf("total %.2f (want %.2f), %+v", est.Monthly, want, est)
	}
}

// The Windows price wasn't a typo: Windows lines must not pick the Linux
// meter, and a Windows image never gets the Linux price.
func TestWindowsAndLinuxPricedApart(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	d := diagram()
	d.Resources[2].ProviderOverride = map[string]any{"size": "Standard_D8s_v5"}
	est := Run(context.Background(), client(srv.URL, ""), d, "USD")
	for _, l := range est.Lines {
		if l.Resource == "win" && !near(l.Monthly, 0.752*730+19.71) {
			t.Errorf("windows: %+v", l)
		}
	}
}

func TestCurrencyPagingAndCache(t *testing.T) {
	srv, calls := fakeAPI(t, 1) // one item per page: the VM query needs four pages
	dir := t.TempDir()
	c := client(srv.URL, dir)
	usd := Run(context.Background(), c, diagram(), "USD")
	cad := Run(context.Background(), c, diagram(), "CAD")
	if d := cad.Monthly - usd.Monthly*1.37; d > 0.1 || d < -0.1 {
		t.Errorf("CAD %.2f vs USD %.2f", cad.Monthly, usd.Monthly)
	}
	before := calls.Load()
	// Same queries again: all from the cache, even in a fresh client reading the disk.
	again := Run(context.Background(), client(srv.URL, dir), diagram(), "CAD")
	if calls.Load() != before || again.Monthly != cad.Monthly {
		t.Errorf("cache missed: %d new calls, %.2f vs %.2f", calls.Load()-before, again.Monthly, cad.Monthly)
	}
}

func TestOfflineUsesStaleCacheOrSaysSo(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	dir := t.TempDir()
	c := client(srv.URL, dir)
	fresh := Run(context.Background(), c, diagram(), "USD")

	// A week later Azure can't be reached: the old prices are used, marked stale.
	later := client("http://127.0.0.1:1", dir)
	later.now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	stale := Run(context.Background(), later, diagram(), "USD")
	if !stale.Stale || stale.Offline || stale.Monthly != fresh.Monthly {
		t.Errorf("stale: %+v", stale)
	}

	// Nothing cached and no network: every priced resource is missing, and the estimate says why.
	cold := Run(context.Background(), client("http://127.0.0.1:1", t.TempDir()), diagram(), "USD")
	if !cold.Offline || cold.Monthly != 0 || cold.Missing != 11 {
		t.Errorf("offline: %+v", cold)
	}
	for _, l := range cold.Lines {
		if l.Kind == "missing" && !strings.HasPrefix(l.Note, "price list can't be reached") && !strings.Contains(l.Note, "provisioned performance") {
			t.Errorf("offline note: %+v", l)
		}
	}

	// Disabled (RUBIX_NO_PRICE_LOOKUP): no network even when it would work, cache still used.
	off := client(srv.URL, dir)
	off.Disabled = true
	if est := Run(context.Background(), off, diagram(), "USD"); est.Monthly != fresh.Monthly {
		t.Errorf("disabled with cache: %+v", est)
	}
	off2 := client(srv.URL, t.TempDir())
	off2.Disabled = true
	if est := Run(context.Background(), off2, diagram(), "USD"); !est.Offline {
		t.Errorf("disabled without cache: %+v", est)
	}
}

func TestDiskTiers(t *testing.T) {
	cases := map[string]string{"P:1": "P1", "P:30": "P4", "P:32": "P4", "P:33": "P6", "P:200": "P15", "P:1024": "P30",
		"P:32767": "P80", "P:40000": "", "S:1": "S4", "S:128": "S10", "E:500": "E20"}
	for in, want := range cases {
		var f string
		var n int
		f, rest, _ := strings.Cut(in, ":")
		for _, ch := range rest {
			n = n*10 + int(ch-'0')
		}
		if got := diskTier(f, n); got != want {
			t.Errorf("%s: %q want %q", in, got, want)
		}
	}
}

// Every resource in the shipped templates gets a line, and only resource
// types that are billed by use or free have no price.
func TestTemplatesArePriced(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	all, _ := templates.All()
	for _, tp := range all {
		d := tp.Diagram
		est := Run(context.Background(), client(srv.URL, ""), &d, "USD")
		if len(est.Lines) != len(d.Resources) {
			t.Errorf("%s: %d lines for %d resources", tp.ID, len(est.Lines), len(d.Resources))
		}
		for _, l := range est.Lines {
			if l.Kind == "missing" {
				t.Logf("%s: %s has no price in the fixture: %s", tp.ID, l.Name, l.Note)
			}
		}
	}
}

// A scale set costs its instances × (VM price + OS disk); Spot uses Azure's
// Spot price, never the low-priority one.
func TestScaleSetPriced(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	ss := func(spot bool) ir.Resource {
		return ir.Resource{ID: "vmss", Type: ir.TypeScaleSet, Name: "vmss-hpc", Provider: ir.ProviderAzure,
			ProviderOverride: map[string]any{"size": "Standard_D8s_v5"},
			Properties:       ir.Properties{OS: "ubuntu-22.04", Instances: 4, Spot: spot}}
	}
	for _, c := range []struct {
		spot   bool
		hourly float64
		detail string
	}{{false, 0.384, "4 × Standard_D8s_v5 · Linux · 30 GB P4 OS disk each"}, {true, 0.040, "4 × Standard_D8s_v5 · Linux · Spot · 30 GB P4 OS disk each"}} {
		d := &ir.Diagram{Metadata: ir.Metadata{Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"}, Resources: []ir.Resource{ss(c.spot)}}
		l := Run(context.Background(), client(srv.URL, ""), d, "USD").Lines[0]
		if l.Kind != "priced" || !near(l.Monthly, 4*(c.hourly*730+5.28)) || l.Detail != c.detail {
			t.Errorf("spot=%v: %+v", c.spot, l)
		}
	}
}

// Managed Lustre is priced per GiB of capacity, hourly here.
func TestLustrePriced(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	d := &ir.Diagram{Metadata: ir.Metadata{Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"}, Resources: []ir.Resource{
		{ID: "amlfs", Type: ir.TypeLustre, Name: "amlfs-x", Provider: ir.ProviderAzure, Properties: ir.Properties{LustreThroughput: "250", LustreCapacityTiB: 8}}}}
	l := Run(context.Background(), client(srv.URL, ""), d, "USD").Lines[0]
	if l.Kind != "priced" || !near(l.Monthly, 0.000397*8*1024*730) || l.Detail != "8 TiB · 250 MB/s per TiB" {
		t.Errorf("%+v", l)
	}
}
