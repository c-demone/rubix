// Package api exposes the backend over HTTP on 127.0.0.1 for the Electron
// renderer. It uses only the standard library.
//
// Every request except CORS preflight must carry the per-launch token that
// Electron generated and handed to this process, so no other program on the
// machine can start a deploy.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/assistant"
	"github.com/c-demone/rubix/backend/icons"
	"github.com/c-demone/rubix/backend/terminal"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/chats"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/directory"
	"github.com/c-demone/rubix/backend/engine"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/pricing"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/rules"
	"github.com/c-demone/rubix/backend/spend"
	"github.com/c-demone/rubix/backend/templates"
)

// Config wires the server to the rest of the backend.
type Config struct {
	Token   string // required
	Version string
	Origins []string // allowed browser origins, e.g. http://localhost:5173
	Auth    *auth.Manager
	Deploy  *deploy.Service
	Logger  *log.Logger
	// Home is where ~/.ssh is looked up. Defaults to the user's home folder.
	Home string
	// Prices answers POST /cost. Nil turns cost estimates off.
	Prices *pricing.Client
	// Spend answers POST /spend (what a deployed diagram has cost). Nil turns
	// it off.
	Spend *spend.Service
	// Options answers GET /options/{field}. Nil serves the built-in lists.
	Options *options.Service
	// Directory answers GET /principals. Nil turns the search off (people
	// type object IDs instead).
	Directory *directory.Service
	// Icons keeps the Azure icon pack the user downloaded or imported. Nil
	// turns the icon endpoints off.
	Icons *icons.Store
	// Terminal keeps open shells on VMs (through Azure Bastion). Nil turns
	// the terminal off.
	Terminal *terminal.Manager
	// TerminalHosts is the file of VMs' SSH host keys, trusted on first use.
	TerminalHosts string
	// Packs are the rule packs added in Settings › Rule packs (GET, POST,
	// PATCH and DELETE /packs). Nil runs the built-in pack only.
	Packs *rules.Packs
	// Agents links `rubixd mcp` to the app. AgentToken is the token it uses:
	// it opens /agent/ routes only, never the rest of the API or /agent/app/.
	Agents     *agent.Hub
	AgentToken string
	// Secrets holds the assistant's API keys (the OS keychain).
	Secrets auth.Secrets
	// AssistantProvider replaces the chosen model (tests, demo mode).
	AssistantProvider assistant.Provider
	// Chats keeps the assistant's conversations. Nil keeps none.
	Chats *chats.Store
	// Engine is the engine chosen in Settings › Engine (GET and PUT
	// /engine). Nil turns those endpoints off.
	Engine *engine.Store
}

