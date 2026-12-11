package auth_test

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/auth"
	awsauth "github.com/c-demone/rubix/backend/auth/aws"
	azauth "github.com/c-demone/rubix/backend/auth/azure"
	demoauth "github.com/c-demone/rubix/backend/auth/demo"
	gcpauth "github.com/c-demone/rubix/backend/auth/gcp"
	"github.com/c-demone/rubix/backend/auth/keystore"
	"github.com/c-demone/rubix/backend/ir"
)

// fakeRunner answers CLI calls from a table keyed by "name arg1 arg2".
type fakeRunner struct {
	answers map[string]string
	calls   []string
}

func (f *fakeRunner) Run(_ context.Context, env []string, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, key)
	// The longest matching prefix wins, so "az account show --subscription X"
	// can answer differently from "az account show".
	best, found := "", false
	for prefix := range f.answers {
		if strings.HasPrefix(key, prefix) && len(prefix) >= len(best) {
			best, found = prefix, true
		}
	}
	if !found {
		return []byte("{}"), nil
	}
	if out := f.answers[best]; out != "ERR" {
		return []byte(out), nil
	}
	return nil, errors.New("simulated failure")
}

func newMgr(t *testing.T, run auth.Runner) (*auth.Manager, *keystore.Memory) {
	t.Helper()
	ks := &keystore.Memory{}
	var ms []auth.Method
	ms = append(ms, azauth.Methods()...)
	ms = append(ms, awsauth.Methods()...)
	ms = append(ms, gcpauth.Methods()...)
	m, err := auth.NewManager(t.TempDir(), ks, run, ms...)
	if err != nil {
		t.Fatal(err)
	}
	return m, ks
}

const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	tenantB = "22222222-2222-2222-2222-222222222222"
	subA    = "aaaaaaaa-0000-0000-0000-000000000001"
	subB    = "bbbbbbbb-0000-0000-0000-000000000002"
)

func TestSecretsGoToKeychainNotDisk(t *testing.T) {
	m, ks := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "prod", Provider: ir.ProviderAzure, Method: "sp-secret",
		Tenant: tenantA, Scope: subA, Params: map[string]string{"client_id": "cid", "client_secret": "TOPSECRET"}})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := ks.Get(c.ID, "client_secret"); v != "TOPSECRET" {
		t.Fatalf("secret not in keychain: %q", v)
	}
	got, err := m.Get(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Params["client_secret"]; ok {
		t.Fatal("secret leaked into connection params")
	}
	if got.Params["client_id"] != "cid" {
		t.Fatal("plain param missing")
	}
}

func TestCreateRequiresParams(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{})
	_, err := m.Create(auth.NewConnection{Name: "x", Provider: ir.ProviderAzure, Method: "sp-secret",
		Tenant: tenantA, Scope: subA, Params: map[string]string{"client_id": "cid"}})
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("want required error, got %v", err)
	}
	if _, err := m.Create(auth.NewConnection{Name: "x", Provider: ir.ProviderAzure, Method: "nope"}); err == nil {
		t.Fatal("unknown method accepted")
	}
}

func TestAzureInteractiveOpenAndTenantGuard(t *testing.T) {
	run := &fakeRunner{answers: map[string]string{
		"az account show": `{"id":"` + subA + `","tenantId":"` + tenantA + `","user":{"name":"chris@corp.example"}}`,
	}}
	m, _ := newMgr(t, run)
	c, err := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subA})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Identity.Principal != "chris@corp.example" {
		t.Fatalf("identity: %+v", s.Identity)
	}
	env := strings.Join(s.Env, "\n")
	for _, want := range []string{"ARM_USE_CLI=true", "ARM_TENANT_ID=" + tenantA, "ARM_SUBSCRIPTION_ID=" + subA} {
		if !strings.Contains(env, want) {
			t.Errorf("env missing %q", want)
		}
	}
	// The CLI session lives in this connection's private directory.
	if !strings.Contains(env, filepath.Join(c.ID, "azure")) {
		t.Error("AZURE_CONFIG_DIR is not connection-private")
	}

	// Diagram pinned to a different tenant: refused before anything runs.
	_, err = m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantB, Scope: subA})
	var mm *auth.MismatchError
	if !errors.As(err, &mm) || mm.Field != "tenant" {
		t.Fatalf("want tenant mismatch, got %v", err)
	}
}

