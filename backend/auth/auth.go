// Package auth decides how a diagram is allowed to deploy.
//
// Two ideas keep it safe across clouds and tenants:
//
//  1. A diagram never holds credentials. It pins a Target (tenant + scope) and
//     names a local Connection. Each machine maps that name to its own
//     identity, so a diagram can be shared without leaking anything.
//  2. Every Connection is isolated. It gets its own config directory, secret
//     namespace and Terraform environment, and every deploy re-checks that
//     the signed-in identity matches the diagram's Target before it starts.
//
// A cloud provider plugs in by implementing Method. Azure, AWS and GCP each
// ship several methods, ordered from "no stored secret" to "long-lived key".
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// Strength ranks how much an auth method exposes if the machine is compromised.
type Strength string

const (
	// StrengthNoSecret means nothing long-lived is stored (interactive sign-in,
	// short-lived federated tokens, managed identity).
	StrengthNoSecret Strength = "no-stored-secret"
	// StrengthKey means a revocable key or certificate is stored in the OS keychain.
	StrengthKey Strength = "stored-key"
	// StrengthSecret means a shared secret is stored. Offered, but discouraged.
	StrengthSecret Strength = "stored-secret"
)

// Param describes one input a method needs when a Connection is created.
type Param struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Secret   bool   `json:"secret,omitempty"` // value goes to the keychain, never to disk
	Required bool   `json:"required,omitempty"`
	Help     string `json:"help,omitempty"`
}

// MethodInfo is what the UI shows when someone picks an auth method.
type MethodInfo struct {
	Provider    ir.Provider `json:"provider"`
	Name        string      `json:"name"`
	Label       string      `json:"label"`
	Description string      `json:"description"`
	Strength    Strength    `json:"strength"`
	Recommended bool        `json:"recommended,omitempty"`
	Interactive bool        `json:"interactive,omitempty"` // needs Login before first use
	Params      []Param     `json:"params"`
}

// Identity is who the cloud says we currently are.
type Identity struct {
	Principal string `json:"principal"`
	Tenant    string `json:"tenant,omitempty"`
	Scope     string `json:"scope,omitempty"`
}

// Session is a ready-to-use environment for one Terraform run.
type Session struct {
	Env      []string
	Identity Identity
	// Inputs are Terraform variables the method supplies when the run request
	// has none, keyed by variable name. Demo mode uses it for a throwaway SSH
	// key so a simulated deploy needs nothing from the user.
	Inputs  map[string]string
	cleanup []func()
}

// OnClose registers cleanup, such as deleting a temporary key file.
func (s *Session) OnClose(f func()) { s.cleanup = append(s.cleanup, f) }

// Close removes anything written for this session. Safe to call twice.
func (s *Session) Close() {
	for i := len(s.cleanup) - 1; i >= 0; i-- {
		s.cleanup[i]()
	}
	s.cleanup = nil
}

// Secrets is the keychain abstraction. See package keystore.
type Secrets interface {
	Get(namespace, key string) (string, error)
	Set(namespace, key, value string) error
	Delete(namespace, key string) error
}

// ErrNotFound is returned by Secrets.Get when nothing is stored.
var ErrNotFound = errors.New("secret not found")

// Env gives a Method what it needs to build one session.
type Env struct {
	Conn    Connection
	Secrets Secrets
	// Dir is a private directory for this connection (0700). Methods keep CLI
	// config and temporary key files here so nothing leaks between tenants.
	Dir string
	Run Runner
}

// Method is one way of authenticating to one cloud.
type Method interface {
	Info() MethodInfo
	// Login runs any interactive step (browser sign-in). Methods with no
	// interactive step return nil.
	Login(ctx context.Context, e Env) error
	// Open builds the environment Terraform will run with.
	Open(ctx context.Context, e Env) (*Session, error)
}

// Connection is a local, non-secret identity profile. Secret parameters are
// held in the keychain under the connection's id.
type Connection struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Provider ir.Provider       `json:"provider"`
	Method   string            `json:"method"`
	Tenant   string            `json:"tenant,omitempty"`
	Scope    string            `json:"scope,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	// Production: every diagram deployed with this connection is treated as
	// production, whatever the diagram says.
	Production bool      `json:"production,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Matches reports whether this connection's own tenant and default scope are
