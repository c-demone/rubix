// Package faketf imitates the parts of the terraform CLI that Rubix drives, so
// the whole pipeline (events, progress, dock) can run with no cloud account and
// no terraform install. It reads the generated main.tf to learn which
// resources exist and emits the same -json lines the real tool does.
package faketf

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// Flag is the first argument that switches rubixd into fake-terraform mode.
const Flag = "--fake-terraform"

var resRe = regexp.MustCompile(`(?m)^resource\s+"([^"]+)"\s+"([^"]+)"`)

// Delay is the pause between resource steps. Tests set it to zero.
var Delay = 700 * time.Millisecond

func emit(w io.Writer, v map[string]any) {
	b, _ := json.Marshal(v)
	fmt.Fprintln(w, string(b))
}

func addrs(dir string) []string {
	b, _ := os.ReadFile(filepath.Join(dir, "main.tf"))
	var out []string
	for _, m := range resRe.FindAllStringSubmatch(string(b), -1) {
		out = append(out, m[1]+"."+m[2])
	}
	return out
}

func hook(a, action string, elapsed float64) map[string]any {
	h := map[string]any{"resource": map[string]any{"addr": a}, "action": action}
	if elapsed > 0 {
		h["elapsed_seconds"] = elapsed
	}
	return h
}

// Main runs one fake terraform command in dir and returns the exit code.
func Main(args []string, dir string, out io.Writer) int {
	if len(args) == 0 {
		return 1
	}
	rs := addrs(dir)
	switch args[0] {
	case "init":
		fmt.Fprintln(out, "Terraform has been successfully initialized! (demo mode: nothing was downloaded)")
	case "plan":
		action, kind := "create", "demo"
		if len(args) > 1 && args[1] == "-destroy" {
			action, kind = "delete", "destroy"
		}
		for _, a := range rs {
			emit(out, map[string]any{"type": "planned_change", "change": map[string]any{
				"resource": map[string]any{"addr": a}, "action": action}})
		}
		ch := map[string]any{"add": len(rs), "change": 0, "remove": 0, "operation": "plan"}
		if kind == "destroy" {
			ch["add"], ch["remove"] = 0, len(rs)
		}
		emit(out, map[string]any{"type": "change_summary", "changes": ch})
		_ = os.WriteFile(filepath.Join(dir, "tfplan"), []byte(kind), 0o600)
	case "apply", "destroy":
		action, op := "create", "apply"
		// "destroy", or applying a plan made with plan -destroy.
		if plan, _ := os.ReadFile(filepath.Join(dir, "tfplan")); args[0] == "destroy" || string(plan) == "destroy" {
			action, op = "delete", "destroy"
		}
		for i, a := range rs {
			emit(out, map[string]any{"type": "apply_start", "hook": hook(a, action, 0)})
			time.Sleep(Delay)
			emit(out, map[string]any{"type": "apply_progress", "hook": hook(a, action, float64(i+1))})
			time.Sleep(Delay)
			emit(out, map[string]any{"type": "apply_complete", "hook": hook(a, action, float64(i+2))})
		}
		ch := map[string]any{"add": len(rs), "change": 0, "remove": 0, "operation": op}
		if op == "destroy" {
			ch["add"], ch["remove"] = 0, len(rs)
		}
		emit(out, map[string]any{"type": "change_summary", "changes": ch})
		emit(out, map[string]any{"type": "outputs", "outputs": map[string]any{
			"demo": map[string]any{"value": "nothing was created: this was a demo run", "sensitive": false}}})
	default:
		fmt.Fprintln(out, "demo terraform: unsupported command "+args[0])
		return 1
	}
	return 0
}
