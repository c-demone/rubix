package deploy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/engine"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/state"
	"github.com/c-demone/rubix/backend/versions"
)

// Action is what a run does.
type Action string

const (
	ActionPlan    Action = "plan"
	ActionApply   Action = "apply"
	ActionDestroy Action = "destroy"
	// ActionDestroyPreview plans a destroy and lists what it would remove,
	// changing nothing. Destroy needs that list back, reviewed.
	ActionDestroyPreview Action = "destroy_preview"
)

// Request starts a run. Connection is the local connection id that supplies
// credentials; the diagram's Target says where it is allowed to deploy.
type Request struct {
	Diagram    *ir.Diagram
	Connection string
	Action     Action
	// Confirm must equal the diagram's name for destroy: the user types what
	// they're about to wipe, and it differs from one diagram to the next
	// (unlike the subscription, which every diagram in it shares).
	Confirm string
	// Expect is what the user reviewed: for destroy, the Terraform addresses
	// in the preview (Destroy re-plans and stops if what it would remove
	// differs); for apply, what the deploy deletes or replaces (a deploy that
	// deletes stops before applying until it gets that list back).
	Expect []string
	// Release lists, for a production change window, the data-holding
	// addresses the user agreed to lose. Every data-holding delete in it
	// must be listed, or nothing runs.
	Release []string
	// KeepVersions is how many deployed versions to keep for this diagram
	// (Settings); 0 means DefaultKeepVersions.
	KeepVersions int
	// SharedStateForProduction: Settings › State › Production diagrams must
	// use shared state. A production Deploy on local state is then refused.
	SharedStateForProduction bool
	// SSHPublicKey is the deploying connection's public key. It is used for
	// Linux VMs whose diagram has no key of its own (TF_VAR_admin_ssh_public_key).
	SSHPublicKey string
	// Accepted are Review errors the person chose to go ahead with, for the
	// run's log.
	Accepted []string
}

// ErrProductionDestroy: production diagrams can't be destroyed. Taking one
// out of production is a deliberate step of its own, with its own Deploy
// (which removes the Azure delete locks); only then can it be destroyed.
var ErrProductionDestroy = errors.New("this diagram is production, so Destroy is off: switch it out of production and deploy (that removes its delete locks), then destroy")

// Run is one execution and its event stream.
type Run struct {
	ID      string
	Hub     *Hub
	Req     Request
	Dir     string
	Started time.Time
	cancel  context.CancelFunc
	// Version is the deployed version this run kept (0: none);
	// ChangeWindow: it applied through one. Both for the run history.
	Version      int
	ChangeWindow bool
	identity     sessionInfo
	// tf is the engine this run uses, fixed when it starts; engine is
	// its kind ("tofu", "terraform"; "" in tests and demo mode).
	tf     Terraform
	engine string
	// state and stateKey: where this run's state is kept (nil: no store).
	state    state.Store
	stateKey string
}

// Cancel stops a running deploy. Terraform is interrupted, not killed.
func (r *Run) Cancel() {
	if r.cancel != nil {
		r.cancel()
	}
}

// Preflighter checks a diagram against what the subscription can use (VM
// sizes offered, vCPU quota) before any Terraform runs. *options.Service.
type Preflighter interface {
	Preflight(ctx context.Context, d *ir.Diagram, conn string) ([]options.Finding, error)
	CheckState(ctx context.Context, d *ir.Diagram, conn string) ([]options.Finding, error)
	CheckDeployerRole(ctx context.Context, d *ir.Diagram, conn string) ([]options.Finding, error)
}

