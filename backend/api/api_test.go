package api_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/auth"
	azauth "github.com/c-demone/rubix/backend/auth/azure"
	"github.com/c-demone/rubix/backend/auth/keystore"
	_ "github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/review"
)

const token = "test-token-0123456789"

func server(t *testing.T) (*httptest.Server, *keystore.Memory) {
	t.Helper()
	ks := &keystore.Memory{}
	mgr, err := auth.NewManager(t.TempDir(), ks, nil, azauth.Methods()...)
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "terraform")
	_ = os.WriteFile(bin, []byte("#!/bin/sh\necho '{\"type\":\"change_summary\",\"changes\":{\"add\":1,\"operation\":\"plan\"}}'\n"), 0o755)
	h, err := api.New(api.Config{Token: token, Version: "t", Auth: mgr,
		Deploy: &deploy.Service{Auth: mgr, TF: deploy.Terraform{Bin: bin}, WorkRoot: t.TempDir()}, Origins: []string{"http://localhost:5173"}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts, ks
}

func do(t *testing.T, method, url string, body any, tok string) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

func TestTokenRequired(t *testing.T) {
	ts, _ := server(t)
	if r, _ := do(t, "GET", ts.URL+"/status", nil, ""); r.StatusCode != 401 {
		t.Fatalf("no token: %d", r.StatusCode)
	}
	if r, _ := do(t, "GET", ts.URL+"/status", nil, "wrong-token-000000000"); r.StatusCode != 401 {
		t.Fatalf("bad token: %d", r.StatusCode)
	}
	if r, _ := do(t, "GET", ts.URL+"/status", nil, token); r.StatusCode != 200 {
		t.Fatalf("good token: %d", r.StatusCode)
	}
}

func TestShortTokenRefused(t *testing.T) {
	if _, err := api.New(api.Config{Token: "short"}); err == nil {
		t.Fatal("weak token accepted")
	}
}

func TestCORSOnlyAllowedOrigins(t *testing.T) {
	ts, _ := server(t)
	for origin, want := range map[string]int{"http://localhost:5173": 200, "https://evil.example": 403} {
		req, _ := http.NewRequest("GET", ts.URL+"/status", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Origin", origin)
		resp, _ := http.DefaultClient.Do(req)
		if resp.StatusCode != want {
			t.Errorf("origin %s: %d, want %d", origin, resp.StatusCode, want)
		}
	}
}

// The app calls every method the API routes use, and a browser asks first.
func TestCORSPreflightAllowsEveryMethodTheAPIUses(t *testing.T) {
	ts, _ := server(t)
	req, _ := http.NewRequest("OPTIONS", ts.URL+"/agent/app/open", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "PUT")
	resp, _ := http.DefaultClient.Do(req)
	allowed := resp.Header.Get("Access-Control-Allow-Methods")
	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		if !strings.Contains(allowed, m) {
			t.Errorf("preflight doesn't allow %s: %q", m, allowed)
		}
	}
}

func TestConnectionResponsesNeverContainSecrets(t *testing.T) {
	ts, ks := server(t)
	resp, body := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: "p", Provider: ir.ProviderAzure, Method: "sp-secret",
		Tenant: "t", Scope: "s", Params: map[string]string{"client_id": "cid", "client_secret": "hunter2-hunter2"}}, token)
	if resp.StatusCode != 201 {
		t.Fatalf("%d %s", resp.StatusCode, body)
	}
	_, list := do(t, "GET", ts.URL+"/connections", nil, token)
	for _, b := range [][]byte{body, list} {
		if strings.Contains(string(b), "hunter2") {
			t.Fatalf("secret leaked in response: %s", b)
		}
	}
	var c auth.Connection
	_ = json.Unmarshal(body, &c)
	if v, _ := ks.Get(c.ID, "client_secret"); v != "hunter2-hunter2" {
		t.Fatal("secret not in keychain")
	}
}

func TestMethodsEndpointListsAllAzureOptions(t *testing.T) {
	ts, _ := server(t)
	_, b := do(t, "GET", ts.URL+"/auth/methods?provider=azure", nil, token)
	var ms []auth.MethodInfo
	_ = json.Unmarshal(b, &ms)
	if len(ms) != 5 || ms[0].Name != "interactive" {
		t.Fatalf("%+v", ms)
	}
}

