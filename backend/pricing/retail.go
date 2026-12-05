// Package pricing estimates what a diagram costs per month from Azure's
// public retail price list (https://prices.azure.com, no account needed).
//
// The prices are list prices: no discounts, reservations, savings plans or
// tax, and usage-based charges (data stored, data processed, operations) are
// listed but not added up. Answers are cached on disk for a week, so editing
// a diagram doesn't query Azure on every keystroke, and Rubix keeps
// estimating from the cache when it is offline.
package pricing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultURL is Azure's Retail Prices API.
const DefaultURL = "https://prices.azure.com/api/retail/prices"

// Item is one price from the API (the fields Rubix uses).
type Item struct {
	CurrencyCode  string  `json:"currencyCode"`
	UnitPrice     float64 `json:"unitPrice"`
	ArmRegionName string  `json:"armRegionName"`
	MeterName     string  `json:"meterName"`
	ProductName   string  `json:"productName"`
	SkuName       string  `json:"skuName"`
	ArmSkuName    string  `json:"armSkuName"`
	ServiceName   string  `json:"serviceName"`
	UnitOfMeasure string  `json:"unitOfMeasure"`
	Type          string  `json:"type"`
}

type page struct {
	Items        []Item `json:"Items"`
	NextPageLink string `json:"NextPageLink"`
}

// ErrOffline means the API couldn't be reached and nothing was cached.
var ErrOffline = errors.New("Azure's price list can't be reached and nothing is cached")

// Client queries the API and caches each answer.
type Client struct {
	BaseURL  string        // DefaultURL unless testing
	HTTP     *http.Client  // with a timeout
	CacheDir string        // where answers are kept; "" keeps them in memory only
	TTL      time.Duration // how long an answer is fresh (a week by default)
	// Disabled stops all network requests (RUBIX_NO_PRICE_LOOKUP): only the
	// cache is used. For machines that mustn't call out.
	Disabled bool

	mu  sync.Mutex
	mem map[string]cached
	now func() time.Time
}

type cached struct {
	Fetched time.Time `json:"fetched"`
	Items   []Item    `json:"items"`
}

// NewClient returns a client caching under dir.
func NewClient(dir string) *Client {
	return &Client{BaseURL: DefaultURL, HTTP: &http.Client{Timeout: 20 * time.Second}, CacheDir: dir, TTL: 7 * 24 * time.Hour}
}

// maxPages bounds one query; every query Rubix makes fits in one or two.
const maxPages = 5

// Query returns every price matching an OData filter, in a currency. A
// fresh cached answer is used as is; otherwise the API is asked, and if it
// can't be reached a stale cached answer is used (stale reports that).
func (c *Client) Query(ctx context.Context, currency, filter string) (items []Item, asOf time.Time, stale bool, err error) {
	return c.QueryPages(ctx, currency, filter, maxPages)
}

// QueryPages is Query for answers longer than five pages of 100, such as
// every VM price in a region (a few thousand), reading at most pages.
func (c *Client) QueryPages(ctx context.Context, currency, filter string, pages int) (items []Item, asOf time.Time, stale bool, err error) {
	key := cacheKey(currency, filter)
	hit, ok := c.load(key)
	if ok && c.clock().Sub(hit.Fetched) < c.ttl() {
		return hit.Items, hit.Fetched, false, nil
	}
	if !c.Disabled {
		items, err = c.fetch(ctx, currency, filter, pages)
		if err == nil {
			got := cached{Fetched: c.clock(), Items: items}
			c.store(key, got)
			return items, got.Fetched, false, nil
		}
	}
	if ok {
		return hit.Items, hit.Fetched, true, nil
	}
	if err == nil {
		err = ErrOffline
	}
	return nil, time.Time{}, false, fmt.Errorf("%w (%v)", ErrOffline, err)
}

func (c *Client) fetch(ctx context.Context, currency, filter string, pages int) ([]Item, error) {
	q := url.Values{}
	q.Set("currencyCode", "'"+currency+"'")
	q.Set("$filter", filter)
	next := c.BaseURL + "?" + q.Encode()
	var out []Item
	for i := 0; next != "" && i < pages; i++ {
		body, err := c.get(ctx, next)
		if err != nil {
			return nil, err
		}
		var p page
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, fmt.Errorf("reading the price list: %w", err)
		}
		out = append(out, p.Items...)
		next = p.NextPageLink
	}
	return out, nil
}

// retries is how many times a throttled (429) or failing (5xx) page is asked
// for again. The price list throttles bursts, such as make price-check's.
const retries = 4

// retryWait is the wait before a retry: Retry-After when Azure sends it,
// otherwise 1, 2, 4, 8 seconds. Tests make it short.
var retryWait = func(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && s > 0 && s <= 30 {
		return time.Duration(s) * time.Second
	}
	return time.Duration(1<<attempt) * time.Second
}

// get fetches one page, retrying throttling and server errors.
func (c *Client) get(ctx context.Context, u string) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode == http.StatusOK {
			return body, nil
		}
		retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		if !retryable || attempt >= retries {
			return nil, fmt.Errorf("price list answered %s", resp.Status)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryWait(attempt, resp.Header.Get("Retry-After"))):
		}
	}
}

func cacheKey(currency, filter string) string {
	h := sha256.Sum256([]byte(currency + "\n" + filter))
	return hex.EncodeToString(h[:16])
}

func (c *Client) load(key string) (cached, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if hit, ok := c.mem[key]; ok {
		return hit, true
	}
	if c.CacheDir == "" {
		return cached{}, false
	}
	b, err := os.ReadFile(filepath.Join(c.CacheDir, key+".json"))
	if err != nil {
		return cached{}, false
	}
	var hit cached
	if json.Unmarshal(b, &hit) != nil {
		return cached{}, false
	}
	c.remember(key, hit)
	return hit, true
}

func (c *Client) store(key string, v cached) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.remember(key, v)
	if c.CacheDir == "" {
		return
	}
	// Prices are public, so the cache needs no protection beyond the user's
	// own folder; it's written atomically so a crash can't leave half a file.
	if err := os.MkdirAll(c.CacheDir, 0o755); err != nil {
		return
	}
	b, _ := json.Marshal(v)
	tmp := filepath.Join(c.CacheDir, key+".tmp")
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, filepath.Join(c.CacheDir, key+".json"))
	}
}

func (c *Client) remember(key string, v cached) {
	if c.mem == nil {
		c.mem = map[string]cached{}
	}
	c.mem[key] = v
}

func (c *Client) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *Client) ttl() time.Duration {
	if c.TTL > 0 {
		return c.TTL
	}
	return 7 * 24 * time.Hour
}
