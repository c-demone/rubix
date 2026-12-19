package options

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/pricing"
)

const sub = "aaaaaaaa-0000-0000-0000-000000000001"

type fakeTokens struct{ err error }

func (f fakeTokens) Token(_ context.Context, id string, _ auth.Resource) (auth.Connection, string, error) {
	return auth.Connection{ID: id, Scope: sub}, "tok", f.err
}

// fakeARM answers the three lookups for canadacentral. The SKU list comes in
// two pages to check nextLink.
func fakeARM(t *testing.T) (*httptest.Server, *atomic.Int32) {
	var calls atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer tok" || r.Method != http.MethodGet {
			t.Errorf("request: %s %s", r.Method, r.Header.Get("Authorization"))
		}
		p := r.URL.Path
		switch {
		case p == "/subscriptions/"+sub+"/providers/Microsoft.Compute/skus" && r.URL.Query().Get("page") == "":
			if r.URL.Query().Get("$filter") != "location eq 'canadacentral'" {
				t.Errorf("filter %q", r.URL.Query().Get("$filter"))
			}
			_, _ = w.Write([]byte(`{"value":[
			  {"resourceType":"virtualMachines","name":"Standard_D16s_v5","family":"standardDSv5Family",
			   "locationInfo":[{"location":"canadacentral","zones":["1","2","3"]}],
			   "capabilities":[{"name":"vCPUs","value":"16"},{"name":"MemoryGB","value":"64"}],
			   "restrictions":[{"type":"Zone","reasonCode":"NotAvailableForSubscription","restrictionInfo":{"zones":["3"]}}]},
			  {"resourceType":"virtualMachines","name":"Standard_D2s_v5","family":"standardDSv5Family",
			   "locationInfo":[{"location":"canadacentral","zones":["1","2","3"]}],
			   "capabilities":[{"name":"vCPUs","value":"2"},{"name":"MemoryGB","value":"8"}]},
			  {"resourceType":"disks","name":"Premium_LRS"},{"resourceType":"disks","name":"StandardSSD_LRS"},{"resourceType":"disks","name":"Standard_LRS"}
			],"nextLink":"` + srv.URL + r.URL.Path + `?page=2"}`))
		case p == "/subscriptions/"+sub+"/providers/Microsoft.Compute/skus":
			_, _ = w.Write([]byte(`{"value":[
			  {"resourceType":"virtualMachines","name":"Standard_ND96asr_v4","family":"standardNDASv4_A100Family",
			   "capabilities":[{"name":"vCPUs","value":"96"},{"name":"MemoryGB","value":"900"},{"name":"GPUs","value":"8"}],
			   "restrictions":[{"type":"Location","reasonCode":"NotAvailableForSubscription","restrictionInfo":{"locations":["canadacentral"]}}]},
			  {"resourceType":"virtualMachines","name":"Standard_HB120rs_v3","family":"standardHBrsv3Family",
			   "capabilities":[{"name":"vCPUs","value":"120"},{"name":"MemoryGB","value":"448"}]}]}`))
		case strings.HasSuffix(p, "/locations/canadacentral/usages"):
			_, _ = w.Write([]byte(`{"value":[
			  {"currentValue":10,"limit":20,"name":{"value":"cores","localizedValue":"Total Regional vCPUs"}},
			  {"currentValue":0,"limit":100,"name":{"value":"standardDSv5Family","localizedValue":"Standard DSv5 Family vCPUs"}},
			  {"currentValue":0,"limit":0,"name":{"value":"standardHBrsv3Family","localizedValue":"Standard HBrsv3 Family vCPUs"}},
			  {"currentValue":0,"limit":64,"name":{"value":"lowPriorityCores","localizedValue":"Total Regional Spot vCPUs"}}]}`))
		case p == "/subscriptions/"+sub+"/locations":
			_, _ = w.Write([]byte(`{"value":[
			  {"name":"canadacentral","displayName":"Canada Central","metadata":{"regionType":"Physical"},
			   "availabilityZoneMappings":[{"logicalZone":"2"},{"logicalZone":"1"},{"logicalZone":"3"}]},
			  {"name":"canada","displayName":"Canada","metadata":{"regionType":"Logical"}},
			  {"name":"canadaeast","displayName":"Canada East","metadata":{"regionType":"Physical"}}]}`))
		case strings.HasSuffix(p, "/images/golden") && !strings.Contains(p, "/galleries/"):
			_, _ = w.Write([]byte(`{"location":"canadaeast"}`))
		case strings.HasSuffix(p, "/galleries/gal/images/node/versions/1.0.0"):
			_, _ = w.Write([]byte(`{"location":"canadacentral","properties":{"publishingProfile":{"targetRegions":[{"name":"Canada East"}]}}}`))
		case strings.HasSuffix(p, "/galleries/gal/images/node/versions/2.0.0"):
			_, _ = w.Write([]byte(`{"location":"canadacentral","properties":{"publishingProfile":{"targetRegions":[{"name":"Canada Central"}]}}}`))
		case strings.HasSuffix(p, "/publishers/azurecyclecloud/artifacttypes/vmimage/offers/azure-cyclecloud/skus/cyclecloud8-gen2/versions"):
			_, _ = w.Write([]byte(`[{"name":"8.7.120240917"}]`))
		case strings.HasSuffix(p, "/publishers/azurecyclecloud/offers/azure-cyclecloud/plans/cyclecloud8-gen2/agreements/current"):
			_, _ = w.Write([]byte(`{"properties":{"accepted":false}}`))
		default:
			http.Error(w, `{"error":{"code":"NotFound","message":"no such thing"}}`, 404)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

// fakePrices answers any query with a few VM prices.
func fakePrices(t *testing.T) *pricing.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		items := []pricing.Item{
			{ArmSkuName: "Standard_D2s_v5", UnitPrice: 0.096, UnitOfMeasure: "1 Hour", SkuName: "D2s v5", ProductName: "Virtual Machines Dsv5 Series", Type: "Consumption"},
			{ArmSkuName: "Standard_D2s_v5", UnitPrice: 0.188, UnitOfMeasure: "1 Hour", SkuName: "D2s v5", ProductName: "Virtual Machines Dsv5 Series Windows", Type: "Consumption"},
			{ArmSkuName: "Standard_D2s_v5", UnitPrice: 0.02, UnitOfMeasure: "1 Hour", SkuName: "D2s v5 Spot", ProductName: "Virtual Machines Dsv5 Series", Type: "Consumption"},
			{ArmSkuName: "Standard_D16s_v5", UnitPrice: 0.768, UnitOfMeasure: "1 Hour", SkuName: "D16s v5", ProductName: "Virtual Machines Dsv5 Series", Type: "Consumption"},
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"Items": items, "NextPageLink": ""})
	}))
	t.Cleanup(srv.Close)
	c := pricing.NewClient("")
	c.BaseURL = srv.URL
	return c
}

