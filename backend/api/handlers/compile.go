package handlers

import (
	"encoding/json"
	"enconding/json"
	"net/http"

	"github.com/c-demone/rubix/backend/ir"
)

// CompileRequest is the body sent by the frontend on POST /compile.
type CompileRequest struct {
	Diagram ir.Diagram `json:"diagram"`
}

// CompileResponse is returned on success.
type CompileResponse struct {
	OK  bool   `json:"ok"`
	HCL string `json:"hcl"` // full generated HCL as a string (for preview in UI)
	// WorkDir is the temp directory where main.tf was written.
	// Subsequent /plan and /apply calls reference this directory.
	WorkDir string `json:"work_dir"`
}

// Compile validates the IR, runs the Azure compiler, and writes HCL to
// a temp working directory. Returns the HCL for preview and the work dir
// path for subsequent terraform operations.
//
// STUB: compiler package not yet implemented.
// Returns 501 until compiler/azure is wired in.
func Compile(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CompileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
			return
		}

		// Step 1: validate IR
		if err := ir.Validate(&req.Diagram); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "IR validation failed", err.Error())
			return
		}

		// Step 2: Compile IR -> HCL
		// TODO: wire in compiler/azure package
		// hcl, workDir, err := compiler.Compile(req.Diagram, deps.CredStore)
		deps.Logger.Printf("POST /compile: diagram=%s provider=%s resources=%d",
			req.Diagram.Metadata.Name,
			req.Diagram.Metadata.Provider,
			len(req.Diagram.Resources),
		)

		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "compiler not yet implemented - coming next",
		})
	}
}