// the target's. Open only checks the tenant: a diagram may pick any
// subscription the identity can reach there.
func (c Connection) Matches(t ir.Target) error {
	if t.Tenant != "" && c.Tenant != "" && !equalFold(t.Tenant, c.Tenant) {
		return &MismatchError{Field: "tenant", Want: t.Tenant, Got: c.Tenant}
	}
	if t.Scope != "" && c.Scope != "" && !equalFold(t.Scope, c.Scope) {
		return &MismatchError{Field: "scope", Want: t.Scope, Got: c.Scope}
	}
	return nil
}

// MismatchError is returned when the signed-in identity is not the one the
// diagram is pinned to. Deploys must stop on it.
type MismatchError struct{ Field, Want, Got string }

func (e *MismatchError) Error() string {
	return fmt.Sprintf("refusing to deploy: diagram targets %s %q but this connection is %q", e.Field, e.Want, e.Got)
}

// Manager owns connections and opens sessions.
type Manager struct {
	dir     string
	secrets Secrets
	run     Runner

	mu      sync.Mutex
	methods map[string]Method // key: provider/name
}

// NewManager stores connection metadata under dir (0700). secrets must be a
// real keychain in production.
func NewManager(dir string, secrets Secrets, run Runner, methods ...Method) (*Manager, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if run == nil {
		run = ExecRunner{}
	}
	m := &Manager{dir: dir, secrets: secrets, run: run, methods: map[string]Method{}}
	for _, mt := range methods {
		m.Register(mt)
	}
	return m, nil
}

// Register adds a method. This is how a new cloud plugs in.
func (m *Manager) Register(mt Method) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := mt.Info()
	m.methods[string(i.Provider)+"/"+i.Name] = mt
}

// Methods lists available methods, optionally for a single provider.
func (m *Manager) Methods(p ir.Provider) []MethodInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []MethodInfo
	for _, mt := range m.methods {
		if i := mt.Info(); p == "" || i.Provider == p {
			out = append(out, i)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Provider != out[b].Provider {
			return out[a].Provider < out[b].Provider
		}
		if ra, rb := rank(out[a].Strength), rank(out[b].Strength); ra != rb {
			return ra < rb
		}
		if out[a].Recommended != out[b].Recommended {
			return out[a].Recommended
		}
		return out[a].Name < out[b].Name
	})
	return out
}

func rank(s Strength) int {
	switch s {
	case StrengthNoSecret:
		return 0
	case StrengthKey:
		return 1
	}
	return 2
}

func (m *Manager) method(c Connection) (Method, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mt, ok := m.methods[string(c.Provider)+"/"+c.Method]
	if !ok {
		return nil, fmt.Errorf("unknown auth method %s/%s", c.Provider, c.Method)
	}
	return mt, nil
}

// NewConnection input: plain params land in the connection file, secret ones
// go to the keychain.
type NewConnection struct {
	Name     string            `json:"name"`
	Provider ir.Provider       `json:"provider"`
	Method   string            `json:"method"`
	Tenant   string            `json:"tenant"`
	Scope    string            `json:"scope"`
	Params   map[string]string `json:"params"`
	// Production marks the connection as production (see Connection).
	Production bool `json:"production"`
}

// Create validates input, stores secrets in the keychain and writes the
// non-secret profile to disk.
func (m *Manager) Create(in NewConnection) (Connection, error) {
	c := Connection{Name: in.Name, Provider: in.Provider, Method: in.Method,
		Tenant: in.Tenant, Scope: in.Scope, Params: map[string]string{}, Production: in.Production, CreatedAt: time.Now().UTC()}
	if c.Name == "" {
		return c, errors.New("connection name is required")
	}
	mt, err := m.method(c)
	if err != nil {
		return c, err
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return c, err
	}
	c.ID = hex.EncodeToString(b)
	info := mt.Info()
	for _, p := range info.Params {
		v := in.Params[p.Key]
		if v == "" {
			if p.Required {
				return c, fmt.Errorf("%s is required", p.Label)
			}
			continue
		}
		if p.Secret {
			if err := m.secrets.Set(c.ID, p.Key, v); err != nil {
				return c, fmt.Errorf("storing %s in keychain: %w", p.Key, err)
			}
			continue
		}
		c.Params[p.Key] = v
	}
	if err := os.MkdirAll(m.connDir(c.ID), 0o700); err != nil {
		return c, err
	}
	return c, m.write(c)
}

