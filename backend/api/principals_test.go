package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/auth"
	azauth "github.com/c-demone/rubix/backend/auth/azure"
	demoauth "github.com/c-demone/rubix/backend/auth/demo"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/directory"
)

// GET /principals searches the demo directory for the demo connection, and
// answers with a note, not an error, when it can't search.
func TestPrincipalsEndpoint(t *testing.T) {
	mgr, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil, append(azauth.Methods(), demoauth.Method{})...)
	if err != nil {
		t.Fatal(err)
	}
	demo, err := demoauth.EnsureConnection(mgr)
	if err != nil {
		t.Fatal(err)
	}
	h, err := api.New(api.Config{Token: token, Auth: mgr,
		Directory: &directory.Service{Auth: mgr, Demo: directory.DemoDirectory()}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	get := func(q url.Values, tok string) (int, directory.Result) {
		t.Helper()
		resp, b := do(t, "GET", ts.URL+"/principals?"+q.Encode(), nil, tok)
		var r directory.Result
		if resp.StatusCode == 200 && json.Unmarshal(b, &r) != nil {
			t.Fatalf("%s", b)
		}
		return resp.StatusCode, r
	}
	code, r := get(url.Values{"connection": {demo.ID}, "q": {"hpc"}}, token)
	if code != 200 || r.Source != directory.SourceDemo || len(r.Principals) != 2 || r.Principals[0].Name != "HPC admins" {
		t.Fatalf("%d %+v", code, r)
	}
	if code, r := get(url.Values{"q": {"hpc"}}, token); code != 200 || r.Source != directory.SourceNone || r.Note == "" || r.Principals == nil {
		t.Errorf("no connection: %d %+v", code, r)
	}
	if code, _ := get(url.Values{"connection": {demo.ID}, "q": {"hpc"}}, ""); code != 401 {
		t.Errorf("no token: %d", code)
	}
	// Without a directory service (as in tests and older builds) it still answers.
	ts2, _ := server(t)
	resp, b := do(t, "GET", ts2.URL+"/principals?connection=x&q=hpc", nil, token)
	if resp.StatusCode != 200 || json.Unmarshal(b, &r) != nil || r.Source != directory.SourceNone {
		t.Errorf("%d %s", resp.StatusCode, b)
	}
}
