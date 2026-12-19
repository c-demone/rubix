package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Ext is the file extension of an encrypted state.
const Ext = ".rbxstate"

// LocalKEK is the name of the keychain KEK for state kept on this computer.
const LocalKEK = "local"

// Local keeps encrypted state in a folder on this computer, one file per
// key (a diagram and the connection it deploys with), 0600 in a 0700 folder.
type Local struct {
	Dir  string
	Keys *Keychain
	Now  func() time.Time // tests

	mu    sync.Mutex
	locks map[string]LockInfo
}

// LockInfo is the engine's lock description (its JSON field names).
type LockInfo struct {
	ID        string    `json:"ID"`
	Operation string    `json:"Operation,omitempty"`
	Who       string    `json:"Who,omitempty"`
	Version   string    `json:"Version,omitempty"`
	Created   time.Time `json:"Created,omitempty"`
	Path      string    `json:"Path,omitempty"`
	Info      string    `json:"Info,omitempty"`
}

// ErrLocked is returned by Lock when someone else holds the lock.
type ErrLocked struct{ Held LockInfo }

func (e *ErrLocked) Error() string {
	return fmt.Sprintf("state is locked by %s since %s (%s)", e.Held.Who, e.Held.Created.Format(time.RFC3339), e.Held.Operation)
}

var keyRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,200}$`)

// ValidKey reports whether key can name a state (a file or blob name).
func ValidKey(key string) bool { return keyRe.MatchString(key) && !strings.Contains(key, "..") }

// Store keeps encrypted state: on this computer (Local) or in Azure Storage
// (Azure). Every method works on plain state; encryption happens inside.
type Store interface {
	// Raw is the stored (encrypted) bytes, nil when there's no state.
	Raw(key string) ([]byte, error)
	Get(key string) ([]byte, error)
	Put(key string, plain []byte, writtenBy string) error
	Delete(key string) error
	Lock(key string, info LockInfo) error
	// Unlock releases the lock if id holds it ("" releases this process's).
	Unlock(key, id string) error
	// Held is the lock this process holds on key, if any.
	Held(key string) (LockInfo, bool)
	// Where says where the state is, for the log.
	Where() string
}

// Where is "on this computer".
func (l *Local) Where() string { return "encrypted on this computer (key in your OS keychain)" }

func (l *Local) path(key string) (string, error) {
	if !ValidKey(key) {
		return "", fmt.Errorf("invalid state key %q", key)
	}
	return filepath.Join(l.Dir, key+Ext), nil
}

func (l *Local) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

// Raw returns the stored (encrypted) bytes, or nil when there's no state.
func (l *Local) Raw(key string) ([]byte, error) {
	p, err := l.path(key)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

// Get decrypts the state for key; nil when there's none.
func (l *Local) Get(key string) ([]byte, error) {
	b, err := l.Raw(key)
	if err != nil || b == nil {
		return nil, err
	}
	plain, _, err := Open(b, l.Keys)
	return plain, err
}

// Put encrypts and stores a state, replacing the file atomically.
func (l *Local) Put(key string, plain []byte, writtenBy string) error {
	p, err := l.path(key)
	if err != nil {
		return err
	}
	kek, err := l.Keys.Get(LocalKEK, true)
	if err != nil {
		return err
	}
	blob, err := Seal(plain, kek, writtenBy, l.now())
	if err != nil {
		return err
	}
	l.keepPrevious(key)
	return writeAtomic(p, blob)
}

// Delete removes the state for key.
func (l *Local) Delete(key string) error {
	p, err := l.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// Keys lists the keys with stored state.
func (l *Local) List() ([]string, error) {
	ents, err := os.ReadDir(l.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, e := range ents {
		if k, ok := strings.CutSuffix(e.Name(), Ext); ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys, nil
}

// Lock takes the state lock for key. Locks live in rubixd's memory: one
// rubixd uses a data folder, and a crash releases them.
func (l *Local) Lock(key string, info LockInfo) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if held, ok := l.locks[key]; ok && held.ID != info.ID {
		return &ErrLocked{Held: held}
	}
	if l.locks == nil {
		l.locks = map[string]LockInfo{}
	}
	l.locks[key] = info
	return nil
}

// Unlock releases the lock if id holds it ("" releases any holder).
func (l *Local) Unlock(key, id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	held, ok := l.locks[key]
	if !ok {
		return nil
	}
	if id != "" && held.ID != id {
		return &ErrLocked{Held: held}
	}
	delete(l.locks, key)
	return nil
}

// Held returns who holds the lock for key, if anyone.
func (l *Local) Held(key string) (LockInfo, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	h, ok := l.locks[key]
	return h, ok
}

// serialOf reads the serial and lineage from a plain state.
func serialOf(plain []byte) (int64, string) {
	var m struct {
		Serial  int64  `json:"serial"`
		Lineage string `json:"lineage"`
	}
	_ = json.Unmarshal(plain, &m)
	return m.Serial, m.Lineage
}

// Import encrypts a plain state file (state Rubix kept before encryption)
// into key and removes the plain file and the engine's .backup next to it.
// When the store already has newer state for key, the plain file is only
// removed. It reports whether anything was imported or removed.
func (l *Local) Import(key, plainPath, writtenBy string) (bool, error) {
	plain, err := os.ReadFile(plainPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if len(strings.TrimSpace(string(plain))) > 0 {
		current, err := l.Get(key)
		if err != nil {
			return false, err
		}
		ps, pl := serialOf(plain)
		cs, cl := serialOf(current)
		if current == nil || pl != cl || ps > cs {
			if current != nil && pl != cl {
				return false, fmt.Errorf("%s belongs to a different deployment (lineage %s) than the encrypted state (lineage %s); move it away and run again", plainPath, pl, cl)
			}
			if err := l.Put(key, plain, writtenBy); err != nil {
				return false, err
			}
		}
	}
	for _, p := range []string{plainPath, plainPath + ".backup"} {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return true, err
		}
	}
	return true, nil
}

// EncryptFile seals a plain state file in place as <name>.rbxstate and
// removes the plain file. Used for state backups kept before encryption.
func (l *Local) EncryptFile(plainPath string) (string, error) {
	plain, err := os.ReadFile(plainPath)
	if err != nil {
		return "", err
	}
	kek, err := l.Keys.Get(LocalKEK, true)
	if err != nil {
		return "", err
	}
	blob, err := Seal(plain, kek, "", l.now())
	if err != nil {
		return "", err
	}
	out := strings.TrimSuffix(plainPath, filepath.Ext(plainPath)) + Ext
	if err := writeAtomic(out, blob); err != nil {
		return "", err
	}
	return out, os.Remove(plainPath)
}

// EncryptBackups encrypts every plain *.tfstate under root (one folder per
// diagram) and returns how many it encrypted.
func (l *Local) EncryptBackups(root string) (int, error) {
	files, _ := filepath.Glob(filepath.Join(root, "*", "*.tfstate"))
	n := 0
	for _, f := range files {
		if _, err := l.EncryptFile(f); err != nil {
			return n, fmt.Errorf("%s: %w", f, err)
		}
		n++
	}
	return n, nil
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
