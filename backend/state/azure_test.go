package state

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeAzure is a tiny Blob service (blobs, leases, metadata) and Key Vault
// (wrapkey/unwrapkey, a reversible fake) in one server.
type fakeVer struct {
	id   string
	data []byte
}

type fakeAzure struct {
	mu     sync.Mutex
	blobs  map[string][]byte
	meta   map[string]string
	leases map[string]string
	tokens []string
	vers   map[string][]fakeVer
	srv    *httptest.Server
}

func newFakeAzure(t *testing.T) *fakeAzure {
	f := &fakeAzure{blobs: map[string][]byte{}, meta: map[string]string{}, leases: map[string]string{}, vers: map[string][]fakeVer{}}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

const fakeVersion = "0123456789abcdef0123456789abcdef"

func (f *fakeAzure) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.tokens = append(f.tokens, r.Header.Get("Authorization"))
	if strings.Contains(r.URL.Path, "/keys/") {
		var in vaultOp
		_ = json.NewDecoder(r.Body).Decode(&in)
		raw, _ := base64.RawURLEncoding.DecodeString(in.Value)
		kid := "https://kv-test.vault.azure.net/keys/state/" + fakeVersion
		switch {
		case strings.HasSuffix(r.URL.Path, "/wrapkey"):
			raw = append([]byte("W"), raw...)
		case strings.HasSuffix(r.URL.Path, "/unwrapkey") && len(raw) > 0 && raw[0] == 'W':
			raw = raw[1:]
		default:
			http.Error(w, `{"error":{"message":"bad"}}`, 400)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"kid": kid, "value": base64.RawURLEncoding.EncodeToString(raw)})
		return
	}
	name := r.URL.Path
	if r.URL.Query().Get("restype") == "container" && r.URL.Query().Get("comp") == "list" {
		prefix := r.URL.Query().Get("prefix")
		out := "<EnumerationResults><Blobs>"
		for n, vs := range f.vers {
			base := n[strings.LastIndex(n, "/")+1:]
			if !strings.HasPrefix(base, prefix) {
				continue
			}
			for i, v := range vs {
				out += fmt.Sprintf("<Blob><Name>%s</Name><VersionId>%s</VersionId><IsCurrentVersion>%t</IsCurrentVersion><Properties><Last-Modified>Mon, 0%d Jan 2026 10:00:00 GMT</Last-Modified></Properties></Blob>",
					base, v.id, i == len(vs)-1, i+1)
			}
		}
		_, _ = io.WriteString(w, out+"</Blobs></EnumerationResults>")
		return
	}
	if v := r.URL.Query().Get("versionid"); v != "" {
		for _, x := range f.vers[name] {
			if x.id == v {
				_, _ = w.Write(x.data)
				return
			}
		}
		w.WriteHeader(404)
		return
	}
	switch q := r.URL.Query().Get("comp"); {
	case q == "lease":
		id, held := f.leases[name]
		switch r.Header.Get("x-ms-lease-action") {
		case "acquire":
			if held {
				w.WriteHeader(409)
				return
			}
			f.leases[name] = r.Header.Get("x-ms-proposed-lease-id")
			w.WriteHeader(201)
		case "renew":
			if id != r.Header.Get("x-ms-lease-id") {
				w.WriteHeader(409)
				return
			}
			w.WriteHeader(200)
		case "break":
			delete(f.leases, name)
			w.WriteHeader(202)
		case "release":
			if id == r.Header.Get("x-ms-lease-id") {
				delete(f.leases, name)
			}
			w.WriteHeader(200)
		}
	case q == "metadata":
		if f.leases[name] != r.Header.Get("x-ms-lease-id") {
			w.WriteHeader(412)
			return
		}
		f.meta[name] = r.Header.Get("x-ms-meta-rubixlock")
		w.WriteHeader(200)
	case r.Method == http.MethodHead:
		if _, ok := f.blobs[name]; !ok {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("x-ms-meta-rubixlock", f.meta[name])
		if _, leased := f.leases[name]; leased {
			w.Header().Set("x-ms-lease-state", "leased")
		}
		w.WriteHeader(200)
	case r.Method == http.MethodGet:
		b, ok := f.blobs[name]
		if !ok {
			w.WriteHeader(404)
			_, _ = io.WriteString(w, "<Error><Message>The specified blob does not exist.</Message></Error>")
			return
		}
		_, _ = w.Write(b)
	case r.Method == http.MethodPut:
		if _, ok := f.blobs[name]; ok && r.Header.Get("If-None-Match") == "*" {
			w.WriteHeader(409)
			return
		}
		b, _ := io.ReadAll(r.Body)
		f.blobs[name] = b
		f.vers[name] = append(f.vers[name], fakeVer{id: fmt.Sprintf("v%d", len(f.vers[name])+1), data: b})
		w.WriteHeader(201)
	case r.Method == http.MethodDelete:
		delete(f.blobs, name)
		w.WriteHeader(202)
	}
}

func azureStore(f *fakeAzure) *Azure {
	tok := func(_ context.Context, res string) (string, error) { return "tok-" + res, nil }
	kek := &VaultKEK{Key: f.srv.URL + "/keys/state", Token: tok}
	return &Azure{Account: "sttest", Container: "team-hpc", Endpoint: f.srv.URL, KEK: kek,
		Keys: fakeKeys{kek: kek}, Token: tok}
}