// Service starts and tracks runs.
type Service struct {
	Auth *auth.Manager
	// TF runs the engine. With Engine set (and no Prefix, which demo mode
	// uses), its binary comes from Engine instead, checked before each run.
	TF        Terraform
	Engine    EngineChecker
	WorkRoot  string
	Preflight Preflighter // nil skips the step
	// VersionRoot keeps the design of each successful deploy (a .rbx per
	// version) for rollback; "" keeps none.
	VersionRoot string
	// BackupRoot keeps a copy of the Terraform state from before each
	// destroy and each deploy that deletes; "" keeps none.
	BackupRoot string
	// HistoryDir keeps a record of every run (runs.jsonl) and the events of
	// the newest ones, for the Deployments page; "" keeps none.
	HistoryDir string
	// State keeps each diagram's state encrypted and serves it to the
	// engine as its http backend; nil leaves state in the run folder in
	// plain text (tests, demo mode).
	State *state.Local
	// LogPath is the local log of destroys and deploys that delete
	// (JSON lines); "" keeps none.
	LogPath string
	Now     func() time.Time // tests

	mu   sync.Mutex
	runs map[string]*Run
}

// lockFile is the shipped provider lock file for an engine (tests replace it).
var lockFile = versions.LockFile

// backendFile holds the engine's backend block when state is encrypted; the
// addresses and credentials come from the TF_HTTP_* environment.
const (
	backendFile = "backend.tf"
	backendHCL  = "# Written by Rubix: state is kept encrypted by rubixd (see docs/state.md).\nterraform {\n  backend \"http\" {}\n}\n"
)

// ErrProductionLocalState refuses a production Deploy on local state when
// Settings asks for shared state.
var ErrProductionLocalState = errors.New("this production diagram keeps its state on this computer, and Settings › State requires shared state for production: choose an Azure Storage location for it in Settings › State first")

// EngineChecker is the engine chosen in Settings › Engine. *engine.Store.
type EngineChecker interface {
	Bin() string
	Check(ctx context.Context) engine.Status
}

// engineFor checks the engine and returns how to run it for one run.
func (s *Service) engineFor(ctx context.Context) (Terraform, string, error) {
	if s.Engine == nil || len(s.TF.Prefix) > 0 {
		return s.TF, "", nil
	}
	st := s.Engine.Check(ctx)
	if err := st.Err(); err != nil {
		return Terraform{}, "", err
	}
	return Terraform{Bin: s.Engine.Bin()}, string(st.Engine), nil
}

// Get returns a run by id.
func (s *Service) Get(id string) (*Run, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.runs[id]
	return r, ok
}

// Start validates the request and begins the run in the background.
// Request-level problems come back as errors; everything after that is
// reported through the run's events.
func (s *Service) Start(req Request) (*Run, error) {
	if req.Diagram == nil {
		return nil, errors.New("no diagram")
	}
	if req.Action == "" {
		req.Action = ActionPlan
	}
	if req.Connection == "" {
		return nil, errors.New("choose a connection to deploy with")
	}
	if k := req.SSHPublicKey; k != "" && !ValidSSHPublicKey(k) {
		return nil, errors.New("the SSH public key in Settings is not a valid OpenSSH public key (expected \"ssh-ed25519 AAAA… user@host\")")
	}
	// A production connection makes every diagram it deploys production.
	// The run works on its own copy, so the editor's diagram is untouched.
	if c, err := s.Auth.Get(req.Connection); err == nil && c.Production && !req.Diagram.Metadata.IsProduction() {
		d := *req.Diagram
		d.Metadata.Environment = ir.EnvProduction
		req.Diagram = &d
	}
	switch req.Action {
	case ActionPlan, ActionApply:
	case ActionDestroyPreview, ActionDestroy:
		if req.Diagram.Metadata.IsProduction() {
			return nil, ErrProductionDestroy
		}
	}
	if req.Action == ActionApply && req.SharedStateForProduction && req.Diagram.Metadata.IsProduction() && req.Diagram.Metadata.State == nil {
		return nil, ErrProductionLocalState
	}
	switch req.Action {
	case ActionPlan, ActionApply, ActionDestroyPreview:
	case ActionDestroy:
		if req.Confirm == "" || req.Confirm != req.Diagram.Metadata.Name {
			return nil, errors.New("destroy needs confirmation: type the diagram's name to continue")
		}
		if len(req.Expect) == 0 {
			return nil, errors.New("destroy needs the reviewed list of what it will remove: run Destroy from the app, which shows it first")
		}
	default:
		return nil, fmt.Errorf("unknown action %q", req.Action)
	}
	tf, kind, err := s.engineFor(context.Background())
	if err != nil {
		return nil, err
	}
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	run := &Run{ID: hex.EncodeToString(b), Hub: NewHub(), Req: req, Started: s.clock(), tf: tf, engine: kind,
		Dir: filepath.Join(s.WorkRoot, req.Diagram.Metadata.ID+"-"+req.Connection)}
	ctx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel

	s.mu.Lock()
	if s.runs == nil {
		s.runs = map[string]*Run{}
	}
	s.runs[run.ID] = run
	s.mu.Unlock()

	go func() {
		defer cancel()
		defer run.Hub.Close()
		for _, m := range req.Accepted {
			run.Hub.Log("warn", "going ahead with a risk Review found: "+m)
		}
		err := s.execute(ctx, run)
		end := Event{Kind: KindEnd, Status: Done}
		if err != nil {
			end.Status = Failed
			end.Message = err.Error()
			run.Hub.Log("error", err.Error())
		}
		run.Hub.Emit(end)
		s.recordRun(run, end)
	}()
	return run, nil
}

