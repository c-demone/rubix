package state

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Version is one earlier (or the current) state of a key.
type Version struct {
	// ID names the version: a file name locally, a blob version id in Azure.
	ID        string    `json:"id"`
	Serial    int64     `json:"serial"`
	WrittenBy string    `json:"written_by,omitempty"`
	WrittenAt time.Time `json:"written_at"`
	Current   bool      `json:"current,omitempty"`
}

// Versioned stores keep earlier states that can be restored.
type Versioned interface {
	Versions(key string) ([]Version, error)
	// Version returns the stored (encrypted) bytes of one version.
	Version(key, id string) ([]byte, error)
}

// Locker stores can say who holds a key's lock and break it.
type Locker interface {
	Holder(key string) (LockInfo, bool, error)
	BreakLock(key string) error
}

// keepHistory is how many earlier states the local store keeps per key.
const keepHistory = 20

func (l *Local) historyDir(key string) string { return filepath.Join(l.Dir, "history", key) }

// keepPrevious copies the current state of key into its history before it's
// replaced, and drops the oldest past keepHistory. The copies are the
// encrypted files as they were.
func (l *Local) keepPrevious(key string) {
	raw, err := l.Raw(key)
	if err != nil || raw == nil {
		return
	}
	e, err := Parse(raw)
	if err != nil {
		return
	}
	dir := l.historyDir(key)
	name := e.WrittenAt.UTC().Format("20060102T150405Z") + fmt.Sprintf("-%d", e.Serial) + Ext
	if err := writeAtomic(filepath.Join(dir, name), raw); err != nil {
		return
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*"+Ext))
	sort.Strings(files)
	for len(files) > keepHistory {
		_ = os.Remove(files[0])
		files = files[1:]
	}
}

// Versions lists the current state and the kept earlier ones, newest first.
func (l *Local) Versions(key string) ([]Version, error) {
	if !ValidKey(key) {
		return nil, fmt.Errorf("invalid state key %q", key)
	}
	var out []Version
	if raw, err := l.Raw(key); err != nil {
		return nil, err
	} else if raw != nil {
		if e, err := Parse(raw); err == nil {
			out = append(out, Version{ID: "current", Serial: e.Serial, WrittenBy: e.WrittenBy, WrittenAt: e.WrittenAt, Current: true})
		}
	}
	files, _ := filepath.Glob(filepath.Join(l.historyDir(key), "*"+Ext))
	sort.Sort(sort.Reverse(sort.StringSlice(files)))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		if e, err := Parse(raw); err == nil {
			out = append(out, Version{ID: filepath.Base(f), Serial: e.Serial, WrittenBy: e.WrittenBy, WrittenAt: e.WrittenAt})
		}
	}
	return out, nil
}

// Version reads one kept state.
func (l *Local) Version(key, id string) ([]byte, error) {
	if id == "current" {
		return l.Raw(key)
	}
	if !ValidKey(key) || id != filepath.Base(id) || !strings.HasSuffix(id, Ext) || strings.Contains(id, "..") {
		return nil, fmt.Errorf("invalid version %q", id)
	}
	return os.ReadFile(filepath.Join(l.historyDir(key), id))
}

// Versions lists the blob's versions (blob versioning must be on), newest
// first; the current one is marked.
func (a *Azure) Versions(key string) ([]Version, error) {
	if !ValidKey(key) {
		return nil, fmt.Errorf("invalid state key %q", key)
	}
	q := "restype=container&comp=list&include=versions,metadata&prefix=" + url.QueryEscape(key+Ext)
	resp, b, err := a.do(http.MethodGet, "", q, nil, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, statusErr("listing state versions", resp, b)
	}
	var list struct {
		Blobs []struct {
			Name             string `xml:"Name"`
			VersionID        string `xml:"VersionId"`
			IsCurrentVersion bool   `xml:"IsCurrentVersion"`
			Properties       struct {
				LastModified string `xml:"Last-Modified"`
			} `xml:"Properties"`
		} `xml:"Blobs>Blob"`
	}
	if err := xml.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("reading the version list: %w", err)
	}
	var out []Version
	for _, x := range list.Blobs {
		if x.Name != key+Ext || x.VersionID == "" {
			continue
		}
		v := Version{ID: x.VersionID, Current: x.IsCurrentVersion}
		v.WrittenAt, _ = time.Parse(time.RFC1123, x.Properties.LastModified)
		if raw, err := a.Version(key, x.VersionID); err == nil {
			if e, err := Parse(raw); err == nil {
				v.Serial, v.WrittenBy, v.WrittenAt = e.Serial, e.WrittenBy, e.WrittenAt
			}
		}
		out = append(out, v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		if !out[i].WrittenAt.Equal(out[j].WrittenAt) {
			return out[i].WrittenAt.After(out[j].WrittenAt)
		}
		return out[i].Serial > out[j].Serial
	})
	if len(out) > 50 {
		out = out[:50]
	}
	return out, nil
}