func TestHandoffEndpoint(t *testing.T) {
	ts, _ := server(t)
	hub := "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-hub/providers/Microsoft.Network/virtualNetworks/vnet-hub"
	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{
			{ID: "rg", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-x"},
			{ID: "v", Type: ir.TypeVPC, Provider: ir.ProviderAzure, Name: "vnet-x", ContainerID: "rg", Properties: ir.Properties{CIDRBlock: "10.20.0.0/16"}},
			{ID: "hub", Type: ir.TypeExistingVNet, Provider: ir.ProviderAzure, Name: "hub", Properties: ir.Properties{CIDRBlock: "10.0.0.0/16", ExistingID: hub}},
		},
		Edges: []ir.Edge{{ID: "p", Source: "v", Target: "hub", Relationship: ir.RelPeeredWith}}}
	resp, b := do(t, "POST", ts.URL+"/handoff", d, token)
	var got struct {
		Handoffs []struct{ Hub, Spoke, Markdown string }
	}
	if resp.StatusCode != 200 || json.Unmarshal(b, &got) != nil || len(got.Handoffs) != 1 || got.Handoffs[0].Hub != "hub" ||
		!strings.Contains(got.Handoffs[0].Markdown, "rg-hub") {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	d.Edges = nil
	if resp, b := do(t, "POST", ts.URL+"/handoff", d, token); resp.StatusCode != 200 || string(b) != "{\"handoffs\":[]}\n" {
		t.Fatalf("none: %d %q", resp.StatusCode, b)
	}
}

// Without a connection or price list, options come from Rubix's own lists.
func TestOptionsEndpoint(t *testing.T) {
	ts, _ := server(t)
	resp, b := do(t, "GET", ts.URL+"/options/vm_size?region=canadacentral", nil, token)
	var l struct {
		Source  string
		Options []struct{ Value string }
	}
	if resp.StatusCode != 200 || json.Unmarshal(b, &l) != nil || l.Source != "built-in" || len(l.Options) < 10 {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	if resp, _ := do(t, "GET", ts.URL+"/options/os_image", nil, token); resp.StatusCode != 404 {
		t.Errorf("unknown field: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "GET", ts.URL+"/options/region", nil, ""); resp.StatusCode != 401 {
		t.Errorf("no token: %d", resp.StatusCode)
	}
}

// Without a connection preflight answers nothing, and says why.
func TestPreflightEndpoint(t *testing.T) {
	ts, _ := server(t)
	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"}}
	resp, b := do(t, "POST", ts.URL+"/preflight", d, token)
	if resp.StatusCode != 200 || string(b) != "{\"findings\":[],\"skipped\":\"no connection\"}\n" {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
}

func TestCompileEndpoint(t *testing.T) {
	ts, _ := server(t)
	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{{ID: "rg", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-x", Region: "canadacentral"}}}
	resp, b := do(t, "POST", ts.URL+"/compile", d, token)
	if resp.StatusCode != 200 || !strings.Contains(string(b), "azurerm_resource_group") {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	d.Metadata.Provider = ir.ProviderAWS
	if resp, _ := do(t, "POST", ts.URL+"/compile", d, token); resp.StatusCode != 501 {
		t.Fatalf("aws compile: %d", resp.StatusCode)
	}
}

func TestRunStreamsEventsOverSSE(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell-script fake terraform; on Windows the pipeline is covered by deploy/faketf")
	}
	ts, _ := server(t)
	_, cb := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: "p", Provider: ir.ProviderAzure, Method: "sp-secret",
		Tenant: "t", Scope: "s", Params: map[string]string{"client_id": "cid", "client_secret": "hunter2-hunter2"}}, token)
	var c auth.Connection
	_ = json.Unmarshal(cb, &c)
	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral",
		Target: &ir.Target{Tenant: "t", Scope: "s"}},
		Resources: []ir.Resource{{ID: "rg", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-x", Region: "canadacentral"}}}
	resp, rb := do(t, "POST", ts.URL+"/runs", map[string]any{"diagram": d, "connection": c.ID, "action": "plan"}, token)
	if resp.StatusCode != 202 {
		t.Fatalf("%d %s", resp.StatusCode, rb)
	}
	var run struct{ ID string }
	_ = json.Unmarshal(rb, &run)

	req, _ := http.NewRequest("GET", ts.URL+"/runs/"+run.ID+"/events?token="+token, nil)
	sse, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer sse.Body.Close()
	var kinds []string
	sc := bufio.NewScanner(sse.Body)
	for sc.Scan() {
		if k, ok := strings.CutPrefix(sc.Text(), "event: "); ok {
			kinds = append(kinds, k)
		}
	}
	joined := strings.Join(kinds, ",")
	if !strings.Contains(joined, "step") || !strings.Contains(joined, "summary") || kinds[len(kinds)-1] != "end" {
		t.Fatalf("event kinds: %s", joined)
	}

	// Reconnect with Last-Event-ID: nothing before that id is replayed.
	req2, _ := http.NewRequest("GET", ts.URL+"/runs/"+run.ID+"/events?token="+token+"&after=1000", nil)
	r2, _ := http.DefaultClient.Do(req2)
	b2, _ := io.ReadAll(r2.Body)
	if len(b2) != 0 {
		t.Fatalf("replayed old events: %s", b2)
	}
}

// The editor won't start a run while Review has errors, and neither does rubixd.
func TestRunStoppedByReviewErrors(t *testing.T) {
	ts, _ := server(t)
	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral",
		RequiredTags: []ir.RequiredTag{{Name: "Owner"}}, Target: &ir.Target{Tenant: "t", Scope: "s"}},
		Resources: []ir.Resource{{ID: "rg", Type: ir.TypeResourceGroup, Provider: ir.ProviderAzure, Name: "rg-x", Region: "canadacentral"}}}
	for _, action := range []string{"plan", "apply"} {
		resp, b := do(t, "POST", ts.URL+"/runs", map[string]any{"diagram": d, "connection": "none", "action": action}, token)
		if resp.StatusCode != 422 || !strings.Contains(string(b), "Owner") {
			t.Errorf("%s: %d %s", action, resp.StatusCode, b)
		}
	}
	// Destroy isn't held up by a rule: it gets as far as looking for the connection.
	if resp, b := do(t, "POST", ts.URL+"/runs", map[string]any{"diagram": d, "connection": "none", "action": "destroy"}, token); resp.StatusCode == 422 {
		t.Errorf("destroy was stopped: %s", b)
	}
}

// The person deploying can accept SSH open to the internet: for the machine
// they were asked about, not in production, and not past any other error.
func TestRunWithAcceptedRisk(t *testing.T) {
	ts, _ := server(t)
	raw, err := os.ReadFile("../../examples/training/lesson-04-exercise.rbx")
	if err != nil {
		t.Fatal(err)
	}
	var d ir.Diagram
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	d.Metadata.Target = &ir.Target{Tenant: "t", Scope: "s"}
	var rep review.Report
	_, b := do(t, "POST", ts.URL+"/review", d, token)
	if err := json.Unmarshal(b, &rep); err != nil || rep.Counts["error"] != 1 || !rep.Findings[0].Acceptable {
		t.Fatalf("want one error, acceptable: %s", b)
	}
	key := rep.Findings[0].Key()

	conn := func(name string, production bool) string {
		_, b := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: name, Provider: ir.ProviderAzure, Method: "sp-secret",
			Tenant: "t", Scope: "s", Production: production, Params: map[string]string{"client_id": "cid", "client_secret": "hunter2-hunter2"}}, token)
		var c auth.Connection
		_ = json.Unmarshal(b, &c)
		if c.ID == "" {
			t.Fatalf("connection: %s", b)
		}
		return c.ID
	}
	dev, prod := conn("dev", false), conn("prod", true)
	inProduction, tagged := d, d
	inProduction.Metadata.Environment = ir.EnvProduction
	tagged.Metadata.RequiredTags = []ir.RequiredTag{{Name: "Owner"}}

	for _, c := range []struct {
		name   string
		d      ir.Diagram
		conn   string
		accept []string
		want   int
	}{
		{"not accepted", d, dev, nil, 422},
		{"another machine", d, dev, []string{"net.ssh-from-internet:other"}, 422},
		{"accepted", d, dev, []string{key}, 202},
		{"production diagram", inProduction, dev, []string{key}, 422},
		{"production connection", d, prod, []string{key}, 422},
		{"another error too", tagged, dev, []string{key, "tags.required:rg"}, 422},
	} {
		resp, b := do(t, "POST", ts.URL+"/runs", map[string]any{"diagram": c.d, "connection": c.conn, "action": "plan", "accept": c.accept}, token)
		if resp.StatusCode != c.want {
			t.Errorf("%s: %d %s", c.name, resp.StatusCode, b)
		}
	}
}

func TestUnknownRun(t *testing.T) {
	ts, _ := server(t)
	if r, _ := do(t, "GET", ts.URL+"/runs/nope/events", nil, token); r.StatusCode != 404 {
		t.Fatal(r.StatusCode)
	}
}

func TestTestConnection(t *testing.T) {
	ts, _ := server(t)
	_, cb := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: "p", Provider: ir.ProviderAzure, Method: "sp-secret",
		Tenant: "t", Scope: "s", Params: map[string]string{"client_id": "a", "client_secret": "never-echo-me"}}, token)
	var c auth.Connection
	_ = json.Unmarshal(cb, &c)

	resp, b := do(t, "POST", ts.URL+"/connections/"+c.ID+"/test", nil, token)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d: %s", resp.StatusCode, b)
	}
	var res auth.CheckResult
	_ = json.Unmarshal(b, &res)
	if res.Status != auth.StatusReady || res.Identity == nil || res.Identity.Scope != "s" {
		t.Fatalf("got %s", b)
	}
	if strings.Contains(string(b), "never-echo-me") {
		t.Fatal("secret in response")
	}
	if resp, _ := do(t, "POST", ts.URL+"/connections/0123abcd/test", nil, token); resp.StatusCode != 404 {
		t.Fatalf("unknown connection: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "POST", ts.URL+"/connections/"+c.ID+"/test", nil, ""); resp.StatusCode != 401 {
		t.Fatalf("no token: %d", resp.StatusCode)
	}
}

