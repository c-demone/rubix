package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A price list that has nothing: every line fails and the lookups are shown.
func TestNothingPricedShowsLookups(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Items":[],"NextPageLink":""}`))
	}))
	defer srv.Close()
	var out, errOut bytes.Buffer
	code := run(context.Background(), []string{"-url", srv.URL, "-currency", "USD"}, &out, &errOut)
	s := out.String()
	if code != 1 || !strings.Contains(s, "FAIL  vm-linux") || !strings.Contains(s, "(for afw-basic, afw-standard, afw-premium)") ||
		!strings.Contains(s, "contains(productName, 'Lustre')") || !strings.Contains(s, "may be wrong") {
		t.Errorf("exit %d\n%s%s", code, s, errOut.String())
	}
}

// No connection: exit 2 and say so.
func TestUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-url", url}, &out, &errOut); code != 2 || !strings.Contains(out.String(), "can't be reached") {
		t.Errorf("exit %d\n%s", code, out.String())
	}
}
