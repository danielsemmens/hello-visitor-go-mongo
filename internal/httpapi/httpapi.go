// Package httpapi holds the HTTP handlers for the Hello, Visitor API.
package httpapi

import (
	"encoding/json"
	"net/http"
)

// health is the body of GET /health, matching the Health schema in the spec's openapi.yaml.
type health struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// New returns the API's handler with every route registered.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	return mux
}

// handleHealth reports the service and its dependencies. There are no dependencies yet, so checks is empty.
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, health{Status: "ok", Checks: map[string]string{}})
}

// writeJSON writes v as a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