func TestSchemaAndValidate(t *testing.T) {
	ts, _ := server(t)
	resp, b := do(t, "GET", ts.URL+"/schema", nil, token)
	var sc ir.Schema
	if resp.StatusCode != 200 || json.Unmarshal(b, &sc) != nil || len(sc.Types) == 0 || len(sc.Relationships) == 0 {
		t.Fatalf("schema: %d %.200s", resp.StatusCode, b)
	}

	d := ir.Diagram{Version: ir.Version, Metadata: ir.Metadata{ID: "d", Name: "d", Provider: ir.ProviderAzure, Region: "canadacentral"},
		Resources: []ir.Resource{{ID: "snet", Type: ir.TypeSubnet, Name: "snet", Provider: ir.ProviderAzure, Properties: ir.Properties{CIDRBlock: "10.0.0.0/30"}}}}
	resp, b = do(t, "POST", ts.URL+"/validate", d, token)
	var out struct{ Issues []ir.Issue }
	_ = json.Unmarshal(b, &out)
	if resp.StatusCode != 200 || len(out.Issues) != 1 || out.Issues[0].Field != "properties.cidr_block" || out.Issues[0].Resource != "snet" {
		t.Fatalf("validate: %d %s", resp.StatusCode, b)
	}

	d.Resources[0].Properties.CIDRBlock = "10.0.0.0/24"
	_, b = do(t, "POST", ts.URL+"/validate", d, token)
	if string(bytes.TrimSpace(b)) != `{"issues":[]}` {
		t.Fatalf("valid diagram: %s", b)
	}
	// A dependency loop is reported on every resource in it.
	d.Resources = append(d.Resources, ir.Resource{ID: "vnet", Type: ir.TypeVPC, Name: "vnet", Provider: ir.ProviderAzure, ResourceGroup: "rg", Properties: ir.Properties{CIDRBlock: "10.0.0.0/16"}},
		ir.Resource{ID: "rg", Type: ir.TypeResourceGroup, Name: "rg", Provider: ir.ProviderAzure})
	d.Resources[0].ContainerID = "vnet"
	d.Edges = []ir.Edge{{ID: "e1", Source: "vnet", Target: "vnet", Relationship: ir.RelBelongsTo}}
	_, b = do(t, "POST", ts.URL+"/validate", d, token)
	out.Issues = nil
	_ = json.Unmarshal(b, &out)
	if len(out.Issues) != 1 || out.Issues[0].Resource != "vnet" || !strings.Contains(out.Issues[0].Message, "vnet belongs to vnet") {
		t.Fatalf("loop: %s", b)
	}
	// POST /review: the same issues as findings, with counts.
	_, b = do(t, "POST", ts.URL+"/review", d, token)
	var rep struct {
		Issues   []ir.Issue
		Findings []struct{ Rule, Severity, Resource, Source string }
		Counts   map[string]int
	}
	_ = json.Unmarshal(b, &rep)
	if len(rep.Findings) != 1 || rep.Findings[0].Rule != "graph.loop" || rep.Findings[0].Severity != "error" ||
		rep.Findings[0].Source != "Rubix" || rep.Counts["error"] != 1 || len(rep.Issues) != 1 {
		t.Fatalf("review: %s", b)
	}
	if resp, _ := do(t, "POST", ts.URL+"/review", nil, ""); resp.StatusCode != 401 {
		t.Fatalf("review without token: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "POST", ts.URL+"/validate", nil, ""); resp.StatusCode != 401 {
		t.Fatalf("no token: %d", resp.StatusCode)
	}
}

func TestCostEndpoint(t *testing.T) {
	// A price server that knows one VM size; rubixd must never reach Azure in tests.
	prices := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Items":[{"currencyCode":"CAD","unitPrice":0.0142,"armRegionName":"canadacentral","armSkuName":"Standard_B1s","skuName":"B1s","productName":"Virtual Machines BS Series","meterName":"B1s","serviceName":"Virtual Machines","unitOfMeasure":"1 Hour","type":"Consumption"}]}`))
	}))
	defer prices.Close()
	pc := pricing.NewClient("")
	pc.BaseURL = prices.URL
	mgr, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, azauth.Methods()...)
	if err != nil {
		t.Fatal(err)
	}
	h, err := api.New(api.Config{Token: token, Prices: pc, Auth: mgr})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	d := ir.Diagram{Metadata: ir.Metadata{Region: "canadacentral", Provider: ir.ProviderAzure},
		Resources: []ir.Resource{{ID: "vm", Type: ir.TypeVirtualMachine, Name: "vm-1", Provider: ir.ProviderAzure}}}
	resp, b := do(t, "POST", ts.URL+"/cost?currency=CAD", d, token)
	var est pricing.Estimate
	_ = json.Unmarshal(b, &est)
	if resp.StatusCode != 200 || est.Currency != "CAD" || len(est.Lines) != 1 || est.Lines[0].Detail != "Standard_B1s · Linux" {
		t.Fatalf("cost: %d %s", resp.StatusCode, b)
	}
	if resp, _ := do(t, "POST", ts.URL+"/cost?currency=EUR", d, token); resp.StatusCode != 400 {
		t.Fatalf("EUR: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "POST", ts.URL+"/cost", d, ""); resp.StatusCode != 401 {
		t.Fatalf("no token: %d", resp.StatusCode)
	}
}

