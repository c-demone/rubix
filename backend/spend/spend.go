// Package spend reads what a deployed diagram has actually cost, from Azure
// Cost Management. It asks for the diagram's resource groups only, once an
// hour at most, and matches each charge to the box it belongs to. It reads;
// it never changes anything.
package spend

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Statuses of a Report.
const (
	StatusOK          = "ok"
	StatusNotDeployed = "not-deployed" // nothing to ask Azure about
	StatusUnavailable = "unavailable"  // Message says why
)

// Day is one day's spend (UTC, as Azure bills).
type Day struct {
	Date   string  `json:"date"` // 2026-12-27
	Amount float64 `json:"amount"`
}

// Line is what one resource of the diagram cost, with what Azure bills
// beside it (a VM's disk, network card and public IP).
type Line struct {
	Resource  string  `json:"resource"`
	Name      string  `json:"name"`
	ThisMonth float64 `json:"this_month"`
	LastMonth float64 `json:"last_month"`
}

// Other is spend in the diagram's resource groups that belongs to no box,
// such as cluster nodes CycleCloud started.
type Other struct {
	Name      string  `json:"name"`
	Type      string  `json:"type,omitempty"`
	ThisMonth float64 `json:"this_month"`
	LastMonth float64 `json:"last_month"`
}

// Report answers POST /spend.
type Report struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	// Demo: the figures are made up (demo mode).
	Demo           bool     `json:"demo,omitempty"`
	Currency       string   `json:"currency,omitempty"` // the subscription's billing currency
	ResourceGroups []string `json:"resource_groups,omitempty"`
	ThisMonth      float64  `json:"this_month"`
	LastMonth      float64  `json:"last_month"`
	// Expected is this month's total if the last week's pace holds. Unset
	// until something is billed this month.
	Expected *float64 `json:"expected,omitempty"`
	// Through is the latest day Azure has charges for; it runs behind.
	Through string    `json:"through,omitempty"`
	Daily   []Day     `json:"daily,omitempty"` // the last 30 days
	Lines   []Line    `json:"lines,omitempty"`
	Others  []Other   `json:"others,omitempty"`
	Fetched time.Time `json:"fetched"`
}

// Request says what to ask about.
type Request struct {
	Connection   string
	Subscription string
	// Diagram is the design that's deployed.
	Diagram *ir.Diagram
	// Refresh asks Azure again rather than using the last hour's answer.
	Refresh bool
}

// Tokens is the part of auth.Manager this needs.
type Tokens interface {
	Token(ctx context.Context, id string, res auth.Resource) (auth.Connection, string, error)
}

// Service answers spend questions.
type Service struct {
	Auth    Tokens
	BaseURL string // Resource Manager; "" is the public cloud
	// Demo answers demo connections with made-up figures.
	Demo bool
	Now  func() time.Time

	mu   sync.Mutex
	last map[string]answer
}

type answer struct {
	charges  []charge
	currency string
	unread   []string // groups Azure wouldn't show
	got      time.Time
}

// Azure updates costs a few times a day and limits how often it's asked.
const (
	keep       = time.Hour
	minRefresh = time.Minute
	chartDays  = 30
)

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func unavailable(format string, a ...any) Report {
	return Report{Status: StatusUnavailable, Message: fmt.Sprintf(format, a...)}
}

// Report asks Azure what the diagram's resource groups cost, this month and last.
func (s *Service) Report(ctx context.Context, r Request) Report {
	groups := resourceGroups(r.Diagram)
	if len(groups) == 0 {
		return Report{Status: StatusNotDeployed}
	}
	c, tok, err := s.Auth.Token(ctx, r.Connection, auth.ResourceARM)
	now := s.now()
	switch {
	case c.ID == "":
		return unavailable("Pick a connection for this diagram to see what it has cost.")
	case c.Method == "demo" && s.Demo:
		charges := demoCharges(r.Diagram, now)
		out := build(r.Diagram, groups, charges, now)
		out.Demo, out.Currency, out.Fetched = true, "CAD", now
		return out
	case errors.Is(err, auth.ErrNoToken):
		return unavailable("This connection's sign-in method can't look up costs.")
	case errors.Is(err, auth.ErrSignInRequired):
		return unavailable("Sign in to the connection to see what this has cost.")
	case err != nil:
		return unavailable("Couldn't sign in to Azure: %v", err)
	}
	sub := r.Subscription
	if sub == "" {
		sub = c.Scope
	}
	if !safeID(sub) {
		return unavailable("This diagram has no subscription to look in.")
	}

	key := strings.ToLower(strings.Join(append([]string{r.Connection, sub}, groups...), "\n"))
	s.mu.Lock()
	a, have := s.last[key]
	s.mu.Unlock()
	age := now.Sub(a.got)
	if !have || age > keep || (r.Refresh && age > minRefresh) {
		if a, err = s.ask(ctx, tok, sub, groups, from(now), now); err != nil {
			return unavailable("%s", explain(err))
		}
		a.got = now
		s.mu.Lock()
		if s.last == nil {
			s.last = map[string]answer{}
		}
		s.last[key] = a
		s.mu.Unlock()
	}
	out := build(r.Diagram, groups, a.charges, now)
	out.Currency, out.Fetched = a.currency, a.got
	if len(a.unread) > 0 {
		out.Message = "Not counted, because Azure wouldn't show it or it's been deleted: " + strings.Join(a.unread, ", ") + "."
	}
	return out
}

