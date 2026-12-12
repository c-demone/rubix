// Package icons downloads Microsoft's Azure Architecture Icons on the user's
// request and keeps them in the data folder. Rubix never ships the icons:
// Microsoft's terms allow them in diagrams and documentation, not in an
// installer. Only the SVGs Rubix draws are kept, unmodified.
package icons

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// PageURL is Microsoft's Azure icons page, which links the current pack.
const PageURL = "https://learn.microsoft.com/en-us/azure/architecture/icons/"

// FallbackURL is the last pack link Rubix knew of, used when the page can't
// be read or no longer has a link Rubix recognises.
const FallbackURL = "https://arch-center.azureedge.net/icons/Azure_Public_Service_Icons_V25.zip"

// TermsURL is where Microsoft's icon terms are.
const TermsURL = PageURL

// MaxPack caps a download or import (the pack is about 10 MB).
const MaxPack = 100 << 20

var packLink = regexp.MustCompile(`https://[A-Za-z0-9.:\-/]+/Azure_Public_Service_Icons_V(\d+)\.zip`)

// Kinds maps each Rubix icon kind to the pack file it uses: the first file
// whose base name ends with one of the names (case-insensitive), after the
// numeric prefix and "icon-service-". Kinds with no match keep Rubix's glyph.
var Kinds = map[string][]string{
	"rg":        {"Resource-Groups"},
	"vnet":      {"Virtual-Networks"},
	"subnet":    {"Subnet"},
	"nsg":       {"Network-Security-Groups"},
	"vm":        {"Virtual-Machine", "Virtual-Machines"},
	"vmss":      {"VM-Scale-Sets", "Virtual-Machine-Scale-Sets"},
	"disk":      {"Disks"},
	"lb":        {"Load-Balancers"},
	"nat":       {"NAT"},
	"rt":        {"Route-Tables"},
	"afw":       {"Firewalls"},
	"bas":       {"Bastions"},
	"pe":        {"Private-Endpoints", "Private-Endpoint"},
	"dns":       {"DNS-Private-Zones", "DNS-Zones"},
	"storage":   {"Storage-Accounts"},
	"fileshare": {"Azure-Fileshares", "File-Shares"},
	"lustre":    {"Azure-Managed-Lustre", "Managed-Lustre"},
	"sql":       {"SQL-Database"},
	"keyvault":  {"Key-Vaults"},
	"log":       {"Log-Analytics-Workspaces"},
	"aks":       {"Kubernetes-Services"},
	"appgw":     {"Application-Gateways"},
	"id":        {"Managed-Identities"},
	"entra":     {"Users", "Entra-ID"},
	"xvnet":     {"Virtual-Networks"},
}

// Pack is what's installed.
type Pack struct {
	Version string            `json:"version"`          // "V25", or "imported"
	Files   map[string]string `json:"files"`            // kind → file name in the pack folder
	Missing []string          `json:"missing"`          // kinds with no match
	Source  string            `json:"source,omitempty"` // the URL it came from, or "file"
}

// Store keeps one pack under Dir (the data folder's icons/azure).
type Store struct {
	Dir    string
	Client *http.Client // nil: http.DefaultClient, which honours HTTPS_PROXY
	Page   string       // "" means PageURL
}

func (s *Store) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return http.DefaultClient
}

