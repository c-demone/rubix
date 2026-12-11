package icons

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// fixture is a pack laid out like Microsoft's: folders per category, file
// names with a number and icon-service-, plus files Rubix doesn't use.
func fixture(t *testing.T, names ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, n := range names {
		f, _ := w.Create(n)
		_, _ = f.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 18 18"><title>` + n + `</title></svg>`))
	}
	f, _ := w.Create("Azure_Public_Service_Icons/Icons/README.txt")
	_, _ = f.Write([]byte("terms"))
	_ = w.Close()
	return b.Bytes()
}

var packFiles = []string{
	"Azure_Public_Service_Icons_V25/Icons/general/10007-icon-service-Resource-Groups.svg",
	"Azure_Public_Service_Icons_V25/Icons/networking/10061-icon-service-Virtual-Networks.svg",
	"Azure_Public_Service_Icons_V25/Icons/networking/02742-icon-service-Subnet.svg",
	"Azure_Public_Service_Icons_V25/Icons/compute/10021-icon-service-Virtual-Machine.svg",
	"Azure_Public_Service_Icons_V25/Icons/networking/02422-icon-service-Bastions.svg",
	"Azure_Public_Service_Icons_V25/Icons/networking/02579-icon-service-Private-Endpoints.svg",
	"Azure_Public_Service_Icons_V25/Icons/other/00001-icon-service-Something-Else.svg",
}

func TestManifest(t *testing.T) {
	p := Manifest([]string{"10061-icon-service-Virtual-Networks.svg", "10021-icon-service-Virtual-Machine.svg", "10084-icon-service-Firewalls.svg"})
	if p.Files["vnet"] != "10061-icon-service-Virtual-Networks.svg" || p.Files["xvnet"] != p.Files["vnet"] ||
		p.Files["vm"] != "10021-icon-service-Virtual-Machine.svg" || p.Files["afw"] != "10084-icon-service-Firewalls.svg" {
		t.Errorf("files: %v", p.Files)
	}
	if !strings.Contains(strings.Join(p.Missing, ","), "rg") {
		t.Errorf("rg should be missing: %v", p.Missing)
	}
}

func TestInstallKeepsOnlyMappedSVGs(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "icons", "azure")}
	p, err := s.Install(fixture(t, packFiles...), "", "file")
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != "V25" || p.Files["bas"] != "02422-icon-service-Bastions.svg" || p.Files["pe"] == "" {
		t.Errorf("pack: %+v", p)
	}
	svgs, err := s.SVGs()
	if err != nil || len(svgs) != len(p.Files) || !strings.Contains(svgs["vm"], "<svg") {
		t.Fatalf("svgs: %v %v", len(svgs), err)
	}
	got, _ := s.Installed()
	if got == nil || got.Version != "V25" {
		t.Errorf("installed: %+v", got)
	}
	if err := s.Remove(); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Installed(); got != nil {
		t.Error("removed, but still installed")
	}
}

func TestInstallRefusesNonPacks(t *testing.T) {
	s := &Store{Dir: filepath.Join(t.TempDir(), "azure")}
	if _, err := s.Install([]byte("not a zip"), "", "file"); err == nil || !strings.Contains(err.Error(), "isn't a zip") {
		t.Errorf("not a zip: %v", err)
	}
	if _, err := s.Install(fixture(t), "", "file"); err == nil || !strings.Contains(err.Error(), "no SVG") {
		t.Errorf("no svgs: %v", err)
	}
}

func TestDownloadFindsTheLinkOnThePage(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/icons/":
			_, _ = w.Write([]byte(`<p>Download <a href="` + srv.URL + `/cdn/Azure_Public_Service_Icons_V26.zip">SVG icons</a></p>`))
		case "/cdn/Azure_Public_Service_Icons_V26.zip":
			_, _ = w.Write(fixture(t, packFiles...))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	s := &Store{Dir: filepath.Join(t.TempDir(), "azure"), Client: srv.Client(), Page: srv.URL + "/icons/"}
	p, err := s.Download(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Version != "V26" || !strings.HasSuffix(p.Source, "_V26.zip") || p.Files["vm"] == "" {
		t.Errorf("pack: %+v", p)
	}

	// No link on the page: the last known pack.
	s.Page = srv.URL + "/nothing"
	if url, v := s.Latest(context.Background()); url != FallbackURL || v != "V25" {
		t.Errorf("fallback: %s %s", url, v)
	}
}
