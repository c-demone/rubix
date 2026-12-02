//go:build windows

package keystore

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"github.com/c-demone/rubix/backend/auth"
)

// Windows Credential Manager, through advapi32 directly so the backend keeps
// no third-party dependencies. Secrets are generic credentials named
// "app.rubix:<namespace>/<key>", stored for the signed-in user only
// (CRED_PERSIST_LOCAL_MACHINE: this machine, this user, not roamed). They show
// up in Control Panel › Credential Manager › Windows Credentials.

var (
	advapi32       = syscall.NewLazyDLL("advapi32.dll")
	procCredWrite  = advapi32.NewProc("CredWriteW")
	procCredRead   = advapi32.NewProc("CredReadW")
	procCredDelete = advapi32.NewProc("CredDeleteW")
	procCredFree   = advapi32.NewProc("CredFree")
)

const (
	credTypeGeneric         = 1
	credPersistLocalMachine = 2
	errNotFound             = syscall.Errno(1168) // ERROR_NOT_FOUND
)

// credential mirrors the Win32 CREDENTIALW struct.
type credential struct {
	Flags              uint32
	Type               uint32
	TargetName         *uint16
	Comment            *uint16
	LastWritten        syscall.Filetime
	CredentialBlobSize uint32
	CredentialBlob     *byte
	Persist            uint32
	AttributeCount     uint32
	Attributes         uintptr
	TargetAlias        *uint16
	UserName           *uint16
}

type windowsStore struct{}

func newPlatform() (auth.Secrets, error) {
	if err := advapi32.Load(); err != nil {
		return nil, fmt.Errorf("no keychain found: %v", err)
	}
	return windowsStore{}, nil
}

func target(name string) string { return service + ":" + name }

// read returns one credential's blob and comment.
func read(name string) (string, string, error) {
	t, err := syscall.UTF16PtrFromString(target(name))
	if err != nil {
		return "", "", err
	}
	var c *credential
	r, _, e := procCredRead.Call(uintptr(unsafe.Pointer(t)), credTypeGeneric, 0, uintptr(unsafe.Pointer(&c)))
	if r == 0 {
		if errors.Is(e, errNotFound) {
			return "", "", auth.ErrNotFound
		}
		return "", "", fmt.Errorf("keychain read failed: %v", e)
	}
	defer procCredFree.Call(uintptr(unsafe.Pointer(c)))
	blob := ""
	if c.CredentialBlobSize > 0 {
		blob = string(unsafe.Slice(c.CredentialBlob, c.CredentialBlobSize))
	}
	return blob, utf16z(c.Comment), nil
}

// utf16z reads a NUL-terminated UTF-16 string, stopping at 64 characters
// (comments here hold a chunk count, so they are always short).
func utf16z(p *uint16) string {
	if p == nil {
		return ""
	}
	var u []uint16
	for i := 0; i < 64; i++ {
		ch := *(*uint16)(unsafe.Add(unsafe.Pointer(p), i*2))
		if ch == 0 {
			break
		}
		u = append(u, ch)
	}
	return syscall.UTF16ToString(u)
}

func write(name, value, comment string) error {
	t, err := syscall.UTF16PtrFromString(target(name))
	if err != nil {
		return err
	}
	cm, err := syscall.UTF16PtrFromString(comment)
	if err != nil {
		return err
	}
	user, _ := syscall.UTF16PtrFromString("rubix")
	c := credential{
		Type:               credTypeGeneric,
		TargetName:         t,
		Comment:            cm,
		CredentialBlobSize: uint32(len(value)),
		Persist:            credPersistLocalMachine,
		UserName:           user,
	}
	if len(value) > 0 {
		b := []byte(value)
		c.CredentialBlob = &b[0]
	}
	if r, _, e := procCredWrite.Call(uintptr(unsafe.Pointer(&c)), 0); r == 0 {
		return fmt.Errorf("keychain write failed: %v", e)
	}
	return nil
}

func remove(name string) {
	if t, err := syscall.UTF16PtrFromString(target(name)); err == nil {
		procCredDelete.Call(uintptr(unsafe.Pointer(t)), credTypeGeneric, 0)
	}
}

func (windowsStore) Get(ns, k string) (string, error) {
	base := account(ns, k)
	first, comment, err := read(base)
	if err != nil {
		return "", err
	}
	n := parseCount(comment)
	var b strings.Builder
	b.WriteString(first)
	for i := 1; i < n; i++ {
		part, _, err := read(chunkName(base, i))
		if err != nil {
			return "", fmt.Errorf("keychain entry %s is incomplete: %v", base, err)
		}
		b.WriteString(part)
	}
	return b.String(), nil
}

func (s windowsStore) Set(ns, k, v string) error {
	base := account(ns, k)
	// Remove an older, longer value first so no stale chunks are left behind.
	_ = s.Delete(ns, k)
	parts := split(v)
	// Later chunks first: chunk 0 (with the count) appears only once the rest exist.
	for i := len(parts) - 1; i >= 0; i-- {
		comment := ""
		if i == 0 {
			comment = itoa(len(parts))
		}
		if err := write(chunkName(base, i), parts[i], comment); err != nil {
			return err
		}
	}
	return nil
}

func (windowsStore) Delete(ns, k string) error {
	base := account(ns, k)
	n := 1
	if _, comment, err := read(base); err == nil {
		n = parseCount(comment)
	}
	for i := n - 1; i >= 0; i-- {
		remove(chunkName(base, i))
	}
	return nil
}
