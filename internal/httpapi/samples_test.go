package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSamples(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("requires sqlite3")
	}
	db := filepath.Join(t.TempDir(), "samples.sqlite")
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
	sql := `pragma journal_mode=WAL;
 create table samples(device text,ts text,oid text,metric text,primary key(device,oid,ts));
 insert into samples values
 ('lab','2026-01-01T00:00:00.000000000Z','.1.2','{"oid":".1.2","value":0,"unit":"items"}'),
 ('lab','2026-01-01T00:01:00.000000000Z','.1.2','{"oid":".1.2","value":null,"quality":"missing_value"}'),
 ('lab','2026-01-01T00:00:00.000000000Z','.1.3','{"oid":".1.3","value":7}'),
 ('other','2026-01-01T00:00:00.000000000Z','.1.2','{"oid":".1.2","value":999}');`
	if out, err := exec.Command("sqlite3", "-init", "/dev/null", db, sql).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	get("/readyz", 200)
	if !strings.Contains(get(devices, 200), `"series":2`) {
		t.Fatal("series count")
	}
	latest := get(base+"latest", 200)
	if !strings.Contains(latest, `"value":null`) || !strings.Contains(latest, `"value":7`) || strings.Contains(latest, "999") {
		t.Fatal(latest)
	}
	path := base + "history?from=2026-01-01T01:00:00%2B01:00&to=2026-01-01T00:01:00Z&oid=.1.2"
	if got := get(path, 200); !strings.Contains(got, `"value":0`) || strings.Contains(got, "null") || strings.Contains(got, `"value":7`) {
		t.Fatal(got)
	}
	get(base+"history?from=2026-01-01T00:00:00Z&to=2026-02-01T00:00:00Z", 400)
	for _, q := range []string{"oid=x", "from=no", "limit=0", "limit=10001", "limit=1&limit=2", "unknown=1", "oid=.1%27"} {
		get(base+"history?"+q, 400)
	}
	get(devices+"/bad%27/latest", 400)
	get(devices+"/missing/latest", 404)
	rangeURL := base + "history?from=2026-01-01T00:00:00Z&to=2026-01-01T00:02:00Z"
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
