package api_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/rules"
)

const pack = `name: Team rules
rules:
  - id: team.no-public-storage
    title: No public storage
    severity: error
    pillar: security
    applies_to: [storage.object]
    when: 'has(resource.properties.azure.allow_blob_public_access) && resource.properties.azure.allow_blob_public_access'
    message: "{name} allows public blobs"
`

func TestPackEndpoints(t *testing.T) {
	h, err := api.New(api.Config{Token: token, Packs: &rules.Packs{Dir: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	r, b := do(t, "POST", ts.URL+"/packs", map[string]any{"filename": "team.yaml", "content": []byte(pack)}, token)
	if r.StatusCode != 200 {
		t.Fatalf("install: %d %s", r.StatusCode, b)
	}
	r, b = do(t, "POST", ts.URL+"/packs", map[string]any{"filename": "bad.yaml", "content": []byte("name: x\n")}, token)
	if r.StatusCode != 400 {
		t.Fatalf("bad pack: %d %s", r.StatusCode, b)
	}
	var list []rules.PackInfo
	r, b = do(t, "PATCH", ts.URL+"/packs/team-rules", map[string]bool{"enabled": false}, token)
	if r.StatusCode != 200 || json.Unmarshal(b, &list) != nil || len(list) != 2 || list[1].Enabled {
		t.Fatalf("toggle: %d %s", r.StatusCode, b)
	}
	r, b = do(t, "DELETE", ts.URL+"/packs/team-rules", nil, token)
	if r.StatusCode != 200 || json.Unmarshal(b, &list) != nil || len(list) != 1 {
		t.Fatalf("remove: %d %s", r.StatusCode, b)
	}
	if r, _ := do(t, "DELETE", ts.URL+"/packs/rubix", nil, token); r.StatusCode != 400 {
		t.Fatalf("removed built-in: %d", r.StatusCode)
	}
}
