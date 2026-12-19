package deploy

import (
	"errors"
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/state"
)

// Actions recorded in the deploy log for state changes made outside a run.
const (
	ActionRestoreState Action = "restore-state"
	ActionUnlockState  Action = "unlock-state"
)

// StateInfo is what Settings › State shows for a diagram.
type StateInfo struct {
	Where    string          `json:"where"`
	Key      string          `json:"key"`
	Versions []state.Version `json:"versions"`
	Locked   bool            `json:"locked"`
	Lock     *state.LockInfo `json:"lock,omitempty"`
}

// ErrStateOff means rubixd keeps no state (demo mode).
var ErrStateOff = errors.New("this Rubix keeps no state (demo mode)")

// StateInfo says where a diagram's state is, its kept versions and who
// holds its lock.
func (s *Service) StateInfo(d *ir.Diagram, conn string) (*StateInfo, error) {
	if s.State == nil {
		return nil, ErrStateOff
	}
	st, key, err := s.storeFor(d, conn)
	if err != nil {
		return nil, err
	}
	out := &StateInfo{Where: st.Where(), Key: key, Versions: []state.Version{}}
	if v, ok := st.(state.Versioned); ok {
		vs, err := v.Versions(key)
		if err != nil {
			return nil, err
		}
		if vs != nil {
			out.Versions = vs
		}
	}
	if l, ok := st.(state.Locker); ok {
		info, held, err := l.Holder(key)
		if err != nil {
			return nil, err
		}
		if held {
			out.Locked, out.Lock = true, &info
		}
	}
	return out, nil
}

// confirmName checks the typed name, as for Destroy.
func confirmName(d *ir.Diagram, typed string) error {
	if strings.TrimSpace(typed) != d.Metadata.Name {
		return fmt.Errorf("type the diagram's name, %q, to confirm", d.Metadata.Name)
	}
	return nil
}

// busy reports whether a run of this diagram and connection is going.
func (s *Service) busy(d *ir.Diagram, conn string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.runs {
		if r.Req.Diagram != nil && r.Req.Diagram.Metadata.ID == d.Metadata.ID && r.Req.Connection == conn && !r.Hub.Closed() {
			return true
		}
	}
	return false
}

// RestoreState makes an earlier version the current state, confirmed by the
// diagram's name, and records it in the deploy log. The replaced state stays
// as a version. Run Plan afterwards to see what differs from Azure.
func (s *Service) RestoreState(d *ir.Diagram, conn, version, typed, who string) (int64, error) {
	if s.State == nil {
		return 0, ErrStateOff
	}
	if err := confirmName(d, typed); err != nil {
		return 0, err
	}
	if s.busy(d, conn) {
		return 0, errors.New("a run of this diagram is going: wait for it to finish")
	}
	st, key, err := s.storeFor(d, conn)
	if err != nil {
		return 0, err
	}
	serial, err := state.Restore(st, key, version, who)
	e := LogEntry{Time: s.clock(), Action: ActionRestoreState, DiagramID: d.Metadata.ID, DiagramName: d.Metadata.Name,
		Environment: string(d.Metadata.Environment), Connection: conn, Principal: who, Removed: []string{}, Backup: version, Status: Done}
	if err != nil {
		e.Status, e.Error = Failed, err.Error()
	}
	_ = s.record(e)
	return serial, err
}

// UnlockState breaks a lock left by a run that can't release it, confirmed
// by the diagram's name, and records it.
func (s *Service) UnlockState(d *ir.Diagram, conn, typed, who string) error {
	if s.State == nil {
		return ErrStateOff
	}
	if err := confirmName(d, typed); err != nil {
		return err
	}
	if s.busy(d, conn) {
		return errors.New("a run of this diagram is going on this computer: it holds the lock, and releases it when it ends")
	}
	st, key, err := s.storeFor(d, conn)
	if err != nil {
		return err
	}
	l, ok := st.(state.Locker)
	if !ok {
		return errors.New("this state store has no locks to break")
	}
	err = l.BreakLock(key)
	e := LogEntry{Time: s.clock(), Action: ActionUnlockState, DiagramID: d.Metadata.ID, DiagramName: d.Metadata.Name,
		Environment: string(d.Metadata.Environment), Connection: conn, Principal: who, Removed: []string{}, Status: Done}
	if err != nil {
		e.Status, e.Error = Failed, err.Error()
	}
	_ = s.record(e)
	return err
}
