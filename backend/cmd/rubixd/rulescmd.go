package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/rules"
)

const rulesUsage = `usage:
  rubixd rules check PACK.yaml [DIAGRAM.rbx ...]
      check a rule pack loads next to the built-in one (format, CEL, ids);
      with diagrams, review each with the built-in pack plus this one and
      print the pack's findings. Exits 1 if the pack doesn't load or any
      diagram has an error-level finding from it.
`

// rulesCmd lets pack authors test a pack without the app, for example in
// the CI of the repository the pack lives in.
func rulesCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[0] != "check" {
		fmt.Fprint(stderr, rulesUsage)
		return 2
	}
	b, err := os.ReadFile(args[1])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	p, err := rules.Parse(b)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	builtin, err := rules.Parse(rules.BuiltinYAML())
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	e, err := rules.New(builtin, p)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	load := "rules load"
	if len(p.Rules) == 1 {
		load = "rule loads"
	}
	fmt.Fprintf(stdout, "%s %s: %d %s\n", p.Name, p.Version, len(p.Rules), load)
	status := 0
	for _, path := range args[2:] {
		raw, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		var d ir.Diagram
		if err := json.Unmarshal(raw, &d); err != nil {
			fmt.Fprintf(stderr, "%s: not a diagram: %v\n", path, err)
			return 1
		}
		rep := review.Run(&d, e.Source())
		n := 0
		for _, f := range rep.Findings {
			if f.Source != p.Name {
				continue
			}
			n++
			fmt.Fprintf(stdout, "%s: %s %s: %s\n", path, f.Severity, f.Rule, f.Message)
			if f.Severity == review.Error {
				status = 1
			}
		}
		if len(rep.Issues) > 0 {
			fmt.Fprintf(stdout, "%s: %d validation issue(s); fix them in Rubix first, rules run on valid diagrams only\n", path, len(rep.Issues))
			status = 1
		} else if n == 0 {
			fmt.Fprintf(stdout, "%s: no findings from %s\n", path, p.Name)
		}
	}
	return status
}
