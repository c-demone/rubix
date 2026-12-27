package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/spend"
	"github.com/c-demone/rubix/backend/templates"
)

type oneToken struct{}

func (oneToken) Token(context.Context, string, auth.Resource) (auth.Connection, string, error) {
	return auth.Connection{ID: "c1", Scope: "sub-1"}, "t", nil
}

// A design that was never deployed must not be asked about: its resource
// group's name could be someone else's.
func TestSpendAsksOnlyAboutDeployedDesigns(t *testing.T) {
	asked := ""
	azure := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		w.WriteHeader(204)
	}))
	defer azure.Close()
	mgr, _ := auth.NewManager(t.TempDir(), &keystore.Memory{}, nil)
	h, err := api.New(api.Config{Token: token, Auth: mgr, Deploy: &deploy.Service{Auth: mgr, WorkRoot: t.TempDir(), VersionRoot: t.TempDir()},
		Spend: &spend.Service{Auth: oneToken{}, BaseURL: azure.URL}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	tp, _ := templates.Get("web-tier")
	d := tp.Diagram
	ask := func() string {
		_, b := do(t, "POST", ts.URL+"/spend", map[string]any{"diagram": d, "connection": "c1"}, token)
		var out spend.Report
		_ = json.Unmarshal(b, &out)
		return out.Status
	}
	if got := ask(); got != spend.StatusNotDeployed || asked != "" {
		t.Fatalf("never deployed: %s, asked %q", got, asked)
	}
	// Shared state: a colleague may have deployed it, to the diagram's target.
	d.Metadata.State = &ir.StateLocation{}
	d.Metadata.Target = &ir.Target{Scope: "sub-team"}
	if got := ask(); got != spend.StatusOK || !strings.HasPrefix(asked, "/subscriptions/sub-team/") {
		t.Fatalf("shared state: %s, asked %q", got, asked)
	}
}
