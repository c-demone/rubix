package rules

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Packs are rule packs added to Rubix next to the built-in one:
//
//   - user packs, added in Settings › Rule packs and kept in the data folder
//     (<data>/packs/<slug>.yaml); each can be turned off;
//   - institution packs, put in the machine-wide folder by an administrator
//     (RUBIX_PACKS_DIR adds a second folder); always on and can't be removed in
//     the app.
//
// Review runs the built-in pack plus every pack that is on. A pack that stops
// loading (edited by hand into a mistake) is skipped and listed with its error.
type Packs struct {
	Dir         string   // user packs
	Institution []string // folders of institution packs, the first one winning

	mu     sync.Mutex
	engine *Engine
	err    error
	built  bool
}

// PackInfo describes a pack for Settings.
type PackInfo struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
	Rules       int    `json:"rules"`
	// Source: builtin, user or institution.
	Source  string `json:"source"`
	Enabled bool   `json:"enabled"`
	// Locked packs can't be turned off or removed here.
	Locked bool   `json:"locked"`
	Error  string `json:"error,omitempty"`
}

const (
	SourceBuiltin     = "builtin"
	SourceUser        = "user"
	SourceInstitution = "institution"
	disabledFile      = "disabled.json"
	maxPackBytes      = 1 << 20
)

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug is a pack's file name, from its name.
func Slug(name string) string {
	s := strings.Trim(slugRe.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(s) > 60 {
		s = strings.TrimRight(s[:60], "-")
	}
	if s == "" {
		s = "pack"
	}
	return s
}

type loaded struct {
	info PackInfo
	pack *Pack
}

func readDir(dir, source string, disabled map[string]bool) []loaded {
	if dir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	more, _ := filepath.Glob(filepath.Join(dir, "*.yml"))
	files = append(files, more...)
	sort.Strings(files)
	var out []loaded
	for _, f := range files {
		slug := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(f), ".yaml"), ".yml")
		info := PackInfo{Slug: slug, Name: slug, Source: source, Locked: source == SourceInstitution,
			Enabled: source == SourceInstitution || !disabled[slug]}
		b, err := os.ReadFile(f)
		var p *Pack
		if err == nil {
			p, err = Parse(b)
		}
		if err != nil {
			info.Error = err.Error()
			out = append(out, loaded{info: info})
			continue
		}
		info.Name, info.Version, info.Description, info.Rules = p.Name, p.Version, p.Description, len(p.Rules)
		out = append(out, loaded{info: info, pack: p})
	}
	return out
}

func (s *Packs) disabled() map[string]bool {
	m := map[string]bool{}
	b, err := os.ReadFile(filepath.Join(s.Dir, disabledFile))
	if err == nil {
		var list []string
		_ = json.Unmarshal(b, &list)
		for _, x := range list {
			m[x] = true
		}
	}
	return m
}

func builtinPack() (*Pack, error) { return Parse(builtinYAML) }

// all loads every pack (built-in first, then institution, then user) and
// compiles the enabled ones together, recording packs that fail.
func (s *Packs) all() ([]loaded, *Engine, error) {
	bp, err := builtinPack()
	if err != nil {
		return nil, nil, err
	}
	list := []loaded{{info: PackInfo{Name: bp.Name, Slug: "rubix", Version: bp.Version, Description: bp.Description,
		Rules: len(bp.Rules), Source: SourceBuiltin, Enabled: true, Locked: true}, pack: bp}}
	for _, dir := range s.Institution {
		list = append(list, readDir(dir, SourceInstitution, nil)...)
	}
	list = append(list, readDir(s.Dir, SourceUser, s.disabled())...)

	// Compile one at a time on top of what's already accepted, so a pack with
	// a bad expression or a clashing id is skipped without taking the others
	// down with it.
	accepted := []*Pack{}
	var eng *Engine
	for i := range list {
		l := &list[i]
		if l.pack == nil || !l.info.Enabled {
			continue
		}
		e, err := New(append(append([]*Pack{}, accepted...), l.pack)...)
		if err != nil {
			if l.info.Source == SourceBuiltin {
				return nil, nil, err
			}
			l.info.Error = err.Error()
			continue
		}
		accepted = append(accepted, l.pack)
		eng = e
	}
	return list, eng, nil
}

// List describes every pack.
func (s *Packs) List() ([]PackInfo, error) {
	list, _, err := s.all()
	if err != nil {
		return nil, err
	}
	out := make([]PackInfo, len(list))
	for i, l := range list {
		out[i] = l.info
	}
	return out, nil
}

