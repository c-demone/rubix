package deploy

import (
	"fmt"
	"strings"

	"github.com/c-demone/rubix/backend/compiler"
)

// sshKeyTypes are the OpenSSH public key types Azure accepts for Linux VMs.
var sshKeyTypes = []string{"ssh-rsa", "ssh-ed25519", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521"}

// ValidSSHPublicKey reports whether s is a single OpenSSH public key line:
// "<type> <base64 key> [comment]". It is a shape check, not a parse.
func ValidSSHPublicKey(s string) bool {
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, "\r\n") {
		return false
	}
	f := strings.Fields(s)
	if len(f) < 2 || len(f[1]) < 60 {
		return false
	}
	for _, t := range sshKeyTypes {
		if f[0] == t {
			return true
		}
	}
	return false
}

// inputEnv turns the compiler's required Terraform variables into TF_VAR_
// entries from the request. A missing input fails the run before Terraform
// starts, with a message that says where to fix it.
func inputEnv(req Request, inputs []string) ([]string, error) {
	var env []string
	for _, name := range inputs {
		switch name {
		case compiler.InputSSHPublicKey:
			key := strings.TrimSpace(req.SSHPublicKey)
			if key == "" {
				return nil, fmt.Errorf("this diagram has Linux VMs without an SSH key; add your SSH public key in Settings › Deploy")
			}
			env = append(env, "TF_VAR_"+name+"="+key)
		default:
			return nil, fmt.Errorf("the compiled config needs Terraform variable %q, which Rubix cannot supply yet", name)
		}
	}
	return env, nil
}

// keySummary shortens a public key for the log: type and comment, no key body.
func keySummary(key string) string {
	f := strings.Fields(key)
	if len(f) >= 3 {
		return f[0] + " … " + strings.Join(f[2:], " ")
	}
	if len(f) >= 1 {
		return f[0] + " …"
	}
	return ""
}
