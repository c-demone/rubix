package options

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// Subscription is one place a diagram can deploy to with a connection.
type Subscription struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Default: the connection's own subscription.
	Default bool `json:"default,omitempty"`
}

// Subscriptions answers GET /connections/{id}/subscriptions.
type Subscriptions struct {
	Tenant        string         `json:"tenant,omitempty"`
	Source        string         `json:"source"`         // azure, demo, or connection (only its default)
	Note          string         `json:"note,omitempty"` // why the list isn't live, when it isn't
	Subscriptions []Subscription `json:"subscriptions"`
}

// SourceConnection: the list is only the connection's own subscription.
const SourceConnection = "connection"

// DemoSubscriptions are demo mode's made-up subscriptions: the demo
// connection's own and two more, so the target picker has something to pick.
func DemoSubscriptions(def string) []Subscription {
	return []Subscription{
		{ID: def, Name: "Demo subscription"},
		{ID: "demo-subscription-dev", Name: "Demo dev"},
		{ID: "demo-subscription-prod", Name: "Demo production"},
	}
}

// armSubscription is one entry of GET /subscriptions.
type armSubscription struct {
	ID       string `json:"subscriptionId"`
	Name     string `json:"displayName"`
	State    string `json:"state"`
	TenantID string `json:"tenantId"`
}

// Subscriptions lists the enabled subscriptions the connection's identity can
// see in its own tenant, by name. Connections that can't look things up get
// just their own subscription, with a note.
func (s *Service) Subscriptions(ctx context.Context, conn string) (Subscriptions, error) {
	if s.Auth == nil {
		return Subscriptions{}, errors.New("connections are turned off")
	}
	c, tok, err := s.Auth.Token(ctx, conn, auth.ResourceARM)
	out := Subscriptions{Tenant: c.Tenant, Source: SourceConnection}
	own := func(note string) (Subscriptions, error) {
		out.Note = note
		out.Subscriptions = []Subscription{{ID: c.Scope, Name: c.Scope, Default: true}}
		return out, nil
	}
	switch {
	case c.ID == "":
		return out, err // unknown connection
	case c.Method == "demo" && s.Demo:
		out.Source = "demo"
		for _, sub := range DemoSubscriptions(c.Scope) {
			sub.Default = sub.ID == c.Scope
			out.Subscriptions = append(out.Subscriptions, sub)
		}
		return out, nil
	case errors.Is(err, auth.ErrNoToken):
		return own("This sign-in method can't list subscriptions; type another subscription ID if this identity can reach it.")
	case errors.Is(err, auth.ErrSignInRequired):
		return own("Sign in to the connection to see its other subscriptions.")
	case err != nil:
		return own("Couldn't ask Azure: " + err.Error())
	case s.ARM == nil:
		return own("")
	}
	subs, err := list[armSubscription](ctx, s.ARM, tok, "/subscriptions?api-version=2022-12-01")
	if err != nil {
		return own("Couldn't ask Azure: " + err.Error())
	}
	out.Source = SourceAzure
	for _, a := range subs {
		if !strings.EqualFold(a.State, "Enabled") || (c.Tenant != "" && !strings.EqualFold(a.TenantID, c.Tenant)) {
			continue
		}
		out.Subscriptions = append(out.Subscriptions, Subscription{ID: a.ID, Name: a.Name, Default: strings.EqualFold(a.ID, c.Scope)})
	}
	sort.Slice(out.Subscriptions, func(i, j int) bool {
		a, b := out.Subscriptions[i], out.Subscriptions[j]
		if !strings.EqualFold(a.Name, b.Name) {
			return strings.ToLower(a.Name) < strings.ToLower(b.Name)
		}
		return a.ID < b.ID
	})
	if out.Subscriptions == nil {
		out.Subscriptions = []Subscription{}
	}
	return out, nil
}

// subscriptionFor is the subscription lookups for d should use: the
// diagram's own when it is in the connection's tenant, else the connection's.
func subscriptionFor(d *ir.Diagram, c auth.Connection) string {
	if d == nil || d.Metadata.Target == nil || d.Metadata.Target.Scope == "" {
		return c.Scope
	}
	t := d.Metadata.Target
	if t.Tenant != "" && c.Tenant != "" && !strings.EqualFold(t.Tenant, c.Tenant) {
		return c.Scope
	}
	return t.Scope
}
