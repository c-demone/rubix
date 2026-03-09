package handlers

// Package hanlders contains one function per HTTP route.
// Each handler is a constructor that closes over its dependencies and
// returns an http.HandlerFunc. This keeps handlers testable
// in isolation.

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/c-demone/rubix/backend/credentials"
)

// Deps holds shared dependencies injected into every handler
type Deps struct {
	Logger    *log.Logger
	CredStore *credentials.Store
}

// -- Shared response helpers ----------------------------------------------

type errorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

type okResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string, details ...string) {
	resp := errorResponse{Error: msg}
	if len(details) > 0 {
		resp.Details = details[0]
	}
	writeJSON(w, status, resp)
}

func writeOK(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusOK, okResponse{OK: true, Message: msg})
}
