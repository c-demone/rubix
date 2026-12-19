package options

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth"
	"github.com/c-demone/rubix/backend/ir"
)

// jwtTokens hands out a token whose oid claim names the principal.
type jwtTokens struct{ c auth.Connection }

func (f jwtTokens) Token(context.Context, string, auth.Resource) (auth.Connection, string, error) {
	claims, _ := json.Marshal(map[string]string{"oid": "oid-1"})
	return f.c, "h." + base64.RawURLEncoding.EncodeToString(claims) + ".s", nil
}

func stateARM(t *testing.T, acct, blob, vault, role string) *Service {
	const sa = "/subscriptions/s1/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/stteam"
	const kv = "/subscriptions/s1/resourceGroups/rg/providers/Microsoft.KeyVault/vaults/kv-state"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, q := r.URL.Path, r.URL.Query()
		switch {
		case p == "/subscriptions":
			_, _ = w.Write([]byte(`{"value":[{"subscriptionId":"s1"}]}`))
		case strings.HasSuffix(p, "/resources"):
			f := q.Get("$filter")
			switch {
			case strings.Contains(f, "storageAccounts") && strings.Contains(f, "stteam"):
				_, _ = w.Write([]byte(`{"value":[{"id":"` + sa + `","name":"stteam"}]}`))
			case strings.Contains(f, "vaults") && strings.Contains(f, "kv-state"):
				_, _ = w.Write([]byte(`{"value":[{"id":"` + kv + `","name":"kv-state"}]}`))
			default:
				_, _ = w.Write([]byte(`{"value":[]}`))
			}
		case p == sa:
			_, _ = w.Write([]byte(acct))
		case p == sa+"/blobServices/default":
			_, _ = w.Write([]byte(blob))
		case p == kv:
			_, _ = w.Write([]byte(vault))
		case strings.HasSuffix(p, "/roleAssignments"):
			if q.Get("$filter") != "assignedTo('oid-1')" {
				t.Errorf("filter %q", q.Get("$filter"))
			}
			_, _ = w.Write([]byte(`{"value":[{"properties":{"roleDefinitionId":"/subscriptions/s1/providers/Microsoft.Authorization/roleDefinitions/r1"}}]}`))
		case strings.HasSuffix(p, "/roleDefinitions/r1"):
			_, _ = w.Write([]byte(`{"properties":{"roleName":"` + role + `"}}`))
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(srv.Close)
	return &Service{Auth: jwtTokens{c: auth.Connection{ID: "c", Scope: "s1"}}, ARM: &ARM{BaseURL: srv.URL, HTTP: srv.Client()}}
}

func stateDiagram() *ir.Diagram {
	return &ir.Diagram{Metadata: ir.Metadata{ID: "d", State: &ir.StateLocation{Store: "azure", Account: "stteam", Container: "team",
		Key: "https://kv-state.vault.azure.net/keys/team"}},
		Resources: []ir.Resource{{ID: "st", Type: ir.TypeObjectStorage, Name: "stdata"}}}
}

func rules(fs []Finding) map[string][]Finding {
	m := map[string][]Finding{}
	for _, f := range fs {
		m[f.Rule] = append(m[f.Rule], f)
	}
	return m
}

func TestCheckStateGood(t *testing.T) {
	s := stateARM(t,
		`{"properties":{"allowSharedKeyAccess":false,"allowBlobPublicAccess":false,"publicNetworkAccess":"Disabled"}}`,
		`{"properties":{"isVersioningEnabled":true,"deleteRetentionPolicy":{"enabled":true,"days":30}}}`,
		`{"properties":{"enablePurgeProtection":true,"enableRbacAuthorization":true}}`, "Rubix Deployer")
	fs, err := s.CheckState(context.Background(), stateDiagram(), "c")
	if err != nil || len(fs) != 0 {
		t.Fatalf("%+v %v", fs, err)
	}
	if fs, _ := s.CheckDeployerRole(context.Background(), stateDiagram(), "c"); len(fs) != 0 {
		t.Fatalf("Rubix Deployer flagged: %+v", fs)
	}
}

func TestCheckStateBad(t *testing.T) {
	s := stateARM(t,
		`{"properties":{"allowBlobPublicAccess":true,"publicNetworkAccess":"Enabled","networkAcls":{"defaultAction":"Allow"}}}`,
		`{"properties":{"isVersioningEnabled":false,"deleteRetentionPolicy":{"enabled":false}}}`,
		`{"properties":{"enableRbacAuthorization":false}}`, "Owner")
	fs, err := s.CheckState(context.Background(), stateDiagram(), "c")
	if err != nil {
		t.Fatal(err)
	}
	m := rules(fs)
	blocking := 0
	for _, f := range fs {
		if f.Error {
			blocking++
		}
	}
	// shared keys (unset means on), public blobs, versioning, soft delete, purge protection
	if blocking != 5 || len(m[RuleStateStorage]) != 5 || len(m[RuleStateVault]) != 2 {
		t.Fatalf("blocking %d, findings %+v", blocking, fs)
	}
	role, _ := s.CheckDeployerRole(context.Background(), stateDiagram(), "c")
	if len(role) != 1 || !strings.Contains(role[0].Message, "deploys as Owner") {
		t.Fatalf("role: %+v", role)
	}
}

func TestCheckStateNotVisible(t *testing.T) {
	s := stateARM(t, "", "", "", "Contributor")
	d := stateDiagram()
	d.Metadata.State.Account, d.Metadata.State.Key = "stother", "https://kv-other.vault.azure.net/keys/x"
	fs, err := s.CheckState(context.Background(), d, "c")
	if err != nil || len(rules(fs)[RuleStateNotFound]) != 2 || fs[0].Error {
		t.Fatalf("%+v %v", fs, err)
	}
	d.Metadata.State = nil
	if fs, _ := s.CheckState(context.Background(), d, "c"); fs != nil {
		t.Fatal("checked a diagram with local state")
	}
}
