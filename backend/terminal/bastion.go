package terminal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// Bastion opens real sessions: an az tunnel, then SSH over it.
type Bastion struct {
	// AZ is the Azure CLI; "az" on PATH when empty.
	AZ string
	// Home holds ~/.ssh (private keys tried after the SSH agent).
	Home string
	// HostsFile keeps each VM's SSH host key, trusted on first use.
	HostsFile string
	// Env is the connection's sign-in environment (its own AZURE_CONFIG_DIR).
	Env []string
}

// Open starts the tunnel and an SSH shell of cols×rows.
func (b *Bastion) Open(ctx context.Context, t Target, cols, rows int) (Session, string, error) {
	port, err := freePort()
	if err != nil {
		return nil, "", err
	}
	az := b.AZ
	if az == "" {
		az = "az"
	}
	tctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(tctx, az, "network", "bastion", "tunnel", "--name", t.BastionName, "--resource-group", t.BastionRG,
		"--target-resource-id", t.VMID, "--resource-port", "22", "--port", strconv.Itoa(port), "--subscription", t.Subscription)
	// The bastion and ssh CLI extensions install themselves if missing.
	cmd.Env = append(append(os.Environ(), b.Env...), "AZURE_EXTENSION_USE_DYNAMIC_INSTALL=yes_without_prompt", "AZURE_CORE_ONLY_SHOW_ERRORS=true")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		cancel()
		return nil, "", fmt.Errorf("couldn't start the Azure CLI (az): %w", err)
	}
	stop := func() { cancel(); _ = cmd.Wait() }

	// Wait for the tunnel to listen (az prints nothing useful until then).
	addr := "127.0.0.1:" + strconv.Itoa(port)
	var conn net.Conn
	for deadline := time.Now().Add(90 * time.Second); ; {
		if conn, err = net.DialTimeout("tcp", addr, time.Second); err == nil {
			break
		}
		if cmd.ProcessState != nil || time.Now().After(deadline) || ctx.Err() != nil {
			stop()
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = "the tunnel didn't open in time"
			}
			return nil, "", fmt.Errorf("Bastion tunnel to %s: %s", t.VMName, lastLine(msg))
		}
		time.Sleep(500 * time.Millisecond)
	}

	auths, err := b.authMethods()
	if err != nil {
		conn.Close()
		stop()
		return nil, "", err
	}
	var fingerprint string
	cfg := &ssh.ClientConfig{User: t.AdminUsername, Auth: auths, Timeout: 30 * time.Second,
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			fp, err := b.checkHost(t.VMID, key)
			fingerprint = fp
			return err
		}}
	sc, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		conn.Close()
		stop()
		return nil, "", fmt.Errorf("SSH to %s as %s: %v (check the VM's NSG allows port 22 from AzureBastionSubnet, and that your key is the one the VM was deployed with)", t.VMName, t.AdminUsername, err)
	}
	client := ssh.NewClient(sc, chans, reqs)
	sess, err := client.NewSession()
	if err != nil {
		client.Close()
		stop()
		return nil, "", err
	}
	in, _ := sess.StdinPipe()
	pr, pw := io.Pipe()
	sess.Stdout, sess.Stderr = pw, pw
	if err := sess.RequestPty("xterm-256color", rows, cols, ssh.TerminalModes{ssh.ECHO: 1}); err != nil {
		client.Close()
		stop()
		return nil, "", err
	}
	if err := sess.Shell(); err != nil {
		client.Close()
		stop()
		return nil, "", err
	}
	s := &sshSession{sess: sess, client: client, in: in, out: pr, stop: stop}
	go func() { _ = sess.Wait(); pw.Close() }()
	return s, fingerprint, nil
}

type sshSession struct {
	sess   *ssh.Session
	client *ssh.Client
	in     io.WriteCloser
	out    *io.PipeReader
	stop   func()
	once   sync.Once
}

func (s *sshSession) Read(p []byte) (int, error)  { return s.out.Read(p) }
func (s *sshSession) Write(p []byte) (int, error) { return s.in.Write(p) }
func (s *sshSession) Resize(cols, rows int) error { return s.sess.WindowChange(rows, cols) }
func (s *sshSession) Close() error {
	s.once.Do(func() { _ = s.sess.Close(); _ = s.client.Close(); s.stop() })
	return nil
}

// authMethods: the SSH agent's keys first, then unencrypted private keys in
// ~/.ssh. Rubix never stores or asks for a passphrase: use an agent for those.
func (b *Bastion) authMethods() ([]ssh.AuthMethod, error) {
	var out []ssh.AuthMethod
	if sock := os.Getenv("SSH_AUTH_SOCK"); sock != "" {
		if c, err := net.Dial("unix", sock); err == nil {
			out = append(out, ssh.PublicKeysCallback(agent.NewClient(c).Signers))
		}
	}
	var signers []ssh.Signer
	for _, name := range []string{"id_ed25519", "id_ecdsa", "id_rsa"} {
		pem, err := os.ReadFile(filepath.Join(b.Home, ".ssh", name))
		if err != nil {
			continue
		}
		if s, err := ssh.ParsePrivateKey(pem); err == nil {
			signers = append(signers, s)
		}
	}
	if len(signers) > 0 {
		out = append(out, ssh.PublicKeys(signers...))
	}
	if len(out) == 0 {
		return nil, errors.New("no SSH key to sign in with: start ssh-agent with your key (ssh-add), or keep an unencrypted key in ~/.ssh")
	}
	return out, nil
}

var hostsMu sync.Mutex

// checkHost trusts a VM's host key the first time and refuses a different
// one later (a changed key can mean someone is in the middle).
func (b *Bastion) checkHost(vmID string, key ssh.PublicKey) (string, error) {
	sum := sha256.Sum256(key.Marshal())
	fp := "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(sum[:]), "=")
	hostsMu.Lock()
	defer hostsMu.Unlock()
	known := map[string]string{}
	if raw, err := os.ReadFile(b.HostsFile); err == nil {
		_ = json.Unmarshal(raw, &known)
	}
	id := strings.ToLower(vmID)
	if old, ok := known[id]; ok {
		if old != fp {
			return fp, fmt.Errorf("the VM's host key changed (was %s, now %s): if you redeployed it, forget it in %s; otherwise don't connect", old, fp, b.HostsFile)
		}
		return fp, nil
	}
	known[id] = fp
	raw, _ := json.MarshalIndent(known, "", "  ")
	if err := os.MkdirAll(filepath.Dir(b.HostsFile), 0o700); err != nil {
		return fp, err
	}
	return fp, os.WriteFile(b.HostsFile, raw, 0o600)
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