func service(t *testing.T, tokErr error) (*Service, *atomic.Int32) {
	srv, calls := fakeARM(t)
	return &Service{Auth: fakeTokens{tokErr}, ARM: &ARM{BaseURL: srv.URL, HTTP: srv.Client()}, Prices: fakePrices(t)}, calls
}

func values(l List) string {
	var out []string
	for _, o := range l.Options {
		v := o.Value
		if o.Disabled {
			v += "(" + o.Reason + ")"
		}
		out = append(out, v)
	}
	return strings.Join(out, " ")
}

func TestSizesFromTheSubscription(t *testing.T) {
	s, calls := service(t, nil)
	l, err := s.List(context.Background(), VMSize, "CanadaCentral ", "conn-1", "", "USD")
	if err != nil || l.Source != SourceAzure || l.Region != "canadacentral" || l.Stale || l.Note != "" {
		t.Fatalf("%v %+v", err, l)
	}
	want := "Standard_D2s_v5 Standard_D16s_v5 Standard_HB120rs_v3 Standard_ND96asr_v4(not available to this subscription here)"
	if got := values(l); got != want {
		t.Errorf("sizes:\n got %s\nwant %s", got, want)
	}
	d16 := l.Options[1]
	if d16.Label != "Standard_D16s_v5 · 16 vCPU · 64 GB" || d16.Hourly != 0.768 || strings.Join(d16.Zones, ",") != "1,2" {
		t.Errorf("D16s: %+v", d16)
	}
	if nd := l.Options[3]; nd.Label != "Standard_ND96asr_v4 · 96 vCPU · 900 GB · 8 GPU" {
		t.Errorf("ND: %+v", nd)
	}
	// Cached for a day, per connection and region.
	n := calls.Load()
	if _, err := s.List(context.Background(), VMSize, "canadacentral", "conn-1", "", "USD"); err != nil || calls.Load() != n {
		t.Errorf("not cached: %d → %d", n, calls.Load())
	}
	// Past the day, with Azure unreachable: the last answer, marked stale.
	s.now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	s.ARM.BaseURL = "http://127.0.0.1:1"
	l, _ = s.List(context.Background(), VMSize, "canadacentral", "conn-1", "", "USD")
	if !l.Stale || l.Source != SourceAzure || !strings.HasPrefix(l.Note, "Couldn't ask Azure") || len(l.Options) != 4 {
		t.Errorf("stale: %+v", l)
	}
}

