package state

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// Session serves one key's state to one engine run, as the engine's `http`
// backend: on 127.0.0.1, a random port, and a token only that run's engine
// process gets (through its environment, which rubixd's log redaction
// masks).
type Session struct {
	store Store
	key   string
	who   string
	token string
	url   string
	srv   *http.Server
}

// maxState is the largest state accepted (the engine's JSON).
const maxState = 256 << 20

// Serve starts a session for key; writes are recorded as written by who.
func Serve(st Store, key, who string) (*Session, error) {
	if !ValidKey(key) {
		return nil, fmt.Errorf("invalid state key %q", key)
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Session{store: st, key: key, who: who, token: hex.EncodeToString(b),
		url: "http://" + ln.Addr().String() + "/state"}
	s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

// Env is what the engine needs to use this session: the backend's
// addresses and credentials, for a config with `backend "http" {}`.
func (s *Session) Env() []string {
	return []string{
		"TF_HTTP_ADDRESS=" + s.url,
		"TF_HTTP_LOCK_ADDRESS=" + s.url + "/lock",
		"TF_HTTP_UNLOCK_ADDRESS=" + s.url + "/lock",
		"TF_HTTP_USERNAME=rubix",
		"TF_HTTP_PASSWORD=" + s.token,
	}
}

// Close stops the session and releases a lock the run left behind.
func (s *Session) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.store.Unlock(s.key, "")
	return s.srv.Shutdown(ctx)
}

// ServeHTTP speaks the engine's http backend protocol: GET, POST and DELETE
// on /state; LOCK and UNLOCK on /state/lock.
func (s *Session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, pass, ok := r.BasicAuth()
	if !ok || subtle.ConstantTimeCompare([]byte(pass), []byte(s.token)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	switch r.URL.Path {
	case "/state":
		s.state(w, r)
	case "/state/lock":
		s.lock(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (s *Session) state(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		plain, err := s.store.Get(s.key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if plain == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(plain)
	case http.MethodPost:
		// The engine adds ?ID=<lock id> when it holds the lock.
		if held, ok := s.store.Held(s.key); ok && held.ID != r.URL.Query().Get("ID") {
			writeLocked(w, held)
			return
		}
		plain, err := io.ReadAll(io.LimitReader(r.Body, maxState+1))
		if err != nil || len(plain) > maxState {
			http.Error(w, "state too large", http.StatusRequestEntityTooLarge)
			return
		}
		if err := s.store.Put(s.key, plain, s.who); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		if err := s.store.Delete(s.key); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Session) lock(w http.ResponseWriter, r *http.Request) {
	var info LockInfo
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&info); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "invalid lock info", http.StatusBadRequest)
		return
	}
	switch r.Method {
	case "LOCK":
		if info.Who == "" {
			info.Who = s.who
		}
		var locked *ErrLocked
		if err := s.store.Lock(s.key, info); errors.As(err, &locked) {
			writeLocked(w, locked.Held)
			return
		}
		w.WriteHeader(http.StatusOK)
	case "UNLOCK":
		var locked *ErrLocked
		if err := s.store.Unlock(s.key, info.ID); errors.As(err, &locked) {
			writeLocked(w, locked.Held)
			return
		}
		w.WriteHeader(http.StatusOK)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeLocked(w http.ResponseWriter, held LockInfo) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusLocked)
	_ = json.NewEncoder(w).Encode(held)
}
