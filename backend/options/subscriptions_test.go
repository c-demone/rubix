package options

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

type connTokens struct {
	c   auth.Connection
	err error
}

func (f connTokens) Token(context.Context, string, auth.Resource) (auth.Connection, string, error) {
	return f.c, "tok", f.err
}

func TestSubscriptionsFilteredAndSorted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/subscriptions" || r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("request %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"value":[
		  {"subscriptionId":"s3","displayName":"zeta","state":"Enabled","tenantId":"T1"},
		  {"subscriptionId":"s1","displayName":"Alpha","state":"Enabled","tenantId":"t1"},
		  {"subscriptionId":"s2","displayName":"beta","state":"Disabled","tenantId":"t1"},
		  {"subscriptionId":"s4","displayName":"other tenant","state":"Enabled","tenantId":"t2"}]}`))
	}))
	defer srv.Close()
	s := &Service{Auth: connTokens{c: auth.Connection{ID: "c", Tenant: "t1", Scope: "s3"}}, ARM: &ARM{BaseURL: srv.URL, HTTP: srv.Client()}}
	got, err := s.Subscriptions(context.Background(), "c")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, x := range got.Subscriptions {
		n := x.Name
		if x.Default {
			n += "*"
		}
		names = append(names, n)
	}
	if got.Source != SourceAzure || strings.Join(names, ",") != "Alpha,zeta*" {
		t.Errorf("%s: %v", got.Source, names)
	}
}

func TestSubscriptionsWithoutLookups(t *testing.T) {
	c := auth.Connection{ID: "c", Tenant: "t1", Scope: "s1"}
	s := &Service{Auth: connTokens{c: c, err: auth.ErrNoToken}}
	got, _ := s.Subscriptions(context.Background(), "c")
	if got.Source != SourceConnection || len(got.Subscriptions) != 1 || !got.Subscriptions[0].Default || got.Note == "" {
		t.Errorf("%+v", got)
	}
	// Demo mode: the demo connection's own and two more.
	c.Method = "demo"
	s = &Service{Auth: connTokens{c: c, err: auth.ErrNoToken}, Demo: true}
	got, _ = s.Subscriptions(context.Background(), "c")
	if got.Source != "demo" || len(got.Subscriptions) != 3 || !got.Subscriptions[0].Default {
		t.Errorf("%+v", got)
	}
}

func TestLookupsUseTheDiagramsSubscription(t *testing.T) {
	c := auth.Connection{Tenant: "t1", Scope: "default"}
	d := func(tg *ir.Target) *ir.Diagram { return &ir.Diagram{Metadata: ir.Metadata{Target: tg}} }
	for _, tc := range []struct {
		d    *ir.Diagram
		want string
	}{
		{d(nil), "default"},
		{d(&ir.Target{Tenant: "T1", Scope: "mine"}), "mine"},
		{d(&ir.Target{Scope: "mine"}), "mine"},
		{d(&ir.Target{Tenant: "t2", Scope: "theirs"}), "default"}, // another tenant: not this connection's to ask about
	} {
		if got := subscriptionFor(tc.d, c); got != tc.want {
			t.Errorf("%+v: %s", tc.d.Metadata.Target, got)
		}
	}
}
