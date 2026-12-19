package state

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/c-demone/rubix/backend/auth/keystore"
)

const plain = `{"version":4,"serial":3,"lineage":"L1","resources":[{"name":"pw","instances":[{"attributes":{"result":"hunter2-secret"}}]}]}`

func store(t *testing.T) *Local {
	t.Helper()
	return &Local{Dir: filepath.Join(t.TempDir(), "state"), Keys: &Keychain{Secrets: &keystore.Memory{}}}
}

func TestRoundTripAndNoPlainText(t *testing.T) {
	l := store(t)
	if err := l.Put("d1-c1", []byte(plain), "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	raw, _ := l.Raw("d1-c1")
	if bytes.Contains(raw, []byte("hunter2")) || bytes.Contains(raw, []byte("resources")) {
		t.Fatal("plain text in the stored file")
	}
	e, err := Parse(raw)
	if err != nil || e.Serial != 3 || e.Lineage != "L1" || e.KEK != "keychain:local" || e.WrittenBy != "alice@example.com" {
		t.Fatalf("envelope %+v, %v", e, err)
	}
	got, err := l.Get("d1-c1")
	if err != nil || string(got) != plain {
		t.Fatalf("got %s, %v", got, err)
	}
	fi, _ := os.Stat(filepath.Join(l.Dir, "d1-c1"+Ext))
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("mode %v", fi.Mode())
	}
}

func TestTamperAndWrongKeyRefused(t *testing.T) {
	l := store(t)
	_ = l.Put("k", []byte(plain), "")
	raw, _ := l.Raw("k")
	var e Envelope
	_ = json.Unmarshal(raw, &e)

	e.Serial = 99 // metadata is bound to the ciphertext
	b, _ := json.Marshal(e)
	if _, _, err := Open(b, l.Keys); err == nil {
		t.Fatal("changed serial accepted")
	}
	_ = json.Unmarshal(raw, &e)
	e.Ciphertext[0] ^= 1
	b, _ = json.Marshal(e)
	if _, _, err := Open(b, l.Keys); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("tampered ciphertext: %v", err)
	}
	other := &Keychain{Secrets: &keystore.Memory{}}
	if _, _, err := Open(raw, other); err == nil || !strings.Contains(err.Error(), "another computer") {
		t.Fatalf("missing key: %v", err)
	}
	_, _ = other.Get(LocalKEK, true) // a different key with the same name
	if _, _, err := Open(raw, other); err == nil {
		t.Fatal("wrong key accepted")
	}
}

func TestBadKeysRejected(t *testing.T) {
	l := store(t)
	for _, k := range []string{"", "../x", "a/b", "x..y"} {
		if err := l.Put(k, []byte(plain), ""); err == nil {
			t.Errorf("key %q accepted", k)
		}
	}
}

func TestImport(t *testing.T) {
	l := store(t)
	dir := t.TempDir()
	p := filepath.Join(dir, "terraform.tfstate")
	_ = os.WriteFile(p, []byte(plain), 0o600)
	_ = os.WriteFile(p+".backup", []byte(plain), 0o600)
	did, err := l.Import("k", p, "me")
	if err != nil || !did {
		t.Fatal(did, err)
	}
	for _, f := range []string{p, p + ".backup"} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Errorf("%s left behind", f)
		}
	}
	if got, _ := l.Get("k"); string(got) != plain {
		t.Fatal("not imported")
	}
	// An older copy is only removed; a different deployment is refused.
	_ = os.WriteFile(p, []byte(strings.Replace(plain, `"serial":3`, `"serial":1`, 1)), 0o600)
	if _, err := l.Import("k", p, "me"); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Get("k"); string(got) != plain {
		t.Fatal("older plain state replaced newer encrypted state")
	}
	_ = os.WriteFile(p, []byte(strings.Replace(plain, "L1", "L2", 1)), 0o600)
	if _, err := l.Import("k", p, "me"); err == nil {
		t.Fatal("other lineage imported")
	}
}

func TestEncryptBackups(t *testing.T) {
	l := store(t)
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "d1"), 0o700)
	f := filepath.Join(root, "d1", "20261201T000000Z-destroy.tfstate")
	_ = os.WriteFile(f, []byte(plain), 0o600)
	n, err := l.EncryptBackups(root)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	raw, err := os.ReadFile(strings.TrimSuffix(f, ".tfstate") + Ext)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := Open(raw, l.Keys); err != nil || string(got) != plain {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatal("plain backup left")
	}
}

