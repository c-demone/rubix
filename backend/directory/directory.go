// Package directory searches Microsoft Entra ID for the users, groups and apps
// (service principals) a diagram grants roles to, so people pick them by name
// instead of pasting object IDs. It reads Microsoft Graph with the chosen
// connection's sign-in and only ever sends GET requests. Nothing is cached on
// disk: directory entries are people's names and addresses.
//
// Searching is a convenience. When a connection can't search (a sign-in method
// with no lookup token, no directory read access, no network), the answer says
// why and the inspector's fields for typing the object ID still work.
package directory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/auth"
)

// Kinds, as the IR's entra_kind names them.
const (
	User             = "user"
	Group            = "group"
	ServicePrincipal = "service_principal"
)

// Where an answer came from.
const (
	SourceEntra = "entra" // the connection's directory
	SourceDemo  = "demo"  // demo mode's made-up directory
	SourceNone  = "none"  // no search: Note says why
)

// Principal is one search result.
type Principal struct {
	ID     string `json:"id"` // object ID
	Kind   string `json:"kind"`
	Name   string `json:"name"`             // display name
	Detail string `json:"detail,omitempty"` // sign-in name, mail, or what kind of app
}

// Result is the answer to GET /principals.
type Result struct {
	Source     string      `json:"source"`
	Note       string      `json:"note,omitempty"`
	Principals []Principal `json:"principals"`
}

// Tokens gets a connection's lookup token (auth.Manager). It returns the
// connection even when it can't give a token.
type Tokens interface {
	Token(ctx context.Context, id string, res auth.Resource) (auth.Connection, string, error)
}

// Service answers searches.
type Service struct {
	Auth  Tokens
	Graph *Graph // nil: searching is off
	// Demo is searched for demo-mode connections instead of Graph. Set only
	// when rubixd runs with --demo.
	Demo []Principal

	mu     sync.Mutex
	tokens map[string]token // per connection, memory only
	now    func() time.Time
}

type token struct {
	conn  auth.Connection
	value string
	got   time.Time
}

// tokenTTL is how long a Graph token is reused, so typing in the search box
// doesn't run the Azure CLI on every keystroke. Graph tokens last an hour.
const tokenTTL = 5 * time.Minute

// MinQuery is the shortest search Rubix sends: one letter matches half the
// directory.
const MinQuery = 2

// maxResults is how many of each kind Graph is asked for.
const maxResults = 10

// Notes shown in the picker when it can't search.
const (
	noteNoConnection = "Choose a connection to search your directory."
	noteNoToken      = "This connection's sign-in method can't search the directory. Type the object ID instead."
	noteSignIn       = "Sign in to the connection to search your directory."
	noteNoAccess     = "The connection's account can't read the directory. Type the object ID instead, or see Connections › What the account needs."
)

// Search finds users, groups and apps whose name (or sign-in name or mail)
// starts with q, or the one object whose ID is q. Problems come back as a
// note, never an error: the picker stays usable.
func (s *Service) Search(ctx context.Context, conn, q string) Result {
	q = clean(q)
	out := Result{Source: SourceNone, Principals: []Principal{}}
	switch {
	case conn == "" || s.Auth == nil:
		out.Note = noteNoConnection
		return out
	case len([]rune(q)) < MinQuery:
		return out
	}
	c, tok, err := s.token(ctx, conn)
	if s.Demo != nil && c.Method == "demo" {
		out.Source, out.Principals = SourceDemo, searchList(s.Demo, q)
		return out
	}
	if err == nil && s.Graph == nil {
		err = auth.ErrNoToken
	}
	if err != nil {
		out.Note = tokenNote(err)
		return out
	}
	ps, note, err := s.Graph.search(ctx, tok, q)
	if errors.Is(err, errUnauthorized) {
		s.forget(conn) // the token expired or was revoked: get a new one next time
	}
	if err != nil {
		out.Note = graphNote(err)
		return out
	}
	out.Source, out.Note, out.Principals = SourceEntra, note, ps
	return out
}

func tokenNote(err error) string {
	switch {
	case errors.Is(err, auth.ErrNoToken):
		return noteNoToken
	case errors.Is(err, auth.ErrSignInRequired):
		return noteSignIn
	}
	return "Couldn't sign in to Microsoft Graph: " + err.Error()
}

func graphNote(err error) string {
	switch {
	case errors.Is(err, errForbidden):
		return noteNoAccess
	case errors.Is(err, errUnauthorized):
		return noteSignIn
	}
	return "Couldn't search the directory: " + err.Error()
}