// Installed returns the installed pack, or nil.
func (s *Store) Installed() (*Pack, error) {
	b, err := os.ReadFile(filepath.Join(s.Dir, "pack.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Pack
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// SVGs returns the installed pack's icons, kind → SVG text.
func (s *Store) SVGs() (map[string]string, error) {
	p, err := s.Installed()
	if err != nil || p == nil {
		return nil, err
	}
	out := map[string]string{}
	for kind, f := range p.Files {
		b, err := os.ReadFile(filepath.Join(s.Dir, "files", f))
		if err == nil {
			out[kind] = string(b)
		}
	}
	return out, nil
}

// Latest finds the current pack's link on Microsoft's page, or FallbackURL.
func (s *Store) Latest(ctx context.Context) (url, version string) {
	page := s.Page
	if page == "" {
		page = PageURL
	}
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, page, nil); err == nil {
		if resp, err := s.client().Do(req); err == nil {
			defer resp.Body.Close()
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			if m := packLink.FindSubmatch(b); resp.StatusCode == http.StatusOK && m != nil {
				return string(m[0]), "V" + string(m[1])
			}
		}
	}
	m := packLink.FindStringSubmatch(FallbackURL)
	return FallbackURL, "V" + m[1]
}

// Download fetches the current pack and installs it.
func (s *Store) Download(ctx context.Context) (*Pack, error) {
	url, version := s.Latest(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("couldn't download the icon pack: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("couldn't download the icon pack: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, MaxPack+1))
	if err != nil {
		return nil, fmt.Errorf("couldn't download the icon pack: %w", err)
	}
	return s.Install(b, version, url)
}

// Install unpacks a pack zip (downloaded, or a file the user picked): it
// must hold SVGs, and only the ones Rubix maps to a kind are kept. The
// previous pack is replaced only once the new one is complete.
func (s *Store) Install(zipBytes []byte, version, source string) (*Pack, error) {
	if len(zipBytes) > MaxPack {
		return nil, errors.New("that file is too big to be the Azure icon pack")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, errors.New("that isn't a zip file")
	}
	svgs := map[string]*zip.File{} // base name → file
	for _, f := range zr.File {
		base := path.Base(f.Name)
		if strings.EqualFold(path.Ext(base), ".svg") && !f.FileInfo().IsDir() && f.UncompressedSize64 < 1<<20 {
			if _, dup := svgs[base]; !dup {
				svgs[base] = f
			}
		}
	}
	if len(svgs) == 0 {
		return nil, errors.New("that zip has no SVG icons in it")
	}
	if version == "" {
		version = "imported"
		for _, f := range zr.File {
			if m := regexp.MustCompile(`(?i)_V(\d+)`).FindStringSubmatch(f.Name); m != nil {
				version = "V" + m[1]
				break
			}
		}
	}
	p := Manifest(sortedKeys(svgs))
	p.Version, p.Source = version, source

	if err := os.MkdirAll(filepath.Dir(s.Dir), 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(s.Dir), ".icons-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(filepath.Join(tmp, "files"), 0o700); err != nil {
		return nil, err
	}
	kept := map[string]bool{}
	for _, name := range p.Files {
		if kept[name] {
			continue
		}
		kept[name] = true
		rc, err := svgs[name].Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		if err != nil {
			return nil, err
		}
		if !bytes.Contains(b, []byte("<svg")) {
			return nil, fmt.Errorf("%s isn't an SVG", name)
		}
		if err := os.WriteFile(filepath.Join(tmp, "files", name), b, 0o600); err != nil {
			return nil, err
		}
	}
	meta, _ := json.MarshalIndent(p, "", "  ")
	if err := os.WriteFile(filepath.Join(tmp, "pack.json"), meta, 0o600); err != nil {
		return nil, err
	}
	if err := os.RemoveAll(s.Dir); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, s.Dir); err != nil {
		return nil, err
	}
	return &p, nil
}

// Remove deletes the installed pack.
func (s *Store) Remove() error { return os.RemoveAll(s.Dir) }

// Manifest matches pack file names to kinds (see Kinds).
func Manifest(files []string) Pack {
	stem := func(f string) string {
		f = strings.TrimSuffix(strings.ToLower(f), ".svg")
		if i := strings.Index(f, "icon-service-"); i >= 0 {
			f = f[i+len("icon-service-"):]
		}
		return f
	}
	p := Pack{Files: map[string]string{}, Missing: []string{}}
	for _, kind := range sortedKeys(Kinds) {
		found := ""
		for _, want := range Kinds[kind] {
			for _, f := range files {
				if stem(f) == strings.ToLower(want) {
					found = f
					break
				}
			}
			if found != "" {
				break
			}
		}
		if found == "" {
			p.Missing = append(p.Missing, kind)
		} else {
			p.Files[kind] = found
		}
	}
	return p
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