// List returns all saved connections.
func (m *Manager) List() ([]Connection, error) {
	ents, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, err
	}
	var out []Connection
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if c, err := m.Get(e.Name()); err == nil {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Get loads one connection by id.
func (m *Manager) Get(id string) (Connection, error) {
	var c Connection
	if !validID(id) {
		return c, fmt.Errorf("invalid connection id")
	}
	b, err := os.ReadFile(filepath.Join(m.connDir(id), "connection.json"))
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}

// SetProduction marks a connection as production, or not. Nothing else about
// a connection changes after it's created.
func (m *Manager) SetProduction(id string, on bool) (Connection, error) {
	c, err := m.Get(id)
	if err != nil {
		return c, err
	}
	c.Production = on
	return c, m.write(c)
}

// Delete removes a connection, its keychain entries and its private directory.
func (m *Manager) Delete(id string) error {
	c, err := m.Get(id)
	if err != nil {
		return err
	}
	if mt, err := m.method(c); err == nil {
		for _, p := range mt.Info().Params {
			if p.Secret {
				_ = m.secrets.Delete(id, p.Key)
			}
		}
	}
	return os.RemoveAll(m.connDir(id))
}

// Login runs the method's interactive step.
func (m *Manager) Login(ctx context.Context, id string) error {
	c, mt, err := m.load(id)
	if err != nil {
		return err
	}
	return mt.Login(ctx, m.env(c))
}

// ErrSignInRequired means the connection needs an interactive sign-in (never
// signed in, or the cached session has expired). The UI offers "Sign in".
var ErrSignInRequired = errors.New("sign-in required")

// Checker is optional. A method implements it when it can prove the live
// identity cheaply (for example by refreshing a token) without opening a run.
// Methods without it are checked by building a session and closing it again.
type Checker interface {
	Check(ctx context.Context, e Env) (Identity, error)
}

// CheckStatus is the outcome of Manager.Check, as shown on the Connections page.
type CheckStatus string

const (
	// StatusSignedIn: the cloud confirmed who we are.
	StatusSignedIn CheckStatus = "signed_in"
	// StatusReady: everything the method needs is stored; the identity itself is
	// confirmed by the cloud when a run starts.
	StatusReady CheckStatus = "ready"
	// StatusSignInRequired: run Login first (or again, after expiry).
	StatusSignInRequired CheckStatus = "sign_in_required"
	// StatusError: anything else, including a tenant or subscription mismatch.
	StatusError CheckStatus = "error"
)

// CheckResult is returned by POST /connections/{id}/test. It never holds secrets.
type CheckResult struct {
	Status   CheckStatus `json:"status"`
	Identity *Identity   `json:"identity,omitempty"`
	Error    string      `json:"error,omitempty"`
}

// Check reports whether a connection can be used right now and who it acts as.
// It is read-only: nothing is deployed and no Terraform runs.
func (m *Manager) Check(ctx context.Context, id string) (CheckResult, error) {
	c, mt, err := m.load(id)
	if err != nil {
		return CheckResult{}, err
	}
	fail := func(err error) CheckResult {
		if errors.Is(err, ErrSignInRequired) {
			return CheckResult{Status: StatusSignInRequired, Error: err.Error()}
		}
		return CheckResult{Status: StatusError, Error: err.Error()}
	}
	var who Identity
	status := StatusSignedIn
	if ck, ok := mt.(Checker); ok {
		if who, err = ck.Check(ctx, m.env(c)); err != nil {
			return fail(err), nil
		}
	} else {
		s, err := mt.Open(ctx, m.env(c))
		if err != nil {
			return fail(err), nil
		}
		who = s.Identity
		s.Close()
		status = StatusReady
	}
	// The live identity must be the one this connection was created for.
	if err := c.Matches(ir.Target{Tenant: who.Tenant, Scope: who.Scope}); err != nil {
		return CheckResult{Status: StatusError, Identity: &who, Error: err.Error()}, nil
	}
	return CheckResult{Status: status, Identity: &who}, nil
}

// Open builds a deploy session for a diagram target. It fails closed: if the
// connection or the live identity does not match the target, nothing runs.
//
// A connection is an identity in a tenant; its subscription is only a default.
// The target's subscription replaces it, so one sign-in can deploy diagrams to
// any subscription it can reach in that tenant. The method then signs in to
// the target's subscription, and the live identity must land there.
func (m *Manager) Open(ctx context.Context, id string, target ir.Target) (*Session, error) {
	c, mt, err := m.load(id)
	if err != nil {
		return nil, err
	}
	if err := c.Matches(ir.Target{Tenant: target.Tenant}); err != nil {
		return nil, err
	}
	if target.Scope != "" {
		c.Scope = target.Scope
	}
	s, err := mt.Open(ctx, m.env(c))
	if err != nil {
		return nil, err
	}
	// Compare what the cloud reports against the diagram's pin.
	if target.Tenant != "" && s.Identity.Tenant != "" && !equalFold(target.Tenant, s.Identity.Tenant) {
		s.Close()
		return nil, &MismatchError{Field: "tenant", Want: target.Tenant, Got: s.Identity.Tenant}
	}
	if target.Scope != "" && s.Identity.Scope != "" && !equalFold(target.Scope, s.Identity.Scope) {
		s.Close()
		return nil, &MismatchError{Field: "scope", Want: target.Scope, Got: s.Identity.Scope}
	}
	s.Env = CleanEnv(s.Env)
	return s, nil
}

// Resource is the API a lookup token is for.
type Resource string

const (
	// ResourceARM is Azure Resource Manager (live options, preflight).
	ResourceARM Resource = "https://management.azure.com/"
	// ResourceGraph is Microsoft Graph (searching Entra users, groups and apps).
	ResourceGraph Resource = "https://graph.microsoft.com/"
	// ResourceStorage is Azure Storage's data plane (shared state in blobs).
	ResourceStorage Resource = "https://storage.azure.com/"
	// ResourceKeyVault is Key Vault's data plane (wrapping state keys). Key
	// Vault's identifier has no trailing slash.
	ResourceKeyVault Resource = "https://vault.azure.net"
)

// Scope is the resource as an OAuth 2.0 scope: <resource>/.default.
func (r Resource) Scope() string { return strings.TrimSuffix(string(r), "/") + "/.default" }

// TokenSource is a Method that can get a short-lived access token for read-only
// lookups: Resource Manager (live options, preflight) or Microsoft Graph (the
// Entra principal picker). The token is only ever held in memory and never
// logged.
type TokenSource interface {
	Token(ctx context.Context, e Env, res Resource) (string, error)
}

// ErrNoToken means a connection's method can't be used for read-only lookups.
var ErrNoToken = errors.New("this sign-in method can't be used for lookups yet")

// Token returns the connection and a token for res. Methods that aren't
// TokenSources answer ErrNoToken, along with the connection.
func (m *Manager) Token(ctx context.Context, id string, res Resource) (Connection, string, error) {
	c, mt, err := m.load(id)
	if err != nil {
		return c, "", err
	}
	ts, ok := mt.(TokenSource)
	if !ok {
		return c, "", ErrNoToken
	}
	tok, err := ts.Token(ctx, m.env(c), res)
	return c, tok, err
}

func (m *Manager) load(id string) (Connection, Method, error) {
	c, err := m.Get(id)
	if err != nil {
		return c, nil, err
	}
	mt, err := m.method(c)
	return c, mt, err
}

func (m *Manager) env(c Connection) Env {
	return Env{Conn: c, Secrets: m.secrets, Dir: m.connDir(c.ID), Run: m.run}
}

func (m *Manager) connDir(id string) string { return filepath.Join(m.dir, id) }

func (m *Manager) write(c Connection) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(m.connDir(c.ID), "connection.json"), b, 0o600)
}

func validID(id string) bool {
	if len(id) == 0 || len(id) > 32 {
		return false
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}
