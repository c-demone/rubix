package spend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

var now = time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)

type tokens struct {
	method string
	err    error
}

func (t tokens) Token(context.Context, string, auth.Resource) (auth.Connection, string, error) {
	return auth.Connection{ID: "c1", Method: t.method, Scope: "sub-own"}, "secret-token", t.err
}

func design() *ir.Diagram {
	return &ir.Diagram{Resources: []ir.Resource{
		{ID: "rg", Type: ir.TypeResourceGroup, Name: "rg-app"},
		{ID: "net", Type: ir.TypeVPC, Name: "vm", ContainerID: "rg"},
		{ID: "sub", Type: ir.TypeSubnet, Name: "snet", ContainerID: "net"},
		{ID: "web", Type: ir.TypeVirtualMachine, Name: "vm-web", ContainerID: "sub"},
		{ID: "web2", Type: ir.TypeVirtualMachine, Name: "vm-web-2", ContainerID: "sub"},
		{ID: "st", Type: ir.TypeObjectStorage, Name: "st-Assets", ContainerID: "rg"},
		{ID: "nfs", Type: ir.TypeFileShare, Name: "home", ContainerID: "rg"},
	}}
}

func TestMatchesChargesToBoxes(t *testing.T) {
	m := newMatcher(design())
	id := func(group, kind, name string) string {
		return "/subscriptions/x/resourceGroups/" + group + "/providers/" + kind + "/" + name
	}
	for in, want := range map[string]string{
		id("RG-APP", "Microsoft.Compute/virtualMachines", "VM-WEB"):                "web",
		id("rg-app", "microsoft.compute/disks", "vm-web_OsDisk_1_ab12"):            "web",
		id("rg-app", "microsoft.compute/disks", "vm-web-2_OsDisk_1_ab12"):          "web2",
		id("rg-app", "microsoft.network/publicIPAddresses", "vm-web-2-pip"):        "web2",
		id("rg-app", "microsoft.storage/storageAccounts", "stassets"):              "st",
		id("rg-app", "microsoft.storage/storageAccounts", "homesa"):                "nfs",
		id("rg-app", "microsoft.compute/virtualMachines", "vm-web-3"):              "", // not ours: a VM, not a part of one
		id("rg-app", "microsoft.compute/disks", "vm-other"):                        "", // vm is the network's name
		id("rg-other", "microsoft.compute/virtualMachines", "vm-web"):              "",
		id("rg-app", "microsoft.network/publicIPAddresses", "vm-website-pip"):      "",
		id("rg-app", "microsoft.compute/virtualMachines", "vm-web/extensions/ama"): "web",
		"": "",
	} {
		if got := m.match(parseARM(in)); got != want {
			t.Errorf("%s: got %q, want %q", in, got, want)
		}
	}
}

func on(date, name string, amount float64) charge {
	d, _ := time.Parse(dateLayout, date)
	return charge{date: d, resource: "/subscriptions/x/resourceGroups/rg-app/providers/Microsoft.Compute/virtualMachines/" + name, amount: amount}
}

func TestAddsUpMonthsDaysAndPace(t *testing.T) {
	var c []charge
	for d := 28; d <= 30; d++ {
		c = append(c, on(fmt.Sprintf("2026-11-%d", d), "vm-web", 5))
	}
	for d := 1; d <= 26; d++ {
		c = append(c, on(fmt.Sprintf("2026-12-%02d", d), "vm-web", 10))
	}
	c = append(c, on("2026-12-26", "node-1", 1))
	r := build(design(), []string{"rg-app"}, c, now)
	if r.ThisMonth != 261 || r.LastMonth != 15 || r.Through != "2026-12-26" {
		t.Fatalf("this %v last %v through %s", r.ThisMonth, r.LastMonth, r.Through)
	}
	// 261 so far, and five more days at 10.
	if r.Expected == nil || *r.Expected != 311 {
		t.Fatalf("expected: %v", r.Expected)
	}
	if len(r.Lines) != 1 || r.Lines[0] != (Line{Resource: "web", Name: "vm-web", ThisMonth: 260, LastMonth: 15}) {
		t.Fatalf("lines: %+v", r.Lines)
	}
	if len(r.Others) != 1 || r.Others[0].Name != "node-1" {
		t.Fatalf("others: %+v", r.Others)
	}
	if len(r.Daily) != 30 || r.Daily[0].Date != "2026-11-28" || r.Daily[29] != (Day{Date: "2026-12-27"}) {
		t.Fatalf("daily: %+v", r.Daily)
	}
}

func TestPaceStopsWhenTheDesignIsTakenDown(t *testing.T) {
	r := build(design(), nil, []charge{on("2026-12-10", "vm-web", 10), on("2026-12-11", "vm-web", 4)}, now)
	if r.Expected == nil || *r.Expected != 14 {
		t.Fatalf("expected: %v", *r.Expected)
	}
	// Nothing billed this month yet: no guess.
	if r = build(design(), nil, []charge{on("2026-11-30", "vm-web", 10)}, now); r.Expected != nil {
		t.Fatalf("expected should be unset, got %v", *r.Expected)
	}
}

