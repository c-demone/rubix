package pricing

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// The price list throttles bursts (make price-check asks ~40 questions):
// 429s and 5xx are retried, honouring Retry-After; other errors aren't.
func TestThrottlingIsRetried(t *testing.T) {
	old := retryWait
	var waits []time.Duration
	retryWait = func(attempt int, ra string) time.Duration {
		w := old(attempt, ra)
		waits = append(waits, w)
		return time.Millisecond
	}
	defer func() { retryWait = old }()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(http.StatusTooManyRequests)
		case 2:
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(`{"Items":[{"retailPrice":1,"unitPrice":1}],"NextPageLink":""}`))
		}
	}))
	defer srv.Close()
	items, _, _, err := client(srv.URL, "").Query(context.Background(), "USD", "x")
	if err != nil || len(items) != 1 || calls.Load() != 3 {
		t.Fatalf("%v %d items, %d calls", err, len(items), calls.Load())
	}
	if len(waits) != 2 || waits[0] != 3*time.Second || waits[1] != 2*time.Second {
		t.Errorf("waits %v: want Retry-After 3s, then backoff 2s", waits)
	}
}

func TestGivesUpAndSaysWhy(t *testing.T) {
	old := retryWait
	retryWait = func(int, string) time.Duration { return time.Millisecond }
	defer func() { retryWait = old }()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	d := &ir.Diagram{Metadata: ir.Metadata{Region: "eastus"}, Resources: []ir.Resource{res("nat", ir.TypeNATGateway, "nat", ir.Properties{})}}
	est := Run(context.Background(), client(srv.URL, ""), d, "USD")
	if l := est.Lines[0]; !est.Offline || l.Note != "price list can't be reached (price list answered 429 Too Many Requests)" {
		t.Errorf("%+v", l)
	}
	if calls.Load() != 1+retries {
		t.Errorf("%d calls, want %d", calls.Load(), 1+retries)
	}

	// A 400 (a bad filter) is an answer, not a hiccup: asked once.
	calls.Store(0)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	})
	if _, _, _, err := client(srv.URL, "").Query(context.Background(), "USD", "y"); err == nil || calls.Load() != 1 ||
		!strings.Contains(err.Error(), "400") {
		t.Errorf("%v after %d calls", err, calls.Load())
	}
}
