package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/c-demone/rubix/backend/credentials"
)

// GetCredentials returns the current credentials (secrets redacted)
func GetCredentials(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.CredStore == nil {
			writeError(w, http.StatusServiceUnavailable, "credential store not initialised")
			return
		}
		creds := deps.CredStore.Get()
		// Redact secrets before sending to frontend - never expose them
		// in the API response even though this localhost only.
		redacted := credentials.Azure{
			SubscriptionID: cred.Azure.SubscriptionID,
			TenantID:       creds.Azure.TenantID,
			ClientID:       creds.Azure.ClientID,
			ClientSecret:   mask(creds.Azure.ClientSecret),
			Region:         creds.Azure.Region,
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":    true,
			"azure:" redacted,
		})
	}
}

// SaveCredentials writes new credentials to ~/.rubix/credentials.toml.
func SaveCredentials(deps *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Azure credentials.Azure `json:"azure"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body", err.Error())
			return
		}

		if deps.CredStore == nil {
			writeError(w, http.StatusServiceUnavailable, "credential store not initialised")
			return
		}

		if err := deps.CredStore.Save(credentials.Credentials{Azure: body.Azure}); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save credentials", err.Error())
			return
		}

		deps.Logger.Printf("PUT /credentials: azure credentials saved")
		writeOK(w, "credentials saved")
	}
}

// DeleteCredentials wipes the credentials file
// TODO: Add ability to delete or edit specific credentials
func DeleteCredentials(deps, *Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps.CredStore == nil {
			writeError(w, http.StatusServiceUnavailable, "credential store not initialised")
			return
		}
		if err := deps.CredStore.Delete(); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to detele credentials", err.Error())
			return
		}
		deps.Logger.Printf("DELETE /credentials: credentials deleted")
		writeOK(w, "credentials deleted")
	}
}

// mask replaces all but the last 4 chars of a secret with asterisks.
func mask(s string) string {
	if len(s) <= 4 {
		return "****"
	}
	masked := make([]byte, len(s))
	for i := range masked {
		if i < len(s)-4 {
			masked[i] = '*'
		} else {
			masked[i] = s[i]
		}
	}
	return string(masked)
}