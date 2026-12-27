// Package chats keeps the assistant's conversations on this computer, one
// file per chat, by diagram. They hold what was said and which steps ran,
// never a key: keys stay in the OS keychain and aren't part of a chat.
package chats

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

var (
	ErrNotFound = errors.New("no such chat")
	ErrBad      = errors.New("not a chat Rubix can keep")
)

// maxItems keeps a runaway conversation from growing without end.
const maxItems = 5000

// Item is one line of a chat, as the app shows it: words from either side,
// a tool step or an error.
type Item struct {
	Kind          string `json:"kind"`
	Text          string `json:"text,omitempty"`
	Tool          string `json:"tool,omitempty"`
	Failed        bool   `json:"failed,omitempty"`
	Proposal      string `json:"proposal,omitempty"`
	DraftProblems int    `json:"draftProblems,omitempty"`
}

// Usage is the tokens a chat has used.
type Usage struct {
	Input  int `json:"input"`
	Output int `json:"output"`
}

// Chat is one conversation about one diagram.
type Chat struct {
	ID        string    `json:"id"`
	DiagramID string    `json:"diagram_id"`
	Title     string    `json:"title"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
	Items     []Item    `json:"items"`
	Usage     Usage     `json:"usage"`
}

// Summary is a chat in a list, without its words.
type Summary struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Updated time.Time `json:"updated"`
}

// Store keeps chats in Dir/<diagram>/<chat id>.json, readable by this user only.
type Store struct {
	Dir string
	Now func() time.Time // for tests

	mu sync.Mutex
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

var validID = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// folder is a diagram's folder. The prefix keeps an ID from being a name the
// system reserves; other characters are escaped, so two diagrams never share one.
func (s *Store) folder(diagram string) (string, error) {
	if diagram == "" || len(diagram) > 100 {
		return "", ErrBad
	}
	var b strings.Builder
	b.WriteString("d-")
	for _, c := range []byte(diagram) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "_%02x", c)
		}
	}
	return filepath.Join(s.Dir, b.String()), nil
}

func (s *Store) path(diagram, id string) (string, error) {
	dir, err := s.folder(diagram)
	if err != nil || !validID.MatchString(id) {
		return "", ErrBad
	}
	return filepath.Join(dir, id+".json"), nil
}

func read(path string) (*Chat, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var c Chat
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// Save writes a chat, replacing its earlier version, and stamps its times.
func (s *Store) Save(c Chat) (Summary, error) {
	p, err := s.path(c.DiagramID, c.ID)
	if err != nil {
		return Summary{}, err
	}
	if len(c.Items) == 0 || len(c.Items) > maxItems {
		return Summary{}, ErrBad
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c.Updated = s.now()
	c.Created = c.Updated
	if old, err := read(p); err == nil {
		c.Created = old.Created
	}
	b, err := json.Marshal(c)
	if err != nil {
		return Summary{}, err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return Summary{}, err
	}
	// Write beside it, then swap, so a crash can't leave half a chat.
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return Summary{}, err
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return Summary{}, err
	}
	return Summary{ID: c.ID, Title: c.Title, Updated: c.Updated}, nil
}

// List gives a diagram's chats, newest first. A file that can't be read is left out.
func (s *Store) List(diagram string) ([]Summary, error) {
	dir, err := s.folder(diagram)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Summary{}
	for _, f := range chatFiles(dir) {
		if c, err := read(f); err == nil {
			out = append(out, Summary{ID: c.ID, Title: c.Title, Updated: c.Updated})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out, nil
}

// chatFiles lists the chats in a diagram's folder. It reads the folder rather
// than matching a pattern, since the path to it may hold [ or *.
func chatFiles(dir string) []string {
	ents, _ := os.ReadDir(dir)
	var out []string
	for _, e := range ents {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// Get reads one chat.
func (s *Store) Get(diagram, id string) (*Chat, error) {
	p, err := s.path(diagram, id)
	if err != nil {
		return nil, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return read(p)
}

// Delete removes one chat.
func (s *Store) Delete(diagram, id string) error {
	p, err := s.path(diagram, id)
	if err != nil {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(p); errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	_ = os.Remove(filepath.Dir(p)) // only if it's empty now
	return nil
}

// Clear removes every chat of every diagram.
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(s.Dir)
}

// Prune removes chats nobody has added to for the given number of days, and
// says how many went. Less than a day does nothing: Clear is for removing all.
func (s *Store) Prune(days int) (int, error) {
	if days < 1 {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cut := s.now().AddDate(0, 0, -days)
	var files []string
	dirs, _ := os.ReadDir(s.Dir)
	for _, d := range dirs {
		if d.IsDir() {
			files = append(files, chatFiles(filepath.Join(s.Dir, d.Name()))...)
		}
	}
	n := 0
	for _, f := range files {
		c, err := read(f)
		if err != nil || !c.Updated.Before(cut) {
			continue
		}
		if err := os.Remove(f); err != nil {
			return n, err
		}
		n++
		_ = os.Remove(filepath.Dir(f))
	}
	return n, nil
}
