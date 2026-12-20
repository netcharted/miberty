package httpapi

import (
	"embed"
	"net/http"
)

//go:embed web/*
var assets embed.FS

func dashboard(mux *http.ServeMux) {
	for path, mime := range map[string]string{
		"index.html": "text/html", "dashboard.css": "text/css",
		"dashboard.js": "text/javascript", "skins.js": "text/javascript",
	} {
		route := "/" + path
		if path == "index.html" {
			route = "/{$}"
		}
		body, err := assets.ReadFile("web/" + path)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET "+route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", mime+"; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'; form-action 'none'")
			_, _ = w.Write(body)
		})
	}
}
