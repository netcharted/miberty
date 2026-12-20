package collector

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/netcharted/miberty/internal/history"
	"github.com/netcharted/miberty/internal/httpapi"
	"github.com/netcharted/miberty/internal/snmp"
)

func TestReplay(t *testing.T) {
	root := t.TempDir()
	db := history.Store(filepath.Join(root, "archive"))
	now := time.Now().UTC().Truncate(time.Minute)
	for _, d := range []device{{"camera", "192.0.2.1", "2c", "axis"}, {"printer", "192.0.2.2", "1", "hp"}} {
		if err := os.Mkdir(filepath.Join(root, d.ID), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, d.ID, "snmp.conf"), []byte("defCommunity fixture-only"), 0600); err != nil {
			t.Fatal(err)
		}
		for i := 2; i > 0; i-- {
			metrics, err := replay(t, d)
			if err != nil {
				t.Fatal(err)
			}
			if err := db.Save(d.ID, now.Add(-time.Duration(i)*time.Minute), metrics); err != nil {
				t.Fatal(err)
			}
		}
	}
	for id, want := range map[string]int{"camera": 6, "printer": 10} {
		rows, err := db.Read(id, "", now.Add(-3*time.Minute), now)
		if err != nil || len(rows) != want {
			t.Fatalf("%s got %d: %v", id, len(rows), err)
		}
		for _, r := range rows {
			m := r.Metric
			if m.Quality != "ok" || m.Value == nil {
				t.Fatal(m)
			}
			if m.Unit == "impressions" && *m.Value != 4591 {
				t.Fatal(m)
			}
			if m.Name == "prtMarkerSuppliesLevel" && m.Index == "1.1" && (m.Percent == nil || *m.Percent < 5.99 || *m.Percent > 6.01) {
				t.Fatal(m)
			}
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	root := t.TempDir()
	row := `{"id":"lab","host":"192.0.2.1","version":"1","profile":"hp"}`
	write := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("devices.json", "["+row+"]")
	if _, err := devices(root); err == nil {
		t.Fatal("missing secret accepted")
	}
	if err := os.Mkdir(filepath.Join(root, "lab"), 0700); err != nil {
		t.Fatal(err)
	}
	write("lab/snmp.conf", "defCommunity fixture-only")
	if _, err := devices(root); err != nil {
		t.Fatal(err)
	}
	write("devices.json", "["+row+","+row+"]")
	if _, err := devices(root); err == nil {
		t.Fatal("duplicate ID accepted")
	}
}

func replay(t *testing.T, d device) ([]snmp.Metric, error) {
	t.Helper()
	files := []string{"axis-temperature.snmpwalk"}
	version := gosnmp.Version2c
	if d.Profile == "hp" {
		files = []string{"hp-cp1518ni.txt", "hp-cp1518ni-supplies.txt"}
		version = gosnmp.Version1
	}
	p := gosnmp.SnmpPacket{Community: "fixture-only", Version: version, RequestID: 123, PDUType: gosnmp.GetResponse}
	for _, file := range files {
		raw, err := os.ReadFile("../../testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			name, wire, _ := strings.Cut(line, " = ")
			kind, value, _ := strings.Cut(wire, ": ")
			b := gosnmp.SnmpPDU{Name: name}
			switch kind {
			case "STRING":
				v, e := strconv.Unquote(value)
				if e != nil {
					t.Fatal(e)
				}
				b.Type, b.Value = gosnmp.OctetString, []byte(v)
			case "INTEGER", "Counter32":
				n, e := strconv.Atoi(value)
				if e != nil {
					t.Fatal(e)
				}
				b.Type, b.Value = gosnmp.Integer, n
				if kind == "Counter32" {
					b.Type, b.Value = gosnmp.Counter32, uint(n)
				}
			default:
				t.Fatal(kind)
			}
			p.Variables = append(p.Variables, b)
		}
	}
	raw, err := p.MarshalMsg()
	if err != nil {
		t.Fatal(err)
	}
	client := &gosnmp.GoSNMP{Version: version, Community: p.Community}
	result, err := client.SnmpDecodePacket(raw)
	if err != nil {
		t.Fatal(err)
	}
	names := oids(d.Profile)
	if _, err = snmp.DecodeResponse(result, names[1:]); err == nil {
		t.Fatal("unexpected bindings accepted")
	}
	return snmp.DecodeResponse(result, names)
}

func TestCombinedSnapshot(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, "archive")
	if err := os.Mkdir(filepath.Join(root, "lab"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{"devices.json": `[{"id":"lab","host":"192.0.2.1","version":"2c","profile":"axis"}]`, "lab/snmp.conf": "defCommunity fixture-only"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := New(root, db)
	if err != nil {
		t.Fatal(err)
	}
	c.poll = func(_ context.Context, _ string, d device) ([]snmp.Metric, error) { return replay(t, d) }
	handler := httpapi.WithMetrics("test", db)
	if err = c.Run(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"/healthz": "ok", "/readyz": "ready", "/metrics": "miberty_temperature_celsius{", "/api/v1/devices/lab/history": "tempSensorValue"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.poll = func(context.Context, string, device) ([]snmp.Metric, error) {
		t.Fatal("poll after cancellation")
		return nil, nil
	}
	if err = c.Run(ctx, false); err != nil {
		t.Fatal(err)
	}
}
