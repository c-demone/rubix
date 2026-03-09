package handlers

import (
	"net/http"
	"runtime"
	"time"
)

var startTime = time.Now()

// Status returns a health check endpoint.
// Electron pulls this after spawning the binary to know when the backend
// is ready to accept requests (before RUBIX_READY fires if signal is missed).
func Status(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"version": version,
			"uptime":  time.Since(startTime).Round(time.Second).String(),
			"go":      runtime.Version(),
			"os":      runtime.GOOS,
			"arch":    runtime.GOARCH
		})
	}
}