// Engine is the built-in pack plus every enabled pack that loads, rebuilt
// after a change.
func (s *Packs) Engine() (*Engine, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.built {
		_, s.engine, s.err = s.all()
		s.built = true
	}
	return s.engine, s.err
}

func (s *Packs) changed() {
	s.mu.Lock()
	s.built = false
	s.mu.Unlock()
}

// Install adds a pack from a .yaml/.yml file or a .zip holding one. It is
// checked against the built-in pack and every enabled pack first (format,
// expressions, ids not already used), and refused with the reason.
func (s *Packs) Install(filename string, data []byte) (PackInfo, error) {
	if len(data) > maxPackBytes*8 {
		return PackInfo{}, errors.New("that file is too large for a rule pack")
	}
	yamlBytes := data
	switch ext := strings.ToLower(filepath.Ext(filename)); ext {
	case ".yaml", ".yml":
	case ".zip":
		var err error
		if yamlBytes, err = packFromZip(data); err != nil {
			return PackInfo{}, err
		}
	default:
		return PackInfo{}, fmt.Errorf("a rule pack is a .yaml file, or a .zip with one in it, not %q", ext)
	}
	p, err := Parse(yamlBytes)
	if err != nil {
		return PackInfo{}, err
	}
	slug := Slug(p.Name)
	list, _, err := s.all()
	if err != nil {
		return PackInfo{}, err
	}
	others := []*Pack{}
	for _, l := range list {
		if l.info.Source != SourceUser || l.info.Slug != slug {
			if l.info.Source == SourceInstitution && l.info.Slug == slug {
				return PackInfo{}, fmt.Errorf("%s is an institution pack on this computer and can't be replaced here", p.Name)
			}
			if l.pack != nil && l.info.Enabled && l.info.Error == "" {
				others = append(others, l.pack)
			}
		}
	}
	if _, err := New(append(others, p)...); err != nil {
		return PackInfo{}, err
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return PackInfo{}, err
	}
	if err := os.WriteFile(filepath.Join(s.Dir, slug+".yaml"), yamlBytes, 0o600); err != nil {
		return PackInfo{}, err
	}
	_ = s.setDisabled(slug, false)
	s.changed()
	return PackInfo{Name: p.Name, Slug: slug, Version: p.Version, Description: p.Description, Rules: len(p.Rules),
		Source: SourceUser, Enabled: true}, nil
}

func packFromZip(data []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("reading the .zip: %w", err)
	}
	var found *zip.File
	for _, f := range zr.File {
		n := strings.ToLower(f.Name)
		if f.FileInfo().IsDir() || strings.HasPrefix(filepath.Base(n), ".") || strings.Contains(n, "__macosx") {
			continue
		}
		if strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml") {
			if found != nil {
				return nil, errors.New("the .zip has more than one .yaml file: a pack is one file")
			}
			found = f
		}
	}
	if found == nil {
		return nil, errors.New("the .zip has no .yaml rule pack in it")
	}
	rc, err := found.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	b, err := io.ReadAll(io.LimitReader(rc, maxPackBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxPackBytes {
		return nil, errors.New("the rule pack in the .zip is larger than 1 MB")
	}
	return b, nil
}

// SetEnabled turns a user pack on or off.
func (s *Packs) SetEnabled(slug string, on bool) error {
	if err := s.userPack(slug); err != nil {
		return err
	}
	if err := s.setDisabled(slug, !on); err != nil {
		return err
	}
	s.changed()
	return nil
}

// Remove deletes a user pack.
func (s *Packs) Remove(slug string) error {
	if err := s.userPack(slug); err != nil {
		return err
	}
	for _, ext := range []string{".yaml", ".yml"} {
		if err := os.Remove(filepath.Join(s.Dir, slug+ext)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	_ = s.setDisabled(slug, false)
	s.changed()
	return nil
}

func (s *Packs) userPack(slug string) error {
	for _, ext := range []string{".yaml", ".yml"} {
		if Slug(slug) == slug {
			if _, err := os.Stat(filepath.Join(s.Dir, slug+ext)); err == nil {
				return nil
			}
		}
	}
	return fmt.Errorf("no rule pack %q of yours here (the built-in and institution packs can't be changed)", slug)
}

func (s *Packs) setDisabled(slug string, off bool) error {
	m := s.disabled()
	if off {
		m[slug] = true
	} else {
		delete(m, slug)
	}
	list := make([]string, 0, len(m))
	for k := range m {
		list = append(list, k)
	}
	sort.Strings(list)
	b, _ := json.Marshal(list)
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Dir, disabledFile), b, 0o600)
}