func TestServerProtocol(t *testing.T) {
	l := store(t)
	s, err := Serve(l, "k", "alice")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	env := map[string]string{}
	for _, kv := range s.Env() {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	do := func(method, url, pass string, body string) *http.Response {
		req, _ := http.NewRequest(method, url, strings.NewReader(body))
		req.SetBasicAuth("rubix", pass)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r
	}
	addr, lock, pw := env["TF_HTTP_ADDRESS"], env["TF_HTTP_LOCK_ADDRESS"], env["TF_HTTP_PASSWORD"]
	if !strings.HasPrefix(addr, "http://127.0.0.1:") {
		t.Fatal(addr)
	}
	if r := do("GET", addr, "wrong", ""); r.StatusCode != 401 {
		t.Fatalf("bad token: %d", r.StatusCode)
	}
	if r := do("GET", addr, pw, ""); r.StatusCode != 204 {
		t.Fatalf("empty GET: %d", r.StatusCode)
	}
	if r := do("LOCK", lock, pw, `{"ID":"a","Operation":"OperationTypeApply"}`); r.StatusCode != 200 {
		t.Fatalf("lock: %d", r.StatusCode)
	}
	if r := do("LOCK", lock, pw, `{"ID":"b"}`); r.StatusCode != http.StatusLocked {
		t.Fatalf("second lock: %d", r.StatusCode)
	}
	if r := do("POST", addr+"?ID=b", pw, plain); r.StatusCode != http.StatusLocked {
		t.Fatalf("write without the lock: %d", r.StatusCode)
	}
	if r := do("POST", addr+"?ID=a", pw, plain); r.StatusCode != 200 {
		t.Fatalf("write: %d", r.StatusCode)
	}
	if r := do("UNLOCK", lock, pw, `{"ID":"a"}`); r.StatusCode != 200 {
		t.Fatalf("unlock: %d", r.StatusCode)
	}
	if got, _ := l.Get("k"); string(got) != plain {
		t.Fatal("state not stored")
	}
	raw, _ := l.Raw("k")
	if e, _ := Parse(raw); e.WrittenBy != "alice" {
		t.Fatalf("written_by %q", e.WrittenBy)
	}
	// Close releases a lock the run left behind.
	_ = do("LOCK", lock, pw, `{"ID":"c"}`)
	_ = s.Close()
	if _, held := l.Held("k"); held {
		t.Fatal("lock survived the session")
	}
}

func TestLocalHistoryAndRestore(t *testing.T) {
	l := store(t)
	clock := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	l.Now = func() time.Time { clock = clock.Add(time.Minute); return clock }
	for i := 1; i <= 3; i++ {
		_ = l.Put("k", []byte(strings.Replace(plain, `"serial":3`, fmt.Sprintf(`"serial":%d`, i), 1)), "me")
	}
	vs, err := l.Versions("k")
	if err != nil || len(vs) != 3 || !vs[0].Current || vs[0].Serial != 3 || vs[2].Serial != 1 {
		t.Fatalf("%+v %v", vs, err)
	}
	if _, err := Restore(l, "k", vs[2].ID, "me"); err != nil {
		t.Fatal(err)
	}
	got, _ := l.Get("k")
	if s, _ := serialOf(got); s != 4 {
		t.Fatalf("serial %d", s)
	}
	if _, err := l.Version("k", "../../etc/passwd"); err == nil {
		t.Fatal("path escape")
	}
	// another deployment's state is refused
	_ = l.Put("k", []byte(strings.Replace(plain, "L1", "L2", 1)), "me")
	vs, _ = l.Versions("k")
	if _, err := Restore(l, "k", vs[len(vs)-1].ID, "me"); err == nil || !strings.Contains(err.Error(), "another deployment") {
		t.Fatalf("lineage: %v", err)
	}
	for i := 0; i < keepHistory+5; i++ {
		_ = l.Put("k", []byte(plain), "me")
	}
	if vs, _ := l.Versions("k"); len(vs) != keepHistory+1 {
		t.Fatalf("history kept %d", len(vs))
	}
}