func TestSubscriptionsEndpoint(t *testing.T) {
	ts, _ := server(t)
	_, cb := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: "mi", Provider: ir.ProviderAzure, Method: "managed-identity",
		Tenant: "t", Scope: "s"}, token)
	var c auth.Connection
	_ = json.Unmarshal(cb, &c)
	resp, b := do(t, "GET", ts.URL+"/connections/"+c.ID+"/subscriptions", nil, token)
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"id":"s"`) || !strings.Contains(string(b), `"default":true`) {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	if resp, _ := do(t, "GET", ts.URL+"/connections/0123abcd/subscriptions", nil, token); resp.StatusCode != 404 {
		t.Fatalf("unknown connection: %d", resp.StatusCode)
	}
}

func TestMarkConnectionProduction(t *testing.T) {
	ts, _ := server(t)
	_, cb := do(t, "POST", ts.URL+"/connections", auth.NewConnection{Name: "mi", Provider: ir.ProviderAzure, Method: "managed-identity", Tenant: "t", Scope: "s"}, token)
	var c auth.Connection
	_ = json.Unmarshal(cb, &c)
	resp, b := do(t, "PATCH", ts.URL+"/connections/"+c.ID, map[string]bool{"production": true}, token)
	if resp.StatusCode != 200 || !strings.Contains(string(b), `"production":true`) {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	if _, list := do(t, "GET", ts.URL+"/connections", nil, token); !strings.Contains(string(list), `"production":true`) {
		t.Fatalf("not saved: %s", list)
	}
	if resp, _ := do(t, "PATCH", ts.URL+"/connections/"+c.ID, map[string]string{}, token); resp.StatusCode != 400 {
		t.Fatalf("empty patch: %d", resp.StatusCode)
	}
}

func TestDeployLogEndpoint(t *testing.T) {
	ts, _ := server(t)
	resp, b := do(t, "GET", ts.URL+"/deploy-log", nil, token)
	if resp.StatusCode != 200 || strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
}

func TestDeployedVersionsEndpoint(t *testing.T) {
	ts, _ := server(t)
	if resp, b := do(t, "GET", ts.URL+"/deployed/d1", nil, token); resp.StatusCode != 200 || strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("%d %s", resp.StatusCode, b)
	}
	if resp, _ := do(t, "GET", ts.URL+"/deployed/d1/x", nil, token); resp.StatusCode != 400 {
		t.Fatalf("bad number: %d", resp.StatusCode)
	}
	if resp, _ := do(t, "GET", ts.URL+"/deployed/d1/3", nil, token); resp.StatusCode != 404 {
		t.Fatalf("missing: %d", resp.StatusCode)
	}
}