// preflight reports sizes the subscription can't use (an error for Deploy, a
// warning for Plan, which changes nothing) and vCPU quota that may run out
// (always a warning: VMs already deployed count against it). Connections that
// can't look things up skip it.
func (s *Service) preflight(ctx context.Context, run *Run) error {
	if s.Preflight == nil {
		return nil
	}
	fs, err := s.Preflight.Preflight(ctx, run.Req.Diagram, run.Req.Connection)
	switch {
	case errors.Is(err, auth.ErrNoToken):
		run.Hub.Log("info", "skipped the size and quota check: this connection's sign-in method can't look them up")
		return nil
	case err != nil:
		run.Hub.Log("warn", "couldn't check sizes and quota: "+err.Error())
		return nil
	}
	// Shared state's set-up stops a production Deploy (design: preflight
	// failures warn, and stop production runs); the deployer role only warns.
	if more, err := s.Preflight.CheckState(ctx, run.Req.Diagram, run.Req.Connection); err != nil {
		run.Hub.Log("warn", "couldn't check the state storage: "+err.Error())
	} else {
		for _, f := range more {
			f.Error = f.Error && run.Req.Diagram.Metadata.IsProduction()
			if f.Hint != "" {
				f.Message += " (" + f.Hint + ")"
			}
			fs = append(fs, f)
		}
	}
	if role, err := s.Preflight.CheckDeployerRole(ctx, run.Req.Diagram, run.Req.Connection); err == nil {
		fs = append(fs, role...)
	}
	var blocking []string
	for _, f := range fs {
		if f.Error && run.Req.Action == ActionApply {
			run.Hub.Log("error", f.Message)
			blocking = append(blocking, f.Message)
		} else {
			run.Hub.Log("warn", f.Message)
		}
	}
	switch len(blocking) {
	case 0:
		if len(fs) == 0 {
			run.Hub.Log("info", "every VM size is offered here and the vCPU quota has room")
		}
		return nil
	case 1:
		return errors.New(blocking[0])
	default:
		return fmt.Errorf("%d VMs can't be created here; see the log", len(blocking))
	}
}

// step runs fn as a named step, reporting its status.
func step(h *Hub, name string, fn func() error) error {
	h.Step(name, Running, "")
	if err := fn(); err != nil {
		h.Step(name, Failed, err.Error())
		return fmt.Errorf("%s: %w", name, err)
	}
	h.Step(name, Done, "")
	return nil
}

