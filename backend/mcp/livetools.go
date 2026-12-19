package mcp

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
)

// LiveLink is what the app answers beyond the open diagram: prices, pick
// lists from Azure and the last Plan. These need the app's price cache and
// the diagram's connection, so they only work with Rubix open.
type LiveLink interface {
	Cost(d ir.Diagram, currency string) (map[string]any, error)
	Options(field, region, currency string) (map[string]any, error)
	LastPlan() (map[string]any, error)
}

// Cost prices a diagram through the app.
func (a *App) Cost(d ir.Diagram, currency string) (map[string]any, error) {
	var out map[string]any
	return out, a.Call("POST", "/agent/cost?currency="+url.QueryEscape(currency), d, &out)
}

// Options reads a pick list through the app.
func (a *App) Options(field, region, currency string) (map[string]any, error) {
	var out map[string]any
	q := url.Values{"region": {region}, "currency": {currency}}
	return out, a.Call("GET", "/agent/options/"+url.PathEscape(field)+"?"+q.Encode(), nil, &out)
}

// LastPlan reads the open diagram's last Plan through the app.
func (a *App) LastPlan() (map[string]any, error) {
	var out map[string]any
	return out, a.Call("GET", "/agent/last-plan", nil, &out)
}

func (s *Server) live() (LiveLink, error) {
	l, ok := s.App.(LiveLink)
	if s.App == nil || !ok {
		return nil, ErrNoApp
	}
	return l, nil
}

// currencyOf is the currency to price in: the one asked for, else the
// diagram's budget's, else CAD (the app's default).
func currencyOf(asked string, d *ir.Diagram) (string, error) {
	c := strings.ToUpper(asked)
	if c == "" && d != nil && d.Metadata.Budget != nil {
		c = strings.ToUpper(d.Metadata.Budget.Currency)
	}
	if c == "" {
		c = "CAD"
	}
	if c != "CAD" && c != "USD" {
		return "", errors.New("currency must be CAD or USD")
	}
	return c, nil
}

var currencyProp = map[string]any{"type": "string", "enum": []string{"CAD", "USD"}, "description": "Defaults to the diagram's budget currency, else CAD."}

var liveTools = []tool{
	{
		info: toolInfo{Name: "estimate_cost", Title: "Estimate the monthly cost",
			Description: "The diagram's monthly cost from Azure's retail price list, as Rubix's cost pill shows it: a line per resource (priced, billed by use, free, or no price found) and the total, with the diagram's budget. Quote these numbers; never estimate prices yourself. Needs Rubix open.",
			InputSchema: schema(map[string]any{"currency": currencyProp}), Annotations: readOnly},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[struct {
				diagramArgs
				Currency string `json:"currency"`
			}](raw)
			if err != nil {
				return nil, err
			}
			l, err := s.live()
			if err != nil {
				return nil, err
			}
			d, err := a.load(s)
			if err != nil {
				return nil, err
			}
			cur, err := currencyOf(a.Currency, d)
			if err != nil {
				return nil, err
			}
			out, err := l.Cost(*d, cur)
			if err != nil {
				return nil, err
			}
			if b := d.Metadata.Budget; b != nil && b.Monthly > 0 {
				out["budget"] = map[string]any{"monthly": b.Monthly, "currency": b.Currency}
			}
			return out, nil
		},
	},
	{
		info: toolInfo{Name: "live_options", Title: "Live options from Azure",
			Description: "What the open diagram's subscription can use in a region, as the inspector's pick lists show it: vm_size (sizes with vCPUs, memory, zones, hourly price, and the ones not allowed with why), disk_sku, or region. " +
				"Live from Azure when the diagram has a connection; otherwise the public price list or Rubix's built-in list (source says which). Use it before choosing sizes. Needs Rubix open.",
			InputSchema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"field"},
				"properties": map[string]any{
					"field":    map[string]any{"type": "string", "enum": []string{"vm_size", "disk_sku", "region"}},
					"region":   map[string]any{"type": "string", "description": "Defaults to the open diagram's region."},
					"currency": currencyProp,
					"search":   map[string]any{"type": "string", "description": "Only options whose name contains this (e.g. \"D4\", \"HB\")."},
				}}, Annotations: readOnly},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[struct {
				Field    string `json:"field"`
				Region   string `json:"region"`
				Currency string `json:"currency"`
				Search   string `json:"search"`
			}](raw)
			if err != nil {
				return nil, err
			}
			l, err := s.live()
			if err != nil {
				return nil, err
			}
			before := s.before()
			if a.Region == "" && before != nil {
				a.Region = before.Metadata.Region
			}
			cur, err := currencyOf(a.Currency, before)
			if err != nil {
				return nil, err
			}
			out, err := l.Options(a.Field, a.Region, cur)
			if err != nil {
				return nil, err
			}
			return trimOptions(out, a.Search), nil
		},
	},
	{
		info: toolInfo{Name: "last_plan", Title: "The last Plan",
			Description: "The open diagram's most recent Plan run in Rubix: when, whether it finished, what it would add, change and remove (by resource), and its error if it failed. Plan is run by the person; you can't run it.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}, Annotations: readOnly},
		run: func(s *Server, _ json.RawMessage) (any, error) {
			l, err := s.live()
			if err != nil {
				return nil, err
			}
			return l.LastPlan()
		},
	},
}

// maxOptions keeps a pick list small enough for a model's context.
const maxOptions = 60

// trimOptions filters a pick list by name and caps it, saying how many were
// left out.
func trimOptions(l map[string]any, search string) map[string]any {
	opts, _ := l["options"].([]any)
	keep := []any{}
	for _, o := range opts {
		m, _ := o.(map[string]any)
		if search != "" {
			v, _ := m["value"].(string)
			lb, _ := m["label"].(string)
			if !strings.Contains(strings.ToLower(v+" "+lb), strings.ToLower(search)) {
				continue
			}
		}
		keep = append(keep, o)
	}
	if len(keep) > maxOptions {
		l["more"] = len(keep) - maxOptions
		keep = keep[:maxOptions]
	}
	l["options"] = keep
	return l
}

func init() {
	tools = append(tools, liveTools...)
	for _, t := range liveTools {
		byName[t.info.Name] = t
	}
}
