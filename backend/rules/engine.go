package rules

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sync"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"

	"github.com/c-demone/rubix/backend/graph"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/review"
)

//go:embed builtin.yaml
var builtinYAML []byte

// Engine checks diagrams against compiled rules. It is safe to share: one
// diagram is checked at a time.
type Engine struct {
	mu    sync.Mutex
	st    *state
	rules []compiled
}

type compiled struct {
	rule    Rule
	pack    string
	prg     cel.Program
	applies map[ir.ResourceType]bool // nil: every type
}

// New compiles every rule in the packs. Any rule that doesn't compile, or
// whose expression isn't true/false, stops it with an error naming the pack,
// the rule and the position in the expression.
func New(packs ...*Pack) (*Engine, error) {
	st := &state{}
	env, err := newEnv(st)
	if err != nil {
		return nil, fmt.Errorf("rule engine: %w", err)
	}
	e := &Engine{st: st}
	owner := map[string]string{}
	for _, p := range packs {
		for _, r := range p.Rules {
			if other, dup := owner[r.ID]; dup {
				return nil, fmt.Errorf("rule pack %s, rule %s: id is also used in pack %s", p.Name, r.ID, other)
			}
			owner[r.ID] = p.Name
			ast, iss := env.Compile(r.When)
			if iss != nil && iss.Err() != nil {
				return nil, fmt.Errorf("rule pack %s, rule %s: when: %v", p.Name, r.ID, iss.Err())
			}
			if t := ast.OutputType(); !t.IsExactType(cel.BoolType) && !t.IsExactType(cel.DynType) {
				return nil, fmt.Errorf("rule pack %s, rule %s: when must be true or false, but it gives %s", p.Name, r.ID, t)
			}
			prg, err := env.Program(ast, cel.CostLimit(costLimit))
			if err != nil {
				return nil, fmt.Errorf("rule pack %s, rule %s: %w", p.Name, r.ID, err)
			}
			c := compiled{rule: r, pack: p.Name, prg: prg}
			if len(r.AppliesTo) > 0 {
				c.applies = map[ir.ResourceType]bool{}
				for _, t := range r.AppliesTo {
					c.applies[t] = true
				}
			}
			e.rules = append(e.rules, c)
		}
	}
	return e, nil
}

var (
	builtinOnce sync.Once
	builtin     *Engine
	builtinErr  error
)

// BuiltinYAML is the built-in pack's source.
func BuiltinYAML() []byte { return builtinYAML }

// Builtin is the engine with Rubix's own rule pack (builtin.yaml).
func Builtin() (*Engine, error) {
	builtinOnce.Do(func() {
		var p *Pack
		if p, builtinErr = Parse(builtinYAML); builtinErr == nil {
			builtin, builtinErr = New(p)
		}
	})
	return builtin, builtinErr
}

// Rules lists the compiled rules, in pack order.
func (e *Engine) Rules() []Rule {
	out := make([]Rule, len(e.rules))
	for i, c := range e.rules {
		out[i] = c.rule
	}
	return out
}

// Source plugs the engine into Review.
func (e *Engine) Source() review.Source { return e.Check }

// acceptable are Rubix's own errors a person may deploy with anyway: a risk
// they can choose to take on something of their own. Not here: what Azure
// refuses (Bastion's rules), and anything from a pack, whose rule ids can't
// repeat a built-in one.
var acceptable = map[string]bool{"net.ssh-from-internet": true, "net.rdp-from-internet": true}

