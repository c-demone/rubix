package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/c-demone/rubix/backend/deploy"
	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/options"
	"github.com/c-demone/rubix/backend/pricing"
)

// Prices, pick lists and the last Plan for agents and the assistant
// (estimate_cost, live_options, last_plan). Agents reach them with the agent
// token; the assistant calls the same functions in-process.

func (s *server) agentLiveRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /agent/cost", s.agentCost)
	mux.HandleFunc("GET /agent/options/{field}", s.agentOptions)
	mux.HandleFunc("GET /agent/last-plan", s.agentLastPlan)
}

func normCurrency(c string) string {
	if strings.ToUpper(c) == "USD" {
		return "USD"
	}
	return "CAD"
}

// costFor prices a diagram as POST /cost does.
func (s *server) costFor(ctx context.Context, d *ir.Diagram, currency string) (map[string]any, error) {
	if s.cfg.Prices == nil {
		return nil, errors.New("cost estimates are turned off in this Rubix")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return toMap(pricing.Run(ctx, s.cfg.Prices, d, normCurrency(currency)))
}

// optionsFor answers a pick list for the open diagram's connection and
// subscription, as the inspector asks for it.
func (s *server) optionsFor(ctx context.Context, field, region, currency string) (map[string]any, error) {
	conn, sub := "", ""
	if h := s.cfg.Agents; h != nil {
		if o, err := h.GetOpen(); err == nil {
			if t := o.Diagram.Metadata.Target; t != nil {
				conn, sub = t.Connection, t.Scope
			}
			if region == "" {
				region = o.Diagram.Metadata.Region
			}
		}
	}
	svc := s.cfg.Options
	if svc == nil {
		svc = &options.Service{}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	l, err := svc.List(ctx, field, region, conn, sub, normCurrency(currency))
	if err != nil {
		return nil, err
	}
	return toMap(l)
}

// planChange is one resource a Plan would change.
type planChange struct {
	Address  string `json:"address"`
	Resource string `json:"resource,omitempty"` // the diagram's resource id
	Action   string `json:"action"`
}

// lastPlan is the open diagram's newest Plan: its record and what it would
// change, without logs (they can carry names and ids from the subscription).
func (s *server) lastPlan() (map[string]any, error) {
	h := s.cfg.Agents
	if h == nil {
		return nil, errors.New("agents are turned off")
	}
	o, err := h.GetOpen()
	if err != nil {
		return nil, err
	}
	if s.cfg.Deploy == nil {
		return map[string]any{"found": false, "note": "no runs in this Rubix"}, nil
	}
	recs, err := s.cfg.Deploy.History(o.Diagram.Metadata.ID, 200)
	if err != nil {
		return nil, err
	}
	for _, r := range recs {
		if r.Action != deploy.ActionPlan {
			continue
		}
		out := map[string]any{"found": true, "id": r.ID, "started": r.Started, "status": r.Status, "error": r.Error,
			"add": r.Add, "change": r.Change, "remove": r.Remove, "environment": r.Environment}
		changes := []planChange{}
		if evs, err := s.cfg.Deploy.RunEvents(r.ID); err == nil {
			for _, e := range evs {
				if e.Kind == deploy.KindResource && e.Addr != "" && e.Action != "" {
					changes = append(changes, planChange{Address: e.Addr, Resource: e.NodeID, Action: e.Action})
				}
			}
		}
		out["changes"] = changes
		return out, nil
	}
	return map[string]any{"found": false, "note": "this diagram hasn't been planned yet; the person runs Plan from the top bar"}, nil
}

func toMap(v any) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	return m, json.Unmarshal(b, &m)
}

func (s *server) agentCost(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.session(w, r); !ok {
		return
	}
	var d ir.Diagram
	if !decode(w, r, &d) {
		return
	}
	out, err := s.costFor(r.Context(), &d, r.URL.Query().Get("currency"))
	if err != nil {
		writeErr(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (s *server) agentOptions(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.session(w, r); !ok {
		return
	}
	q := r.URL.Query()
	out, err := s.optionsFor(r.Context(), r.PathValue("field"), q.Get("region"), q.Get("currency"))
	if errors.Is(err, options.ErrUnknownField) {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

func (s *server) agentLastPlan(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.session(w, r); !ok {
		return
	}
	out, err := s.lastPlan()
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, 200, out)
}

// The assistant's in-process link answers the same.

func (l *inProcess) Cost(d ir.Diagram, currency string) (map[string]any, error) {
	return l.s.costFor(context.Background(), &d, currency)
}

func (l *inProcess) Options(field, region, currency string) (map[string]any, error) {
	return l.s.optionsFor(context.Background(), field, region, currency)
}

func (l *inProcess) LastPlan() (map[string]any, error) { return l.s.lastPlan() }