func TestDiagramSubscriptionOverridesConnectionDefault(t *testing.T) {
	const subC = "cccccccc-0000-0000-0000-000000000003"
	run := &fakeRunner{answers: map[string]string{
		"az account show -o json":                `{"id":"` + subA + `","tenantId":"` + tenantA + `","user":{"name":"chris@corp.example"}}`,
		"az account show --subscription " + subB: `{"id":"` + subB + `","tenantId":"` + tenantA + `","user":{"name":"chris@corp.example"}}`,
		"az account show --subscription " + subC: "ERR",
	}}
	m, _ := newMgr(t, run)
	c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})

	// Another subscription in the same tenant: signs in there.
	s, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subB})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Identity.Scope != subB || !strings.Contains(strings.Join(s.Env, "\n"), "ARM_SUBSCRIPTION_ID="+subB) {
		t.Fatalf("not signed in to the diagram's subscription: %+v", s.Identity)
	}

	// A subscription the identity can't see: refused.
	if _, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subC}); err == nil || !strings.Contains(err.Error(), "can't reach subscription") {
		t.Fatalf("want unreachable subscription refused, got %v", err)
	}

	// Methods that declare their identity take the diagram's subscription too.
	sp, _ := m.Create(auth.NewConnection{Name: "sp", Provider: ir.ProviderAzure, Method: "managed-identity", Tenant: tenantA, Scope: subA})
	s2, err := m.Open(context.Background(), sp.ID, ir.Target{Tenant: tenantA, Scope: subB})
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	if !strings.Contains(strings.Join(s2.Env, "\n"), "ARM_SUBSCRIPTION_ID="+subB) {
		t.Fatal("managed identity not pointed at the diagram's subscription")
	}
}

func TestLiveIdentityElsewhereIsRefused(t *testing.T) {
	// The CLI says it switched, but lands in another subscription.
	run := &fakeRunner{answers: map[string]string{
		"az account show -o json":                `{"id":"` + subA + `","tenantId":"` + tenantA + `","user":{"name":"u"}}`,
		"az account show --subscription " + subB: `{"id":"` + subA + `","tenantId":"` + tenantA + `","user":{"name":"u"}}`,
	}}
	m, _ := newMgr(t, run)
	c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	_, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subB})
	var mm *auth.MismatchError
	if !errors.As(err, &mm) || mm.Field != "scope" {
		t.Fatalf("want scope mismatch, got %v", err)
	}
}

func TestLiveIdentityMismatchIsCaught(t *testing.T) {
	// The connection says tenant A, but the az CLI session in its directory
	// is actually signed in to tenant B. The preflight must stop the deploy.
	run := &fakeRunner{answers: map[string]string{
		"az account show": `{"id":"` + subA + `","tenantId":"` + tenantB + `","user":{"name":"someone"}}`,
	}}
	m, _ := newMgr(t, run)
	c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	_, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subA})
	var mm *auth.MismatchError
	if !errors.As(err, &mm) || mm.Got != tenantB {
		t.Fatalf("want live tenant mismatch, got %v", err)
	}
}

func TestNotSignedInGivesActionableError(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{answers: map[string]string{"az account show": "ERR"}})
	c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	_, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subA})
	if err == nil || !strings.Contains(err.Error(), "sign in") {
		t.Fatalf("got %v", err)
	}
}

