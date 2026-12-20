package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/netcharted/miberty/internal/history"
	"github.com/netcharted/miberty/internal/snmp"
)

func TestSamples(t *testing.T) {
	db := filepath.Join(t.TempDir(), "whisper")
	api := WithSamples("test", db)
	get := func(path string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		api.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), db) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	const devices = "/api/v1/devices"
	const base = devices + "/lab/"
	get("/readyz", 503)
	get(devices, 503)
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatal("read created database")
	}
	if got := get("/healthz", 200); got != `{"status":"ok"}` {
		t.Fatal(got)
	}
	start := time.Now().UTC().Truncate(time.Minute).Add(-3 * time.Minute)
	mid := start.Add(time.Minute)
	end := mid.Add(time.Minute)
	save := func(id string, ts time.Time, ms ...snmp.Metric) {
		t.Helper()
		if err := history.Store(db).Save(id, ts, ms); err != nil {
			t.Fatal(err)
		}
	}
	zero, seven, foreign := int64(0), int64(7), int64(999)
	save("lab", start, snmp.Metric{OID: ".1.2", Value: &zero, Unit: "items"}, snmp.Metric{OID: ".1.3", Value: &seven})
	save("lab", mid, snmp.Metric{OID: ".1.2", Quality: "missing_value"})
	save("other", start, snmp.Metric{OID: ".1.2", Value: &foreign})
	get("/readyz", 200)
	if !strings.Contains(get(devices, 200), `"series":2`) {
		t.Fatal("series count")
	}
	latest := get(base+"latest", 200)
	if !strings.Contains(latest, `"value":null`) || !strings.Contains(latest, `"value":7`) || strings.Contains(latest, `"value":999`) {
		t.Fatal(latest)
	}
	path := base + "history?from=" + start.Format(time.RFC3339) + "&to=" + mid.Format(time.RFC3339) + "&oid=.1.2"
	if got := get(path, 200); !strings.Contains(got, `"value":0`) || strings.Contains(got, "null") || strings.Contains(got, `"value":7`) {
		t.Fatal(got)
	}
	get(base+"history?from=2026-01-01T00:00:00Z&to=2026-02-01T00:00:00Z", 400)
	for _, q := range []string{"oid=x", "from=no", "limit=0", "limit=10001", "limit=1&limit=2", "unknown=1", "oid=.1%27"} {
		get(base+"history?"+q, 400)
	}
	get(devices+"/bad%27/latest", 400)
	get(devices+"/missing/latest", 404)
	rangeURL := base + "history?from=" + start.Format(time.RFC3339) + "&to=" + end.Format(time.RFC3339)
	if got := get(rangeURL+"&limit=1", 200); !strings.Contains(got, `"truncated":true`) || !strings.Contains(got, `"value":null`) || strings.Contains(got, `"value":7`) {
		t.Fatal(got)
	}
	if got := get(rangeURL+"&oid=.1.2", 200); strings.Index(got, `"value":0`) >= strings.Index(got, `"value":null`) {
		t.Fatal(got)
	}
	if got := get(rangeURL+"&oid=.1.8", 200); !strings.Contains(got, `"samples":[]`) {
		t.Fatal(got)
	}
	w := httptest.NewRecorder()
	api.ServeHTTP(w, httptest.NewRequest("POST", base+"history", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}
