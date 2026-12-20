package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	api := New("dev")
	for _, tc := range []struct {
		method string
		path   string
		code   int
		body   string
	}{
		{"GET", "/healthz", 200, `{"status":"ok"}`},
		{"GET", "/readyz", 200, `{"status":"ready"}`},
		{"GET", "/api/v1/version", 200, `{"version":"dev"}`},
		{"GET", "/api/v1/devices", 404, ""},
		{"POST", "/healthz", 405, ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			api.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.code {
				t.Fatalf("status %d, want %d", w.Code, tc.code)
			}
			if tc.body != "" && (w.Body.String() != tc.body || w.Header().Get("Content-Type") != "application/json") {
				t.Fatalf("unexpected response %v %q", w.Header(), w.Body.String())
			}
		})
	}
}