func (s *Service) execute(ctx context.Context, run *Run) error {
	h, d := run.Hub, run.Req.Diagram

	if err := step(h, StepValidate, func() error { return ir.Validate(d) }); err != nil {
		return err
	}

	var sess *auth.Session
	if err := step(h, StepAuth, func() error {
		if t := d.Metadata.Target; t == nil || t.Scope == "" {
			return errors.New("this diagram doesn't say where it deploys: choose a subscription for it in the top bar first")
		}
		var err error
		sess, err = s.Auth.Open(ctx, run.Req.Connection, *d.Metadata.Target)
		if err == nil {
			h.Log("info", fmt.Sprintf("signed in as %s (%s)", sess.Identity.Principal, scopeLabel(sess.Identity)))
			run.identity = sessionInfo{sess.Identity.Principal, sess.Identity.Tenant, sess.Identity.Scope}
		}
		return err
	}); err != nil {
		return err
	}
	defer sess.Close()

	// State: rubixd is the engine's http backend and keeps it encrypted.
	// State from before encryption (terraform.tfstate in the run folder) is
	// encrypted into the store first, and the plain copy removed.
	var stateEnv []string
	if s.State != nil {
		key := filepath.Base(run.Dir)
		did, err := s.State.Import(key, filepath.Join(run.Dir, "terraform.tfstate"), run.identity.Principal)
		if err != nil {
			return fmt.Errorf("encrypting this diagram's state: %w", err)
		}
		if did {
			h.Log("info", "this diagram's state was kept in plain text: it is now encrypted, with its key in your OS keychain, and the plain copy is removed")
		}
		st, skey, err := s.stateStore(run)
		if err != nil {
			return err
		}
		if st != state.Store(s.State) {
			if err := moveState(h, s.State, key, st, skey, run.identity.Principal); err != nil {
				return err
			}
		}
		run.state, run.stateKey = st, skey
		h.Log("info", "state: "+st.Where())
		ss, err := state.Serve(st, skey, run.identity.Principal)
		if err != nil {
			return fmt.Errorf("starting the encrypted state backend: %w", err)
		}
		defer ss.Close()
		stateEnv = ss.Env()
	}
	red := NewRedactor(append(append([]string{}, sess.Env...), stateEnv...))

	destroying := run.Req.Action == ActionDestroy || run.Req.Action == ActionDestroyPreview
	if !destroying {
		if err := step(h, StepPreflight, func() error { return s.preflight(ctx, run) }); err != nil {
			return err
		}
	}

	var res *compiler.Result
	env := append(append([]string{}, sess.Env...), stateEnv...)
	// In production the plan is written without prevent_destroy, so it can
	// show what a change would delete; rubixd refuses those deletes itself
	// unless they come through a change window (see changeWindow).
	prod := d.Metadata.IsProduction()
	var comp compiler.Compiler
	if err := step(h, StepCompile, func() error {
		var err error
		if comp, err = compiler.New(d.Metadata.Provider); err != nil {
			return err
		}
		if res, err = compiler.CompileWith(comp, d, compiler.Protection{NoPreventDestroy: prod}); err != nil {
			return err
		}
		inputs, notes, err := inputEnv(run.Req, sess.Inputs, res.Inputs)
		if err != nil {
			return err
		}
		for _, n := range notes {
			h.Log("info", n)
		}
		env = append(env, inputs...)
		files := res.Files
		if s.State != nil {
			files = make(map[string]string, len(res.Files)+1)
			for k, v := range res.Files {
				files[k] = v
			}
			files[backendFile] = backendHCL
		}
		return writeFiles(run.Dir, files)
	}); err != nil {
		return err
	}

	tr := NewTranslator(h, res.Index)
	if err := step(h, StepInit, func() error {
		args := []string{"init", "-input=false", "-no-color"}
		if s.State != nil {
			// The backend's address changes every run (a new port).
			args = append(args, "-reconfigure")
		}
		// The shipped lock file pins the exact provider builds; with it, init
		// installs those and nothing newer. Without one (not shipped yet), a
		// diagram first deployed with an older provider major moves to the one
		// Rubix now writes.
		if lock := lockFile(run.engine); lock != nil {
			if v := lockedMajor(run.Dir, "hashicorp/azurerm"); v != "" && v != ProviderMajor {
				h.Log("info", "moving this diagram from azurerm "+v+".x to "+ProviderMajor+".x (the provider Rubix now uses)")
			}
			if err := os.WriteFile(filepath.Join(run.Dir, ".terraform.lock.hcl"), lock, 0o600); err != nil {
				return err
			}
		} else if v := lockedMajor(run.Dir, "hashicorp/azurerm"); v != "" && v != ProviderMajor {
			h.Log("info", "moving this diagram from azurerm "+v+".x to "+ProviderMajor+".x (the provider Rubix now uses)")
			args = append(args, "-upgrade")
		}
		return run.tf.Run(ctx, run.Dir, env, tr, red, args...)
	}); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(run.Dir, "tfplan")) // plan files can hold secrets

	switch run.Req.Action {
	case ActionDestroyPreview, ActionDestroy:
		// Always plan first, so the user sees (and Destroy checks) exactly
		// what will go.
		if err := step(h, StepPlan, func() error {
			return run.tf.Run(ctx, run.Dir, env, tr, red, "plan", "-destroy", "-json", "-input=false", "-no-color", "-out=tfplan")
		}); err != nil {
			return err
		}
		items := DestroyList(tr.Deletes(), res.Index)
		if run.Req.Action == ActionDestroyPreview {
			h.Emit(Event{Kind: KindDestroyList, Items: items})
			break
		}
		if added, gone := diffAddrs(run.Req.Expect, tr.Deletes()); len(added)+len(gone) > 0 {
			return fmt.Errorf("what Destroy would remove changed since you reviewed it (%d new, %d no longer there): nothing was destroyed; run Destroy again to review the new list", len(added), len(gone))
		}
		backup := s.backup(run, "destroy")
		err := step(h, StepDestroy, func() error {
			return run.tf.Run(ctx, run.Dir, env, tr, red, "apply", "-json", "-input=false", "-no-color", "tfplan")
		})
		s.logRun(run, sess, items, backup, err)
		if err != nil {
			return err
		}
	default:
		if err := step(h, StepPlan, func() error {
			return run.tf.Run(ctx, run.Dir, env, tr, red, "plan", "-json", "-input=false", "-no-color", "-out=tfplan")
		}); err != nil {
			return err
		}
		if run.Req.Action == ActionApply {
			// A deploy can delete too: a box removed from the canvas, or a
			// change Azure can only make by replacing. Those are listed and
			// confirmed first; in production, through a change window.
			var items []DestroyItem
			backup := ""
			if dels := tr.Deletes(); len(dels) > 0 {
				items = DestroyList(dels, res.Index)
				for i := range items {
					items[i].Replace = tr.Replaces(items[i].Addr)
				}
				if why := confirmed(run.Req, d, items); why != "" {
					h.Emit(Event{Kind: KindDeleteList, Items: items})
					h.Log("warn", deleteMessage(items)+why)
					return nil // nothing applied; the app asks, then deploys again with the list
				}
				backup = s.backup(run, "deploy")
				if prod {
					err := s.changeWindow(ctx, run, comp, env, tr, red, res.Index)
					s.logRun(run, sess, items, backup, err)
					if err != nil {
						return err
					}
					s.keepVersion(run, sess, true, backup)
					break
				}
			}
			err := step(h, StepApply, func() error {
				return run.tf.Run(ctx, run.Dir, env, tr, red, "apply", "-json", "-input=false", "-no-color", "tfplan")
			})
			if len(items) > 0 {
				s.logRun(run, sess, items, backup, err)
			}
			if err != nil {
				return err
			}
			s.keepVersion(run, sess, false, backup)
		}
	}
	h.Step(StepDone, Done, "")
	return nil
}

