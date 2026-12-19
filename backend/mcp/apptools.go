package mcp

import (
	"encoding/json"
	"errors"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/ir"
)

// AppLink is how tools reach the running app.
type AppLink interface {
	Open() (agent.Open, error)
	// Propose checks and shows a proposal; an invalid one is an error
	// carrying its problems.
	Propose(summary string, d ir.Diagram) (map[string]any, error)
	Status(id string) (map[string]any, error)
	Close()
}

func (s *Server) open() (agent.Open, error) {
	if s.App == nil {
		return agent.Open{}, ErrNoApp
	}
	return s.App.Open()
}

// Open reads the app's open diagram over HTTP.
func (a *App) Open() (agent.Open, error) {
	var o agent.Open
	err := a.Call("GET", "/agent/diagram", nil, &o)
	return o, err
}

// Propose sends a proposal to the app over HTTP.
func (a *App) Propose(summary string, d ir.Diagram) (map[string]any, error) {
	var out map[string]any
	err := a.Call("POST", "/agent/proposals", map[string]any{"summary": summary, "diagram": d}, &out)
	var ae *APIError
	if errors.As(err, &ae) && ae.Status == 422 {
		// Hand back the problems so the agent can fix them.
		return nil, errors.New(ae.Message + ": " + string(ae.Body))
	}
	return out, err
}

// Status reads a proposal's answer over HTTP.
func (a *App) Status(id string) (map[string]any, error) {
	var out map[string]any
	return out, a.Call("GET", "/agent/proposals/"+id, nil, &out)
}

// Tools that work with the running app.
var appTools = []tool{
	{
		info: toolInfo{Name: "open_diagram", Title: "Read the open diagram",
			Description: "The whole diagram open in the Rubix app right now, unsaved edits included, as IR JSON (the .rbx format; describe_ir explains it). Read this before propose_change, and edit what it returns.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false}, Annotations: readOnly},
		run: func(s *Server, _ json.RawMessage) (any, error) {
			o, err := s.open()
			if err != nil {
				return nil, err
			}
			return map[string]any{"name": o.Name, "diagram": o.Diagram}, nil
		},
	},
	{
		info: toolInfo{Name: "propose_change", Title: "Propose a change",
			Description: "Suggest a new version of the open diagram: send the whole diagram (from open_diagram, edited), a one- or two-sentence summary, " +
				"the flows it must allow or block, and any Review warnings you keep on purpose (accept, with a reason). " +
				"Rubix checks the draft first, as check_design does: validation, Review errors and new warnings, and your flows. A draft with problems comes back " +
				"with them and isn't shown; fix them and propose again. A clean one appears in the app with Review's findings, " +
				"and the person accepts or rejects it; accepting applies it as one undoable edit. Nothing is deployed. Give new resources canvas positions " +
				"inside their container. A newer proposal replaces your pending one. Check the answer with proposal_status.",
			InputSchema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"summary", "diagram"},
				"properties": map[string]any{
					"summary": map[string]any{"type": "string", "description": "What the change does and why, for the person deciding."},
					"diagram": map[string]any{"type": "object", "description": "The whole proposed diagram, same metadata.id as the open one."},
					"flows":   flowsSchema,
					"accept":  acceptSchema,
				}},
			Annotations: map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": false}},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[struct {
				Summary string     `json:"summary"`
				Diagram ir.Diagram `json:"diagram"`
				Flows   []Flow     `json:"flows"`
				Accept  []Accept   `json:"accept"`
			}](raw)
			if err != nil {
				return nil, err
			}
			if s.App == nil {
				return nil, ErrNoApp
			}
			summary, rep, err := s.gate(a.Summary, &a.Diagram, a.Flows, a.Accept)
			if err != nil {
				return nil, err
			}
			out, err := s.App.Propose(summary, a.Diagram)
			if err != nil {
				return nil, err
			}
			out["checks"] = rep
			out["next"] = "Shown in Rubix for the person to accept or reject; call proposal_status with this id to see their answer."
			return out, nil
		},
	},
	{
		info: toolInfo{Name: "proposal_status", Title: "Proposal status",
			Description: "Whether the person accepted or rejected a proposal (pending until they answer; stale if the diagram was closed or replaced), with their note if they left one.",
			InputSchema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"id"},
				"properties": map[string]any{"id": map[string]any{"type": "string"}}}, Annotations: readOnly},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[struct {
				ID string `json:"id"`
			}](raw)
			if err != nil {
				return nil, err
			}
			if a.ID == "" {
				return nil, errors.New("id is required")
			}
			if s.App == nil {
				return nil, ErrNoApp
			}
			return s.App.Status(a.ID)
		},
	},
}

func init() {
	tools = append(tools, appTools...)
	for _, t := range appTools {
		byName[t.info.Name] = t
	}
}
