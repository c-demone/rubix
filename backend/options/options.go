package options

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/pricing"
)

// Fields with live options. The schema names them on the fields they feed
// (Field.Live).
const (
	VMSize = "vm_size" // provider_override.size of VMs and scale sets
	Disk   = "disk_sku"
	Region = "region"
)

// Where a list came from.
const (
	SourceAzure     = "azure"      // the connection's subscription, in that region
	SourcePriceList = "price-list" // Azure's public price list (sizes sold in the region)
	SourceBuiltIn   = "built-in"   // Rubix's own list
)

// Option is one choice. Disabled ones are shown with their reason, so people
// see why a size they know isn't available.
type Option struct {
	Value    string   `json:"value"`
	Label    string   `json:"label"`
	Disabled bool     `json:"disabled,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	Hourly   float64  `json:"hourly,omitempty"` // Linux pay-as-you-go, in the asked currency
	VCPUs    int      `json:"vcpus,omitempty"`
	MemoryGB float64  `json:"memory_gb,omitempty"`
	GPUs     int      `json:"gpus,omitempty"`
	Zones    []string `json:"zones,omitempty"`
	// NoSpot marks a size Azure doesn't sell as Spot: its LowPriorityCapable
	// capability is False, or, without that, a burstable (B-series) size.
	NoSpot bool `json:"no_spot,omitempty"`
}

// noSpot says whether a size can't run as Spot. capable is the SKU's
// LowPriorityCapable capability, "" when unknown.
func noSpot(size, capable string) bool {
	if capable != "" {
		return strings.EqualFold(capable, "False")
	}
	return strings.HasPrefix(strings.ToLower(size), "standard_b")
}

// List is the answer to GET /options/{field}.
type List struct {
	Field   string    `json:"field"`
	Region  string    `json:"region,omitempty"`
	Source  string    `json:"source"`
	Updated time.Time `json:"updated,omitzero"`
	Stale   bool      `json:"stale,omitempty"` // Azure couldn't be reached; this is the last answer
	Note    string    `json:"note,omitempty"`  // why it isn't live, when it isn't
	Options []Option  `json:"options"`
}

// Tokens gets a connection's management API token (auth.Manager).
type Tokens interface {
	Token(ctx context.Context, id string, res auth.Resource) (auth.Connection, string, error)
}

// Service answers option and preflight questions.
type Service struct {
	Auth     Tokens
	ARM      *ARM
	Prices   *pricing.Client // nil: no prices on sizes
	CacheDir string          // "" keeps answers in memory only
	TTL      time.Duration   // a day by default
	// Demo answers demo-mode connections with made-up subscriptions. Set only
	// when rubixd runs with --demo.
	Demo bool

	mu     sync.Mutex
	mem    map[string]entry
	tokens map[string]token // per connection, memory only
	now    func() time.Time
}

type entry struct {
	Fetched   time.Time  `json:"fetched"`
	SKUs      []SKU      `json:"skus,omitempty"`
	Locations []Location `json:"locations,omitempty"`
	Usages    []Usage    `json:"usages,omitempty"`
}

type token struct {
	conn  auth.Connection
	value string
	got   time.Time
}

// tokenTTL is how long a management token is reused. Azure's last an hour or
// more; reusing one for a few minutes keeps Review from running the CLI on
// every edit.
const tokenTTL = 5 * time.Minute

// token gets the connection's token, reusing one from the last few minutes.
// Tokens are kept in memory only.
func (s *Service) token(ctx context.Context, conn string) (auth.Connection, string, error) {
	s.mu.Lock()
	t, ok := s.tokens[conn]
	s.mu.Unlock()
	if ok && s.clock().Sub(t.got) < tokenTTL {
		return t.conn, t.value, nil
	}
	c, v, err := s.Auth.Token(ctx, conn, auth.ResourceARM)
	if err != nil {
		return c, "", err
	}
	s.mu.Lock()
	if s.tokens == nil {
		s.tokens = map[string]token{}
	}
	s.tokens[conn] = token{conn: c, value: v, got: s.clock()}
	s.mu.Unlock()
	return c, v, nil
}

// ErrUnknownField is answered for a field with no live options.
var ErrUnknownField = errors.New("no live options for that field")

// List returns the options for a field in a region, live from Azure when the
// connection allows it. sub is the subscription to ask about (the diagram's);
// empty means the connection's own.
func (s *Service) List(ctx context.Context, field, region, conn, sub, currency string) (List, error) {
	region = cleanRegion(region)
	out := List{Field: field, Region: region, Source: SourceBuiltIn}
	switch field {
	case VMSize, Disk, Region:
	default:
		return out, ErrUnknownField
	}
	e, note, stale := s.azure(ctx, conn, sub, region, field == Region)
	out.Note, out.Stale = note, stale
	if e != nil {
		out.Source, out.Updated = SourceAzure, e.Fetched
	}
	switch field {
	case VMSize:
		prices, asOf := s.vmPrices(ctx, region, currency)
		switch {
		case e != nil:
			out.Options = vmOptions(e.SKUs, prices)
		case len(prices) > 0:
			out.Source, out.Updated = SourcePriceList, asOf
			for size, p := range prices {
				out.Options = append(out.Options, Option{Value: size, Label: size, Hourly: p, NoSpot: noSpot(size, "")})
			}
			sortOptions(out.Options)
		default:
			out.Options = builtInSizes(prices)
		}
	case Disk:
		if e != nil {
			out.Options = diskOptions(e.SKUs)
		} else {
			out.Options = builtInDisks()
		}
	case Region:
		if e != nil {
			out.Options = regionOptions(e.Locations)
		} else {
			out.Options = builtInRegions()
		}
	}
	return out, nil
}

// azure returns the cached or fresh SKU (or location) list for a connection,
// or nil with a note saying why the list isn't live.
func (s *Service) azure(ctx context.Context, conn, sub, region string, locations bool) (e *entry, note string, stale bool) {
	if conn == "" || s.Auth == nil || s.ARM == nil {
		return nil, "", false
	}
	what := "skus|" + region
	if locations {
		what = "locations"
	}
	key := cacheKey(conn + "|" + strings.ToLower(sub) + "|" + what)
	hit, ok := s.load(key)
	if ok && s.clock().Sub(hit.Fetched) < s.ttl() {
		return &hit, "", false
	}
	c, tok, err := s.token(ctx, conn)
	if err == nil {
		if sub == "" {
			sub = c.Scope
		}
		var fresh entry
		if locations {
			fresh.Locations, err = s.ARM.locations(ctx, tok, sub)
		} else {
			fresh.SKUs, err = s.ARM.skus(ctx, tok, sub, region)
		}
		if err == nil {
			fresh.Fetched = s.clock()
			s.store(key, fresh)
			return &fresh, "", false
		}
	}
	switch {
	case errors.Is(err, auth.ErrNoToken):
		note = "Live lists need a connection that signs in with a browser or a service principal secret."
	case errors.Is(err, auth.ErrSignInRequired):
		note = "Sign in to the connection to see what your subscription can use."
	default:
		note = "Couldn't ask Azure: " + err.Error()
	}
	if ok {
		return &hit, note, true
	}
	return nil, note, false
}

func (s *Service) vmPrices(ctx context.Context, region, currency string) (map[string]float64, time.Time) {
	if s.Prices == nil || region == "" {
		return nil, time.Time{}
	}
	p, asOf, err := pricing.VMHourly(ctx, s.Prices, region, currency)
	if err != nil {
		return nil, time.Time{}
	}
	return p, asOf
}

func vmOptions(skus []SKU, prices map[string]float64) []Option {
	var out []Option
	for _, k := range skus {
		if k.ResourceType != "virtualMachines" {
			continue
		}
		o := Option{Value: k.Name, Hourly: prices[k.Name], Zones: k.Zones()}
		o.VCPUs, _ = strconv.Atoi(k.Capability("vCPUs"))
		o.MemoryGB, _ = strconv.ParseFloat(k.Capability("MemoryGB"), 64)
		o.GPUs, _ = strconv.Atoi(k.Capability("GPUs"))
		o.NoSpot = noSpot(k.Name, k.Capability("LowPriorityCapable"))
		o.Label = sizeLabel(o)
		if r := k.Restricted(); r != "" {
			o.Disabled, o.Reason = true, r
		}
		out = append(out, o)
	}
	sortOptions(out)
	return out
}

func sizeLabel(o Option) string {
	l := o.Value
	if o.VCPUs > 0 {
		l += fmt.Sprintf(" · %d vCPU · %s GB", o.VCPUs, strconv.FormatFloat(o.MemoryGB, 'f', -1, 64))
	}
	if o.GPUs > 0 {
		l += fmt.Sprintf(" · %d GPU", o.GPUs)
	}
	return l
}

// diskOptions are the disk types Rubix can deploy that the region offers.
func diskOptions(skus []SKU) []Option {
	have := map[string]SKU{}
	for _, k := range skus {
		if k.ResourceType == "disks" {
			have[k.Name] = k
		}
	}
	var out []Option
	for _, o := range builtInDisks() {
		k, ok := have[o.Value]
		switch {
		case !ok:
			o.Disabled, o.Reason = true, "not offered in this region"
		case k.Restricted() != "":
			o.Disabled, o.Reason = true, k.Restricted()
		}
		out = append(out, o)
	}
	return out
}

func regionOptions(locs []Location) []Option {
	var out []Option
	for _, l := range locs {
		if l.Metadata.RegionType != "Physical" {
			continue
		}
		o := Option{Value: l.Name, Label: l.DisplayName + " · " + l.Name}
		for _, z := range l.Zones {
			o.Zones = append(o.Zones, z.LogicalZone)
		}
		sort.Strings(o.Zones)
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out
}

// sortOptions orders sizes by name, with numbers in number order
// (D2s before D16s), so families stay together.
func sortOptions(o []Option) {
	sort.Slice(o, func(i, j int) bool { return natLess(o[i].Value, o[j].Value) })
}

func natLess(a, b string) bool {
	for a != "" && b != "" {
		da, db := digits(a), digits(b)
		if da != "" && db != "" {
			na, _ := strconv.Atoi(da)
			nb, _ := strconv.Atoi(db)
			if na != nb {
				return na < nb
			}
			a, b = a[len(da):], b[len(db):]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digits(s string) string {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}

// ---- cache ------------------------------------------------------------------

func (s *Service) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *Service) ttl() time.Duration {
	if s.TTL > 0 {
		return s.TTL
	}
	return 24 * time.Hour
}

func cacheKey(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:16])
}

func (s *Service) load(key string) (entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.mem[key]; ok {
		return e, true
	}
	if s.CacheDir == "" {
		return entry{}, false
	}
	b, err := os.ReadFile(filepath.Join(s.CacheDir, key+".json"))
	if err != nil {
		return entry{}, false
	}
	var e entry
	if json.Unmarshal(b, &e) != nil {
		return entry{}, false
	}
	s.remember(key, e)
	return e, true
}

func (s *Service) store(key string, e entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remember(key, e)
	if s.CacheDir == "" {
		return
	}
	// What a subscription may use isn't secret, but it's the user's own: a
	// private folder, written atomically.
	if err := os.MkdirAll(s.CacheDir, 0o700); err != nil {
		return
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	tmp := filepath.Join(s.CacheDir, key+".tmp")
	if os.WriteFile(tmp, b, 0o600) == nil {
		_ = os.Rename(tmp, filepath.Join(s.CacheDir, key+".json"))
	}
}

func (s *Service) remember(key string, e entry) {
	if s.mem == nil {
		s.mem = map[string]entry{}
	}
	s.mem[key] = e
}

// lower-cases and trims a region name ("Canada Central" isn't accepted).
func cleanRegion(r string) string { return strings.ToLower(strings.TrimSpace(r)) }