// fakeKeys sends the vault's versioned IDs back to the fake server.
type fakeKeys struct{ kek *VaultKEK }

func (k fakeKeys) Find(id string) (KEK, error) {
	return &VaultKEK{Key: k.kek.Key + "/" + fakeVersion, Token: k.kek.Token}, nil
}

func TestAzureRoundTrip(t *testing.T) {
	f := newFakeAzure(t)
	a := azureStore(f)
	if got, err := a.Get("d1"); err != nil || got != nil {
		t.Fatalf("empty: %s %v", got, err)
	}
	if err := a.Put("d1", []byte(plain), "bob@example.com"); err != nil {
		t.Fatal(err)
	}
	stored := f.blobs["/team-hpc/d1.rbxstate"]
	if stored == nil || strings.Contains(string(stored), "hunter2") {
		t.Fatalf("stored: %s", stored)
	}
	e, _ := Parse(stored)
	if e.KEK != "https://kv-test.vault.azure.net/keys/state/"+fakeVersion || e.WrittenBy != "bob@example.com" {
		t.Fatalf("envelope %+v", e)
	}
	if got, err := a.Get("d1"); err != nil || string(got) != plain {
		t.Fatalf("got %s %v", got, err)
	}
	sawStorage, sawVault := false, false
	for _, h := range f.tokens {
		sawStorage = sawStorage || h == "Bearer tok-"+ResourceStorage
		sawVault = sawVault || h == "Bearer tok-"+ResourceKeyVault
	}
	if !sawStorage || !sawVault {
		t.Fatalf("tokens: %v", f.tokens)
	}
	if err := a.Delete("d1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := a.Get("d1"); got != nil {
		t.Fatal("not deleted")
	}
}

func TestAzureLease(t *testing.T) {
	f := newFakeAzure(t)
	a, b := azureStore(f), azureStore(f) // two people, one container
	if err := a.Lock("d1", LockInfo{ID: "x", Who: "alice@example.com", Operation: "OperationTypeApply"}); err != nil {
		t.Fatal(err)
	}
	err := b.Lock("d1", LockInfo{ID: "y", Who: "bob"})
	locked, ok := err.(*ErrLocked)
	if !ok || locked.Held.Who != "alice@example.com" {
		t.Fatalf("second lock: %v", err)
	}
	if _, held := a.Held("d1"); !held {
		t.Fatal("a doesn't hold its lock")
	}
	if err := a.Unlock("d1", "x"); err != nil {
		t.Fatal(err)
	}
	if err := b.Lock("d1", LockInfo{ID: "y", Who: "bob"}); err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	_ = b.Unlock("d1", "")
	if len(f.leases) != 0 {
		t.Fatalf("leases left: %v", f.leases)
	}
}

func TestAzureThroughTheServer(t *testing.T) {
	f := newFakeAzure(t)
	a := azureStore(f)
	s, err := Serve(a, "d1", "carol")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	env := map[string]string{}
	for _, kv := range s.Env() {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	req, _ := http.NewRequest("POST", env["TF_HTTP_ADDRESS"], strings.NewReader(plain))
	req.SetBasicAuth("rubix", env["TF_HTTP_PASSWORD"])
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST: %v %v", resp, err)
	}
	if got, _ := a.Get("d1"); string(got) != plain {
		t.Fatal("not stored through the backend")
	}
}

func TestKeyRing(t *testing.T) {
	r := KeyRing{}
	if _, err := r.Find("https://kv-a.vault.azure.net/keys/state/" + fakeVersion); err == nil || !strings.Contains(err.Error(), "connection") {
		t.Fatalf("no token: %v", err)
	}
	if _, err := r.Find("https://evil.example.com/keys/x"); err == nil {
		t.Fatal("accepted a non-vault URL")
	}
	r.Token = func(context.Context, string) (string, error) { return "t", nil }
	if k, err := r.Find("https://kv-a.vault.azure.net/keys/state"); err != nil || k == nil {
		t.Fatal(err)
	}
}

func TestAzureVersionsRestoreAndBreakLock(t *testing.T) {
	f := newFakeAzure(t)
	a := azureStore(f)
	v1 := strings.Replace(plain, `"serial":3`, `"serial":1`, 1)
	_ = a.Put("d1", []byte(v1), "alice")
	_ = a.Put("d1", []byte(plain), "bob") // serial 3
	vs, err := a.Versions("d1")
	if err != nil || len(vs) != 2 || !vs[0].Current || vs[0].Serial != 3 || vs[1].Serial != 1 || vs[1].WrittenBy != "alice" {
		t.Fatalf("versions %+v %v", vs, err)
	}
	serial, err := Restore(a, "d1", vs[1].ID, "carol")
	if err != nil || serial != 4 {
		t.Fatalf("restore: %d %v", serial, err)
	}
	got, _ := a.Get("d1")
	if s, _ := serialOf(got); s != 4 || !strings.Contains(string(got), "hunter2") {
		t.Fatalf("restored: %s", got)
	}

	other := azureStore(f)
	_ = other.Lock("d1", LockInfo{ID: "x", Who: "dave"})
	h, held, err := a.Holder("d1")
	if err != nil || !held || h.Who != "dave" {
		t.Fatalf("holder %+v %v %v", h, held, err)
	}
	if err := a.BreakLock("d1"); err != nil {
		t.Fatal(err)
	}
	if _, held, _ := a.Holder("d1"); held {
		t.Fatal("lock still held after break")
	}
}