func TestAsksAzure(t *testing.T) {
	calls := 0
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		b, _ := io.ReadAll(r.Body)
		var q struct {
			Type       string
			TimePeriod struct{ From, To string }
			Dataset    struct {
				Granularity string
				Filter      struct{ Dimensions struct{ Values []string } }
			}
		}
		_ = json.Unmarshal(b, &q)
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer secret-token" || r.URL.Path != "/subscriptions/sub-9/providers/Microsoft.CostManagement/query" ||
			q.Type != "ActualCost" || q.Dataset.Granularity != "Daily" || q.TimePeriod.From != "2026-11-01T00:00:00Z" || strings.Join(q.Dataset.Filter.Dimensions.Values, ",") != "rg-app" {
			t.Errorf("asked %s %s: %s", r.Method, r.URL, b)
		}
		row, next := `[1.5,20261225,"/subscriptions/x/resourcegroups/rg-app/providers/microsoft.compute/virtualmachines/vm-web","CAD"]`, `"`+srv.URL+`/subscriptions/sub-9/providers/Microsoft.CostManagement/query?$skiptoken=2"`
		if r.URL.Query().Get("$skiptoken") == "2" {
			next = "null"
		}
		fmt.Fprintf(w, `{"properties":{"nextLink":%s,"columns":[{"name":"PreTaxCost","type":"Number"},{"name":"UsageDate","type":"Number"},{"name":"ResourceId","type":"String"},{"name":"Currency","type":"String"}],"rows":[%s]}}`, next, row)
	}))
	defer srv.Close()
	at := now
	s := &Service{Auth: tokens{}, BaseURL: srv.URL, Now: func() time.Time { return at }}
	req := Request{Connection: "c1", Subscription: "sub-9", Diagram: design()}
	r := s.Report(context.Background(), req)
	if r.Status != StatusOK || r.ThisMonth != 3 || r.Currency != "CAD" || calls != 2 {
		t.Fatalf("%d calls: %+v", calls, r)
	}
	s.Report(context.Background(), req)
	at = at.Add(30 * time.Minute)
	s.Report(context.Background(), req)
	if calls != 2 {
		t.Fatalf("asked again within the hour (%d calls)", calls)
	}
	req.Refresh = true
	s.Report(context.Background(), req)
	if calls != 4 {
		t.Fatalf("refresh should ask again (%d calls)", calls)
	}
}

func TestFallsBackToEachGroup(t *testing.T) {
	d := design()
	d.Resources = append(d.Resources, ir.Resource{ID: "rg2", Type: ir.TypeResourceGroup, Name: "rg-data"})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/resourceGroups/rg-app/") {
			fmt.Fprint(w, `{"properties":{"columns":[{"name":"UsageDate"},{"name":"PreTaxCost"},{"name":"ResourceId"},{"name":"Currency"}],"rows":[[20261225,2,"","CAD"]]}}`)
			return
		}
		w.WriteHeader(403)
		fmt.Fprint(w, `{"error":{"code":"AuthorizationFailed","message":"no"}}`)
	}))
	defer srv.Close()
	r := (&Service{Auth: tokens{}, BaseURL: srv.URL, Now: func() time.Time { return now }}).Report(context.Background(), Request{Connection: "c1", Diagram: d})
	if r.Status != StatusOK || r.ThisMonth != 2 || !strings.Contains(r.Message, "rg-data") || strings.Contains(r.Message, "rg-app") {
		t.Fatalf("%+v", r)
	}
}

func TestSaysWhyThereAreNoCosts(t *testing.T) {
	status, header, body := 403, "", `{"error":{"message":"no"}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if header != "" {
			w.Header().Set("x-ms-ratelimit-microsoft.costmanagement-qpu-retry-after", header)
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	ask := func(tk tokens, d *ir.Diagram) Report {
		return (&Service{Auth: tk, BaseURL: srv.URL, Now: func() time.Time { return now }}).Report(context.Background(), Request{Connection: "c1", Diagram: d})
	}
	if r := ask(tokens{}, design()); r.Status != StatusUnavailable || !strings.Contains(r.Message, "Cost Management Reader") {
		t.Errorf("denied: %+v", r)
	}
	status, header = 429, "17"
	if r := ask(tokens{}, design()); !strings.Contains(r.Message, "17 seconds") {
		t.Errorf("throttled: %+v", r)
	}
	status, header, body = 200, "", `{"properties":{"nextLink":"https://evil.example/x","columns":[],"rows":[]}}`
	if r := ask(tokens{}, design()); r.Status != StatusUnavailable {
		t.Errorf("followed a link off Azure: %+v", r)
	}
	status, body = 204, ""
	if r := ask(tokens{}, design()); r.Status != StatusOK || r.ThisMonth != 0 {
		t.Errorf("nothing billed: %+v", r)
	}
	if r := ask(tokens{err: auth.ErrSignInRequired}, design()); !strings.Contains(r.Message, "Sign in") {
		t.Errorf("signed out: %+v", r)
	}
	if r := ask(tokens{}, nil); r.Status != StatusNotDeployed {
		t.Errorf("not deployed: %+v", r)
	}
}

func TestDemoFiguresAreMarked(t *testing.T) {
	r := (&Service{Auth: tokens{method: "demo"}, Demo: true, Now: func() time.Time { return now }}).Report(context.Background(), Request{Connection: "c1", Diagram: design()})
	if !r.Demo || r.ThisMonth <= 0 || len(r.Lines) != 4 || len(r.Others) != 0 {
		t.Fatalf("%+v", r)
	}
}
