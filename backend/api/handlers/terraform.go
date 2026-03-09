package handlers

import (
	"net/http"
)

// -- Shared terraform request body ----------------------------------------

type terraformRequest struct {
	// WorkDir is returned by POST /compile and identifies which diagram's
	// generated HCL to operate on.
	WorkDir string `json:"work_dir"`
}

// Plan runs `terraform plan` again the HCL in WorkDir and returns a
// structured diff for the UI to render before the user confirms apply.
//
// STUB: terraform runner not yet implemented.
func Plan(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "terraform plan not yet implemented",
		})
	}
}

// Apply runs `terraform apply` and stream stdout/stderr back to the
// client as Server-Sent Events so the UI can display a live terminal.
//
// SSE format:
//
//		 data: {"type":"log","line":"azurerm_resource_group.rg: Creating..."}
//	  data: {"type":"log","line":"Apply complete! Resources: 3 added."}
//	  data: {"type":"done","exit_code":0}
//
// STUB: terraform runner + SSE streaming not yet implemented.
func Apply(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Real implementation:
		//   1. Parse work_dir from body
		//   2. Set SSE headers
		//   3. Shell out to `terraform apply -auto-approve -json`
		//   4. Stream each line as an SSE event
		//   5. Send done event with exit code
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "terraform apply not yet implemented",
		})
	}
}

// Destroy runs `terraform destroy` with SSE streaming.
// Same stream format as Apply.
//
// STUB: terraform runniner not yet implemented.
func Destroy(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotImplemented, map[string]any{
			"ok":      false,
			"message": "terraform destroy not yet implemented",
		})
	}
}
