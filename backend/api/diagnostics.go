package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/ir"
)

// Diagnostics is what Help › Copy Diagnostics puts on the clipboard for a
// bug report: versions, connections, recent runs and the open diagram, with
// secrets removed and IDs, emails and keys masked.
type Diagnostics struct {
	Rubix       string             `json:"rubix"`
	OS          string             `json:"os"`
	Go          string             `json:"go"`
	Terraform   string             `json:"terraform"`
	Provider    string             `json:"provider"`
	Created     time.Time          `json:"created"`
	Connections []diagConnection   `json:"connections"`
	Runs        []deploy.RunRecord `json:"runs"`
	// LastFailure is the warnings and errors of the newest failed run.
	LastFailure []string        `json:"last_failure,omitempty"`
	Diagram     json.RawMessage `json:"diagram,omitempty"`
}

type diagConnection struct {
	Name       string `json:"name"`
	Provider   string `json:"provider"`
	Method     string `json:"method"`
	Tenant     string `json:"tenant,omitempty"`
	Scope      string `json:"scope,omitempty"`
	Production bool   `json:"production,omitempty"`
}

// diagnosticsRuns is how many recent runs the report lists.
const diagnosticsRuns = 10

// diagnostics builds the report. The body is optional: {"diagram": {...}}.
func (s *server) diagnostics(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Diagram *ir.Diagram `json:"diagram"`
	}
	if r.ContentLength != 0 && !decode(w, r, &body) {
		return
	}
	d := Diagnostics{
		Rubix:       s.cfg.Version,
		OS:          runtime.GOOS + "/" + runtime.GOARCH,
		Go:          runtime.Version(),
		Provider:    "azurerm ~> " + deploy.ProviderMajor + ".x",
		Created:     time.Now().UTC().Truncate(time.Second),
		Connections: []diagConnection{}, Runs: []deploy.RunRecord{},
	}
	if s.cfg.Deploy != nil {
		d.Terraform = terraformVersion(r.Context(), s.cfg.Deploy.TF)
		runs, _ := s.cfg.Deploy.History("", diagnosticsRuns)
		for _, run := range runs {
			run.Principal = Redact(run.Principal)
			run.Subscription = Redact(run.Subscription)
			run.Error = Redact(run.Error)
			d.Runs = append(d.Runs, run)
		}
		for _, run := range runs {
			if run.Status != deploy.Failed {
				continue
			}
			evs, _ := s.cfg.Deploy.RunEvents(run.ID)
			for _, e := range evs {
				if e.Kind == deploy.KindLog && (e.Level == "warn" || e.Level == "error") {
					d.LastFailure = append(d.LastFailure, Redact(e.Message))
				}
			}
			if n := len(d.LastFailure); n > 50 {
				d.LastFailure = d.LastFailure[n-50:]
			}
			break
		}
	}
	if s.cfg.Auth != nil {
		conns, _ := s.cfg.Auth.List()
		for _, c := range conns {
			d.Connections = append(d.Connections, diagConnection{
				Name: Redact(c.Name), Provider: string(c.Provider), Method: c.Method,
				Tenant: Redact(c.Tenant), Scope: Redact(c.Scope), Production: c.Production,
			})
		}
	}
	if body.Diagram != nil {
		d.Diagram = RedactDiagram(body.Diagram)
	}
	writeJSON(w, 200, d)
}

// terraformVersion is `terraform version`'s first line, "demo" in demo mode
// (where terraform is rubixd itself), or why it couldn't be run.
func terraformVersion(ctx context.Context, tf deploy.Terraform) string {
	if len(tf.Prefix) > 0 {
		return "demo (simulated)"
	}
	bin := tf.Bin
	if bin == "" {
		bin = "terraform"
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "version").Output()
	if err != nil {
		return "not found: " + err.Error()
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return line
}

// secretKeys are diagram properties left out of the report entirely.
var secretKeys = map[string]bool{
	"admin_password": true, "ssh_key": true, "user_data": true, "custom_data": true,
	"params": true, "password": true, "secret": true, "client_secret": true,
}

// RedactDiagram returns the diagram as JSON without secrets and with IDs,
// emails and keys masked.
func RedactDiagram(d *ir.Diagram) json.RawMessage {
	b, err := json.Marshal(d)
	if err != nil {
		return nil
	}
	var v any
	if json.Unmarshal(b, &v) != nil {
		return nil
	}
	out, _ := json.Marshal(redactValue(v))
	return out
}

func redactValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if secretKeys[k] {
				t[k] = "(removed)"
				continue
			}
			t[k] = redactValue(x)
		}
	case []any:
		for i, x := range t {
			t[i] = redactValue(x)
		}
	case string:
		return Redact(t)
	}
	return v
}

var (
	guidRe  = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-([0-9a-f]{8})([0-9a-f]{4})\b`)
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9.-]+\.[A-Za-z]{2,})`)
	sshRe   = regexp.MustCompile(`\b(ssh-(?:rsa|ed25519|dss)|ecdsa-sha2-nistp\d+) [A-Za-z0-9+/=]+(?: \S+)?`)
	keyRe   = regexp.MustCompile(`(?i)((?:password|secret|token|key|sig|AccountKey|SharedAccessSignature)["']?\s*[=:]\s*["']?)[^\s"'&;,]+`)
	bearRe  = regexp.MustCompile(`(?i)\bBearer [A-Za-z0-9._~+/=-]+`)
)

// Redact masks what could identify a tenant or person, or let someone in:
// GUIDs keep their last 4 characters, emails keep their domain, SSH public
// keys, bearer tokens and key=value secrets are replaced.
func Redact(s string) string {
	if s == "" {
		return s
	}
	s = guidRe.ReplaceAllString(s, "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx$2")
	s = emailRe.ReplaceAllString(s, "***@$1")
	s = sshRe.ReplaceAllString(s, "$1 (key removed)")
	s = bearRe.ReplaceAllString(s, "Bearer (removed)")
	s = keyRe.ReplaceAllString(s, "${1}(removed)")
	return s
}
