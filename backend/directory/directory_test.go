package directory

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/auth"
)

type fakeTokens struct {
	method string
	err    error
	calls  atomic.Int32
	res    auth.Resource
}

func (f *fakeTokens) Token(_ context.Context, id string, res auth.Resource) (auth.Connection, string, error) {
	f.calls.Add(1)
	f.res = res
	c := auth.Connection{ID: id, Method: f.method}
	if f.err != nil {
		return c, "", f.err
	}
	return c, "tok-graph", nil
}

// fakeGraph answers like Microsoft Graph. forbid lists collection paths that
// answer 403 (an account without that read permission).
func fakeGraph(t *testing.T, forbid ...string) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery)
		mu.Unlock()
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer tok-graph" || r.Header.Get("ConsistencyLevel") != "eventual" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		for _, f := range forbid {
			if r.URL.Path == f {
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":{"code":"Authorization_RequestDenied","message":"Insufficient privileges"}}`))
				return
			}
		}
		search := r.URL.Query().Get("$search")
		switch r.URL.Path {
		case "/v1.0/groups":
			if !strings.Contains(search, `"displayName:hpc"`) {
				t.Errorf("group search: %s", search)
			}
			_, _ = w.Write([]byte(`{"value":[{"id":"AAAAAAAA-0000-0000-0000-000000000002","displayName":"HPC users","mail":"hpc-users@contoso.com"},
				{"id":"aaaaaaaa-0000-0000-0000-000000000001","displayName":"HPC admins","description":"Admins of the cluster"}]}`))
		case "/v1.0/servicePrincipals":
			_, _ = w.Write([]byte(`{"value":[{"id":"bbbbbbbb-0000-0000-0000-000000000001","displayName":"hpc-exporter","appId":"app-1"},
				{"id":"bbbbbbbb-0000-0000-0000-000000000002","displayName":"hpc-mi","servicePrincipalType":"ManagedIdentity"}]}`))
		case "/v1.0/users":
			if !strings.Contains(search, `"userPrincipalName:hpc"`) {
				t.Errorf("user search: %s", search)
			}
			_, _ = w.Write([]byte(`{"value":[{"id":"cccccccc-0000-0000-0000-000000000001","displayName":"Hpc Operator","userPrincipalName":"hpc.op@contoso.com"}]}`))
		case "/v1.0/directoryObjects/cccccccc-0000-0000-0000-000000000001":
			_, _ = w.Write([]byte(`{"@odata.type":"#microsoft.graph.user","id":"cccccccc-0000-0000-0000-000000000001","displayName":"Hpc Operator","userPrincipalName":"hpc.op@contoso.com"}`))
		case "/v1.0/directoryObjects/dddddddd-0000-0000-0000-000000000001":
			_, _ = w.Write([]byte(`{"@odata.type":"#microsoft.graph.device","id":"dddddddd-0000-0000-0000-000000000001","displayName":"laptop"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func svc(srv *httptest.Server, tok *fakeTokens) *Service {
	return &Service{Auth: tok, Graph: &Graph{BaseURL: srv.URL, HTTP: srv.Client()}}
}

func names(r Result) string {
	var out []string
	for _, p := range r.Principals {
		out = append(out, p.Kind+":"+p.Name+"|"+p.Detail)
	}
	return strings.Join(out, ", ")
}

// Groups first, then apps, then people; each kind by name. IDs lower-cased.
func TestSearch(t *testing.T) {
	srv, _ := fakeGraph(t)
	tok := &fakeTokens{method: "interactive"}
	r := svc(srv, tok).Search(context.Background(), "c1", "  hpc ")
	want := "group:HPC admins|Admins of the cluster, group:HPC users|hpc-users@contoso.com, " +
		"service_principal:hpc-exporter|App ID app-1, service_principal:hpc-mi|Managed identity, user:Hpc Operator|hpc.op@contoso.com"
	if r.Source != SourceEntra || r.Note != "" || names(r) != want {
		t.Fatalf("%+v\n%s", r, names(r))
	}
	if r.Principals[1].ID != "aaaaaaaa-0000-0000-0000-000000000002" {
		t.Errorf("id: %s", r.Principals[1].ID)
	}
	if tok.res != auth.ResourceGraph {
		t.Errorf("token for %q", tok.res)
	}
}

// Pasting an object ID finds that one object, whatever its kind.
func TestSearchByID(t *testing.T) {
	srv, seen := fakeGraph(t)
	s := svc(srv, &fakeTokens{method: "interactive"})
	r := s.Search(context.Background(), "c1", "CCCCCCCC-0000-0000-0000-000000000001")
	if names(r) != "user:Hpc Operator|hpc.op@contoso.com" {
		t.Fatalf("%+v", r)
	}
	if len(*seen) != 1 {
		t.Errorf("one lookup, not a search: %v", *seen)
	}
	for _, id := range []string{"dddddddd-0000-0000-0000-000000000001", "eeeeeeee-0000-0000-0000-000000000001"} {
		if r := s.Search(context.Background(), "c1", id); len(r.Principals) != 0 || r.Note != "" || r.Source != SourceEntra {
			t.Errorf("%s: %+v", id, r)
		}
	}
}

// A kind the account can't read is left out with a note; none readable is a note only.
func TestSearchPartialAccess(t *testing.T) {
	srv, _ := fakeGraph(t, "/v1.0/servicePrincipals")
	r := svc(srv, &fakeTokens{method: "interactive"}).Search(context.Background(), "c1", "hpc")
	if r.Source != SourceEntra || strings.Contains(names(r), "service_principal") || !strings.Contains(r.Note, "can't list apps") {
		t.Fatalf("%+v", r)
	}
	srv, _ = fakeGraph(t, "/v1.0/servicePrincipals", "/v1.0/groups", "/v1.0/users")
	r = svc(srv, &fakeTokens{method: "interactive"}).Search(context.Background(), "c1", "hpc")
	if r.Source != SourceNone || len(r.Principals) != 0 || r.Note != noteNoAccess {
		t.Fatalf("%+v", r)
	}
}

// Problems are notes, never errors, so the picker's typed fields still work.
func TestSearchNotes(t *testing.T) {
	srv, seen := fakeGraph(t)
	cases := []struct {
		name, conn, q string
		tok           *fakeTokens
		note          string
	}{
		{"no connection", "", "hpc", &fakeTokens{}, noteNoConnection},
		{"too short", "c1", "h", &fakeTokens{}, ""},
		{"method has no token", "c1", "hpc", &fakeTokens{err: auth.ErrNoToken}, noteNoToken},
		{"signed out", "c1", "hpc", &fakeTokens{err: auth.ErrSignInRequired}, noteSignIn},
		{"other", "c1", "hpc", &fakeTokens{err: errors.New("boom")}, "Couldn't sign in to Microsoft Graph: boom"},
	}
	for _, c := range cases {
		r := svc(srv, c.tok).Search(context.Background(), c.conn, c.q)
		if r.Source != SourceNone || r.Note != c.note || r.Principals == nil || len(r.Principals) != 0 {
			t.Errorf("%s: %+v", c.name, r)
		}
	}
	if len(*seen) != 0 {
		t.Errorf("Graph asked: %v", *seen)
	}
	// No Graph configured: as if the method had no token.
	r := (&Service{Auth: &fakeTokens{method: "interactive"}}).Search(context.Background(), "c1", "hpc")
	if r.Note != noteNoToken {
		t.Errorf("no graph: %+v", r)
	}
}

// Quotes can't break out of the $search term.
func TestSearchCleansQuery(t *testing.T) {
	if got := clean(` hp"c\` + "\n"); got != "hpc" {
		t.Errorf("%q", got)
	}
	if got := clean(strings.Repeat("é", 150)); len([]rune(got)) != 100 {
		t.Errorf("len %d", len([]rune(got)))
	}
}

// A token is reused for a few minutes, and dropped when Graph refuses it.
func TestTokenReuse(t *testing.T) {
	srv, _ := fakeGraph(t)
	tok := &fakeTokens{method: "interactive"}
	s := svc(srv, tok)
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.Search(context.Background(), "c1", "hpc")
	s.Search(context.Background(), "c1", " hpc")
	if tok.calls.Load() != 1 {
		t.Fatalf("token asked %d times", tok.calls.Load())
	}
	now = now.Add(tokenTTL + time.Second)
	s.Search(context.Background(), "c1", "hpc")
	if tok.calls.Load() != 2 {
		t.Fatalf("expired token reused")
	}
	// A refused token is forgotten.
	s.tokens["c1"] = token{conn: auth.Connection{ID: "c1"}, value: "stale", got: now}
	if r := s.Search(context.Background(), "c1", "hpc"); r.Note != noteSignIn {
		t.Fatalf("%+v", r)
	}
	if _, ok := s.tokens["c1"]; ok {
		t.Error("refused token kept")
	}
}

// Demo connections search the made-up directory, never Graph.
func TestDemo(t *testing.T) {
	srv, seen := fakeGraph(t)
	s := svc(srv, &fakeTokens{method: "demo", err: auth.ErrNoToken})
	s.Demo = DemoDirectory()
	r := s.Search(context.Background(), "demo", "hpc")
	if r.Source != SourceDemo || names(r) != "group:HPC admins|hpc-admins@rubix.local, group:HPC users|hpc-users@rubix.local" {
		t.Fatalf("%+v", r)
	}
	if r := s.Search(context.Background(), "demo", "doe"); names(r) != "user:Jane Doe|jane.doe@rubix.local" {
		t.Errorf("word match: %+v", r)
	}
	if r := s.Search(context.Background(), "demo", "sam.lee@"); names(r) != "user:Sam Lee|sam.lee@rubix.local" {
		t.Errorf("detail match: %+v", r)
	}
	if r := s.Search(context.Background(), "demo", "6F1C2A3E-0002-4A5B-9C8D-000000000003"); names(r) != "service_principal:id-backup|Managed identity" {
		t.Errorf("by id: %+v", r)
	}
	if len(*seen) != 0 {
		t.Errorf("Graph asked: %v", *seen)
	}
	// Outside demo mode a demo-named method gets no made-up directory.
	s.Demo = nil
	if r := s.Search(context.Background(), "demo", "hpc"); r.Source != SourceNone || r.Note != noteNoToken {
		t.Errorf("%+v", r)
	}
}

// Every demo entry has a well-formed ID and a kind the IR accepts.
func TestDemoDirectory(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range DemoDirectory() {
		if !guid.MatchString(p.ID) || seen[p.ID] || (p.Kind != User && p.Kind != Group && p.Kind != ServicePrincipal) {
			t.Errorf("%+v", p)
		}
		seen[p.ID] = true
	}
}
