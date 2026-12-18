package deploy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/compiler"
	"github.com/c-demone/rubix/backend/compiler/azure"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/state"
)

// confirmed says why a deploy that deletes or replaces items can't go ahead
// yet, as the end of the dock's message ("" when it can): the user hasn't reviewed exactly this list, and, in
// production, typed the diagram's name and released each data-holding item.
func confirmed(req Request, d *ir.Diagram, items []DestroyItem) string {
	addrs := make([]string, len(items))
	for i, it := range items {
		addrs[i] = it.Addr
	}
	if added, gone := diffAddrs(req.Expect, addrs); len(added)+len(gone) > 0 {
		return "."
	}
	if !d.Metadata.IsProduction() {
		return ""
	}
	if req.Confirm != d.Metadata.Name {
		return " (production: type the diagram's name to open a change window)."
	}
	released := map[string]bool{}
	for _, a := range req.Release {
		released[a] = true
	}
	for _, it := range items {
		if it.Data && !released[it.Addr] {
			return " (production: " + it.Addr + " holds data; release it to delete it)."
		}
	}
	return ""
}

// relockTimeout bounds putting the locks back. It runs on its own context so
// cancelling the deploy can't leave a production diagram unlocked.
const relockTimeout = 10 * time.Minute

// changeWindow applies a reviewed production change that deletes or
// replaces, in one run: remove Rubix's delete locks, apply the change with
// prevent_destroy kept on every data-holding resource that wasn't released,
// then put the locks back, even when the apply fails.
func (s *Service) changeWindow(ctx context.Context, run *Run, comp compiler.Compiler, env []string, tr *Translator, red *Redactor, index map[string]string) (err error) {
	h, d := run.Hub, run.Req.Diagram
	var locks []string
	for addr := range index {
		if strings.HasPrefix(addr, azure.LockType+".") {
			locks = append(locks, addr)
		}
	}
	sort.Strings(locks)
	targets := func(args ...string) []string {
		for _, l := range locks {
			args = append(args, "-target="+l)
		}
		return args
	}
	h.Log("warn", fmt.Sprintf("change window: removing %d delete lock(s), applying the reviewed change, then locking again", len(locks)))

	defer func() {
		rctx, cancel := context.WithTimeout(context.Background(), relockTimeout)
		defer cancel()
		rerr := step(h, StepRelock, func() error {
			res, err := compiler.CompileWith(comp, d, compiler.Protection{})
			if err != nil {
				return err
			}
			if err := writeFiles(run.Dir, res.Files); err != nil {
				return err
			}
			if len(locks) == 0 {
				return nil
			}
			return run.tf.Run(rctx, run.Dir, env, tr, red, targets("apply", "-auto-approve", "-json", "-input=false", "-no-color")...)
		})
		if rerr != nil {
			h.Log("error", "the delete locks may not be back: deploy again to restore them")
			if err == nil {
				err = rerr
			}
		}
	}()

	if err := step(h, StepUnlock, func() error {
		if len(locks) == 0 {
			return nil
		}
		return run.tf.Run(ctx, run.Dir, env, tr, red, targets("apply", "-destroy", "-auto-approve", "-json", "-input=false", "-no-color")...)
	}); err != nil {
		return err
	}
	release := map[string]bool{}
	for _, a := range run.Req.Release {
		release[a] = true
	}
	return step(h, StepApply, func() error {
		res, err := compiler.CompileWith(comp, d, compiler.Protection{NoLocks: true, Release: release})
		if err != nil {
			return err
		}
		if err := writeFiles(run.Dir, res.Files); err != nil {
			return err
		}
		ctr := NewTranslator(h, res.Index)
		if err := run.tf.Run(ctx, run.Dir, env, ctr, red, "plan", "-json", "-input=false", "-no-color", "-out=tfplan"); err != nil {
			return err
		}
		if added, gone := diffAddrs(run.Req.Expect, ctr.Deletes()); len(added)+len(gone) > 0 {
			return fmt.Errorf("the change differs from what you reviewed (%d new, %d no longer there): nothing was applied; deploy again to review it", len(added), len(gone))
		}
		return run.tf.Run(ctx, run.Dir, env, ctr, red, "apply", "-json", "-input=false", "-no-color", "tfplan")
	})
}

// keepBackups is how many state backups are kept per diagram.
const keepBackups = 20

