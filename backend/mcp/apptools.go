package mcp

import (
	"encoding/json"
	"errors"

	"github.com/c-demone/rubix/backend/agent"
	"github.com/c-demone/rubix/backend/ir"
)

func (s *Server) open() (agent.Open, error) {
	if s.App == nil {
		return agent.Open{}, ErrNoApp
	}
	var o agent.Open
	err := s.App.Call("GET", "/agent/diagram", nil, &o)
	return o, err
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
			Description: "Suggest a new version of the open diagram: send the whole diagram (from open_diagram, edited) and a one- or two-sentence summary. " +
				"Rubix validates it first: an invalid one comes back with its problems and isn't shown. A valid one appears in the app with Review's findings, " +
				"and the person accepts or rejects it; accepting applies it as one undoable edit. Nothing is deployed. Give new resources canvas positions " +
				"inside their container. A newer proposal replaces your pending one. Check the answer with proposal_status.",
			InputSchema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"summary", "diagram"},
				"properties": map[string]any{
					"summary": map[string]any{"type": "string", "description": "What the change does and why, for the person deciding."},
					"diagram": map[string]any{"type": "object", "description": "The whole proposed diagram, same metadata.id as the open one."},
				}},
			Annotations: map[string]any{"readOnlyHint": false, "destructiveHint": false, "idempotentHint": false, "openWorldHint": false}},
		run: func(s *Server, raw json.RawMessage) (any, error) {
			a, err := args[struct {
				Summary string     `json:"summary"`
				Diagram ir.Diagram `json:"diagram"`
			}](raw)
			if err != nil {
				return nil, err
			}
			if s.App == nil {
				return nil, ErrNoApp
			}
			var out map[string]any
			err = s.App.Call("POST", "/agent/proposals", map[string]any{"summary": a.Summary, "diagram": a.Diagram}, &out)
			var ae *APIError
			if errors.As(err, &ae) && ae.Status == 422 {
				// Hand back the problems so the agent can fix them.
				return nil, errors.New(ae.Message + ": " + string(ae.Body))
			}
			if err != nil {
				return nil, err
			}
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
			var out map[string]any
			return out, s.App.Call("GET", "/agent/proposals/"+a.ID, nil, &out)
		},
	},
}

func init() {
	tools = append(tools, appTools...)
	for _, t := range appTools {
		byName[t.info.Name] = t
	}
}
