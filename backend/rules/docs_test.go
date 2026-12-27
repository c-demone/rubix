package rules_test

import (
	"os"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/rules"
	"github.com/c-demone/rubix/backend/templates"
)

// The docs list every built-in rule and every template; these fail when one is
// added, or a rule's severity changes, without its row.
func TestEveryRuleIsDocumented(t *testing.T) {
	page := read(t, "../../docs/review.md")
	e, err := rules.Builtin()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range e.Rules() {
		if !strings.Contains(page, "| `"+r.ID+"` | "+string(r.Severity)+" |") {
			t.Errorf("docs/review.md has no row for %s (%s) in its built-in rules", r.ID, r.Severity)
		}
	}
}

func TestEveryFunctionIsDocumented(t *testing.T) {
	page := read(t, "../../docs/rules.md")
	names, err := rules.FunctionNames()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) < 15 {
		t.Fatalf("only found %v", names)
	}
	for _, n := range names {
		if !strings.Contains(page, "| `"+n+"(") {
			t.Errorf("docs/rules.md has no row for %s() in its functions", n)
		}
	}
}

func TestEveryTemplateIsDocumented(t *testing.T) {
	all, err := templates.All()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../../docs/quickstart.md", "../../docs/templates.md"} {
		page := read(t, name)
		for _, tp := range all {
			// State storage (personal) and (enterprise) share a row.
			if base, _, _ := strings.Cut(tp.Name, " (p"); !strings.Contains(page, "| **"+tp.Name+"**") && !strings.Contains(page, "| **"+strings.TrimSuffix(base, " (enterprise)")) {
				t.Errorf("%s doesn't list the %s template", name, tp.Name)
			}
		}
	}
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
