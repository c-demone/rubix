package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/c-demone/rubix/backend/deploy"
)

// defaultKeyFiles are tried in order. Only .pub files are ever opened: the
// private key next to them is never read.
var defaultKeyFiles = []string{"id_ed25519.pub", "id_ecdsa.pub", "id_rsa.pub"}

// findDefaultSSHKey returns the first valid public key under home/.ssh.
func findDefaultSSHKey(home string) (path, key string, ok bool) {
	for _, name := range defaultKeyFiles {
		p := filepath.Join(home, ".ssh", name)
		fi, err := os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > 16<<10 {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		k := strings.TrimSpace(string(b))
		if deploy.ValidSSHPublicKey(k) {
			return p, k, true
		}
	}
	return "", "", false
}

// defaultSSHKey lets Settings prefill the SSH key. 404 when none is found.
func (s *server) defaultSSHKey(w http.ResponseWriter, _ *http.Request) {
	home := s.cfg.Home
	if home == "" {
		var err error
		if home, err = os.UserHomeDir(); err != nil {
			writeErr(w, http.StatusNotFound, "no home folder")
			return
		}
	}
	p, k, ok := findDefaultSSHKey(home)
	if !ok {
		writeErr(w, http.StatusNotFound, "no public key found in ~/.ssh (looked for "+strings.Join(defaultKeyFiles, ", ")+")")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": p, "key": k})
}
