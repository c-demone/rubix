// Package rules is Rubix's rule engine. A rule is a CEL expression that runs
// against each resource in a diagram; when it is true, the rule fires and
// becomes a finding in the Review panel.
//
// Rules come in packs: YAML files with a name, a version and a list of rules.
// Rubix's own rules are a pack too (builtin.yaml), in the same format that
// institution packs will use, so anything a built-in rule can do, a pack rule
// can do. Go adds two things a YAML file can't: the functions rules call
// (reachable, has_edge, …, see env.go) and one-click fixes (fixes.go).
//
// CEL is sandboxed: an expression can read the resource and call the
// functions Rubix declares, and nothing else. It can't loop forever (a cost
// limit stops it), touch files or reach the network.
package rules

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/review"
)

// Pack is one YAML rule file.
type Pack struct {
	// Name identifies the pack in findings ("Rubix" for the built-in pack).
	Name string `yaml:"name"`
	// Version of the pack, shown with its findings in reports.
	Version string `yaml:"version"`
	// Description says what the pack is for.
	Description string `yaml:"description,omitempty"`
	Rules       []Rule `yaml:"rules"`
}

// Rule is one check.
type Rule struct {
	// ID is unique across all loaded packs: "net.ssh-from-internet".
	ID string `yaml:"id"`
	// Title is a short name for lists and docs.
	Title string `yaml:"title"`
	// Severity: error (blocks Plan and Deploy), warning or info.
	Severity review.Severity `yaml:"severity"`
	// Pillar: reliability, security, cost, operations or performance.
	Pillar review.Pillar `yaml:"pillar"`
	// AppliesTo lists resource types ("compute.virtual_machine"). Empty means
	// every resource.
	AppliesTo []ir.ResourceType `yaml:"applies_to,omitempty"`
	// When is the CEL expression. The rule fires when it is true.
	When string `yaml:"when"`
	// Message is the finding text. {name}, {type}, {id} and {region} are replaced with
	// the resource's values.
	Message string `yaml:"message"`
	// Hint says how to fix it.
	Hint string `yaml:"hint,omitempty"`
}

var (
	idPattern  = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z0-9][a-z0-9-]*)+$`)
	severities = map[review.Severity]bool{review.Error: true, review.Warning: true, review.Info: true}
	pillars    = map[review.Pillar]bool{review.Reliability: true, review.Security: true, review.Cost: true,
		review.Operations: true, review.Performance: true}
)

// Parse reads a pack and checks every field except the expressions, which
// Compile checks. Unknown keys are errors, so a typo like "serverity" isn't
// silently ignored.
func Parse(data []byte) (*Pack, error) {
	var p Pack
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("reading rule pack: %w", err)
	}
	if strings.TrimSpace(p.Name) == "" {
		return nil, fmt.Errorf("rule pack: name is required")
	}
	if len(p.Rules) == 0 {
		return nil, fmt.Errorf("rule pack %s: no rules", p.Name)
	}
	known := map[ir.ResourceType]bool{}
	for _, t := range ir.EditorSchema().Types {
		known[t.Type] = true
	}
	seen := map[string]bool{}
	for i, r := range p.Rules {
		at := fmt.Sprintf("rule pack %s, rule %d", p.Name, i+1)
		if r.ID != "" {
			at = fmt.Sprintf("rule pack %s, rule %s", p.Name, r.ID)
		}
		switch {
		case !idPattern.MatchString(r.ID):
			return nil, fmt.Errorf("%s: id %q must be lowercase words separated by dots, like net.ssh-from-internet", at, r.ID)
		case seen[r.ID]:
			return nil, fmt.Errorf("%s: id is used twice", at)
		case strings.TrimSpace(r.Title) == "":
			return nil, fmt.Errorf("%s: title is required", at)
		case !severities[r.Severity]:
			return nil, fmt.Errorf("%s: severity %q must be error, warning or info", at, r.Severity)
		case !pillars[r.Pillar]:
			return nil, fmt.Errorf("%s: pillar %q must be reliability, security, cost, operations or performance", at, r.Pillar)
		case strings.TrimSpace(r.When) == "":
			return nil, fmt.Errorf("%s: when (the CEL expression) is required", at)
		case strings.TrimSpace(r.Message) == "":
			return nil, fmt.Errorf("%s: message is required", at)
		}
		for _, t := range r.AppliesTo {
			if !known[t] {
				return nil, fmt.Errorf("%s: applies_to: unknown resource type %q", at, t)
			}
		}
		seen[r.ID] = true
	}
	return &p, nil
}

// message fills in {name}, {type}, {id} and {region}.
func message(tmpl string, r ir.Resource) string {
	return strings.NewReplacer("{name}", r.Name, "{type}", string(r.Type), "{id}", r.ID, "{region}", r.Region).Replace(tmpl)
}