func TestSPCertWritesPrivateFileAndCleansUp(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{})
	pfx := base64.StdEncoding.EncodeToString([]byte("PFXBYTES"))
	c, err := m.Create(auth.NewConnection{Name: "ent", Provider: ir.ProviderAzure, Method: "sp-cert", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "cid", "pfx": pfx, "pfx_password": "pw"}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.Open(context.Background(), c.ID, ir.Target{Tenant: tenantA, Scope: subA})
	if err != nil {
		t.Fatal(err)
	}
	var path string
	for _, kv := range s.Env {
		if strings.HasPrefix(kv, "ARM_CLIENT_CERTIFICATE_PATH=") {
			path = strings.TrimPrefix(kv, "ARM_CLIENT_CERTIFICATE_PATH=")
		}
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatalf("cert file not written: %v", err)
	}
	// Windows has no Unix modes; the file sits in the user's profile, which
	// only that user can read by default.
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Fatalf("cert file mode %v, want 0600", st.Mode().Perm())
	}
	s.Close()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("cert file survived Close")
	}
}

func TestAmbientCredentialsAreStripped(t *testing.T) {
	t.Setenv("ARM_CLIENT_SECRET", "from-my-shell")
	t.Setenv("AWS_PROFILE", "prod-admin")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "/tmp/other.json")
	env := auth.CleanEnv([]string{"ARM_USE_CLI=true"})
	joined := strings.Join(env, "\n")
	for _, bad := range []string{"ARM_CLIENT_SECRET", "AWS_PROFILE", "GOOGLE_APPLICATION_CREDENTIALS"} {
		if strings.Contains(joined, bad+"=") {
			t.Errorf("%s leaked into terraform environment", bad)
		}
	}
	if !strings.Contains(joined, "ARM_USE_CLI=true") {
		t.Error("method env dropped")
	}
}

func TestConnectionsAreIsolated(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{answers: map[string]string{"az account show": `{"id":"x","tenantId":"y","user":{"name":"u"}}`}})
	a, _ := m.Create(auth.NewConnection{Name: "a", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	b, _ := m.Create(auth.NewConnection{Name: "b", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantB, Scope: subB})
	if a.ID == b.ID {
		t.Fatal("ids collide")
	}
	// A connection cannot be used for the other tenant's diagram.
	if _, err := m.Open(context.Background(), a.ID, ir.Target{Tenant: tenantB, Scope: subB}); err == nil {
		t.Fatal("connection A opened for tenant B")
	}
}

func TestDeleteRemovesSecretsAndDir(t *testing.T) {
	m, ks := newMgr(t, &fakeRunner{})
	c, _ := m.Create(auth.NewConnection{Name: "x", Provider: ir.ProviderAzure, Method: "sp-secret", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "c", "client_secret": "s"}})
	if err := m.Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ks.Get(c.ID, "client_secret"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatal("secret survived delete")
	}
	if _, err := m.Get(c.ID); err == nil {
		t.Fatal("connection survived delete")
	}
	if _, err := m.Get("../../etc"); err == nil {
		t.Fatal("path traversal id accepted")
	}
}

