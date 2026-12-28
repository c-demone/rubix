package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/c-demone/rubix/backend/compiler"
	_ "github.com/c-demone/rubix/backend/compiler/azure" // registers the Azure compiler
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
	"github.com/c-demone/rubix/backend/review"
	"github.com/c-demone/rubix/backend/templates"
)

// Reviewer runs Review on a diagram.
type Reviewer func(d *ir.Diagram) review.Report

type toolInfo struct {
	Name        string         `json:"name"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations"`
}

type tool struct {
	info toolInfo
	run  func(s *Server, args json.RawMessage) (any, error)
}

// Every tool is read-only and touches nothing outside the file it reads.
var readOnly = map[string]any{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false}

// The diagram a tool works on: a .rbx file, or a shipped template by id.
var diagramProps = map[string]any{
	"path":     map[string]any{"type": "string", "description": "Path to a Rubix diagram (.rbx). Leave out, with template, for the diagram open in the app."},
	"template": map[string]any{"type": "string", "description": "Or the id of a shipped template (see list_templates)."},
}

func schema(extra map[string]any, required ...string) map[string]any {
	props := map[string]any{}
	for k, v := range diagramProps {
		props[k] = v
	}
	for k, v := range extra {
		props[k] = v
	}
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

type diagramArgs struct {
	Path     string `json:"path"`
	Template string `json:"template"`
}

// load reads the diagram named by a call's arguments: a file, a template,
// or with neither the diagram open in the app.
func (a diagramArgs) load(s *Server) (*ir.Diagram, error) {
	switch {
	case a.Path == "" && a.Template == "":
		o, err := s.open()
		if err != nil {
			return nil, err
		}
		return &o.Diagram, nil
	case a.Path != "" && a.Template != "":
		return nil, errors.New("give path or template, not both")
	case a.Template != "":
		t, ok := templates.Get(a.Template)
		if !ok {
			return nil, fmt.Errorf("no template %q; list_templates shows the ids", a.Template)
		}
		d := t.Diagram
		return &d, nil
	}
	if !strings.EqualFold(filepath.Ext(a.Path), ".rbx") {
		return nil, fmt.Errorf("%s isn't a Rubix diagram (.rbx)", a.Path)
	}
	b, err := os.ReadFile(a.Path)
	if err != nil {
		return nil, err
	}
	var d ir.Diagram
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s isn't a readable diagram: %w", a.Path, err)
	}
	ir.FlattenGroups(&d) // files from before v0.9 nest boxes in resource groups
	return &d, nil
}

// groupOf is the name of the group a resource deploys into, "" for a group itself.
func groupOf(d *ir.Diagram, r ir.Resource) string {
	id := ir.ResourceGroupOf(d, r.ID)
	if id == r.ID {
		return ""
	}
	for _, g := range d.Resources {
		if g.ID == id {
			return g.Name
		}
	}
	return ""
}

func args[T any](raw json.RawMessage) (T, error) {
	var v T
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, fmt.Errorf("bad arguments: %w", err)
	}
	return v, nil
}

// withDiagram is a tool whose only arguments name the diagram.
func withDiagram(f func(s *Server, d *ir.Diagram) (any, error)) func(*Server, json.RawMessage) (any, error) {
	return func(s *Server, raw json.RawMessage) (any, error) {
		a, err := args[diagramArgs](raw)
		if err != nil {
			return nil, err
		}
		d, err := a.load(s)
		if err != nil {
			return nil, err
		}
		return f(s, d)
	}
}

type resourceSummary struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Name      string `json:"name"`
	Container string `json:"container,omitempty"`
	Group     string `json:"resource_group,omitempty"`
}

type edgeSummary struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	Relationship string `json:"relationship"`
}