func TestSizesWithoutAConnection(t *testing.T) {
	s, calls := service(t, nil)
	l, _ := s.List(context.Background(), VMSize, "canadacentral", "", "", "USD")
	if l.Source != SourcePriceList || values(l) != "Standard_D2s_v5 Standard_D16s_v5" || l.Options[0].Hourly != 0.096 || calls.Load() != 0 {
		t.Errorf("price list: %+v", l)
	}
	// A connection that can't look things up: the price list, and why.
	s, _ = service(t, auth.ErrNoToken)
	l, _ = s.List(context.Background(), VMSize, "canadacentral", "mi", "", "USD")
	if l.Source != SourcePriceList || !strings.Contains(l.Note, "browser or a service principal secret") {
		t.Errorf("no token: %+v", l)
	}
	s, _ = service(t, auth.ErrSignInRequired)
	if l, _ = s.List(context.Background(), VMSize, "canadacentral", "c", "", "USD"); l.Note != "Sign in to the connection to see what your subscription can use." {
		t.Errorf("signed out: %+v", l)
	}
	// No price list either (demo mode): Rubix's own list.
	s.Prices = nil
	l, _ = s.List(context.Background(), VMSize, "canadacentral", "", "", "USD")
	if l.Source != SourceBuiltIn || len(l.Options) < 10 || l.Options[0].Label != "Standard_B1ls · 1 vCPU · 0.5 GB" {
		t.Errorf("built in: %+v", l)
	}
}

func TestDisksAndRegions(t *testing.T) {
	s, _ := service(t, nil)
	l, _ := s.List(context.Background(), Disk, "canadacentral", "c", "", "USD")
	if got := values(l); got != "Premium_LRS StandardSSD_LRS Standard_LRS Premium_ZRS(not offered in this region) StandardSSD_ZRS(not offered in this region)" {
		t.Errorf("disks: %s", got)
	}
	l, _ = s.List(context.Background(), Region, "", "c", "", "USD")
	if values(l) != "canadacentral canadaeast" || l.Options[0].Label != "Canada Central · canadacentral" || strings.Join(l.Options[0].Zones, "") != "123" {
		t.Errorf("regions: %+v", l)
	}
	if l, _ = s.List(context.Background(), Region, "", "", "", "USD"); l.Source != SourceBuiltIn || len(l.Options) < 30 {
		t.Errorf("built-in regions: %d", len(l.Options))
	}
	if _, err := s.List(context.Background(), "os_image", "", "", "", "USD"); !errors.Is(err, ErrUnknownField) {
		t.Errorf("unknown field: %v", err)
	}
}

