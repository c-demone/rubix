package api

import (
	"net/http"
	"strings"

	"github.com/c-demone/rubix/backend/ir"
	"github.com/c-demone/rubix/backend/netmodel"
)

// connectivityRequest asks the network model one question about a diagram:
// can traffic from Source reach Target on Port? Either end may be "internet".
type connectivityRequest struct {
	Diagram ir.Diagram `json:"diagram"`
	Source  string     `json:"source"`
	Target  string     `json:"target"`
	Port    int        `json:"port"`
	Proto   string     `json:"protocol"`
}

type connectivityStep struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
}

type connectivityResult struct {
	Allowed  bool               `json:"allowed"`
	Reason   string             `json:"reason"`
	Path     []connectivityStep `json:"path"`
	Rule     string             `json:"rule,omitempty"`
	RuleNSG  string             `json:"rule_nsg,omitempty"`
	Firewall string             `json:"firewall,omitempty"`
	DNAT     string             `json:"dnat,omitempty"`
	LeavesTo string             `json:"leaves_to,omitempty"` // an existing network whose firewall decides; not "blocked"
}

// connectivity answers from the IR alone, as Review's network rules do: no
// Azure call, nothing deployed.
func (s *server) connectivity(w http.ResponseWriter, r *http.Request) {
	var q connectivityRequest
	if !decode(w, r, &q) {
		return
	}
	if q.Source == "" || q.Target == "" {
		writeErr(w, http.StatusBadRequest, "source and target are required")
		return
	}
	if q.Port < 0 || q.Port > 65535 {
		writeErr(w, http.StatusBadRequest, "port must be 0-65535 (0 is any port)")
		return
	}
	if q.Proto == "" {
		q.Proto = "tcp"
	}
	switch strings.ToLower(q.Proto) {
	case "tcp", "udp", "icmp", "*":
	default:
		writeErr(w, http.StatusBadRequest, "protocol must be tcp, udp, icmp or *")
		return
	}
	res := netmodel.Build(&q.Diagram).Reachable(q.Source, q.Target, q.Port, q.Proto)
	out := connectivityResult{Allowed: res.Allowed, Reason: res.Reason, Path: []connectivityStep{}, Firewall: res.Firewall, DNAT: res.DNAT, LeavesTo: res.LeavesTo}
	for _, st := range res.Path {
		out.Path = append(out.Path, connectivityStep{ID: st.At, Name: st.Name, Note: st.Note})
	}
	if res.Decided != nil {
		out.Rule, out.RuleNSG = res.Decided.String(), res.Decided.NSG
	}
	writeJSON(w, 200, out)
}
