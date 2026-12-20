// Package httpapi exposes the MIBerty HTTP endpoints.
package httpapi

import (
	"encoding/json"
	"net/http"
)

func New(version string) http.Handler {
	return routes(version, nil, false)
}

func WithSamples(version, path string) http.Handler {
	return routes(version, &store{path: path, slots: make(chan struct{}, 4)}, false)
}

func WithMetrics(version, path string) http.Handler {
	return routes(version, &store{path: path, slots: make(chan struct{}, 4)}, true)
}

func routes(version string, db *store, metrics bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", response("status", "ok"))
	if db == nil {
		mux.HandleFunc("GET /readyz", response("status", "ready"))
	} else {
		dashboard(mux)
		if metrics {
			mux.HandleFunc("GET /metrics", db.metrics)
		}
		mux.HandleFunc("GET /readyz", db.ready)
		mux.HandleFunc("GET /api/v1/devices", db.devices)
		mux.HandleFunc("GET /api/v1/devices/{id}/latest", db.samples)
		mux.HandleFunc("GET /api/v1/devices/{id}/history", db.samples)
	}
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