// Check runs every rule on every resource it applies to, in diagram order.
// A rule that fails at run time (say it reads a property a resource doesn't
// have without has()) becomes a warning that names it, instead of stopping
// the review.
func (e *Engine) Check(d *ir.Diagram) []review.Finding {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.st.ix = graph.NewIndex(d)
	e.st.net = netmodel.Build(d)
	e.st.grants = ir.Grants(d)
	dmap := diagramMap(d)

	var out []review.Finding
	for _, r := range e.st.ix.All() {
		rmap := toMap(r)
		for _, c := range e.rules {
			if c.applies != nil && !c.applies[r.Type] {
				continue
			}
			e.st.reached = nil
			val, _, err := c.prg.Eval(map[string]any{"resource": rmap, "diagram": dmap})
			if err != nil {
				out = append(out, review.Finding{
					Rule: c.rule.ID, Severity: review.Warning, Pillar: c.rule.Pillar, Source: c.pack, Resource: r.ID,
					Message: fmt.Sprintf("Rule %s couldn't be checked on %s: %v", c.rule.ID, r.Name, err),
					Hint:    fmt.Sprintf("This is a problem in the rule, not the diagram. Fix its expression in the %s pack, for example with has() before reading an optional property.", c.pack),
				})
				continue
			}
			if val != types.True {
				continue
			}
			f := review.Finding{
				Rule: c.rule.ID, Severity: c.rule.Severity, Pillar: c.rule.Pillar, Source: c.pack,
				Message: message(c.rule.Message, r), Hint: c.rule.Hint, Resource: r.ID,
				Acceptable: acceptable[c.rule.ID],
			}
			if res := e.st.reached; res != nil {
				for _, s := range res.Path {
					f.Path = append(f.Path, review.Hop{At: s.At, Name: s.Name, Note: s.Note})
				}
			}
			if fix, ok := fixers[c.rule.ID]; ok {
				f.Fix = fix(d, e.st.ix, r, e.st.reached)
			}
			out = append(out, f)
		}
	}
	return out
}

// toMap is a resource as rules see it: its JSON form (the same keys as in an
// .rbx file), with whole numbers as integers so `port == 22` works.
func toMap(r ir.Resource) map[string]any {
	b, _ := json.Marshal(r)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	props, _ := m["properties"].(map[string]any)
	if props == nil {
		props = map[string]any{}
		m["properties"] = props
	}
	// Always there, so has(resource.properties.azure.kv_network) can be asked of anything.
	azure, _ := props["azure"].(map[string]any)
	if azure == nil {
		azure = map[string]any{}
		props["azure"] = azure
	}
	// Rules written before format 2 name Azure's settings without "azure".
	for k, v := range azure {
		if _, ok := props[k]; !ok {
			props[k] = v
		}
	}
	return ints(m).(map[string]any)
}

func ints(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = ints(e)
		}
		return x
	case []any:
		for i, e := range x {
			x[i] = ints(e)
		}
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int64(x)
		}
	}
	return v
}

func diagramMap(d *ir.Diagram) map[string]any {
	res := make([]any, len(d.Resources))
	for i, r := range d.Resources {
		res[i] = toMap(r)
	}
	return map[string]any{
		"name": d.Metadata.Name, "provider": string(d.Metadata.Provider), "region": d.Metadata.Region,
		"resources": res,
	}
}

// Exposure is a Review source that lists everything the internet can reach,
// as information. It isn't a judgement (a web server should be reachable on
// 443); rules such as net.ssh-from-internet make the judgement.
func Exposure(d *ir.Diagram) []review.Finding {
	m := netmodel.Build(d)
	var out []review.Finding
	for _, e := range m.ExposedToInternet() {
		f := review.Finding{
			Rule: "net.internet-exposure", Severity: review.Info, Pillar: review.Security, Source: "Rubix",
			Resource: e.VM, Message: "Reachable from the internet: " + e.String(),
			Hint: "Expected for public services. If it isn't meant to be public, narrow the NSG rule or remove the public IP or load balancer rule.",
		}
		if e.Rule != nil {
			f.Message += " (" + e.Rule.String() + ")"
		}
		proto := e.Protocol
		if proto == "*" {
			proto = "tcp"
		}
		if r := m.Reachable(netmodel.Internet, e.VM, e.FromPort, proto); r.Allowed {
			for _, s := range r.Path {
				f.Path = append(f.Path, review.Hop{At: s.At, Name: s.Name, Note: s.Note})
			}
		}
		out = append(out, f)
	}
	return out
}
