package deploy

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Terraform runs the terraform binary and feeds its output to a Translator.
type Terraform struct {
	Bin string // defaults to "terraform"
	// Prefix is placed before every argument. Demo mode uses it to re-run
	// rubixd itself as a fake terraform.
	Prefix []string
}

func (t Terraform) bin() string {
	if t.Bin != "" {
		return t.Bin
	}
	return "terraform"
}

// Run executes `terraform <args>` in dir with exactly the given environment.
// Both output streams are read to completion before Wait, so no line is lost.
// Cancelling ctx sends an interrupt first so Terraform can release its state
// lock and stop cleanly.
func (t Terraform) Run(ctx context.Context, dir string, env []string, tr *Translator, red *Redactor, args ...string) error {
	cmd := exec.CommandContext(ctx, t.bin(), append(append([]string{}, t.Prefix...), args...)...)
	cmd.Dir = dir
	cmd.Env = append(env, "TF_IN_AUTOMATION=1", "TF_INPUT=0", "CHECKPOINT_DISABLE=1")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGINT) }
	cmd.WaitDelay = 30 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	var wg sync.WaitGroup
	pump := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			tr.Line(red.Clean(sc.Text()))
		}
	}
	wg.Add(2)
	go pump(stdout)
	go pump(stderr)
	wg.Wait()
	return cmd.Wait()
}

// Redactor masks secret values before text leaves the backend.
type Redactor struct{ values []string }

var secretKey = regexp.MustCompile(`(?i)(SECRET|PASSWORD|TOKEN|KEY|CERTIFICATE)`)

// NewRedactor collects the values of secret-looking environment variables.
func NewRedactor(env []string) *Redactor {
	r := &Redactor{}
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if ok && len(v) >= 6 && secretKey.MatchString(k) && !strings.HasSuffix(k, "_PATH") && !strings.HasPrefix(v, "/") {
			r.values = append(r.values, v)
		}
	}
	return r
}

// Clean replaces any secret value in s with ***.
func (r *Redactor) Clean(s string) string {
	if r == nil {
		return s
	}
	for _, v := range r.values {
		s = strings.ReplaceAll(s, v, "***")
	}
	return s
}

func writeFiles(dir string, files map[string]string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(dir+"/"+name, []byte(body), 0o600); err != nil {
			return err
		}
	}
	return nil
}