// backup copies the state before something is removed. A failed backup is
// logged, not fatal: the reviewed list and the confirmation still apply.
func (s *Service) backup(run *Run, what string) string {
	path, err := s.backupState(run, what)
	switch {
	case err != nil:
		run.Hub.Log("warn", "couldn't back up the Terraform state first: "+err.Error())
	case path != "":
		run.Hub.Log("info", "backed up the Terraform state to "+path)
	}
	return path
}

// keepVersion saves the design a successful deploy applied, for rollback.
// Failing to save it is a warning: the deploy itself succeeded.
func (s *Service) keepVersion(run *Run, sess *auth.Session, changeWindow bool, backup string) {
	var who sessionInfo
	if sess != nil {
		who = sessionInfo{sess.Identity.Principal, sess.Identity.Tenant, sess.Identity.Scope}
	}
	v, err := s.saveVersion(run, who, changeWindow, backup)
	switch {
	case err != nil:
		run.Hub.Log("warn", "couldn't keep this deployed version for rollback: "+err.Error())
	case v != nil:
		run.Version = v.Number
		run.Hub.Log("info", fmt.Sprintf("kept as deployed version %d (%s) for rollback", v.Number, v.File))
	}
	run.ChangeWindow = changeWindow
}

// logRun records a destroy, or a deploy that deleted, in the deploy log.
func (s *Service) logRun(run *Run, sess *auth.Session, items []DestroyItem, backup string, runErr error) {
	d := run.Req.Diagram
	e := LogEntry{Time: s.clock().UTC(), Action: run.Req.Action, DiagramID: d.Metadata.ID, DiagramName: d.Metadata.Name,
		Environment: string(d.Metadata.Environment), Connection: run.Req.Connection, Removed: removedLabels(items), Backup: backup, Status: Done,
		ChangeWindow: d.Metadata.IsProduction() && run.Req.Action == ActionApply}
	if sess != nil {
		e.Principal, e.Tenant, e.Subscription = sess.Identity.Principal, sess.Identity.Tenant, sess.Identity.Scope
	}
	if runErr != nil {
		e.Status, e.Error = Failed, runErr.Error()
	}
	if err := s.record(e); err != nil {
		run.Hub.Log("warn", "couldn't write the deploy log: "+err.Error())
	}
}