func (s *Service) token(ctx context.Context, conn string) (auth.Connection, string, error) {
	s.mu.Lock()
	t, ok := s.tokens[conn]
	s.mu.Unlock()
	if ok && s.clock().Sub(t.got) < tokenTTL {
		return t.conn, t.value, nil
	}
	c, v, err := s.Auth.Token(ctx, conn, auth.ResourceGraph)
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

func (s *Service) forget(conn string) {
	s.mu.Lock()
	delete(s.tokens, conn)
	s.mu.Unlock()
}

func (s *Service) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// clean trims q and drops the characters that would break out of Graph's
// quoted $search term.
func clean(q string) string {
	q = strings.Map(func(r rune) rune {
		if r == '"' || r == '\\' || r < ' ' {
			return -1
		}
		return r
	}, q)
	q = strings.TrimSpace(q)
	if r := []rune(q); len(r) > 100 {
		q = string(r[:100])
	}
	return q
}

var guid = regexp.MustCompile(`^(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// searchList is the demo directory's search: the same matching Graph does,
// near enough (a word of the name, or the detail, starts with q; or the ID is q).
func searchList(all []Principal, q string) []Principal {
	lq := strings.ToLower(q)
	out := []Principal{}
	for _, p := range all {
		if guid.MatchString(q) {
			if strings.EqualFold(p.ID, q) {
				out = append(out, p)
			}
			continue
		}
		if wordPrefix(p.Name, lq) || strings.HasPrefix(strings.ToLower(p.Detail), lq) {
			out = append(out, p)
		}
	}
	sortPrincipals(out)
	return out
}

func wordPrefix(s, lq string) bool {
	s = strings.ToLower(s)
	if strings.HasPrefix(s, lq) {
		return true
	}
	for i, r := range s {
		if (r == ' ' || r == '-' || r == '_' || r == '.') && strings.HasPrefix(s[i+1:], lq) {
			return true
		}
	}
	return false
}

// sortPrincipals puts groups first (the better choice for people), then
// apps, then users, each by name.
func sortPrincipals(ps []Principal) {
	rank := map[string]int{Group: 0, ServicePrincipal: 1, User: 2}
	sort.SliceStable(ps, func(i, j int) bool {
		if rank[ps[i].Kind] != rank[ps[j].Kind] {
			return rank[ps[i].Kind] < rank[ps[j].Kind]
		}
		return strings.ToLower(ps[i].Name) < strings.ToLower(ps[j].Name)
	})
}

// ---- Microsoft Graph --------------------------------------------------------

// Graph reads Microsoft Graph.
type Graph struct {
	BaseURL string // https://graph.microsoft.com unless testing or another cloud
	HTTP    *http.Client
}

// DefaultGraph is the public Azure cloud's Graph.
func DefaultGraph() *Graph {
	return &Graph{BaseURL: "https://graph.microsoft.com", HTTP: &http.Client{Timeout: 20 * time.Second}}
}

var (
	errUnauthorized = errors.New("not signed in")
	errForbidden    = errors.New("no directory read access")
)

// kindQuery is one collection searched, and how its entries read.
type kindQuery struct {
	kind, path, search, sel, label string
}

var kindQueries = []kindQuery{
	{Group, "/v1.0/groups", `"displayName:%s" OR "mail:%s"`, "id,displayName,mail,description", "groups"},
	{ServicePrincipal, "/v1.0/servicePrincipals", `"displayName:%s"`, "id,displayName,appId,servicePrincipalType", "apps"},
	{User, "/v1.0/users", `"displayName:%s" OR "userPrincipalName:%s" OR "mail:%s"`, "id,displayName,userPrincipalName,mail", "users"},
}

// graphObject has the fields of a user, group or service principal that Rubix reads.
type graphObject struct {
	Type                 string `json:"@odata.type"`
	ID                   string `json:"id"`
	DisplayName          string `json:"displayName"`
	UserPrincipalName    string `json:"userPrincipalName"`
	Mail                 string `json:"mail"`
	Description          string `json:"description"`
	AppID                string `json:"appId"`
	ServicePrincipalType string `json:"servicePrincipalType"`
}

func (o graphObject) principal(kind string) Principal {
	p := Principal{ID: strings.ToLower(o.ID), Kind: kind, Name: o.DisplayName}
	switch kind {
	case User:
		p.Detail = o.UserPrincipalName
	case Group:
		p.Detail = o.Mail
		if p.Detail == "" {
			p.Detail = o.Description
		}
	case ServicePrincipal:
		if o.ServicePrincipalType == "ManagedIdentity" {
			p.Detail = "Managed identity"
		} else if o.AppID != "" {
			p.Detail = "App ID " + o.AppID
		}
	}
	if p.Name == "" {
		p.Name = p.ID
	}
	return p
}

// search asks for each kind at once. A kind the account can't read is left
// out with a note; only when none can be read is it an error.
func (g *Graph) search(ctx context.Context, tok, q string) ([]Principal, string, error) {
	if guid.MatchString(q) {
		p, err := g.byID(ctx, tok, q)
		if err != nil || p == nil {
			return []Principal{}, "", err
		}
		return []Principal{*p}, "", nil
	}
	type answer struct {
		ps  []Principal
		err error
	}
	answers := make([]answer, len(kindQueries))
	var wg sync.WaitGroup
	for i, k := range kindQueries {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := url.Values{}
			v.Set("$search", strings.ReplaceAll(k.search, "%s", q))
			v.Set("$select", k.sel)
			v.Set("$top", fmt.Sprint(maxResults))
			var page struct {
				Value []graphObject `json:"value"`
			}
			err := g.get(ctx, tok, k.path+"?"+v.Encode(), &page)
			for _, o := range page.Value {
				answers[i].ps = append(answers[i].ps, o.principal(k.kind))
			}
			answers[i].err = err
		}()
	}
	wg.Wait()
	out := []Principal{}
	var missed []string
	var firstErr error
	for i, a := range answers {
		if a.err != nil {
			missed = append(missed, kindQueries[i].label)
			if firstErr == nil || errors.Is(a.err, errUnauthorized) {
				firstErr = a.err
			}
			continue
		}
		out = append(out, a.ps...)
	}
	if len(missed) == len(kindQueries) {
		return nil, "", firstErr
	}
	sortPrincipals(out)
	note := ""
	if len(missed) > 0 {
		note = "The connection's account can't list " + strings.Join(missed, " or ") + "; type the object ID for those."
	}
	return out, note, nil
}

// byID looks up one object by its ID, whatever its kind; nil when there's none.
func (g *Graph) byID(ctx context.Context, tok, id string) (*Principal, error) {
	var o graphObject
	err := g.get(ctx, tok, "/v1.0/directoryObjects/"+url.PathEscape(strings.ToLower(id)), &o)
	if errors.Is(err, errNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var kind string
	switch o.Type {
	case "#microsoft.graph.user":
		kind = User
	case "#microsoft.graph.group":
		kind = Group
	case "#microsoft.graph.servicePrincipal":
		kind = ServicePrincipal
	default:
		return nil, nil // a device, an app registration…: nothing roles can be granted to here
	}
	p := o.principal(kind)
	return &p, nil
}

var errNotFound = errors.New("not found")

func (g *Graph) get(ctx context.Context, tok, path string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(g.BaseURL, "/")+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	// $search needs eventual consistency on directory objects.
	req.Header.Set("ConsistencyLevel", "eventual")
	resp, err := g.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("asking Microsoft Graph: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return json.Unmarshal(body, v)
	case http.StatusUnauthorized:
		return errUnauthorized
	case http.StatusForbidden:
		return errForbidden
	case http.StatusNotFound:
		return errNotFound
	}
	var e struct {
		Error struct{ Code, Message string } `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	if e.Error.Message != "" {
		return fmt.Errorf("Microsoft Graph answered %s: %s", resp.Status, e.Error.Message)
	}
	return fmt.Errorf("Microsoft Graph answered %s", resp.Status)
}

// ---- demo -------------------------------------------------------------------

// DemoDirectory is demo mode's made-up directory: a few groups, apps and
// people, so the picker can be tried without a cloud account.
func DemoDirectory() []Principal {
	return []Principal{
		{ID: "6f1c2a3e-0001-4a5b-9c8d-000000000001", Kind: Group, Name: "HPC admins", Detail: "hpc-admins@rubix.local"},
		{ID: "6f1c2a3e-0001-4a5b-9c8d-000000000002", Kind: Group, Name: "HPC users", Detail: "hpc-users@rubix.local"},
		{ID: "6f1c2a3e-0001-4a5b-9c8d-000000000003", Kind: Group, Name: "Research data readers", Detail: "Read access to research storage"},
		{ID: "6f1c2a3e-0001-4a5b-9c8d-000000000004", Kind: Group, Name: "Platform team", Detail: "platform@rubix.local"},
		{ID: "6f1c2a3e-0002-4a5b-9c8d-000000000001", Kind: ServicePrincipal, Name: "ci-deploy", Detail: "App ID 0b7e9f12-3c4d-4e5f-8a9b-0c1d2e3f4a5b"},
		{ID: "6f1c2a3e-0002-4a5b-9c8d-000000000002", Kind: ServicePrincipal, Name: "slurm-exporter", Detail: "App ID 1c8fa023-4d5e-4f60-9bac-1d2e3f4a5b6c"},
		{ID: "6f1c2a3e-0002-4a5b-9c8d-000000000003", Kind: ServicePrincipal, Name: "id-backup", Detail: "Managed identity"},
		{ID: "6f1c2a3e-0003-4a5b-9c8d-000000000001", Kind: User, Name: "Jane Doe", Detail: "jane.doe@rubix.local"},
		{ID: "6f1c2a3e-0003-4a5b-9c8d-000000000002", Kind: User, Name: "Sam Lee", Detail: "sam.lee@rubix.local"},
		{ID: "6f1c2a3e-0003-4a5b-9c8d-000000000003", Kind: User, Name: "Alex Martin", Detail: "alex.martin@rubix.local"},
	}
}
