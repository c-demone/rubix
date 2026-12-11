package deploy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// DefaultKeepVersions is how many deployed versions are kept per diagram
// when the request doesn't say (Settings › Deployed versions kept).
const DefaultKeepVersions = 10

// Version is one successful deploy of a diagram, kept so it can be rolled
// back to. The design itself is VersionRoot/<diagram id>/<File>, a normal .rbx.
type Version struct {
	Number       int       `json:"number"` // 1, 2, 3… per diagram, never reused
	File         string    `json:"file"`   // v0007-20261211T192233Z.rbx
	Time         time.Time `json:"time"`
	DiagramName  string    `json:"diagram_name"`
	Environment  string    `json:"environment,omitempty"`
	Connection   string    `json:"connection"`
	Principal    string    `json:"principal,omitempty"`
	Tenant       string    `json:"tenant,omitempty"`
	Subscription string    `json:"subscription,omitempty"`
	ChangeWindow bool      `json:"change_window,omitempty"`
	// Backup is the state backup taken before this deploy, if it deleted.
	Backup string `json:"backup,omitempty"`
	// Hash of the design (resources and edges), to skip deploys that
	// changed nothing in it.
	Hash string `json:"hash"`
}

// versionsFile lists a diagram's versions, oldest first.
const versionsFile = "versions.json"

var versionsMu sync.Mutex

// designHash identifies a design by what deploys: resources, edges, region,
// environment and target. Layout and timestamps don't count.
func designHash(d *ir.Diagram) string {
	strip := *d
	strip.Resources = make([]ir.Resource, len(d.Resources))
	for i, r := range d.Resources {
		r.Canvas = ir.CanvasPosition{}
		strip.Resources[i] = r
	}
	b, _ := json.Marshal(struct {
		Region      string
		Environment ir.Environment
		Target      *ir.Target
		Resources   []ir.Resource
		Edges       []ir.Edge
	}{strip.Metadata.Region, strip.Metadata.Environment, strip.Metadata.Target, strip.Resources, strip.Edges})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// saveVersion keeps the design a successful deploy applied, unless it's the
// same design as the newest version. Keeps the newest keep (default 10).
func (s *Service) saveVersion(run *Run, sess sessionInfo, changeWindow bool, backup string) (*Version, error) {
	if s.VersionRoot == "" {
		return nil, nil
	}
	d := run.Req.Diagram
	versionsMu.Lock()
	defer versionsMu.Unlock()
	dir := filepath.Join(s.VersionRoot, safeName(d.Metadata.ID))
	list, err := readVersions(dir)
	if err != nil {
		return nil, err
	}
	h := designHash(d)
	if n := len(list); n > 0 && list[n-1].Hash == h {
		return nil, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	num := 1
	if n := len(list); n > 0 {
		num = list[n-1].Number + 1
	}
	now := s.clock().UTC()
	v := Version{Number: num, File: fmt.Sprintf("v%04d-%s.rbx", num, now.Format("20060102T150405Z")), Time: now,
		DiagramName: d.Metadata.Name, Environment: string(d.Metadata.Environment), Connection: run.Req.Connection,
		Principal: sess.Principal, Tenant: sess.Tenant, Subscription: sess.Scope, ChangeWindow: changeWindow, Backup: backup, Hash: h}
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, v.File), append(b, '\n'), 0o600); err != nil {
		return nil, err
	}
	list = append(list, v)
	keep := run.Req.KeepVersions
	if keep <= 0 {
		keep = DefaultKeepVersions
	}
	for len(list) > keep {
		_ = os.Remove(filepath.Join(dir, list[0].File))
		list = list[1:]
	}
	b, err = json.MarshalIndent(list, "", "  ")
	if err != nil {
		return nil, err
	}
	return &v, os.WriteFile(filepath.Join(dir, versionsFile), append(b, '\n'), 0o600)
}

func readVersions(dir string) ([]Version, error) {
	b, err := os.ReadFile(filepath.Join(dir, versionsFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Version
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, fmt.Errorf("reading %s: %w", versionsFile, err)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Number < list[j].Number })
	return list, nil
}

// Versions lists a diagram's deployed versions, newest first.
func (s *Service) Versions(diagramID string) ([]Version, error) {
	out := []Version{}
	if s.VersionRoot == "" {
		return out, nil
	}
	versionsMu.Lock()
	defer versionsMu.Unlock()
	list, err := readVersions(filepath.Join(s.VersionRoot, safeName(diagramID)))
	if err != nil {
		return nil, err
	}
	for i := len(list) - 1; i >= 0; i-- {
		out = append(out, list[i])
	}
	return out, nil
}

// VersionDiagram returns the design a deployed version applied.
func (s *Service) VersionDiagram(diagramID string, number int) (*ir.Diagram, error) {
	list, err := s.Versions(diagramID)
	if err != nil {
		return nil, err
	}
	for _, v := range list {
		if v.Number != number {
			continue
		}
		if strings.ContainsAny(v.File, `/\`) {
			return nil, errors.New("bad version file name")
		}
		b, err := os.ReadFile(filepath.Join(s.VersionRoot, safeName(diagramID), v.File))
		if err != nil {
			return nil, err
		}
		var d ir.Diagram
		return &d, json.Unmarshal(b, &d)
	}
	return nil, fmt.Errorf("no deployed version %d of this diagram", number)
}

// sessionInfo is who a run signed in as (empty before sign-in).
type sessionInfo struct{ Principal, Tenant, Scope string }
