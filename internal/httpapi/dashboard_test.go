package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboard(t *testing.T) {
	api := WithSamples("dev", t.TempDir())
	for path, needle := range map[string]string{"/": "dashboard.js", "/skins.js": "parseSkin", "/dashboard.css": "#content", "/dashboard.js": "/api/v1/devices"} {
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), needle) || w.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("bad asset %s", path)
		}
	}
	for _, path := range []string{"/api/unknown", "/private/live/devices.json", "/web/", "/catalog.json"} {
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatal(path, w.Code)
		}
	}
}
