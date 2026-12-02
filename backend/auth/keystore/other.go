//go:build !windows

package keystore

import (
	"fmt"
	"runtime"

	"github.com/c-demone/rubix/backend/auth"
)

// newPlatform is the fallback for systems without a keychain implementation.
func newPlatform() (auth.Secrets, error) {
	return nil, fmt.Errorf("no keychain implementation for %s yet", runtime.GOOS)
}
