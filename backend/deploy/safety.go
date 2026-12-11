package deploy

import (
	"bufio"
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
)

// ErrProductionDeletes: a production deploy whose plan deletes or replaces
// something. Its resource groups are locked against deletion, so Azure would
// refuse partway through; it stops before applying instead.
var ErrProductionDeletes = errors.New("this diagram is production and this deploy would delete or replace what's listed, " +
	"which its delete locks don't allow: nothing was changed. To make this change, take the diagram out of production " +
	"and deploy (that removes the locks), deploy the change, then put it back in production")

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
	// Names sort by time; drop the oldest past the limit.
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".tfstate") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > keepBackups {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
	return path, nil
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
	Backup  string   `json:"backup,omitempty"` // the state backup taken first
	Status  Status   `json:"status"`
	Error   string   `json:"error,omitempty"`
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