// A nextLink to another host is refused: the token goes to Azure only.
func TestNextLinkStaysOnAzure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"value":[],"nextLink":"https://evil.example/steal"}`))
	}))
	defer srv.Close()
	if _, err := list[SKU](context.Background(), &ARM{BaseURL: srv.URL, HTTP: srv.Client()}, "tok", "/x"); err == nil ||
		!strings.Contains(err.Error(), "unexpected next page") {
		t.Errorf("%v", err)
	}
}

func TestPreflight(t *testing.T) {
	s, _ := service(t, nil)
	r := func(id string, typ ir.ResourceType, size string, p ir.Properties) ir.Resource {
		return ir.Resource{ID: id, Name: id, Type: typ, ProviderOverride: map[string]any{"size": size}, Properties: p}
	}
	d := &ir.Diagram{Metadata: ir.Metadata{Region: "canadacentral"}, Resources: []ir.Resource{
		r("login", ir.TypeVirtualMachine, "Standard_D2s_v5", ir.Properties{}),
		r("zoned", ir.TypeVirtualMachine, "Standard_D16s_v5", ir.Properties{AvailabilityZone: "3"}),
		r("gpu", ir.TypeVirtualMachine, "Standard_ND96asr_v4", ir.Properties{}),
		r("typo", ir.TypeVirtualMachine, "Standard_D2s_v9", ir.Properties{}),
		r("hpc", ir.TypeScaleSet, "Standard_HB120rs_v3", ir.Properties{Instances: 2}),
		r("burst", ir.TypeScaleSet, "Standard_D16s_v5", ir.Properties{Instances: 3, Spot: true}),
		r("empty", ir.TypeScaleSet, "Standard_HB120rs_v3", ir.Properties{Instances: 0}),
	}}
	fs, err := s.Preflight(context.Background(), d, "c")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range fs {
		kind := "warning"
		if f.Error {
			kind = "error"
		}
		got = append(got, kind+" "+f.Resource+": "+f.Message)
	}
	want := []string{
		"error zoned: zoned: Standard_D16s_v5 isn't available in zone 3 of canadacentral (zones: 1, 2)",
		"error gpu: gpu: Standard_ND96asr_v4 is not available to this subscription here (canadacentral)",
		"error typo: typo: Standard_D2s_v9 isn't offered in canadacentral",
		// login 2 + zoned 16 + hpc 240 regular vCPUs; 10 of 20 free.
		"warning login: login, zoned, hpc need 258 vCPUs of “Total Regional vCPUs” quota in canadacentral; 10 of 20 are free. " +
			"VMs already deployed from this diagram count as in use, so an update may still fit. Otherwise request more quota (Azure portal › Quotas).",
		"warning hpc: hpc need 240 vCPUs of “Standard HBrsv3 Family vCPUs” quota in canadacentral; 0 of 0 are free. " +
			"VMs already deployed from this diagram count as in use, so an update may still fit. Otherwise request more quota (Azure portal › Quotas).",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s", strings.Join(got, "\n"))
	}
	// Spot (48 of 64) and the DSv5 family (18 of 100) fit.
	s, _ = service(t, auth.ErrNoToken)
	if _, err := s.Preflight(context.Background(), d, "mi"); !errors.Is(err, auth.ErrNoToken) {
		t.Errorf("no token: %v", err)
	}
}

// Every field the schema marks live has a list here.
func TestSchemaLiveFieldsAreServed(t *testing.T) {
	s := &Service{}
	n := 0
	for _, ti := range ir.EditorSchema().Types {
		for _, f := range ti.Fields {
			if f.Live == "" {
				continue
			}
			n++
			if l, err := s.List(context.Background(), f.Live, "canadacentral", "", "", "USD"); err != nil || len(l.Options) == 0 {
				t.Errorf("%s %s: %v", ti.Type, f.Path, err)
			}
		}
	}
	if n < 5 {
		t.Errorf("only %d live fields", n)
	}
}

func TestPreflightImages(t *testing.T) {
	s, _ := service(t, nil)
	img := "/subscriptions/" + sub + "/resourceGroups/rg/providers/Microsoft.Compute/"
	vm := func(id string, p ir.Properties) ir.Resource {
		p.OS = "ubuntu-22.04"
		return ir.Resource{ID: id, Name: id, Type: ir.TypeVirtualMachine, ProviderOverride: map[string]any{"size": "Standard_D2s_v5"}, Properties: p}
	}
	d := &ir.Diagram{Metadata: ir.Metadata{Region: "canadacentral", Target: &ir.Target{Scope: sub}}, Resources: []ir.Resource{
		vm("managed-elsewhere", ir.Properties{ImageID: img + "images/golden"}),
		vm("not-replicated", ir.Properties{ImageID: img + "galleries/gal/images/node/versions/1.0.0"}),
		vm("replicated", ir.Properties{ImageID: img + "galleries/gal/images/node/versions/2.0.0"}),
		vm("missing", ir.Properties{ImageID: img + "galleries/gal/images/gone"}),
		vm("cc-terms", ir.Properties{ImageURN: "azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2:latest", ImagePlan: true}),
		vm("cc-accept", ir.Properties{ImageURN: "azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2:latest", ImagePlan: true, ImageAcceptTerms: true}),
		vm("cc-old", ir.Properties{ImageURN: "azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2:7.0.0"}),
		vm("no-such", ir.Properties{ImageURN: "nobody:nothing:none:latest"}),
	}}
	fs, err := s.Preflight(context.Background(), d, "c")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range fs {
		if !f.Quota {
			got[f.Resource] = fmt.Sprint(f.Error) + " " + f.Message
		}
	}
	want := map[string]string{
		"managed-elsewhere": "true managed-elsewhere: the managed image is in canadaeast",
		"not-replicated":    "true not-replicated: image version 1.0.0 isn't replicated to canadacentral",
		"missing":           "true missing: the image doesn't exist",
		"cc-terms":          "true cc-terms: the image's terms aren't accepted",
		"cc-old":            "true cc-old: version 7.0.0 of azurecyclecloud:azure-cyclecloud:cyclecloud8-gen2 isn't offered",
		"no-such":           "true no-such: Marketplace image nobody:nothing:none:latest isn't offered in canadacentral",
	}
	for id, w := range want {
		if !strings.HasPrefix(got[id], w) {
			t.Errorf("%s: %q, want %q…", id, got[id], w)
		}
	}
	for _, id := range []string{"replicated", "cc-accept"} {
		if got[id] != "" {
			t.Errorf("%s: unexpected %q", id, got[id])
		}
	}
}