func TestAWSAssumeRoleChecksAccount(t *testing.T) {
	run := &fakeRunner{answers: map[string]string{
		"aws sts assume-role":         `{"Credentials":{"AccessKeyId":"AKIA","SecretAccessKey":"SK","SessionToken":"TOK"}}`,
		"aws sts get-caller-identity": `{"Account":"111122223333","Arn":"arn:aws:sts::111122223333:assumed-role/deploy/rubix"}`,
	}}
	m, _ := newMgr(t, run)
	c, err := m.Create(auth.NewConnection{Name: "aws", Provider: ir.ProviderAWS, Method: "assume-role", Scope: "111122223333",
		Params: map[string]string{"role_arn": "arn:aws:iam::111122223333:role/deploy", "source_profile": "base", "external_id": "xid"}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.Open(context.Background(), c.ID, ir.Target{Scope: "111122223333"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(s.Env, "\n"), "AWS_SESSION_TOKEN=TOK") {
		t.Fatal("short-lived credentials missing")
	}
	// Same connection, diagram pinned to another account: refused.
	if _, err := m.Open(context.Background(), c.ID, ir.Target{Scope: "999988887777"}); err == nil {
		t.Fatal("wrong account accepted")
	}
	// The external id must be passed to the CLI from the keychain.
	found := false
	for _, c := range run.calls {
		if strings.Contains(c, "--external-id xid") {
			found = true
		}
	}
	if !found {
		t.Fatal("external id not used")
	}
}

func TestGCPServiceAccountKey(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{})
	key := `{"client_email":"deploy@proj.iam.gserviceaccount.com","project_id":"proj-1"}`
	c, err := m.Create(auth.NewConnection{Name: "gcp", Provider: ir.ProviderGCP, Method: "sa-key", Scope: "proj-1",
		Params: map[string]string{"key_json": key}})
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.Open(context.Background(), c.ID, ir.Target{Scope: "proj-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Identity.Principal != "deploy@proj.iam.gserviceaccount.com" {
		t.Fatalf("%+v", s.Identity)
	}
	if _, err := m.Open(context.Background(), c.ID, ir.Target{Scope: "other-project"}); err == nil {
		t.Fatal("wrong project accepted")
	}
}

func TestMethodsAreRankedSafestFirst(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{})
	for _, p := range []ir.Provider{ir.ProviderAzure, ir.ProviderAWS, ir.ProviderGCP} {
		ms := m.Methods(p)
		if len(ms) < 3 {
			t.Fatalf("%s has %d methods", p, len(ms))
		}
		if ms[0].Strength != auth.StrengthNoSecret || !ms[0].Recommended && p != ir.ProviderGCP {
			t.Errorf("%s: first method should be a recommended no-secret method, got %+v", p, ms[0])
		}
		if ms[len(ms)-1].Strength == auth.StrengthNoSecret {
			t.Errorf("%s: weakest method should not be last-ranked no-secret", p)
		}
	}
}

func TestCheckInteractive(t *testing.T) {
	show := `{"id":"` + subA + `","tenantId":"` + tenantA + `","user":{"name":"chris@corp.example"}}`
	cases := []struct {
		name    string
		answers map[string]string
		want    auth.CheckStatus
	}{
		{"signed in", map[string]string{"az account show": show}, auth.StatusSignedIn},
		{"never signed in", map[string]string{"az account show": "ERR"}, auth.StatusSignInRequired},
		{"token expired", map[string]string{"az account show": show, "az account get-access-token": "ERR"}, auth.StatusSignInRequired},
		{"wrong tenant", map[string]string{"az account show": `{"id":"` + subA + `","tenantId":"` + tenantB + `","user":{"name":"x"}}`}, auth.StatusError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := &fakeRunner{answers: tc.answers}
			m, _ := newMgr(t, run)
			c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
			res, err := m.Check(context.Background(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status != tc.want {
				t.Fatalf("status %q, want %q (%s)", res.Status, tc.want, res.Error)
			}
			if tc.want == auth.StatusSignedIn && res.Identity.Principal != "chris@corp.example" {
				t.Fatalf("identity: %+v", res.Identity)
			}
			// The token itself is never requested in a printable form.
			for _, call := range run.calls {
				if strings.Contains(call, "get-access-token") && !strings.Contains(call, "--query expiresOn") {
					t.Fatalf("token printed: %s", call)
				}
			}
		})
	}
}

func TestCheckWithoutCheckerIsReady(t *testing.T) {
	m, _ := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "sp", Provider: ir.ProviderAzure, Method: "sp-secret", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "app", "client_secret": "s3cret"}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := m.Check(context.Background(), c.ID)
	if err != nil || res.Status != auth.StatusReady {
		t.Fatalf("got %+v, %v", res, err)
	}
	if strings.Contains(fmt.Sprint(res), "s3cret") {
		t.Fatal("check result leaked the secret")
	}
	if _, err := m.Check(context.Background(), "ffff"); err == nil {
		t.Fatal("unknown id should fail")
	}
}

// notFoundRunner behaves as if no CLI is installed.
type notFoundRunner struct{}

func (notFoundRunner) Run(context.Context, []string, string, ...string) ([]byte, error) {
	return nil, &auth.CmdError{Name: "az", Err: exec.ErrNotFound}
}

func TestMissingAzureCLIIsExplained(t *testing.T) {
	m, _ := newMgr(t, notFoundRunner{})
	c, _ := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	if err := m.Login(context.Background(), c.ID); err == nil || !strings.Contains(err.Error(), "aka.ms/installazurecli") {
		t.Fatalf("login: %v", err)
	}
	res, _ := m.Check(context.Background(), c.ID)
	if res.Status != auth.StatusError || !strings.Contains(res.Error, "not installed") {
		t.Fatalf("check: %+v", res)
	}
}

// A browser sign-in gets its lookup token from the connection's own CLI session.
func TestInteractiveToken(t *testing.T) {
	run := &fakeRunner{answers: map[string]string{"az account get-access-token --resource https://management.azure.com/": "tok-123\n"}}
	m, _ := newMgr(t, run)
	c, err := m.Create(auth.NewConnection{Name: "corp", Provider: ir.ProviderAzure, Method: "interactive", Tenant: tenantA, Scope: subA})
	if err != nil {
		t.Fatal(err)
	}
	got, tok, err := m.Token(context.Background(), c.ID, auth.ResourceARM)
	if err != nil || tok != "tok-123" || got.ID != c.ID {
		t.Fatalf("%q %v", tok, err)
	}
	if last := run.calls[len(run.calls)-1]; !strings.Contains(last, "--subscription "+subA) {
		t.Errorf("call: %s", last)
	}
	// Graph tokens are for the tenant, not a subscription.
	run.answers = map[string]string{"az account get-access-token --resource https://graph.microsoft.com/": "tok-graph\n"}
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceGraph); err != nil || tok != "tok-graph" {
		t.Fatalf("graph: %q %v", tok, err)
	}
	if last := run.calls[len(run.calls)-1]; !strings.Contains(last, "--tenant "+tenantA) || strings.Contains(last, "--subscription") {
		t.Errorf("graph call: %s", last)
	}
	run.answers = map[string]string{"az account get-access-token": "ERR"}
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); !errors.Is(err, auth.ErrSignInRequired) {
		t.Errorf("expired: %v", err)
	}
}

