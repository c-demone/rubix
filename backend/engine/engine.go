// Package engine chooses and checks the infrastructure-as-code engine Rubix
// runs: OpenTofu (the default) or Terraform, during the transition. Both read
// the same configuration and state; Rubix needs version 1.11 or later of
// either (ephemeral resources and write-only attributes).
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/versions"
)

// Kind is an engine.
type Kind string

const (
	OpenTofu  Kind = "tofu"
	Terraform Kind = "terraform"
)

// Min is the oldest version Rubix runs, for either engine.
const Min = versions.EngineMin

// Label is the engine's product name.
func (k Kind) Label() string {
	if k == Terraform {
		return "Terraform"
	}
	return "OpenTofu"
}

// Install says how to get the engine.
func (k Kind) Install() string {
	if k == Terraform {
		return "install Terraform " + minShort + " or later (https://developer.hashicorp.com/terraform/install, or brew install hashicorp/tap/terraform)"
	}
	return "install OpenTofu " + minShort + " or later (https://opentofu.org/docs/intro/install/, or brew install opentofu)"
}

const minShort = "1.11"

// Config is what Settings › Engine saves.
type Config struct {
	Engine Kind `json:"engine"`
	// Path is the engine's binary; "" looks it up on PATH.
	Path string `json:"path,omitempty"`
}

// Status is the result of checking the configured engine.
type Status struct {
	Engine Kind   `json:"engine"`
	Label  string `json:"label"`
	Path   string `json:"path,omitempty"` // as configured
	Bin    string `json:"bin,omitempty"`  // the binary found
	// Version is the engine's own version line, e.g. "OpenTofu v1.11.2".
	Version string `json:"version,omitempty"`
	Min     string `json:"min"`
	OK      bool   `json:"ok"`
	// Message says what's wrong and what to do; "" when OK.
	Message string `json:"message,omitempty"`
	// Demo: rubixd runs in demo mode, which needs no engine.
	Demo bool `json:"demo,omitempty"`
}

// Store keeps the engine choice in a small JSON file in the data folder.
type Store struct {
	File string
	// Run returns `<bin> version` output; tests replace it.
	Run func(ctx context.Context, bin string) (string, error)

	mu  sync.Mutex
	cfg Config
}

// Open reads the saved choice; a missing file means OpenTofu on PATH.
func Open(file string) (*Store, error) {
	s := &Store{File: file, cfg: Config{Engine: OpenTofu}}
	b, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if c.Engine != Terraform {
		c.Engine = OpenTofu
	}
	s.cfg = c
	return s, nil
}

// Get returns the current choice.
func (s *Store) Get() Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// Set saves a new choice.
func (s *Store) Set(c Config) error {
	switch c.Engine {
	case OpenTofu, Terraform:
	default:
		return fmt.Errorf("unknown engine %q: use tofu or terraform", c.Engine)
	}
	c.Path = strings.TrimSpace(c.Path)
	if c.Path != "" && !filepath.IsAbs(c.Path) {
		return errors.New("the engine path must be absolute, or empty to use PATH")
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.File), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(s.File, b, 0o600); err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg = c
	s.mu.Unlock()
	return nil
}

// Bin is the binary to run: the configured path, else the engine found on
// PATH or in a usual install folder, else just its name.
func (s *Store) Bin() string {
	c := s.Get()
	if c.Path != "" {
		return c.Path
	}
	if p, err := find(string(c.Engine)); err == nil {
		return p
	}
	return string(c.Engine)
}

// Extra are folders searched after PATH. An app opened from the macOS
// Finder or Dock gets a short PATH without Homebrew's folders.
var Extra = []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin"}

func find(name string) (string, error) {
	p, err := exec.LookPath(name)
	if err == nil || runtime.GOOS == "windows" {
		return p, err
	}
	dirs := append([]string{}, Extra...)
	if home, herr := os.UserHomeDir(); herr == nil {
		dirs = append(dirs, filepath.Join(home, ".local", "bin"), filepath.Join(home, "bin"))
	}
	for _, d := range dirs {
		if p, ferr := exec.LookPath(filepath.Join(d, name)); ferr == nil {
			return p, nil
		}
	}
	return "", err
}

// Check finds the engine and checks its version.
func (s *Store) Check(ctx context.Context) Status {
	c := s.Get()
	st := Status{Engine: c.Engine, Label: c.Engine.Label(), Path: c.Path, Min: Min}
	bin, err := exec.LookPath(s.Bin())
	if err != nil && c.Path == "" {
		bin, err = find(string(c.Engine))
	}
	if err != nil {
		where := "on your PATH"
		if c.Path != "" {
			where = "at " + c.Path
		}
		st.Message = fmt.Sprintf("%s wasn't found %s: %s, or set its path in Settings › Engine.", st.Label, where, c.Engine.Install())
		return st
	}
	st.Bin = bin
	run := s.Run
	if run == nil {
		run = versionOutput
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := run(ctx, bin)
	if err != nil {
		st.Message = fmt.Sprintf("%s at %s didn't report its version (%v).", st.Label, bin, err)
		return st
	}
	product, ver, ok := Parse(out)
	if !ok {
		st.Message = fmt.Sprintf("couldn't read a version from %s's output.", bin)
		return st
	}
	st.Version = product + " v" + ver
	if !strings.EqualFold(product, c.Engine.Label()) {
		st.Message = fmt.Sprintf("%s is %s, not %s: pick %s in Settings › Engine, or point it at the %s binary.", bin, product, st.Label, product, st.Label)
		return st
	}
	if Less(ver, Min) {
		st.Message = fmt.Sprintf("%s %s is too old: Rubix needs %s or later. %s.", st.Label, ver, minShort, upper(c.Engine.Install()))
		return st
	}
	st.OK = true
	return st
}

// Err is the check as an error, nil when the engine is usable.
func (st Status) Err() error {
	if st.OK {
		return nil
	}
	return errors.New(st.Message)
}

func versionOutput(ctx context.Context, bin string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, "version")
	cmd.Env = append(os.Environ(), "CHECKPOINT_DISABLE=1")
	out, err := cmd.Output()
	return string(out), err
}

var versionLine = regexp.MustCompile(`(?m)^(OpenTofu|Terraform) v(\d+\.\d+\.\d+)`)

// Parse reads the product and version from `tofu version` or
// `terraform version` output ("OpenTofu v1.11.2", "Terraform v1.11.0").
func Parse(out string) (product, version string, ok bool) {
	m := versionLine.FindStringSubmatch(out)
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// Less compares two x.y.z versions.
func Less(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		x, y := part(pa, i), part(pb, i)
		if x != y {
			return x < y
		}
	}
	return false
}

func part(p []string, i int) int {
	if i >= len(p) {
		return 0
	}
	n, _ := strconv.Atoi(p[i])
	return n
}

func upper(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
