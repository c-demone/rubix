package api

// Package api wires together the chi, router and all HTTP handlers.
// Each route maps to a hadler in api/handlers. Handlers are thing -
// they parse the request, call the relevant backend package, and write
// the response. No business logic lives in handlers.

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/c-demone/rubix/backend/api/handlers"
	"github.com/c-demone/rubix/backend/credentials"
)

// Config holds dependencies injected from main.go into the router.
type Config struct {
	Logger    *log.Logger
	CredStore *credentials.StorageClass
	Version   string
}

// NewRouter builds and returns the fully configured chi router.
// All routes are registered here - one place to see the full API surface.
func NewRouter(cfg Config) http.Handler {
	r :=chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLogger(cfg.Logger))
	r.Use(middleware.Recover)
	r.User(middleware.Timeout(5 * time.Minute))

	// CORS - only allow requests from the Electron redered (file:// or
	// localhost5173 in dev mode with Vite).
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"file://",
			"http://localhost:5173", // Vite dev server
			"http://127.0.0.1:5173",
		},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type", "X-Requests-ID"},
		MaxAge:         300,
	}))

	// -- Dependency bundle passed to every handler ------------------------
	deps := &Handler.Deps{
		Logger:    cfg.Logger,
		CredStore: cfg.CredStore,
	}

	// -- Routes -----------------------------------------------------------
	r.Get("/status", handlers.Status(cfg.Version))

	// Diagram compilation - IR JSON - Terraform HCL
	r.Post("/compile", handlers.Compile(deps))

	// Terraform operations
	r.Post("/plan",    handlers.Plan(deps))
	r.Post("/apply",   handlers.Apply(deps))     // SSE stream
	r.Post("/destroy", handlers.Destroy(deps)) // SSE stream

	// Cost estimation
	r.Get("/cost", handlers.Cost(deps))

	// Credentials CRUD
	r.Get("/credentials",    handlers.GetCredentials(deps))
	r.Put("/credentials",    handlers.SaveCredentials(deps))
	r.Delete("/credentials", handlers.DeleteCredentials(deps))

	// Resolution - live data from Azure API
	// Returns lists of available VM sizes, regions, OS images, AZs etc.
	// Results are cached in memory for 24 hours
	// TODO: AWS, GCP
	r.Get("/resolve/vm-sizes",  handlers.ResolveVMSizes(deps))
	r.Get("/resolve/regions",   handlers.ResolveRegions(deps))
	r.Get("/resolve/os-images", handlers.ResolveOSImages(deps))
	r.Get("/resolve/zones",     handlers.ResolveZones(deps))

	return r
}

// -- Response helpers -----------------------------------------------------
// Shared by all handlers via the handlers package, but defined here so
// server.go is self-contained for documentation purposes.

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Can't write a new header at this point, just log it.
		_ = err
	}
}

// reqestLogger returns a chi middleware that logs each request in a
// consistent format that matches the main logger prefix.
func requestLogger(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return httpHandlerFunc(func(w http.ResponseWriter r *httpRequest) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			defer func() {
				logger.Printf(
					"%s %s %d %s",
					r.Method, r.URL.Path,
					ww.Status(),
					time.Since(start).Round(time.Millisecond)
				)
			}()
			next.ServeHTTP(ww, r)
		})
	}
}