// backupState copies the run's Terraform state (if there is one) into
// BackupRoot/<diagram id>/ before a destroy or a deploy that deletes, so a
// mistake can be investigated or the state restored by hand. State can hold
// secrets: files are 0600 in 0700 folders. The newest keepBackups are kept.
func (s *Service) backupState(run *Run, what string) (string, error) {
	if s.BackupRoot == "" {
		return "", nil
	}
	if s.State != nil {
		return s.backupEncrypted(run, what)
	}
	src, err := os.Open(filepath.Join(run.Dir, "terraform.tfstate"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil // nothing deployed from here yet
	}
	if err != nil {
		return "", err
	}
	defer src.Close()
	dir := filepath.Join(s.BackupRoot, safeName(run.Req.Diagram.Metadata.ID))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, s.clock().UTC().Format("20060102T150405Z")+"-"+what+".tfstate")
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return "", err
	}
	if err := dst.Close(); err != nil {
		return "", err
	}
	pruneBackups(dir)
	return path, nil
}

// backupEncrypted copies the encrypted state as it is stored: backups are
// never decrypted.
func (s *Service) backupEncrypted(run *Run, what string) (string, error) {
	st, key := state.Store(s.State), filepath.Base(run.Dir)
	if run.state != nil {
		st, key = run.state, run.stateKey
	}
	raw, err := st.Raw(key)
	if err != nil || raw == nil {
		return "", err // nil: nothing deployed from here yet
	}
	dir := filepath.Join(s.BackupRoot, safeName(run.Req.Diagram.Metadata.ID))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, s.clock().UTC().Format("20060102T150405Z")+"-"+what+state.Ext)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", err
	}
	pruneBackups(dir)
	return path, nil
}

// pruneBackups keeps the newest keepBackups (names sort by time).
func pruneBackups(dir string) {
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".tfstate") || strings.HasSuffix(e.Name(), state.Ext) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keepBackups {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// LogEntry is one destroy, or one deploy that deleted or replaced something,
// in the local deploy log.
type LogEntry struct {
	Time         time.Time `json:"time"`
	Action       Action    `json:"action"`
	DiagramID    string    `json:"diagram_id"`
	DiagramName  string    `json:"diagram_name"`
	Environment  string    `json:"environment,omitempty"`
	Connection   string    `json:"connection"`
	Principal    string    `json:"principal,omitempty"`
	Tenant       string    `json:"tenant,omitempty"`
	Subscription string    `json:"subscription,omitempty"`
	// Removed: what was deleted (or replaced, marked "(replaced)").
	Removed []string `json:"removed"`
	// ChangeWindow: a production change, applied with its locks removed.
	ChangeWindow bool   `json:"change_window,omitempty"`
	Backup       string `json:"backup,omitempty"` // the state backup taken first
	Status       Status `json:"status"`
	Error        string `json:"error,omitempty"`
}

var logMu sync.Mutex

// record appends an entry to the deploy log (one JSON object per line).
func (s *Service) record(e LogEntry) error {
	if s.LogPath == "" {
		return nil
	}
	logMu.Lock()
	defer logMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.LogPath), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.LogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	b, err := json.Marshal(e)
	if err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Log returns the deploy log, newest first, at most limit entries (0: all).
// Lines that can't be read are skipped.
func (s *Service) Log(limit int) ([]LogEntry, error) {
	out := []LogEntry{}
	if s.LogPath == "" {
		return out, nil
	}
	logMu.Lock()
	defer logMu.Unlock()
	f, err := os.Open(s.LogPath)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 8<<20)
	for sc.Scan() {
		var e LogEntry
		if json.Unmarshal(sc.Bytes(), &e) == nil {
			out = append(out, e)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, sc.Err()
}

func (s *Service) clock() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// safeName keeps a diagram id usable as a folder name.
func safeName(id string) string {
	if id == "" {
		return "unnamed"
	}
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, id)
}

// removedLabels lists what a run removed, replacements marked.
func removedLabels(items []DestroyItem) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Addr
		if it.Replace {
			out[i] += " (replaced)"
		}
	}
	return out
}

// deleteMessage is the dock's line when a deploy stops to have its deletes
// reviewed.
func deleteMessage(items []DestroyItem) string {
	var del, rep int
	for _, it := range items {
		if it.Replace {
			rep++
		} else {
			del++
		}
	}
	var parts []string
	if del > 0 {
		parts = append(parts, fmt.Sprintf("deletes %d", del))
	}
	if rep > 0 {
		parts = append(parts, fmt.Sprintf("replaces %d", rep))
	}
	return "stopped before applying: this deploy " + strings.Join(parts, " and ") + " resource(s). Review them, then confirm to go on"
}
