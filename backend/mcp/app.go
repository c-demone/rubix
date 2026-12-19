package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DiscoveryFile is where a running Rubix app says how to reach it, in its
// data folder. It holds the agent token, so only this user can read it.
const DiscoveryFile = "agent.json"

type discovery struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	PID   int    `json:"pid"`
}

// WriteDiscovery is called by the app's rubixd once it's listening.
func WriteDiscovery(dataDir string, port int, token string) error {
	b, _ := json.Marshal(discovery{Port: port, Token: token, PID: os.Getpid()})
	tmp := filepath.Join(dataDir, DiscoveryFile+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dataDir, DiscoveryFile))
}

// RemoveDiscovery deletes the file on exit, if it's still this app's.
func RemoveDiscovery(dataDir, token string) {
	p := filepath.Join(dataDir, DiscoveryFile)
	var d discovery
	if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &d) == nil && d.Token == token {
		_ = os.Remove(p)
	}
}

// ErrNoApp means Rubix isn't running (or isn't reachable).
var ErrNoApp = errors.New("Rubix isn't open: start the app to work with the open diagram, or give a path")

// App talks to the running app's rubixd for the tools that need it.
type App struct {
	DataDir string
	Client  string // the agent's name, from initialize
	HTTP    *http.Client

	mu      sync.Mutex
	base    string
	token   string
	session string
}

// APIError is an answer from the app other than success.
type APIError struct {
	Status  int
	Message string
	Body    json.RawMessage
}

func (e *APIError) Error() string { return e.Message }

func (a *App) http() *http.Client {
	if a.HTTP != nil {
		return a.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// connect finds the app and starts a session, once.
func (a *App) connect() error {
	if a.session != "" {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(a.DataDir, DiscoveryFile))
	if err != nil {
		return ErrNoApp
	}
	var d discovery
	if json.Unmarshal(b, &d) != nil || d.Port == 0 || d.Token == "" {
		return ErrNoApp
	}
	a.base, a.token = fmt.Sprintf("http://127.0.0.1:%d", d.Port), d.Token
	var s struct {
		ID string `json:"id"`
	}
	if err := a.do("POST", "/agent/session", map[string]string{"client": a.Client}, &s, false); err != nil {
		a.base = ""
		var ae *APIError
		if errors.As(err, &ae) {
			return err
		}
		return ErrNoApp // stale file: the app has quit
	}
	a.session = s.ID
	return nil
}

// Call makes one request to the app, starting a session first if needed and
// again if the app has restarted since.
func (a *App) Call(method, path string, body, out any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for try := 0; ; try++ {
		if err := a.connect(); err != nil {
			return err
		}
		err := a.do(method, path, body, out, true)
		var ae *APIError
		if try == 0 && (errors.As(err, &ae) && ae.Status == http.StatusUnauthorized || err != nil && !errors.As(err, &ae)) {
			a.session = "" // restarted or gone: find it again once
			continue
		}
		return err
	}
}

// Close ends the session, so the app stops showing this agent.
func (a *App) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.session != "" {
		_ = a.do("DELETE", "/agent/session/"+a.session, nil, nil, false)
		a.session = ""
	}
}

func (a *App) do(method, path string, body, out any, withSession bool) error {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, a.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Content-Type", "application/json")
	if withSession {
		req.Header.Set("X-Rubix-Session", a.session)
	}
	res, err := a.http().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Error == "" {
			e.Error = res.Status
		}
		return &APIError{Status: res.StatusCode, Message: e.Error, Body: b}
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}
