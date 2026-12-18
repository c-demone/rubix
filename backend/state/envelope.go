// Package state keeps OpenTofu/Terraform state encrypted at rest.
//
// rubixd is the engine's `http` backend (see Server): every state the engine
// writes is sealed with AES-256-GCM under a fresh data key, and that data key
// is wrapped by a key-encryption key (KEK). The KEK lives in the OS keychain
// (KeychainKEK); later an Azure Key Vault key can take its place. Plain text
// exists only in the engine's and rubixd's memory during a run.
//
// The stored format is documented in docs/state.md so state can be recovered
// without Rubix (unwrap the data key, then AES-256-GCM decrypt).
package state

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Format is the envelope's format marker.
const Format = "rubix-state/1"

// Envelope is one stored state: the engine's state JSON, encrypted.
type Envelope struct {
	Format string `json:"format"`
	// KEK names the key that wraps the data key: "keychain:<id>", later a
	// Key Vault key URL.
	KEK        string `json:"kek"`
	WrappedDEK []byte `json:"wrapped_dek"` // base64 in JSON
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
	// Serial and Lineage are copied from the state, so a store can check
	// them without decrypting; they're bound to the ciphertext (AAD).
	Serial    int64     `json:"serial"`
	Lineage   string    `json:"lineage"`
	WrittenBy string    `json:"written_by,omitempty"`
	WrittenAt time.Time `json:"written_at"`
}

// KEK wraps and unwraps data keys.
type KEK interface {
	// Wrap returns the wrapped key and the exact key that wrapped it (a Key
	// Vault key's versioned ID), which the envelope records.
	Wrap(dek []byte) (wrapped []byte, id string, err error)
	Unwrap(wrapped []byte) ([]byte, error)
}

// Keys finds the KEK an envelope names.
type Keys interface {
	Find(id string) (KEK, error)
}

// ErrFormat means the bytes aren't a Rubix state envelope.
var ErrFormat = errors.New("not a Rubix encrypted state (" + Format + ")")

// aad binds the envelope's metadata to its ciphertext, so changing the
// serial, lineage or key name makes decryption fail.
func (e *Envelope) aad() []byte {
	return []byte(e.Format + "\n" + e.KEK + "\n" + strconv.FormatInt(e.Serial, 10) + "\n" + e.Lineage)
}

// Seal encrypts a state with a fresh data key wrapped by kek.
func Seal(plain []byte, kek KEK, writtenBy string, now time.Time) ([]byte, error) {
	var meta struct {
		Serial  int64  `json:"serial"`
		Lineage string `json:"lineage"`
	}
	if err := json.Unmarshal(plain, &meta); err != nil {
		return nil, fmt.Errorf("the engine sent state that isn't JSON: %w", err)
	}
	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		return nil, err
	}
	wrapped, kid, err := kek.Wrap(dek)
	if err != nil {
		return nil, fmt.Errorf("wrapping the data key: %w", err)
	}
	e := &Envelope{Format: Format, KEK: kid, WrappedDEK: wrapped, Serial: meta.Serial, Lineage: meta.Lineage,
		WrittenBy: writtenBy, WrittenAt: now.UTC().Truncate(time.Second)}
	gcm, err := newGCM(dek)
	if err != nil {
		return nil, err
	}
	e.Nonce = make([]byte, gcm.NonceSize())
	if _, err := rand.Read(e.Nonce); err != nil {
		return nil, err
	}
	e.Ciphertext = gcm.Seal(nil, e.Nonce, plain, e.aad())
	return json.MarshalIndent(e, "", "  ")
}

// Parse reads an envelope without decrypting it.
func Parse(blob []byte) (*Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(blob, &e); err != nil || e.Format != Format {
		return nil, ErrFormat
	}
	return &e, nil
}

// Open decrypts an envelope with the KEK it names.
func Open(blob []byte, keys Keys) ([]byte, *Envelope, error) {
	e, err := Parse(blob)
	if err != nil {
		return nil, nil, err
	}
	kek, err := keys.Find(e.KEK)
	if err != nil {
		return nil, e, err
	}
	dek, err := kek.Unwrap(e.WrappedDEK)
	if err != nil {
		return nil, e, fmt.Errorf("unwrapping the data key with %s: %w", e.KEK, err)
	}
	gcm, err := newGCM(dek)
	if err != nil {
		return nil, e, err
	}
	plain, err := gcm.Open(nil, e.Nonce, e.Ciphertext, e.aad())
	if err != nil {
		return nil, e, errors.New("state failed its integrity check: wrong key, or the file was changed")
	}
	return plain, e, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