// from is the first day asked for: the start of last month, or 30 days back
// when that's earlier.
func from(now time.Time) time.Time {
	first := monthStart(now).AddDate(0, -1, 0)
	if back := day(now).AddDate(0, 0, 1-chartDays); back.Before(first) {
		return back
	}
	return first
}

func day(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

const dateLayout = "2006-01-02"

// build adds the charges up: per box, per day and per month.
func build(d *ir.Diagram, groups []string, charges []charge, now time.Time) Report {
	out := Report{Status: StatusOK, ResourceGroups: groups, Lines: []Line{}, Others: []Other{}}
	this := monthStart(now)
	last := this.AddDate(0, -1, 0)
	m := newMatcher(d)
	type sums struct{ this, last float64 }
	boxes, others := map[string]*sums{}, map[string]*sums{}
	otherOf := map[string]armID{}
	daily := map[string]float64{}
	var through time.Time
	for _, c := range charges {
		if c.amount == 0 {
			continue
		}
		if c.date.After(through) {
			through = c.date
		}
		daily[c.date.Format(dateLayout)] += c.amount
		into := others
		id := parseARM(c.resource)
		key := strings.ToLower(c.resource)
		if box := m.match(id); box != "" {
			into, key = boxes, box
		} else {
			otherOf[key] = id
		}
		s := into[key]
		if s == nil {
			s = &sums{}
			into[key] = s
		}
		switch {
		case !c.date.Before(this):
			s.this += c.amount
			out.ThisMonth += c.amount
		case !c.date.Before(last):
			s.last += c.amount
			out.LastMonth += c.amount
		}
	}
	names := map[string]string{}
	for _, r := range d.Resources {
		names[r.ID] = r.Name
	}
	for id, s := range boxes {
		if s.this != 0 || s.last != 0 {
			out.Lines = append(out.Lines, Line{Resource: id, Name: names[id], ThisMonth: round2(s.this), LastMonth: round2(s.last)})
		}
	}
	sort.Slice(out.Lines, func(i, j int) bool {
		a, b := out.Lines[i], out.Lines[j]
		return a.ThisMonth > b.ThisMonth || a.ThisMonth == b.ThisMonth && a.Resource < b.Resource
	})
	for key, s := range others {
		if s.this != 0 || s.last != 0 {
			id := otherOf[key]
			out.Others = append(out.Others, Other{Name: id.label(), Type: id.kind, ThisMonth: round2(s.this), LastMonth: round2(s.last)})
		}
	}
	sort.Slice(out.Others, func(i, j int) bool {
		a, b := out.Others[i], out.Others[j]
		return a.ThisMonth > b.ThisMonth || a.ThisMonth == b.ThisMonth && a.Name < b.Name
	})
	for i := chartDays - 1; i >= 0; i-- {
		date := day(now).AddDate(0, 0, -i).Format(dateLayout)
		out.Daily = append(out.Daily, Day{Date: date, Amount: round2(daily[date])})
	}
	if !through.IsZero() {
		out.Through = through.Format(dateLayout)
		if !through.Before(this) {
			e := round2(expected(out.ThisMonth, daily, through, now))
			out.Expected = &e
		}
	}
	out.ThisMonth, out.LastMonth = round2(out.ThisMonth), round2(out.LastMonth)
	return out
}

// expected is the month's total if the pace of the last week holds. The
// latest day is left out of the pace, since Azure is still adding to it. When
// nothing has been billed for days, the design has been taken down and the
// month stays where it is.
func expected(sofar float64, daily map[string]float64, through, now time.Time) float64 {
	if day(now).Sub(through) > 3*24*time.Hour {
		return sofar
	}
	pace, n := 0.0, 0
	for i := 1; i <= 7; i++ {
		v, ok := daily[through.AddDate(0, 0, -i).Format(dateLayout)]
		if !ok {
			break // not deployed yet that day
		}
		pace, n = pace+v, n+1
	}
	latest := daily[through.Format(dateLayout)]
	if n == 0 {
		pace, n = latest, 1
	}
	pace /= float64(n)
	daysInMonth := monthStart(through).AddDate(0, 1, -1).Day()
	// The latest day counts as a whole one once Azure has finished it.
	return sofar + math.Max(0, pace-latest) + pace*float64(daysInMonth-through.Day())
}
