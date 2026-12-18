package state

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/c-demone/rubix/backend/auth"
)

// keychainNamespace is where KEKs live in the OS keychain.
const keychainNamespace = "rubix-state"

// KeychainKEK is a 256-bit key kept in the OS keychain (macOS Keychain,
// Windows Credential Manager, Linux Secret Service). It wraps data keys with
// AES-256-GCM. It can't be shared, so it only protects state on this
// computer.
type KeychainKEK struct {
	name string
	key  []byte
}

// ID is "keychain:<name>".
func (k *KeychainKEK) ID() string { return "keychain:" + k.name }

// Wrap returns nonce || AES-256-GCM(dek).
func (k *KeychainKEK) Wrap(dek []byte) ([]byte, string, error) {
	gcm, err := newGCM(k.key)
	if err != nil {
		return nil, "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, "", err
	}
	return gcm.Seal(nonce, nonce, dek, []byte(k.ID())), k.ID(), nil
}

// Unwrap reverses Wrap.
func (k *KeychainKEK) Unwrap(w []byte) ([]byte, error) {
	gcm, err := newGCM(k.key)
	if err != nil {
		return nil, err
	}
	n := gcm.NonceSize()
	if len(w) < n {
		return nil, errors.New("wrapped key too short")
	}
	return gcm.Open(nil, w[:n], w[n:], []byte(k.ID()))
}

// Keychain hands out KEKs from the OS keychain, creating one on first use.
type Keychain struct {
	Secrets auth.Secrets

	mu    sync.Mutex
	cache map[string]*KeychainKEK
}

// Get returns the named KEK, creating it if create is set and none exists.
func (c *Keychain) Get(name string, create bool) (*KeychainKEK, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if k := c.cache[name]; k != nil {
		return k, nil
	}
	v, err := c.Secrets.Get(keychainNamespace, "kek-"+name)
	var key []byte
	switch {
	case err == nil:
		if key, err = base64.StdEncoding.DecodeString(v); err != nil || len(key) != 32 {
			return nil, fmt.Errorf("the state key %q in the keychain is damaged", name)
		}
	case errors.Is(err, auth.ErrNotFound) && create:
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := c.Secrets.Set(keychainNamespace, "kek-"+name, base64.StdEncoding.EncodeToString(key)); err != nil {
			return nil, fmt.Errorf("saving the state key in the keychain: %w", err)
		}
	case errors.Is(err, auth.ErrNotFound):
		return nil, fmt.Errorf("the state key %q isn't in this computer's keychain: this state was encrypted on another computer or by another user", name)
	default:
		return nil, fmt.Errorf("reading the state key from the keychain: %w", err)
	}
	if c.cache == nil {
		c.cache = map[string]*KeychainKEK{}
	}
	k := &KeychainKEK{name: name, key: key}
	c.cache[name] = k
	return k, nil
}

// Find implements Keys for "keychain:<name>" IDs.
func (c *Keychain) Find(id string) (KEK, error) {
	name, ok := strings.CutPrefix(id, "keychain:")
	if !ok {
		return nil, fmt.Errorf("state is encrypted with %s, which this version of Rubix can't reach", id)
	}
	return c.Get(name, false)
}