// Version reads one blob version.
func (a *Azure) Version(key, id string) ([]byte, error) {
	if !ValidKey(key) || strings.ContainsAny(id, "/?&") {
		return nil, fmt.Errorf("invalid version %q", id)
	}
	resp, b, err := a.do(http.MethodGet, key+Ext, "versionid="+url.QueryEscape(id), nil, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, statusErr("reading a state version", resp, b)
	}
	return b, nil
}

// Holder says who holds the lock, from the lock blob's lease and metadata.
func (a *Azure) Holder(key string) (LockInfo, bool, error) {
	resp, _, err := a.do(http.MethodHead, key+".lock", "", nil, nil)
	if err != nil {
		return LockInfo{}, false, err
	}
	if resp.StatusCode == http.StatusNotFound || resp.Header.Get("x-ms-lease-state") != "leased" {
		return LockInfo{}, false, nil
	}
	return a.holder(key + ".lock"), true, nil
}

// BreakLock breaks the lease at once: for a lock left by a run that can't
// release it, such as a laptop that went to sleep mid-run. Break only a lock
// you know is stale: a run that is still going would carry on unlocked.
func (a *Azure) BreakLock(key string) error {
	resp, b, err := a.do(http.MethodPut, key+".lock", "comp=lease", nil, map[string]string{
		"x-ms-lease-action": "break", "x-ms-lease-break-period": "0"})
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusConflict {
		return statusErr("breaking the state lock", resp, b)
	}
	return nil
}

// Holder is the lock this process holds (local locks live in memory).
func (l *Local) Holder(key string) (LockInfo, bool, error) {
	h, ok := l.Held(key)
	return h, ok, nil
}

// BreakLock releases a local lock left behind.
func (l *Local) BreakLock(key string) error { return l.Unlock(key, "") }

// ErrNoVersions means the store keeps no earlier states.
var ErrNoVersions = errors.New("this state store keeps no earlier versions")

// Restore makes an earlier version the current state: it's decrypted,
// given a serial above the current one (so the engine treats it as the
// newest), and written as a new state. The state it replaces stays as a
// version, so a restore can itself be undone. It refuses a version from a
// different deployment (lineage).
func Restore(st Store, key, id, who string) (int64, error) {
	vs, ok := st.(Versioned)
	if !ok {
		return 0, ErrNoVersions
	}
	keys := keysOf(st)
	raw, err := vs.Version(key, id)
	if err != nil {
		return 0, err
	}
	plain, _, err := Open(raw, keys)
	if err != nil {
		return 0, err
	}
	cur, err := st.Get(key)
	if err != nil {
		return 0, err
	}
	var doc map[string]any
	if err := json.Unmarshal(plain, &doc); err != nil {
		return 0, err
	}
	serial, lineage := serialOf(plain)
	if cur != nil {
		cs, cl := serialOf(cur)
		if cl != lineage {
			return 0, fmt.Errorf("that version belongs to another deployment (lineage %s, current %s)", lineage, cl)
		}
		if cs >= serial {
			serial = cs
		}
	}
	doc["serial"] = serial + 1
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return 0, err
	}
	return serial + 1, st.Put(key, out, who)
}

func keysOf(st Store) Keys {
	switch s := st.(type) {
	case *Local:
		return s.Keys
	case *Azure:
		return s.Keys
	}
	return nil
}
