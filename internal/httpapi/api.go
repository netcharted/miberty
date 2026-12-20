// Package httpapi exposes the MIBerty HTTP endpoints.
package httpapi

import (
	"encoding/json"
	"net/http"
)

func New(version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", response("status", "ok"))
	mux.HandleFunc("GET /readyz", response("status", "ready"))
	mux.HandleFunc("GET /api/v1/version", response("version", version))
	return mux
}

func response(key, value string) http.HandlerFunc {
	body, err := json.Marshal(map[string]string{key: value})
	if err != nil {
		panic(err)
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}
}