// A service principal with a secret uses the client-credentials flow; the
// secret goes in the form body, never the URL.
func TestServicePrincipalToken(t *testing.T) {
	var form string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		form = r.URL.Path + "?" + r.PostForm.Encode()
		if r.PostForm.Get("client_secret") != "s3cret" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"AADSTS7000215: Invalid client secret provided.\r\nTrace ID: x"}`))
			return
		}
		_, _ = w.Write([]byte(`{"access_token":"tok-sp","token_type":"Bearer"}`))
	}))
	defer srv.Close()
	old := azauth.TokenURL
	azauth.TokenURL = srv.URL + "/%s/token"
	defer func() { azauth.TokenURL = old }()

	m, ks := newMgr(t, &fakeRunner{})
	c, err := m.Create(auth.NewConnection{Name: "ci", Provider: ir.ProviderAzure, Method: "sp-secret", Tenant: tenantA, Scope: subA,
		Params: map[string]string{"client_id": "app-1", "client_secret": "s3cret"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, tok, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err != nil || tok != "tok-sp" {
		t.Fatalf("%q %v", tok, err)
	}
	if !strings.HasPrefix(form, "/"+tenantA+"/token?") || !strings.Contains(form, "scope=https%3A%2F%2Fmanagement.azure.com%2F.default") {
		t.Errorf("request: %s", form)
	}
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceGraph); err != nil ||
		!strings.Contains(form, "scope=https%3A%2F%2Fgraph.microsoft.com%2F.default") {
		t.Errorf("graph request: %s %v", form, err)
	}
	_ = ks.Set(c.ID, "client_secret", "wrong")
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); err == nil || !strings.Contains(err.Error(), "AADSTS7000215: Invalid client secret provided.") ||
		strings.Contains(err.Error(), "Trace ID") {
		t.Errorf("refused: %v", err)
	}
}

// Methods without a token source say so.
func TestNoToken(t *testing.T) {
	m, err := auth.NewManager(t.TempDir(), &keystore.Memory{}, &fakeRunner{}, demoauth.Method{})
	if err != nil {
		t.Fatal(err)
	}
	c, err := demoauth.EnsureConnection(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Token(context.Background(), c.ID, auth.ResourceARM); !errors.Is(err, auth.ErrNoToken) {
		t.Errorf("%v", err)
	}
}
