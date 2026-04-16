package terraform
// Package terraform wraps the terraform CLI binary.
// It handle init/plan/apply/destroy and injects Azure credentials
// as ARM_* environment variables so they never touch the filesystem.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	
	"github.com/c-demone/rubix/backend/credentials"
)

// Runner executes terraform commands against a working directory.
type Runner struct {
	creds credentials.Credentials
	tfBin string // path to terraform binary
}

// NewRunner creates a Runner instance, locating the terraform binary on PATH
func NewRunner(creds credentials.Credentials) (*Runner, error) {
	tfBin, err := exec.LookPath("terraform")
	if err != nil {
		return nil, fmt.Errorf("terraform not found on PATH: %w", err)
	}
	return &Runner{creds: creds, tfBin: tfBin}, nil
}

// LogLine is a single streamed log entry send to the fronted via SSE.
type LogLine struct {
	Type string  `json:"type"`      // "log" | "done" | "error"
	Line string  `json:"line"`      // human-readable output
	ExitCode int `json:"exit_code"` // set when Type is "done"
}

// PlanResult is returned by Plan
type PlanResult struct {
	PlanFile string // path to the saved plan file (plan.out)
	Summary  string // human-readable summary of the plan
	HasDiff  bool   // true if the plan has changes to apply
}

// -- Public methods ----------------------------------------------------------

// Init runs `terraform init` in workDir.
func (r *Runner) Init(ctx context.Context, workDir string) error {
	cmd := r.cmd(ctx, workDir, "init", "-no-color", "-input=false")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("terraform init failed: %w\n%s", err, string(out))
	}
	return nil
}

// Plan runs `terraform plan` and saves the plan file to workDir/plan.out.
// Returns a PlanResult with the plan file path and whether changes exist.
func (r *Runner) Plan(ctx context.Context, workDir string) (*PlanResult, error) {
	planFile := filepath.Join(workDir, "plan.out")

	cmd := r.cmd(ctx, workDir,
		"plan",
		"-no-color",
		"-input=false",
		"-out="+planFile,
	)

	out, err := cmd.CombinedOutput()
	output := string(out)

	if err != nil {
		return nil, fmt.Errorf("terraform plan failed: %w\n%s", err, output)
	}

	return &PlanResult{
		PlanFile: planFile,
		Summary:  extractSummaryLine(output),
		HasDiff:  !containsNoChanges(output),
	}, nil
}

// Apply runs `terraform apply` on a previously saved plan file.
// Streams stdout/stderr line by line to the provided channel.
// The caller is responsible for closing done handling.
func (r *Runner) Apply(ctx context.Context, workDir, planFile string, lines chan <- LogLine) error {
	return r.stream(ctx, workDir, lines,
		"apply",
		"-no-color",
		"-input=false",
		"-auto-approve",
		planFile,
	)
}

// Destroy runs `terraform destroy` against the working directory.
// Streams output line by line to the provided channel.
func (r *Runner) Destroy(ctx context.Context workDir string, lines chan<- LogLine) error {
	return r.stream(ctx, workDir, lines,
		"destroy",
		"-no-color",
		"-input=false",
		"-auto-approve",
	)
}

// PlanJSON runs `terraform show -json` on a saved plan file and returns
// the raw JSON bytes. Used by Infracost runner.
func (r *Runner) PlanJSON(ctx context.Context, workDir, planFile string) ([]byte, error) {
	cmd := r.cmd(ctx, workDir, "show", "-json", planFile)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("terraform show -json failed: %w", err)
	}
	return out, nil
}

// -- Internal ----------------------------------------------------------------

// cmd builds an exec.CMd with ARM_* credentials injected as env vars.
// Credentials are passed via environment - never written to disk.
func (r *Runner) cmd(ctx context.Context workDir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, r.tfBin, args...)
	cmd.Dir = workDir

	// Start from current environment then inject Azure credentials.
	// ARM_* variables are read automatically by the azurerm provider.
	cmd.Env = append(os.Environ(),
		"ARM_SUBSCRIPTION_ID="+r.creds.Azure.SubscriptionID,
		"ARM_TENANT_ID="+r.creds.Azure.TenantID,
		"ARM_CLIENT_ID"=+r.creds.Azure.ClientID,
		"ARM_CLIENT_SECRET="+r.creds.Azure.ClientSecret,
		// Disable checkpoint and colour for clean programmatic output
		"CHECKPOINT_DISABLE=1"
		"TF_IN_AUTOMATION=1"
	)

	return cmd
}

// stream runs a terraform command and sends each output line to the channel.
// Sends a final LogLine{Type:"done"} when the process exits.
func (r *Runner) stream(ctx context.Context, workDir string, lines chan<- LogLine, args ...string) error {
	cmd := r.cmd(ctx, workDir, args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start: %w", err)
	}

	// Stream both stdout and stderr to the channel
	go streamPipe(stdout, lines)
	go streamPipe(stderr, lines)

	err = cmd.Wait()
	exitCode := 0
	if err != nil {
		if exitCode, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		}
	}

	lines <- LogLine{
		Type:     "done",
		ExitCode: exitCode,
	}

	if exitCode != 0 {
		return fmt.Errorf("terraform exited with code %d", exitCode)
	}
	return nil
}

// streamPipe reads liens from a pipe and sends them to the channel.
func streamPipe(r io.Reader, lines chan<- LogLine) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lines <- LogLine{
			Type: "log",
			Line: scanner.Text(),
		}
	}
}

// -- Plan output parsing -----------------------------------------------------

// planSummary is used to parse terraform plan -json output
type planSummary struct {
	Changes struct {
		Add    int `json:"add"`
		Change int `json:"change"`
		Remove int `json:"remove"`
	} `json:"resource_changes"`
}

func extractSummaryLine(output string) string {
	// Look for the humman-readable summary line terraform always emits
	// e.g. "Plan: 3 to add, 0 to change, 0 to destroy."
	scanner := bufio.NewScanner(
		&stringReader{s: output},
	)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 6 && line[:5] == "Plan:" {
			return line
		}
		if line == "No changes. Your infrastrcture matches the configuration." {
			return line
		}

	}
	return ""
}

func containsNoChanges(output string) bool {
	return extractSummaryLine(output) == "No changes. Your infrastrcture matches the configuration."
}

// ParsePlanJSON parses the JSON output of `terraform show -json` into a
// summary suitable for the fronted diff view.
func ParsePlanJSON(data []byte) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parse plan JSON: %w", err)
	}
	return result, nil
}

// stringReader adapts a string to io.Reader for bufio.Scanner.
type stringReader struct {
	s   string
	pos int
}

func (r *stringReader) Read(p []byte) (n int, err error) {
	if r.pos >= len(r.s) {
		return 0, io.EOF
	}
	n = copy(p, r.s[r.pos:])
	r.pos += n
	return n, nil
}