// New builds the HTTP handler.
func New(cfg Config) (http.Handler, error) {
	if len(cfg.Token) < 16 {
		return nil, fmt.Errorf("api token must be at least 16 characters")
	}
	if cfg.Logger == nil {
		cfg.Logger = log.Default()
	}
	s := &server{cfg: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", s.status)
	mux.HandleFunc("POST /compile", s.compile)
	mux.HandleFunc("GET /schema", s.schema)
	mux.HandleFunc("POST /validate", s.validate)
	mux.HandleFunc("POST /review", s.review)
	mux.HandleFunc("POST /connectivity", s.connectivity)
	s.agentRoutes(mux)
	s.assistantRoutes(mux)
	s.docRoutes(mux)
	mux.HandleFunc("POST /cost", s.cost)
	mux.HandleFunc("POST /spend", s.spend)
	mux.HandleFunc("POST /handoff", s.handoff)
	mux.HandleFunc("GET /options/{field}", s.options)
	mux.HandleFunc("POST /preflight", s.preflight)
	mux.HandleFunc("GET /principals", s.principals)
	mux.HandleFunc("GET /icons/azure", s.iconPack)
	mux.HandleFunc("GET /icons/azure/latest", s.iconLatest)
	mux.HandleFunc("POST /icons/azure/download", s.iconDownload)
	mux.HandleFunc("POST /icons/azure/import", s.iconImport)
	mux.HandleFunc("DELETE /icons/azure", s.iconRemove)
	mux.HandleFunc("GET /templates", s.listTemplates)
	mux.HandleFunc("GET /templates/{id}", s.getTemplate)
	mux.HandleFunc("GET /ssh/default-key", s.defaultSSHKey)

	mux.HandleFunc("GET /auth/methods", s.methods)
	mux.HandleFunc("GET /connections", s.listConnections)
	mux.HandleFunc("POST /connections", s.createConnection)
	mux.HandleFunc("DELETE /connections/{id}", s.deleteConnection)
	mux.HandleFunc("PATCH /connections/{id}", s.updateConnection)
	mux.HandleFunc("POST /connections/{id}/login", s.login)
	mux.HandleFunc("POST /connections/{id}/test", s.testConnection)
	mux.HandleFunc("GET /connections/{id}/subscriptions", s.subscriptions)

	mux.HandleFunc("POST /runs", s.startRun)
	mux.HandleFunc("GET /runs/{id}/events", s.events)
	mux.HandleFunc("POST /runs/{id}/cancel", s.cancel)
	mux.HandleFunc("GET /runs", s.runHistory)
	mux.HandleFunc("GET /runs/{id}/record", s.runRecord)
	mux.HandleFunc("GET /deploy-log", s.deployLog)
	mux.HandleFunc("POST /diagnostics", s.diagnostics)
	mux.HandleFunc("GET /engine", s.getEngine)
	mux.HandleFunc("GET /packs", s.listPacks)
	mux.HandleFunc("POST /state/info", s.stateInfo)
	mux.HandleFunc("POST /state/restore", s.restoreState)
	mux.HandleFunc("POST /state/unlock", s.unlockState)
	mux.HandleFunc("POST /packs", s.installPack)
	mux.HandleFunc("PATCH /packs/{slug}", s.togglePack)
	mux.HandleFunc("DELETE /packs/{slug}", s.removePack)
	mux.HandleFunc("PUT /engine", s.putEngine)
	mux.HandleFunc("POST /terminal", s.openTerminal)
	mux.HandleFunc("GET /terminal/{id}/stream", s.terminalStream)
	mux.HandleFunc("POST /terminal/{id}/input", s.terminalInput)
	mux.HandleFunc("POST /terminal/{id}/resize", s.terminalResize)
	mux.HandleFunc("DELETE /terminal/{id}", s.closeTerminal)
	mux.HandleFunc("GET /deployed/{diagram}", s.deployedVersions)
	mux.HandleFunc("GET /deployed/{diagram}/{number}", s.deployedVersion)

	return s.cors(s.guard(s.logging(mux))), nil
}

type server struct {
	cfg Config
	// The built-in assistant's hub session, reused across chat turns.
	asstMu      sync.Mutex
	asstSession string
	asstPrivate *assistant.Private // one per launch, so stand-ins mean the same thing all chat
}

func (s *server) guard(next http.Handler) http.Handler {
	want := []byte(s.cfg.Token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if got == "" {
			got = r.URL.Query().Get("token") // EventSource cannot set headers
		}
		agentRoute := strings.HasPrefix(r.URL.Path, "/agent/") && !strings.HasPrefix(r.URL.Path, "/agent/app/")
		if agentRoute && s.cfg.AgentToken != "" && subtle.ConstantTimeCompare([]byte(got), []byte(s.cfg.AgentToken)) == 1 {
			r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
			next.ServeHTTP(w, r)
			return
		}
		if subtle.ConstantTimeCompare([]byte(got), want) != 1 {
			writeErr(w, http.StatusUnauthorized, "missing or invalid token")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
		next.ServeHTTP(w, r)
	})
}

func (s *server) cors(next http.Handler) http.Handler {
	allowed := map[string]bool{"file://": true, "null": true}
	for _, o := range s.cfg.Origins {
		allowed[o] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" {
			if !allowed[o] {
				writeErr(w, http.StatusForbidden, "origin not allowed")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		// Path only: never log query strings, which can carry the token.
		s.cfg.Logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func (s *server) status(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok", "version": s.cfg.Version})
}

func (s *server) compile(w http.ResponseWriter, r *http.Request) {
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	c, err := compiler.New(d.Metadata.Provider)
	if err != nil {
		writeErr(w, http.StatusNotImplemented, err.Error())
		return
	}
	res, err := c.Compile(&d)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

// handoff returns, for each spoke-only peering with an existing network, the
// request for its owner: the values for their ticket and the Terraform and
// CLI for their side.
func (s *server) handoff(w http.ResponseWriter, r *http.Request) {
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	hs := azure.Handoffs(&d)
	if hs == nil {
		hs = []azure.Handoff{}
	}
	writeJSON(w, 200, map[string][]azure.Handoff{"handoffs": hs})
}

// options returns a field's pick list (vm_size, disk_sku, region): from the
// connection's subscription when ?connection= can look things up, otherwise
// from the price list or Rubix's own list. Never an error for a missing or
// signed-out connection: the answer says where it came from and why.
func (s *server) options(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cur := strings.ToUpper(q.Get("currency"))
	if cur != "USD" {
		cur = "CAD"
	}
	svc := s.cfg.Options
	if svc == nil {
		svc = &options.Service{}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	l, err := svc.List(ctx, r.PathValue("field"), q.Get("region"), q.Get("connection"), q.Get("subscription"), cur)
	if errors.Is(err, options.ErrUnknownField) {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, 200, l)
}

// principals searches the connection's Microsoft Entra ID for users, groups
// and apps to grant roles to (?connection=&q=). It always answers 200: when it
// can't search, the note says why and the picker falls back to typed IDs.
func (s *server) principals(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	svc := s.cfg.Directory
	if svc == nil {
		svc = &directory.Service{}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	writeJSON(w, 200, svc.Search(ctx, q.Get("connection"), q.Get("q")))
}

// preflight checks a diagram's VM sizes and vCPU quota against the
// subscription of ?connection=, as Review findings, so problems show before
// Plan or Deploy. Connections that can't look things up get no findings and
// a "skipped" reason; so does any failure to ask Azure (Review stays usable).
func (s *server) preflight(w http.ResponseWriter, r *http.Request) {
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	out := struct {
		Findings []review.Finding `json:"findings"`
		Skipped  string           `json:"skipped,omitempty"`
	}{Findings: []review.Finding{}}
	conn := r.URL.Query().Get("connection")
	if conn == "" || s.cfg.Options == nil {
		out.Skipped = "no connection"
		writeJSON(w, 200, out)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	fs, err := s.cfg.Options.Preflight(ctx, &d, conn)
	if err != nil {
		out.Skipped = err.Error()
		writeJSON(w, 200, out)
		return
	}
	// Shared state's set-up and the role the connection deploys with: also
	// warnings here; a production Deploy stops on the state errors.
	more, _ := s.cfg.Options.CheckState(ctx, &d, conn)
	role, _ := s.cfg.Options.CheckDeployerRole(ctx, &d, conn)
	fs = append(append(fs, more...), role...)
	for _, f := range fs {
		out.Findings = append(out.Findings, preflightFinding(f))
	}
	writeJSON(w, 200, out)
}

// preflightFinding turns a preflight result into a Review finding. Both kinds
// are warnings in Review (Plan stays free to run); the message says when
// Deploy will stop.
func preflightFinding(f options.Finding) review.Finding {
	rf := review.Finding{Rule: "preflight.size", Severity: review.Warning, Pillar: review.Reliability,
		Source: "Your subscription", Resource: f.Resource, Field: "provider_override.size", Message: f.Message}
	if f.Rule == options.RuleImage {
		rf.Rule, rf.Field = f.Rule, ""
		if f.Error {
			rf.Message += ". Deploy stops on this."
		}
		return rf
	}
	if f.Rule != "" {
		rf.Rule, rf.Field, rf.Pillar, rf.Hint = f.Rule, "", review.Security, f.Hint
		if f.Error {
			rf.Message += ". A production Deploy stops on this."
		}
		return rf
	}
	if f.Quota {
		rf.Rule, rf.Field = "preflight.quota", ""
		rf.Hint = "Request more vCPU quota for this family and region (Azure portal › Quotas), pick a size from a family with room, or use fewer instances."
		return rf
	}
	rf.Message += ". Deploy stops on this."
	rf.Hint = "Pick another size: the inspector's Exact Azure size lists the ones your subscription can use in this region, or choose another region or zone."
	return rf
}

// schema describes resource types, their editable fields and the allowed
// relationships. The inspector and the connect tool are built from it.
func (s *server) schema(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, ir.EditorSchema())
}

// validate returns every problem in a diagram, each located on a resource or
// edge field. An invalid diagram is a normal answer (200), not an error.
func (s *server) validate(w http.ResponseWriter, r *http.Request) {
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	writeJSON(w, 200, map[string][]ir.Issue{"issues": compiler.Issues(&d)})
}

// review returns the validation issues plus every finding for the Review
// panel, in one request per edit.
func (s *server) review(w http.ResponseWriter, r *http.Request) {
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	writeJSON(w, 200, review.Run(&d, s.reviewSources()...))
}

// cost estimates a diagram's monthly cost from Azure's retail price list, in
// the currency asked for (?currency=CAD or USD; CAD by default).
func (s *server) cost(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Prices == nil {
		writeErr(w, http.StatusServiceUnavailable, "cost estimates are turned off")
		return
	}
	cur := strings.ToUpper(r.URL.Query().Get("currency"))
	if cur == "" {
		cur = "CAD"
	}
	if cur != "CAD" && cur != "USD" {
		writeErr(w, http.StatusBadRequest, "currency must be CAD or USD")
		return
	}
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	writeJSON(w, 200, pricing.Run(ctx, s.cfg.Prices, &d, cur))
}

// spend says what a diagram has actually cost, from Azure Cost Management. It
// looks at the design last deployed from this computer, or at the diagram
// itself when its state is shared (a colleague may have deployed it). With
// neither it answers "not-deployed" without asking Azure, since a resource
// group that happens to have the same name could be anyone's.
func (s *server) spend(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Spend == nil {
		writeErr(w, http.StatusServiceUnavailable, "actual costs are turned off")
		return
	}
	var in struct {
		Diagram    ir.Diagram `json:"diagram"`
		Connection string     `json:"connection"`
		Refresh    bool       `json:"refresh"`
	}
	if !decode(w, r, &in) {
		return
	}
	req := spend.Request{Connection: in.Connection, Refresh: in.Refresh}
	id := in.Diagram.Metadata.ID
	versions, err := s.cfg.Deploy.Versions(id)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	switch {
	case len(versions) > 0:
		if req.Diagram, err = s.cfg.Deploy.VersionDiagram(id, versions[0].Number); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		req.Subscription = versions[0].Subscription
	case in.Diagram.Metadata.State != nil:
		req.Diagram = &in.Diagram
	}
	if t := in.Diagram.Metadata.Target; req.Subscription == "" && t != nil {
		req.Subscription = t.Scope
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	writeJSON(w, 200, s.cfg.Spend.Report(ctx, req))
}

// reviewSources are the checks Review runs on a valid diagram: the built-in
// rule pack (plus the rule packs that are on, when Packs is set) and the list
// of what the internet can reach. The built-in pack is tested to compile, so
// failing here means a broken build; Review then still shows everything else.
func (s *server) reviewSources() []review.Source {
	out := []review.Source{rules.Exposure, rules.RequiredTags}
	engine := rules.Builtin
	if s.cfg.Packs != nil {
		engine = s.cfg.Packs.Engine
	}
	if e, err := engine(); err == nil && e != nil {
		out = append([]review.Source{e.Source()}, out...)
	} else {
		log.Printf("rule engine: %v", err)
	}
	return out
}

func (s *server) methods(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.cfg.Auth.Methods(ir.Provider(r.URL.Query().Get("provider"))))
}

func (s *server) listConnections(w http.ResponseWriter, _ *http.Request) {
	cs, err := s.cfg.Auth.List()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if cs == nil {
		cs = []auth.Connection{}
	}
	writeJSON(w, 200, cs)
}

func (s *server) createConnection(w http.ResponseWriter, r *http.Request) {
	var in auth.NewConnection
	if !decode(w, r, &in) {
		return
	}
	c, err := s.cfg.Auth.Create(in)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c) // Connection holds no secrets by construction
}

func (s *server) deleteConnection(w http.ResponseWriter, r *http.Request) {
	if err := s.cfg.Auth.Delete(r.PathValue("id")); err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// updateConnection changes what can change after a connection is made:
// whether it is production.
func (s *server) updateConnection(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Production *bool `json:"production"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Production == nil {
		writeErr(w, http.StatusBadRequest, "nothing to change")
		return
	}
	c, err := s.cfg.Auth.SetProduction(r.PathValue("id"), *in.Production)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, c)
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if err := s.cfg.Auth.Login(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// testConnection is read-only: it reports who the connection acts as, or why
// it cannot be used. A failed check is a normal answer (200), not an error.
func (s *server) testConnection(w http.ResponseWriter, r *http.Request) {
	res, err := s.cfg.Auth.Check(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, res)
}

// subscriptions lists where a diagram can deploy with a connection: the
// enabled subscriptions its identity sees in its tenant. Read-only.
func (s *server) subscriptions(w http.ResponseWriter, r *http.Request) {
	svc := s.cfg.Options
	if svc == nil {
		svc = &options.Service{Auth: s.cfg.Auth}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	out, err := svc.Subscriptions(ctx, r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

type runRequest struct {
	Diagram    ir.Diagram    `json:"diagram"`
	Connection string        `json:"connection"`
	Action     deploy.Action `json:"action"`
	Confirm    string        `json:"confirm"`
	Expect     []string      `json:"expect"`
	Release    []string      `json:"release"`
	// KeepVersions: Settings › Deployed versions kept.
	KeepVersions int `json:"keep_versions"`
	// SSHPublicKey is the connection's key; see deploy.Request.SSHPublicKey.
	SSHPublicKey string `json:"ssh_public_key"`
	// SharedStateForProduction: Settings › State.
	SharedStateForProduction bool `json:"shared_state_for_production"`
	// Accept lists the findings (review.Finding.Key) the person was shown and
	// chose to deploy with anyway.
	Accept []string `json:"accept"`
}

// blockedBy names the Review errors that stop a diagram from being planned or
// deployed, or "". Company rule packs count like the built-in rules. It also
// returns the errors the person accepted, which don't stop it.
func (s *server) blockedBy(in *runRequest) (string, []string) {
	production := in.Diagram.Metadata.IsProduction()
	if c, err := s.cfg.Auth.Get(in.Connection); err == nil && c.Production {
		production = true
	}
	var errs, accepted []string
	for _, f := range review.Run(&in.Diagram, s.reviewSources()...).Findings {
		switch {
		case f.Severity != review.Error:
		case f.Acceptable && !production && slices.Contains(in.Accept, f.Key()):
			accepted = append(accepted, f.Message)
		default:
			errs = append(errs, f.Message)
		}
	}
	switch len(errs) {
	case 0:
		return "", accepted
	case 1:
		return "Review found an error to fix first: " + errs[0], nil
	}
	return fmt.Sprintf("Review found %d errors to fix first, starting with: %s", len(errs), errs[0]), nil
}

func (s *server) startRun(w http.ResponseWriter, r *http.Request) {
	var in runRequest
	if !decode(w, r, &in) {
		return
	}
	// The editor stops these too. Here it holds for anything that asks for a run.
	var accepted []string
	if in.Action == deploy.ActionPlan || in.Action == deploy.ActionApply {
		var msg string
		if msg, accepted = s.blockedBy(&in); msg != "" {
			writeErr(w, http.StatusUnprocessableEntity, msg)
			return
		}
	}
	run, err := s.cfg.Deploy.Start(deploy.Request{Diagram: &in.Diagram, Connection: in.Connection, Action: in.Action, Confirm: in.Confirm, Expect: in.Expect, Release: in.Release, KeepVersions: in.KeepVersions, SSHPublicKey: in.SSHPublicKey,
		SharedStateForProduction: in.SharedStateForProduction, Accepted: accepted})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": run.ID})
}

// deployLog lists destroys and deploys that deleted something, newest first
// (?limit=, 100 by default).
func (s *server) deployLog(w http.ResponseWriter, r *http.Request) {
	limit := 100
	fmt.Sscanf(r.URL.Query().Get("limit"), "%d", &limit)
	out, err := s.cfg.Deploy.Log(limit)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// runHistory lists past runs, newest first (?diagram= for one, ?limit=, 200 by default).
func (s *server) runHistory(w http.ResponseWriter, r *http.Request) {
	limit := 200
	fmt.Sscanf(r.URL.Query().Get("limit"), "%d", &limit)
	out, err := s.cfg.Deploy.History(r.URL.Query().Get("diagram"), limit)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// runRecord returns one run's events (logs, plan changes, summary).
func (s *server) runRecord(w http.ResponseWriter, r *http.Request) {
	evs, err := s.cfg.Deploy.RunEvents(r.PathValue("id"))
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, evs)
}

// deployedVersions lists a diagram's deployed versions, newest first.
func (s *server) deployedVersions(w http.ResponseWriter, r *http.Request) {
	out, err := s.cfg.Deploy.Versions(r.PathValue("diagram"))
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// deployedVersion returns the design one deployed version applied.
func (s *server) deployedVersion(w http.ResponseWriter, r *http.Request) {
	var n int
	if _, err := fmt.Sscanf(r.PathValue("number"), "%d", &n); err != nil {
		writeErr(w, 400, "version must be a number")
		return
	}
	d, err := s.cfg.Deploy.VersionDiagram(r.PathValue("diagram"), n)
	if err != nil {
		writeErr(w, 404, err.Error())
		return
	}
	writeJSON(w, 200, d)
}

// events streams a run as server-sent events. A reconnecting client sends
// Last-Event-ID (or ?after=) and receives only what it missed.
func (s *server) events(w http.ResponseWriter, r *http.Request) {
	run, ok := s.cfg.Deploy.Get(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "unknown run")
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, 500, "streaming unsupported")
		return
	}
	after := 0
	fmt.Sscanf(firstNonEmpty(r.Header.Get("Last-Event-ID"), r.URL.Query().Get("after")), "%d", &after)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func(e deploy.Event) {
		if e.Seq <= after {
			return
		}
		b, _ := json.Marshal(e)
		fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", e.Seq, e.Kind, b)
		fl.Flush()
	}
	past, ch := run.Hub.Subscribe()
	for _, e := range past {
		send(e)
	}
	for {
		select {
		case e, open := <-ch:
			if !open {
				return
			}
			send(e)
		case <-r.Context().Done():
			return
		}
	}
}

func (s *server) cancel(w http.ResponseWriter, r *http.Request) {
	run, ok := s.cfg.Deploy.Get(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "unknown run")
		return
	}
	run.Cancel()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}

func (s *server) listTemplates(w http.ResponseWriter, _ *http.Request) {
	all, err := templates.All()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, all)
}

func (s *server) getTemplate(w http.ResponseWriter, r *http.Request) {
	t, ok := templates.Get(r.PathValue("id"))
	if !ok {
		writeErr(w, 404, "no such template")
		return
	}
	writeJSON(w, 200, t)
}

// getEngine checks the engine chosen in Settings › Engine: found, which
// version, and what to do when it's missing or too old.
func (s *server) getEngine(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Engine == nil {
		writeErr(w, http.StatusNotFound, "no engine setting")
		return
	}
	st := s.cfg.Engine.Check(r.Context())
	if s.cfg.Deploy != nil && len(s.cfg.Deploy.TF.Prefix) > 0 {
		// Demo mode replays runs itself; the engine is only checked for
		// Settings, and never stops a run.
		st.Demo = true
	}
	writeJSON(w, 200, st)
}

// putEngine saves the engine choice ({"engine": "tofu", "path": ""}) and
// returns its check.
func (s *server) putEngine(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Engine == nil {
		writeErr(w, http.StatusNotFound, "no engine setting")
		return
	}
	var c engine.Config
	if !decode(w, r, &c) {
		return
	}
	if err := s.cfg.Engine.Set(c); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.getEngine(w, r)
}

// listPacks lists the rule packs: built-in, institution and yours.
func (s *server) listPacks(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.Packs == nil {
		writeErr(w, http.StatusNotFound, "rule packs are off")
		return
	}
	list, err := s.cfg.Packs.List()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, list)
}

// installPack adds a pack: {"filename": "contoso.yaml", "content": "<base64>"}.
// It's checked first and refused with the reason.
func (s *server) installPack(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Packs == nil {
		writeErr(w, http.StatusNotFound, "rule packs are off")
		return
	}
	var in struct {
		Filename string `json:"filename"`
		Content  []byte `json:"content"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if !decode(w, r, &in) {
		return
	}
	info, err := s.cfg.Packs.Install(in.Filename, in.Content)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, info)
}

// togglePack turns one of your packs on or off: {"enabled": false}.
func (s *server) togglePack(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Packs == nil {
		writeErr(w, http.StatusNotFound, "rule packs are off")
		return
	}
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if !decode(w, r, &in) {
		return
	}
	if err := s.cfg.Packs.SetEnabled(r.PathValue("slug"), in.Enabled); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.listPacks(w, r)
}

// removePack deletes one of your packs.
func (s *server) removePack(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Packs == nil {
		writeErr(w, http.StatusNotFound, "rule packs are off")
		return
	}
	if err := s.cfg.Packs.Remove(r.PathValue("slug")); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.listPacks(w, r)
}

// stateRequest names a diagram's state: the diagram (for where its state is
// kept) and the connection that deploys it.
type stateRequest struct {
	Diagram    ir.Diagram `json:"diagram"`
	Connection string     `json:"connection"`
	Version    string     `json:"version,omitempty"`
	// Confirm is the diagram's name, typed, for restore and unlock.
	Confirm string `json:"confirm,omitempty"`
}

func (s *server) stateCall(w http.ResponseWriter, r *http.Request) (*stateRequest, bool) {
	if s.cfg.Deploy == nil {
		writeErr(w, http.StatusNotFound, "deploys are off")
		return nil, false
	}
	var in stateRequest
	if !decode(w, r, &in) {
		return nil, false
	}
	if in.Connection == "" {
		writeErr(w, http.StatusBadRequest, "choose a connection: state is kept per diagram and connection")
		return nil, false
	}
	return &in, true
}

// stateInfo: where the state is, its kept versions, and who holds its lock.
func (s *server) stateInfo(w http.ResponseWriter, r *http.Request) {
	in, ok := s.stateCall(w, r)
	if !ok {
		return
	}
	info, err := s.cfg.Deploy.StateInfo(&in.Diagram, in.Connection)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, info)
}

// restoreState makes an earlier version current (confirm: the diagram's name).
func (s *server) restoreState(w http.ResponseWriter, r *http.Request) {
	in, ok := s.stateCall(w, r)
	if !ok {
		return
	}
	serial, err := s.cfg.Deploy.RestoreState(&in.Diagram, in.Connection, in.Version, in.Confirm, in.Connection)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, map[string]int64{"serial": serial})
}

// unlockState breaks a stale lock (confirm: the diagram's name).
func (s *server) unlockState(w http.ResponseWriter, r *http.Request) {
	in, ok := s.stateCall(w, r)
	if !ok {
		return
	}
	if err := s.cfg.Deploy.UnlockState(&in.Diagram, in.Connection, in.Confirm, in.Connection); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
