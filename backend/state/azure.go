package state

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// TokenFunc returns an Entra ID access token for an Azure data plane
// (Storage or Key Vault), from the connection the run deploys with.
type TokenFunc func(ctx context.Context, resource string) (string, error)

// The data planes TokenFunc is asked for (the same strings as auth.Resource).
const (
	ResourceStorage  = "https://storage.azure.com/"
	ResourceKeyVault = "https://vault.azure.net"
)

var httpClient = &http.Client{Timeout: 60 * time.Second}

// ---- Key Vault key-encryption key ------------------------------------------

// VaultKeyRe matches a Key Vault key ID, with or without its version.
var VaultKeyRe = regexp.MustCompile(`^https://[a-z0-9-]{3,24}\.vault\.(azure\.net|azure\.cn|usgovcloudapi\.net)/keys/[A-Za-z0-9-]{1,127}(/[0-9a-f]{32})?$`)

// VaultKEK wraps data keys with an RSA key in Azure Key Vault (RSA-OAEP-256):
// the key never leaves the vault, and every unwrap is in the vault's audit
// log. Reading state then needs the storage role and Key Vault Crypto User on
// this key: two separate grants.
type VaultKEK struct {
	Key   string // the key's ID; unversioned uses the current version
	Token TokenFunc
}

type vaultOp struct {
	Alg   string `json:"alg"`
	Value string `json:"value"`
}

