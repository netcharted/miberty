package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/netcharted/miberty/internal/history"
	"github.com/netcharted/miberty/internal/snmp"
)

func TestPrometheus(t *testing.T) {
	dir := t.TempDir()
	scrape := func(h http.Handler, code int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		if w.Code != code {
			t.Fatalf("got %d, want %d", w.Code, code)
		}
		if code == 200 && !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain; version=0.0.4") {
			t.Fatal(w.Header())
		}
		return w.Body.String()
	}
	scrape(WithSamples("dev", dir), 404)
	scrape(WithMetrics("dev", dir+"/absent"), 503)
	value := int64(42)
	pct := 25.0
	metrics := []snmp.Metric{
		{OID: ".1.1", Index: "1.1", Name: "tempSensorValue", Unit: "celsius", Quality: "ok", Value: &value},
		{OID: ".1.2", Index: "2.1", Name: "tempSensorValue", Unit: "celsius", Quality: "missing_value"},
		{OID: ".1.3", Index: "1.1", Name: "prtMarkerSuppliesLevel", Description: "private", Quality: "ok", Value: &value, Percent: &pct},
		{OID: ".1.4", Index: "1.1", Name: "prtMarkerLifeCount", Unit: "impressions", Quality: "ok", Value: &value},
		{OID: ".1.5", Index: "2.1", Name: "prtMarkerLifeCount", Unit: "sheets", Quality: "ok", Value: &value},
		{OID: ".1.6", Index: "private", Name: "tempSensorValue", Unit: "celsius", Quality: "ok", Value: &value},
	}
	ts := time.Now().Add(-time.Minute)
	if err := history.Store(dir).Save("lab", ts, metrics); err != nil {
		t.Fatal(err)
	}
	body := scrape(WithMetrics("dev", dir), 200)
	for _, want := range []string{
		"# HELP miberty_temperature_celsius Sensor temperature in degrees Celsius.",
		"# TYPE miberty_impressions_total counter",
		`miberty_temperature_celsius{device="lab",index="1.1"} 42`,
		`miberty_toner_ratio{device="lab",index="1.1"} 0.25`,
		`miberty_impressions_total{device="lab",index="1.1"} 42`,
		`miberty_sample_ok{device="lab",index="2.1",metric="temperature"} 0`,
		`miberty_sample_timestamp_seconds{device="lab",index="1.1",metric="temperature"} ` + strconv.FormatInt(ts.Unix(), 10),
	} {
		if !strings.Contains(body, want+"\n") {
			t.Fatal(want, body)
		}
	}
	if strings.Contains(body, "private") || strings.Count(body, "miberty_temperature_celsius{") != 1 || strings.Count(body, "miberty_impressions_total{") != 1 {
		t.Fatal(body)
	}
}