type connectivityArgs struct {
	diagramArgs
	Source   string `json:"source"`
	Target   string `json:"target"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
}

var tools = []tool{
	{
		info: toolInfo{Name: "describe_ir", Title: "Describe the diagram format",
			Description: "The resource types Rubix supports, each one's fields (with allowed values and defaults) and which relationships connect them. A resource's container_id is the network box it sits in (a VNet or subnet; `parents` lists what each type allows). Its resource_group is the id of the group it deploys into: every type with in_resource_group true needs one when it has no container, and inside a network it follows the network's unless set. Read this before reading or proposing diagrams.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}, Annotations: readOnly},
		run: func(_ *Server, _ json.RawMessage) (any, error) { return ir.EditorSchema(), nil },
	},
	{
		info: toolInfo{Name: "list_templates", Title: "List templates",
			Description: "The templates that ship with Rubix: id, name, description and tags. Any tool that takes a diagram accepts a template id instead of a path.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}, Annotations: readOnly},
		run: func(_ *Server, _ json.RawMessage) (any, error) {
			all, err := templates.All()
			if err != nil {
				return nil, err
			}
			type t struct {
				ID          string   `json:"id"`
				Name        string   `json:"name"`
				Summary     string   `json:"summary"`
				Description string   `json:"description"`
				Tags        []string `json:"tags"`
				Resources   int      `json:"resources"`
			}
			out := []t{}
			for _, x := range all {
				out = append(out, t{x.ID, x.Name, x.Summary, x.Description, x.Tags, len(x.Diagram.Resources)})
			}
			return map[string]any{"templates": out}, nil
		},
	},
	{
		info: toolInfo{Name: "read_diagram", Title: "Read a diagram",
			Description: "A diagram's name, region, environment, resources (id, type, name, the network box it's in, the resource group it deploys into) and connections. For a resource's fields, read the .rbx itself.",
			InputSchema: schema(nil), Annotations: readOnly},
		run: withDiagram(func(_ *Server, d *ir.Diagram) (any, error) {
			res := []resourceSummary{}
			for _, r := range d.Resources {
				res = append(res, resourceSummary{r.ID, string(r.Type), r.Name, r.ContainerID, groupOf(d, r)})
			}
			edges := []edgeSummary{}
			for _, e := range d.Edges {
				edges = append(edges, edgeSummary{e.Source, e.Target, string(e.Relationship)})
			}
			return map[string]any{"name": d.Metadata.Name, "region": d.Metadata.Region, "environment": d.Metadata.Environment,
				"resources": res, "edges": edges}, nil
		}),
	},
	{
		info: toolInfo{Name: "validate", Title: "Validate a diagram",
			Description: "Every problem that would stop the diagram compiling, each on a resource or edge field. An empty list means it's valid.",
			InputSchema: schema(nil), Annotations: readOnly},
		run: withDiagram(func(_ *Server, d *ir.Diagram) (any, error) {
			issues := compiler.Issues(d)
			if issues == nil {
				issues = []ir.Issue{}
			}
			return map[string]any{"valid": len(issues) == 0, "issues": issues}, nil
		}),
	},
	{
		info: toolInfo{Name: "review", Title: "Review a diagram",
			Description: "What Rubix's Review panel shows: validation problems plus findings from the built-in rules and installed rule packs (security, reliability, cost, tags), each with a severity, the resource and a hint.",
			InputSchema: schema(nil), Annotations: readOnly},
		run: withDiagram(func(s *Server, d *ir.Diagram) (any, error) {
			if s.Reviewer == nil {
				return review.Run(d), nil
			}
			return s.Reviewer(d), nil
		}),
	},
	{
		info: toolInfo{Name: "compile", Title: "Compile to OpenTofu/Terraform",
			Description: "The HCL files Rubix would write for this diagram, by file name. OpenTofu (Rubix's default engine) and Terraform both run the same files. A diagram with validation problems doesn't compile; validate says why.",
			InputSchema: schema(nil), Annotations: readOnly},
		run: withDiagram(func(_ *Server, d *ir.Diagram) (any, error) {
			c, err := compiler.New(d.Metadata.Provider)
			if err != nil {
				return nil, err
			}
			res, err := c.Compile(d)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(res.Files))
			for n := range res.Files {
				names = append(names, n)
			}
			sort.Strings(names)
			return map[string]any{"files": res.Files, "order": names, "inputs": res.Inputs,
				"engines": "OpenTofu and Terraform (1.11 or later) both run these files; Rubix adds the lock file for the engine chosen in Settings › Engine."}, nil
		}),
	},
	{
		info: toolInfo{Name: "check_connectivity", Title: "Check connectivity",
			Description: "Whether traffic gets from source to target on a port, from the design alone: the reason, the NSG rule that decided it, and the path. source is a VM, scale set or Lustre id, or \"internet\"; target is any of those or a load balancer.",
			InputSchema: schema(map[string]any{
				"source":   map[string]any{"type": "string", "description": "Resource id, or \"internet\"."},
				"target":   map[string]any{"type": "string", "description": "Resource id, or \"internet\"."},
				"port":     map[string]any{"type": "integer", "minimum": 0, "maximum": 65535, "description": "0 is any port."},
				"protocol": map[string]any{"type": "string", "enum": []string{"tcp", "udp", "icmp", "*"}, "default": "tcp"},
			}, "source", "target", "port"), Annotations: readOnly},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[connectivityArgs](raw)
			if err != nil {
				return nil, err
			}
			d, err := a.load(s)
			if err != nil {
				return nil, err
			}
			if a.Port < 0 || a.Port > 65535 {
				return nil, errors.New("port must be 0-65535")
			}
			if a.Protocol == "" {
				a.Protocol = "tcp"
			}
			r := netmodel.Build(d).Reachable(a.Source, a.Target, a.Port, a.Protocol)
			path := []map[string]string{}
			for _, st := range r.Path {
				path = append(path, map[string]string{"id": st.At, "name": st.Name, "note": st.Note})
			}
			out := map[string]any{"allowed": r.Allowed, "reason": r.Reason, "path": path}
			if r.Decided != nil {
				out["rule"] = r.Decided.String()
			}
			if r.Firewall != "" {
				out["firewall"] = r.Firewall
			}
			if r.LeavesTo != "" {
				out["decided_by"] = "a firewall in the existing network " + r.LeavesTo + ", whose rules Rubix can't see: not known to be blocked"
			}
			if r.DNAT != "" {
				out["dnat"] = r.DNAT
			}
			return out, nil
		},
	},
}

var byName = func() map[string]tool {
	m := map[string]tool{}
	for _, t := range tools {
		m[t.info.Name] = t
	}
	return m
}()
