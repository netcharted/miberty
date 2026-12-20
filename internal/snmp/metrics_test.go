package snmp

import (
	"os"
	"strings"
	"testing"
)

func TestMetricFixtures(t *testing.T) {
	for _, tc := range []struct {
		file   string
		units  []string
		values []int64
	}{
		{"axis-temperature.snmpwalk", []string{"celsius", "celsius", "celsius"}, []int64{35, 20, 43}},
		{"printer-walk.txt", []string{"impressions", "sheets"}, []int64{12480, 8944}},
	} {
		data, err := os.ReadFile("../../testdata/" + tc.file)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := ReadMetrics(strings.NewReader(string(data)))
		if err != nil || len(rows) != len(tc.units) {
			t.Fatalf("unexpected rows %v: %v", rows, err)
		}
		for i, m := range rows {
			if m.Unit != tc.units[i] || m.Value == nil || *m.Value != tc.values[i] || m.Quality != "ok" || !strings.HasSuffix(m.OID, "."+m.Index) {
				t.Errorf("bad reading %+v", m)
			}
			if m.Unit == "celsius" && (m.Kind != "gauge" || m.Status == nil || *m.Status != 1) {
				t.Error("lost sensor status")
			}
		}
	}
}

func TestPrinterQuality(t *testing.T) {
	input := marker + "3.1.10 = INTEGER: 99\n" + marker + "4.1.10 = Counter32: 0\n" + marker + "4.1.2 = Counter32: 4294967295\n" + marker + "3.2.1 = INTEGER: 7\n"
	rows, err := ReadMetrics(strings.NewReader(input))
	if err != nil || len(rows) != 3 {
		t.Fatal(rows, err)
	}
	if rows[0].Index != "1.2" || *rows[0].Value != 4294967295 || rows[0].Unit != "unknown" || rows[0].Quality != "missing_unit" || rows[0].Kind != "counter32" {
		t.Error(rows[0])
	}
	if rows[1].Quality != "unknown_unit" || *rows[1].UnitCode != 99 || *rows[1].Value != 0 {
		t.Error(rows[1])
	}
	if rows[2].Quality != "missing_value" || rows[2].Value != nil {
		t.Error(rows[2])
	}
}

func TestRejectedMetrics(t *testing.T) {
	cell := marker + "4.1.1 = Counter32: 1\n"
	for _, bad := range []string{"", cell + cell, marker + "3.1.1 = Counter32: 8", marker + "4.1.1 = Counter32: 4294967296", marker + "4.1.1 = Counter32: -1", marker + "4.1 = Counter32: 1", marker + "4.0.1 = Counter32: 1", marker + "4.1.1 = INTEGER: 7", marker + "4.1.1 = Counter32: secret", cell + strings.Repeat("\n", 2048)} {
		if _, err := ReadMetrics(strings.NewReader(bad)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal("expected sanitized error")
		}
	}
}

func TestMixedWalk(t *testing.T) {
	input := entry + "4.1.2 = INTEGER: -4\n" + marker + "4.1.1 = Counter32: 3\n" + marker + "3.1.1 = INTEGER: 8\n" + marker + "5.1.1 = Counter32: 2\n"
	rows, err := ReadMetrics(strings.NewReader(input))
	if err != nil || len(rows) != 2 || *rows[0].Value != -4 || rows[0].Quality != "missing_status" || rows[1].Unit != "sheets" {
		t.Fatal(rows, err)
	}
}

// The CP1518ni walk has exactly one marker. Do not manufacture a sheet count.
func TestHPColorLaserJetCP1518ni(t *testing.T) {
	f, err := os.Open("../../testdata/hp-cp1518ni.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := ReadMetrics(f)
	if err != nil || len(rows) != 1 {
		t.Fatalf("expected one marker, got %v, err=%v", rows, err)
	}
	m := rows[0]
	if m.Name != "prtMarkerLifeCount" || m.Index != "1.1" || m.OID != ".1.3.6.1.2.1.43.10.2.1.4.1.1" ||
		m.Kind != "counter32" || m.Value == nil || *m.Value != 4591 || m.UnitCode == nil || *m.UnitCode != 7 ||
		m.Unit != "impressions" || m.Quality != "ok" {
		t.Fatalf("unexpected marker: %+v", m)
	}
}
