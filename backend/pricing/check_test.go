package pricing

import (
	"context"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/ir"
)

// The price check covers every resource type the estimate prices, each
// firewall tier and each Lustre tier, and Rubix knows how to price all of it.
func TestCheckDiagramCoversEveryVariant(t *testing.T) {
	d := CheckDiagram("canadacentral")
	types := map[ir.ResourceType]int{}
	for _, r := range d.Resources {
		types[r.Type]++
	}
	for typ, want := range map[ir.ResourceType]int{
		ir.TypeVirtualMachine: 3, ir.TypeScaleSet: 1, ir.TypeBlockStorage: 4, ir.TypeLoadBalancer: 2,
		ir.TypeNATGateway: 1, ir.TypeFirewall: 3, ir.TypeFileShare: 1, ir.TypeLustre: len(ir.LustreTiers),
	} {
		if types[typ] != want {
			t.Errorf("%s: %d in the check, want %d", typ, types[typ], want)
		}
	}
	srv, _ := fakeAPI(t, 100)
	for _, l := range Run(context.Background(), client(srv.URL, ""), d, "USD").Lines {
		if strings.Contains(l.Note, "can't price this resource type") {
			t.Errorf("%s: %s", l.Name, l.Note)
		}
	}
}

func TestProblem(t *testing.T) {
	for _, c := range []struct {
		l    Line
		want bool
	}{
		{Line{Kind: "priced"}, false},
		{Line{Kind: "missing"}, true},
		{Line{Kind: "priced", Note: "OS disk not priced: no P4 LRS disk price"}, true},
		{Line{Kind: "priced", Note: "plus data processed, billed by use"}, false},
		{Line{Kind: "usage"}, false},
	} {
		if got := Problem(c.l); got != c.want {
			t.Errorf("%+v: %v", c.l, got)
		}
	}
}

// A firewall that wasn't priced shows every meter the service has, so the
// right name can be read off.
func TestLookupsShowWhatThePriceListHas(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	c := client(srv.URL, "")
	afw := ir.Resource{ID: "afw", Type: ir.TypeFirewall, Name: "afw", Provider: ir.ProviderAzure, Properties: ir.Properties{FirewallTier: "standard"}}
	lks := Lookups(afw, "canadacentral")
	if len(lks) != 2 || lks[1].What != "public IP" {
		t.Fatalf("%+v", lks)
	}
	cands, used, err := Find(context.Background(), c, "USD", "canadacentral", lks[0], 0)
	if err != nil || used != lks[0].Filter {
		t.Fatal(err, used)
	}
	var meters []string
	for _, k := range cands {
		meters = append(meters, k.MeterName)
	}
	if strings.Join(meters, ",") != "Standard Data Processed,Standard Deployment,Standard Secured Virtual Hub Deployment" {
		t.Errorf("%v", meters)
	}
	if cands, _, _ := Find(context.Background(), c, "USD", "canadacentral", lks[0], 1); len(cands) != 1 {
		t.Errorf("limit: %d", len(cands))
	}
}

// When the service name finds nothing, a keyword search on product names
// shows what the service is really called.
func TestFindFallsBackToAKeyword(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	lk := Lookup{What: "Lustre", Filter: "armRegionName eq 'canadacentral' and serviceName eq 'Managed Lustre'", Keyword: "Lustre"}
	cands, used, err := Find(context.Background(), client(srv.URL, ""), "USD", "canadacentral", lk, 0)
	if err != nil || !strings.HasPrefix(used, "armRegionName eq 'canadacentral' and contains(productName, 'Lustre')") {
		t.Fatal(err, used)
	}
	if len(cands) == 0 || cands[0].ServiceName != "Storage" || cands[0].SkuName != "AMLFS-Durable-Premium-125" {
		t.Errorf("%+v", cands)
	}
}

// Load balancers and NAT gateways aren't priced per region: when the region
// has nothing, every region is searched and the answer says which one.
func TestFindSearchesEveryRegion(t *testing.T) {
	srv, _ := fakeAPI(t, 100)
	lk := Lookup{What: "NAT gateway", Filter: "armRegionName eq 'canadacentral' and serviceName eq 'NAT Gateway'", Keyword: "NAT Gateway"}
	cands, used, err := Find(context.Background(), client(srv.URL, ""), "USD", "canadacentral", lk, 0)
	if err != nil || used != "contains(productName, 'NAT Gateway')" {
		t.Fatal(err, used)
	}
	if len(cands) != 2 || cands[0].Region != "Global" || cands[1].MeterName != "Standard Gateway" {
		t.Errorf("%+v", cands)
	}
}

func TestNetworkRegion(t *testing.T) {
	for region, want := range map[string]string{"canadacentral": "Global", "eastus": "Global", "usgovvirginia": "US Gov", "usdodeast": "US Gov"} {
		if got := NetworkRegion(region); got != want {
			t.Errorf("%s: %s", region, got)
		}
	}
}

// VMs and scale sets look up their size, OS disk tier and public IP.
func TestLookupsForAVM(t *testing.T) {
	vm := ir.Resource{ID: "vm", Type: ir.TypeVirtualMachine, ProviderOverride: map[string]any{"size": "Standard_D8s_v5"},
		Properties: ir.Properties{OS: "ubuntu-22.04", PublicIP: true}}
	var got []string
	for _, l := range Lookups(vm, "eastus") {
		got = append(got, l.What)
	}
	if strings.Join(got, ",") != "Standard_D8s_v5,P4 LRS disk,public IP" {
		t.Errorf("%v", got)
	}
}
