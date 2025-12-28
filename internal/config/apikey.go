package config

import (
	"net/http"
	"os"
)

func RequireAPIKey(w http.ResponseWriter, r *http.Request) bool {
	expected := os.Getenv("CONFIGSYNC_API_KEY")
	if expected == "" {
		http.Error(w, "server misconfigured: missing API key", http.StatusInternalServerError)
		return false
	}

	provided := r.Header.Get("X-API-Key")
	if provided == "" {
		http.Error(w, "missing API key", http.StatusInternalServerError)
		return false
	}

	if provided != expected {
		http.Error(w, "invalid API Key", http.StatusForbidden)
		return false
	}
	return true
}