func (k *VaultKEK) op(kid, op string, in []byte) (string, []byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tok, err := k.Token(ctx, ResourceKeyVault)
	if err != nil {
		return "", nil, fmt.Errorf("signing in to Key Vault: %w", err)
	}
	body, _ := json.Marshal(vaultOp{Alg: "RSA-OAEP-256", Value: base64.RawURLEncoding.EncodeToString(in)})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(kid, "/")+"/"+op+"?api-version=7.4", bytes.NewReader(body))
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("Key Vault %s on %s: %s%s", op, kid, resp.Status, azureError(b))
	}
	var out struct {
		Kid   string `json:"kid"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", nil, err
	}
	v, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(out.Value, "="))
	return out.Kid, v, err
}

// Wrap wraps dek with the key's current version and returns that version's ID.
func (k *VaultKEK) Wrap(dek []byte) ([]byte, string, error) {
	kid, w, err := k.op(k.Key, "wrapkey", dek)
	if err == nil && kid == "" {
		kid = k.Key
	}
	return w, kid, err
}

// Unwrap unwraps with the key version named in Key.
func (k *VaultKEK) Unwrap(w []byte) ([]byte, error) {
	_, dek, err := k.op(k.Key, "unwrapkey", w)
	return dek, err
}

// KeyRing finds the KEK an envelope names: a keychain key, or a Key Vault key
// reached with Token.
type KeyRing struct {
	Keychain *Keychain
	Token    TokenFunc
}

// Find implements Keys.
func (r KeyRing) Find(id string) (KEK, error) {
	if strings.HasPrefix(id, "https://") {
		if !VaultKeyRe.MatchString(id) {
			return nil, fmt.Errorf("%s isn't a Key Vault key", id)
		}
		if r.Token == nil {
			return nil, fmt.Errorf("state is encrypted with the Key Vault key %s: open it with a connection that can use that key", id)
		}
		return &VaultKEK{Key: id, Token: r.Token}, nil
	}
	if r.Keychain == nil {
		return nil, fmt.Errorf("state is encrypted with %s, which isn't reachable here", id)
	}
	return r.Keychain.Find(id)
}

// ---- Azure Blob Storage ----------------------------------------------------

// Azure keeps encrypted state as blobs in a container, sealed with a Key
// Vault key so a team can share it: <key>.rbxstate, and <key>.lock whose
// lease is the run's lock (60 s, renewed every 20 s, so a crashed run's
// lock lapses by itself). It uses Entra ID only, never account keys.
type Azure struct {
	Account   string
	Container string
	// KEK wraps new data keys; Keys opens existing state (any KEK version).
	KEK   KEK
	Keys  Keys
	Token TokenFunc
	// Endpoint is the blob service URL; "" is https://<account>.blob.core.windows.net.
	Endpoint string
	Now      func() time.Time

	mu    sync.Mutex
	locks map[string]*azLease
}

type azLease struct {
	info  LockInfo
	id    string
	stop  chan struct{}
	done  chan struct{}
	renew error
}

const (
	blobAPIVersion = "2023-11-03"
	leaseSeconds   = 60
	renewEvery     = 20 * time.Second
	lockMetaKey    = "rubixlock"
)

// Where names the container.
func (a *Azure) Where() string {
	return fmt.Sprintf("encrypted in Azure Storage (%s/%s)", a.Account, a.Container)
}

func (a *Azure) blobURL(name string) string {
	base := a.Endpoint
	if base == "" {
		base = "https://" + a.Account + ".blob.core.windows.net"
	}
	u := strings.TrimRight(base, "/") + "/" + url.PathEscape(a.Container)
	if name == "" {
		return u // the container itself (listing)
	}
	return u + "/" + url.PathEscape(name)
}

func (a *Azure) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// do sends one blob request with a Storage token.
func (a *Azure) do(method, name, query string, body []byte, hdr map[string]string) (*http.Response, []byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tok, err := a.Token(ctx, ResourceStorage)
	if err != nil {
		return nil, nil, fmt.Errorf("signing in to Azure Storage: %w", err)
	}
	u := a.blobURL(name)
	if query != "" {
		u += "?" + query
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("x-ms-version", blobAPIVersion)
	req.Header.Set("x-ms-date", time.Now().UTC().Format(http.TimeFormat))
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.ContentLength = int64(len(body))
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("Azure Storage %s: %w", a.Account, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, maxState+1))
	return resp, b, nil
}

func statusErr(what string, resp *http.Response, body []byte) error {
	msg := fmt.Sprintf("%s: %s%s", what, resp.Status, azureError(body))
	if resp.StatusCode == http.StatusForbidden {
		msg += " (the identity needs Storage Blob Data Contributor on the container, and the account must allow its network)"
	}
	return errors.New(msg)
}

// Raw reads the stored blob.
func (a *Azure) Raw(key string) ([]byte, error) {
	if !ValidKey(key) {
		return nil, fmt.Errorf("invalid state key %q", key)
	}
	resp, b, err := a.do(http.MethodGet, key+Ext, "", nil, nil)
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return b, nil
	case http.StatusNotFound:
		return nil, nil
	}
	return nil, statusErr("reading state", resp, b)
}

// Get reads and decrypts.
func (a *Azure) Get(key string) ([]byte, error) {
	b, err := a.Raw(key)
	if err != nil || b == nil {
		return nil, err
	}
	plain, _, err := Open(b, a.Keys)
	return plain, err
}

// Put encrypts with the Key Vault key and writes the blob.
func (a *Azure) Put(key string, plain []byte, writtenBy string) error {
	if !ValidKey(key) {
		return fmt.Errorf("invalid state key %q", key)
	}
	blob, err := Seal(plain, a.KEK, writtenBy, a.now())
	if err != nil {
		return err
	}
	resp, b, err := a.do(http.MethodPut, key+Ext, "", blob, map[string]string{
		"x-ms-blob-type": "BlockBlob", "x-ms-blob-content-type": "application/json"})
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusCreated {
		return statusErr("writing state", resp, b)
	}
	return nil
}

// Delete removes the blob (versioning and soft delete keep it recoverable).
func (a *Azure) Delete(key string) error {
	resp, b, err := a.do(http.MethodDelete, key+Ext, "", nil, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusNotFound {
		return statusErr("deleting state", resp, b)
	}
	return nil
}

func newLeaseID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// Lock leases <key>.lock and records who holds it in its metadata.
func (a *Azure) Lock(key string, info LockInfo) error {
	if !ValidKey(key) {
		return fmt.Errorf("invalid state key %q", key)
	}
	a.mu.Lock()
	if l := a.locks[key]; l != nil {
		a.mu.Unlock()
		if l.info.ID == info.ID {
			return nil
		}
		return &ErrLocked{Held: l.info}
	}
	a.mu.Unlock()

	name := key + ".lock"
	// The lock blob exists once; creating it again is refused, which is fine.
	resp, b, err := a.do(http.MethodPut, name, "", []byte{}, map[string]string{"x-ms-blob-type": "BlockBlob", "If-None-Match": "*"})
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict && resp.StatusCode != http.StatusPreconditionFailed {
		return statusErr("creating the state lock", resp, b)
	}
	id := newLeaseID()
	resp, b, err = a.do(http.MethodPut, name, "comp=lease", nil, map[string]string{
		"x-ms-lease-action": "acquire", "x-ms-lease-duration": fmt.Sprint(leaseSeconds), "x-ms-proposed-lease-id": id})
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusConflict {
		return &ErrLocked{Held: a.holder(name)}
	}
	if resp.StatusCode != http.StatusCreated {
		return statusErr("taking the state lock", resp, b)
	}
	if info.Created.IsZero() {
		info.Created = a.now().UTC()
	}
	meta, _ := json.Marshal(info)
	resp, b, err = a.do(http.MethodPut, name, "comp=metadata", nil, map[string]string{
		"x-ms-lease-id": id, "x-ms-meta-" + lockMetaKey: base64.StdEncoding.EncodeToString(meta)})
	if err == nil && resp.StatusCode != http.StatusOK {
		err = statusErr("recording the state lock", resp, b)
	}
	if err != nil {
		a.release(name, id)
		return err
	}
	l := &azLease{info: info, id: id, stop: make(chan struct{}), done: make(chan struct{})}
	go a.keepAlive(name, l)
	a.mu.Lock()
	if a.locks == nil {
		a.locks = map[string]*azLease{}
	}
	a.locks[key] = l
	a.mu.Unlock()
	return nil
}

// holder reads who holds a lock blob's lease from its metadata.
func (a *Azure) holder(name string) LockInfo {
	info := LockInfo{Who: "someone else", Operation: "a run"}
	resp, _, err := a.do(http.MethodHead, name, "", nil, nil)
	if err != nil || resp.StatusCode != http.StatusOK {
		return info
	}
	if v := resp.Header.Get("x-ms-meta-" + lockMetaKey); v != "" {
		if b, err := base64.StdEncoding.DecodeString(v); err == nil {
			_ = json.Unmarshal(b, &info)
		}
	}
	return info
}

func (a *Azure) keepAlive(name string, l *azLease) {
	defer close(l.done)
	t := time.NewTicker(renewEvery)
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		case <-t.C:
			resp, b, err := a.do(http.MethodPut, name, "comp=lease", nil, map[string]string{"x-ms-lease-action": "renew", "x-ms-lease-id": l.id})
			if err == nil && resp.StatusCode != http.StatusOK {
				err = statusErr("renewing the state lock", resp, b)
			}
			if err != nil {
				a.mu.Lock()
				l.renew = err
				a.mu.Unlock()
			}
		}
	}
}

func (a *Azure) release(name, id string) {
	_, _, _ = a.do(http.MethodPut, name, "comp=lease", nil, map[string]string{"x-ms-lease-action": "release", "x-ms-lease-id": id})
}

// Unlock releases this process's lease.
func (a *Azure) Unlock(key, id string) error {
	a.mu.Lock()
	l := a.locks[key]
	if l == nil {
		a.mu.Unlock()
		return nil
	}
	if id != "" && l.info.ID != id {
		a.mu.Unlock()
		return &ErrLocked{Held: l.info}
	}
	delete(a.locks, key)
	a.mu.Unlock()
	close(l.stop)
	<-l.done
	a.release(key+".lock", l.id)
	return nil
}

// Held is the lock this process holds.
func (a *Azure) Held(key string) (LockInfo, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if l := a.locks[key]; l != nil {
		return l.info, true
	}
	return LockInfo{}, false
}

// azureError pulls the message out of an Azure error body (XML or JSON).
func azureError(b []byte) string {
	s := string(b)
	if i := strings.Index(s, "<Message>"); i >= 0 {
		if j := strings.Index(s[i:], "</Message>"); j > 0 {
			return ": " + strings.SplitN(s[i+9:i+j], "\n", 2)[0]
		}
	}
	var j struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &j) == nil && j.Error.Message != "" {
		return ": " + j.Error.Message
	}
	return ""
}
