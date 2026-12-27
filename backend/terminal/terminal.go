// Package terminal opens a shell on a deployed VM through Azure Bastion, with
// no public IP on the VM and no SSH port open to the internet.
//
// rubixd runs `az network bastion tunnel` with the connection's own Azure CLI
// sign-in, then speaks SSH over that local tunnel with Go's SSH client, so no
// system ssh is needed. The editor shows the session in its terminal panel:
// output streams as server-sent events, keystrokes come back as POSTs.
package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/c-demone/rubix/backend/ir"
)

// Session is one open shell.
type Session interface {
	io.ReadWriter
	Resize(cols, rows int) error
	Close() error
}

// Target is what to connect to, worked out from the diagram.
type Target struct {
	Subscription  string
	VMName        string
	VMID          string // Azure resource ID
	BastionName   string
	BastionRG     string
	AdminUsername string
}

// Resolve finds the VM and the Bastion host that can reach it, and checks the
// Bastion can open a native-client tunnel. The diagram must say where it
// deploys; ids are built from its subscription and the resource groups' names.
func Resolve(d *ir.Diagram, vmID string) (Target, error) {
	if d.Metadata.Target == nil || d.Metadata.Target.Scope == "" {
		return Target{}, errors.New("this diagram doesn't say where it deploys")
	}
	byID := map[string]*ir.Resource{}
	for i := range d.Resources {
		byID[d.Resources[i].ID] = &d.Resources[i]
	}
	vm := byID[vmID]
	if vm == nil || vm.Type != ir.TypeVirtualMachine {
		return Target{}, errors.New("that box isn't a virtual machine")
	}
	if strings.HasPrefix(strings.ToLower(vm.Properties.OS), "windows") {
		return Target{}, fmt.Errorf("%s runs Windows: connect with RDP through Bastion in the Azure portal", vm.Name)
	}
	up := func(r *ir.Resource, t ir.ResourceType) *ir.Resource {
		for r != nil && r.Type != t {
			r = byID[r.ContainerID]
		}
		return r
	}
	vnet := up(vm, ir.TypeVPC)
	if vnet == nil {
		return Target{}, fmt.Errorf("%s isn't in a virtual network", vm.Name)
	}
	peered := map[string]bool{vnet.ID: true}
	for _, e := range d.Edges {
		if e.Relationship == ir.RelPeeredWith {
			if e.Source == vnet.ID {
				peered[e.Target] = true
			} else if e.Target == vnet.ID {
				peered[e.Source] = true
			}
		}
	}
	var bas *ir.Resource
	for i := range d.Resources {
		r := &d.Resources[i]
		if r.Type == ir.TypeBastion {
			if v := up(r, ir.TypeVPC); v != nil && peered[v.ID] && (bas == nil || v.ID == vnet.ID) {
				bas = r
			}
		}
	}
	if bas == nil {
		return Target{}, fmt.Errorf("no Azure Bastion can reach %s: add one to its virtual network (or one peered with it)", vm.Name)
	}
	sku := ir.BastionSKUOf(*bas)
	if sku != ir.BastionStandard && sku != ir.BastionPremium {
		return Target{}, fmt.Errorf("%s is Bastion %s, which only connects from the Azure portal: the terminal needs Standard or Premium with Native client on", bas.Name, sku)
	}
	if !bas.Properties.BastionTunneling {
		return Target{}, fmt.Errorf("turn on Native client for %s (its inspector) so Rubix can open a tunnel", bas.Name)
	}
	groupOf := func(r *ir.Resource) *ir.Resource { return byID[ir.ResourceGroupOf(d, r.ID)] }
	vmRG, basRG := groupOf(vm), groupOf(bas)
	if vmRG == nil || basRG == nil {
		return Target{}, errors.New("the VM and the Bastion must be in resource groups")
	}
	sub := d.Metadata.Target.Scope
	user := vm.Properties.AdminUsername
	if user == "" {
		user = "azureuser"
	}
	return Target{Subscription: sub, VMName: vm.Name, BastionName: bas.Name, BastionRG: basRG.Name, AdminUsername: user,
		VMID: fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Compute/virtualMachines/%s", sub, vmRG.Name, vm.Name)}, nil
}

// live is an open session and the output not yet sent to the editor.
type live struct {
	s       Session
	mu      sync.Mutex
	out     chan []byte
	done    chan struct{}
	closeMu sync.Once
	last    time.Time
}

// Manager keeps the open sessions.
type Manager struct {
	mu       sync.Mutex
	sessions map[string]*live
	// IdleTimeout closes a session nobody has typed into or read from.
	IdleTimeout time.Duration
}

// NewManager starts a manager that closes idle sessions.
func NewManager() *Manager {
	m := &Manager{sessions: map[string]*live{}, IdleTimeout: 30 * time.Minute}
	go m.reap()
	return m
}

// Add starts pumping a session's output and returns its id.
func (m *Manager) Add(s Session) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	l := &live{s: s, out: make(chan []byte, 256), done: make(chan struct{}), last: time.Now()}
	m.mu.Lock()
	m.sessions[id] = l
	m.mu.Unlock()
	go func() {
		defer m.Close(id)
		buf := make([]byte, 32<<10)
		for {
			n, err := s.Read(buf)
			if n > 0 {
				select {
				case l.out <- append([]byte(nil), buf[:n]...):
				case <-l.done:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return id
}

func (m *Manager) get(id string) *live {
	m.mu.Lock()
	defer m.mu.Unlock()
	l := m.sessions[id]
	if l != nil {
		l.last = time.Now()
	}
	return l
}

// ErrNoSession: unknown or closed.
var ErrNoSession = errors.New("no such terminal session (it may have closed)")

// Output returns the session's output channel and a channel closed when it ends.
func (m *Manager) Output(id string) (<-chan []byte, <-chan struct{}, error) {
	l := m.get(id)
	if l == nil {
		return nil, nil, ErrNoSession
	}
	return l.out, l.done, nil
}

// Input sends keystrokes.
func (m *Manager) Input(id string, b []byte) error {
	l := m.get(id)
	if l == nil {
		return ErrNoSession
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := l.s.Write(b)
	return err
}

// Resize changes the terminal's size.
func (m *Manager) Resize(id string, cols, rows int) error {
	l := m.get(id)
	if l == nil {
		return ErrNoSession
	}
	if cols < 2 || rows < 2 || cols > 1000 || rows > 1000 {
		return errors.New("bad terminal size")
	}
	return l.s.Resize(cols, rows)
}

// Close ends a session (and its tunnel).
func (m *Manager) Close(id string) {
	m.mu.Lock()
	l := m.sessions[id]
	delete(m.sessions, id)
	m.mu.Unlock()
	if l != nil {
		l.closeMu.Do(func() { close(l.done); _ = l.s.Close() })
	}
}

// CloseAll ends every session (rubixd shutting down).
func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.Close(id)
	}
}

func (m *Manager) reap() {
	for range time.Tick(time.Minute) {
		m.mu.Lock()
		var idle []string
		for id, l := range m.sessions {
			if time.Since(l.last) > m.IdleTimeout {
				idle = append(idle, id)
			}
		}
		m.mu.Unlock()
		for _, id := range idle {
			m.Close(id)
		}
	}
}
