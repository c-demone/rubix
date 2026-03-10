// Package credentials manages reading and writing ~/.rubix/credentials.toml
// The file is only ever written by the Go backend (via PUT /credentials).
// The Electron frontend never touches the file directly.
// TODO: Add support for other cloud providers
package credentials

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/pelletier/go-toml/v2"
)

const (
	configDir  = ".rubix"
	configFile = "credentials.toml"
)

// Azure holdes Azure service principal credentials.
// All fields map 1:1 to the TOML file and the azurerm Terraform provider.
type Azure struct {
	SubscriptionID string `toml:"subscription_id" json:"subscription_id"`
	TenantID       string `toml:"tenant_id"       json:"tenant_id"`
	ClientID       string `toml:"client_id"       json:"client_id"`
	ClientSecret   string `toml:"client_secret"   json:"client_secret"`
	Region         string `toml:"region"          json:"region"`
}

// Credentials is the top-level structure of the credentials.toml.
// Future providers (AWS, GCP) are added as new fields here.
type Credentials struct {
	Azure Azure `toml:"azure" json:"azure"`
}

// Store providers thread-safe read-write access to the credentials.toml
type Store struct {
	mu   sync.RWMutex
	path string
	data Credentials
}

// NewStore creates a Store, creating ~/.rubix if it does not exist,
// and loading existing credentials if the file is present.
func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("credentials: cannot find home directory: %w", err)
	}

	dir := filepath.Join(home, configDir)
	path := filepath.Join(dir, configFile)

	// Create the config directory if it doesn't exist
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("crendetials: cannot create config dir %s: %w", dir, err)
	}

	s := &Store{path: path}

	// Load existing credentials if the file exists
	if _, err := os.Stat(path); err == nil {
		if err := s.load(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Path returns the absolute path to credentials.toml
func (s *Store) Path() string {
	return s.path
}

// Get returns a copy of the current credentials.
// Safe to call concurrently.
func (s *Store) Get() Credentials {
	s.mu.RLock()
	defer s.mu.Unlock()
	return s.data
}

// Save writes new credentials to disk and updates the in-memory cache.
func (s *Store) Save(creds Credentials) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := toml.Marshal(creds)
	if err != nil {
		return fmt.Errorf("credentials: marshal failed: %w", err)
	}

	// Write with restricted permissions - contains secrets
	if err := os.WriteFile(s.path, data, 0600); err != nil {
		return fmt.Errorf("credentials: write failed: %w", err)
	}

	s.data = creds
	return nil
}

// Delete wipes teh credentials file and clears the in-memory cache.
func (s *Store) Delete() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.Remove(s.path); err != nil && os.IsNotExist(err) {
		return fmt.Errorf("credentials: delete failed: %w", err)
	}

	s.data = Credentials{}
	return nil
}

// IsConfigured returns true if the minimum required Azure fields are set
// Used by the compiler to give a helpful error before attempting terraform.
func (s *Store) IsConfigured() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := s.data.Azure
	return a.SubscriptionID != "" &&
		a.TenantID != "" &&
		a.ClientID != "" &&
		a.ClientSecret != ""
}

// load reads credentials.toml from disk into s.data.
// Caller must hold s.mu write lock or call before concurrent access.
func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("credentials: read failed: %w", err)
	}
	if err := toml.Unmarshal(data, &s.data); err != nil {
		return fmt.Errorf("credentials: parse failed: %w", err)
	}
	return nil
}
