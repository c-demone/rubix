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

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/ir"
)

// Action is what a run does.
type Action string

const (
	ActionPlan    Action = "plan"
	ActionApply   Action = "apply"
	ActionDestroy Action = "destroy"
)

// Request starts a run. Connection is the local connection id that supplies
// credentials; the diagram's Target says where it is allowed to deploy.
type Request struct {
	Diagram    *ir.Diagram
	Connection string
	Action     Action
	// Confirm must equal the target scope (subscription, account or project)
	// for destroy. It makes the user type the thing they are about to wipe.
	Confirm string
	// SSHPublicKey is the user's public key from Settings. It is used for
	// Linux VMs whose diagram has no key of its own (TF_VAR_admin_ssh_public_key).
	SSHPublicKey string
}

// Run is one execution and its event stream.
type Run struct {
	ID     string
	Hub    *Hub
	Req    Request
	Dir    string
	cancel context.CancelFunc
}

// Cancel stops a running deploy. Terraform is interrupted, not killed.
func (r *Run) Cancel() {
	if r.cancel != nil {
		r.cancel()
	}
}

// Service starts and tracks runs.
type Service struct {
	Auth     *auth.Manager
	TF       Terraform
	WorkRoot string

	mu   sync.Mutex
	runs map[string]*Run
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
	if req.Action == ActionDestroy {
		t := req.Diagram.Metadata.Target
		if t == nil || req.Confirm == "" || req.Confirm != t.Scope {
			return nil, errors.New("destroy needs confirmation: type the target subscription/account/project to continue")
		}
	}
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	run := &Run{ID: hex.EncodeToString(b), Hub: NewHub(), Req: req,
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
		err := s.execute(ctx, run)
		end := Event{Kind: KindEnd, Status: Done}
		if err != nil {
			end.Status = Failed
			end.Message = err.Error()
			run.Hub.Log("error", err.Error())
		}
		run.Hub.Emit(end)
	}()
	return run, nil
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
		if d.Metadata.Target == nil {
			return errors.New("this diagram has no target; pin it to a tenant/account before deploying")
		}
		var err error
		sess, err = s.Auth.Open(ctx, run.Req.Connection, *d.Metadata.Target)
		if err == nil {
			h.Log("info", fmt.Sprintf("signed in as %s (%s)", sess.Identity.Principal, scopeLabel(sess.Identity)))
		}
		return err
	}); err != nil {
		return err
	}
	defer sess.Close()
	red := NewRedactor(sess.Env)

	var res *compiler.Result
	env := append([]string{}, sess.Env...)
	if err := step(h, StepCompile, func() error {
		c, err := compiler.New(d.Metadata.Provider)
		if err != nil {
			return err
		}
		if res, err = c.Compile(d); err != nil {
			return err
		}
		inputs, err := inputEnv(run.Req, res.Inputs)
		if err != nil {
			return err
		}
		if len(inputs) > 0 {
			h.Log("info", "using your SSH public key from Settings ("+keySummary(run.Req.SSHPublicKey)+")")
		}
		env = append(env, inputs...)
		return writeFiles(run.Dir, res.Files)
	}); err != nil {
		return err
	}

	tr := NewTranslator(h, res.Index)
	if err := step(h, StepInit, func() error {
		return s.TF.Run(ctx, run.Dir, env, tr, red, "init", "-input=false", "-no-color")
	}); err != nil {
		return err
	}
	defer os.Remove(filepath.Join(run.Dir, "tfplan")) // plan files can hold secrets

	switch run.Req.Action {
	case ActionDestroy:
		return step(h, StepDestroy, func() error {
			return s.TF.Run(ctx, run.Dir, env, tr, red, "destroy", "-json", "-auto-approve", "-input=false", "-no-color")
		})
	default:
		if err := step(h, StepPlan, func() error {
			return s.TF.Run(ctx, run.Dir, env, tr, red, "plan", "-json", "-input=false", "-no-color", "-out=tfplan")
		}); err != nil {
			return err
		}
		if run.Req.Action == ActionApply {
			if err := step(h, StepApply, func() error {
				return s.TF.Run(ctx, run.Dir, env, tr, red, "apply", "-json", "-input=false", "-no-color", "tfplan")
			}); err != nil {
				return err
			}
		}
	}
	h.Step(StepDone, Done, "")
	return nil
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