func scopeLabel(i auth.Identity) string {
	switch {
	case i.Tenant != "" && i.Scope != "":
		return "tenant " + i.Tenant + ", " + i.Scope
	case i.Scope != "":
		return i.Scope
	}
	return i.Tenant
}

// stateStore is where a diagram's state is kept: on this computer, or the
// Azure Storage container its metadata names, reached with the run's
// connection (Entra ID tokens for Storage and Key Vault).
func (s *Service) stateStore(run *Run) (state.Store, string, error) {
	return s.storeFor(run.Req.Diagram, run.Req.Connection)
}

// storeFor is where a diagram's state is kept when deployed with conn, and
// its key there.
func (s *Service) storeFor(d *ir.Diagram, conn string) (state.Store, string, error) {
	loc := d.Metadata.State
	if loc == nil {
		return s.State, d.Metadata.ID + "-" + conn, nil
	}
	if loc.Store != ir.StateStoreAzure {
		return nil, "", fmt.Errorf("unknown state store %q", loc.Store)
	}
	tok := func(ctx context.Context, res string) (string, error) {
		_, t, err := s.Auth.Token(ctx, conn, auth.Resource(res))
		if errors.Is(err, auth.ErrNoToken) {
			return "", errors.New("this connection's sign-in method can't reach Azure Storage or Key Vault for shared state yet")
		}
		return t, err
	}
	return &state.Azure{Account: loc.Account, Container: loc.Container, Token: tok,
		KEK:  &state.VaultKEK{Key: loc.Key, Token: tok},
		Keys: state.KeyRing{Keychain: s.State.Keys, Token: tok}}, d.Metadata.ID, nil
}

// moveState moves state kept on this computer into a shared store the
// diagram now names, once: written, read back and compared, then the local
// copy removed. State in both places is left for a person to sort out.
func moveState(h *Hub, local *state.Local, lkey string, to state.Store, tkey, who string) error {
	plain, err := local.Get(lkey)
	if err != nil || plain == nil {
		return err
	}
	there, err := to.Get(tkey)
	if err != nil {
		return fmt.Errorf("reading the shared state: %w", err)
	}
	if there != nil {
		return fmt.Errorf("this diagram has state on this computer and %s: Rubix won't pick one for you. Keep the right one with rubixd state pull, then remove the other", to.Where())
	}
	if err := to.Put(tkey, plain, who); err != nil {
		return fmt.Errorf("moving state to %s: %w", to.Where(), err)
	}
	back, err := to.Get(tkey)
	if err != nil || string(back) != string(plain) {
		return fmt.Errorf("moving state: reading it back from %s didn't match (%v); the copy on this computer is kept", to.Where(), err)
	}
	if err := local.Delete(lkey); err != nil {
		return err
	}
	h.Log("info", "moved this diagram's state from this computer to "+to.Where())
	return nil
}
