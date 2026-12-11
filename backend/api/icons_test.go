package api_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/icons"
)

func TestIconPackImportServeRemove(t *testing.T) {
	h, err := api.New(api.Config{Token: token, Icons: &icons.Store{Dir: filepath.Join(t.TempDir(), "icons", "azure")}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	type pack struct {
		Installed *icons.Pack       `json:"installed"`
		Icons     map[string]string `json:"icons"`
	}
	get := func() pack {
		_, b := do(t, "GET", ts.URL+"/icons/azure", nil, token)
		var p pack
		_ = json.Unmarshal(b, &p)
		return p
	}
	if p := get(); p.Installed != nil || len(p.Icons) != 0 {
		t.Fatalf("nothing installed yet: %+v", p)
	}

	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	f, _ := zw.Create("Azure_Public_Service_Icons_V25/Icons/compute/10021-icon-service-Virtual-Machine.svg")
	_, _ = f.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	_ = zw.Close()
	req, _ := http.NewRequest("POST", ts.URL+"/icons/azure/import", &zb)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("import: %v %v", resp.StatusCode, err)
	}
	if p := get(); p.Installed == nil || p.Installed.Version != "V25" || p.Icons["vm"] == "" {
		t.Fatalf("after import: %+v", p)
	}

	req, _ = http.NewRequest("POST", ts.URL+"/icons/azure/import", bytes.NewReader([]byte("nope")))
	req.Header.Set("Authorization", "Bearer "+token)
	if resp, _ := http.DefaultClient.Do(req); resp.StatusCode != 400 {
		t.Errorf("bad zip: %d", resp.StatusCode)
	}

	if r, _ := do(t, "DELETE", ts.URL+"/icons/azure", nil, token); r.StatusCode != 204 {
		t.Fatalf("remove: %d", r.StatusCode)
	}
	if p := get(); p.Installed != nil {
		t.Errorf("after remove: %+v", p)
	}
}
