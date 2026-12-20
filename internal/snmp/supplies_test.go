package snmp

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestHPSupplies(t *testing.T) {
	f, err := os.Open("../../testdata/hp-cp1518ni-supplies.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := ReadMetrics(f)
	if err != nil || len(rows) != 4 {
		t.Fatal(rows, err)
	}
	for i, want := range []float64{6, 69, 69, 68} {
		m := rows[i]
		if m.Percent == nil || math.Abs(*m.Percent-want) > 0.0001 || m.Unit != "items" || m.Quality != "ok" || !strings.HasSuffix(m.Description, []string{"CB540A", "CB541A", "CB543A", "CB542A"}[i]) {
			t.Errorf("invalid cartridge %+v", m)
		}
	}
}

func TestSupplyQuality(t *testing.T) {
	for _, tc := range []struct {
		unit, capacity, level, quality string
		percent                        float64
	}{
		{"18", "100", "0", "ok", 0}, {"18", "0", "1", "invalid_capacity", -1},
		{"18", "-2", "1", "unknown_capacity", -1}, {"18", "100", "-1", "other", -1},
		{"18", "100", "-2", "unknown", -1}, {"18", "100", "-3", "some_remaining", -1},
		{"18", "100", "101", "out_of_range", -1}, {"19", "-2", "37", "ok", 37},
		{"99", "100", "5", "unknown_unit", -1}, {"18", "200", "125", "ok", 62.5},
	} {
		input := supplies + "9.2.1 = INTEGER: " + tc.level + "\n" + supplies + "7.2.1 = INTEGER: " + tc.unit + "\n" + supplies + "8.2.1 = INTEGER: " + tc.capacity
		rows, err := ReadMetrics(strings.NewReader(input))
		if err != nil || len(rows) != 1 {
			t.Fatal(err)
		}
		m := rows[0]
		if m.Quality != tc.quality || (tc.percent < 0 && m.Percent != nil) || (tc.percent >= 0 && (m.Percent == nil || *m.Percent != tc.percent)) {
			t.Errorf("case %+v got %+v", tc, m)
		}
	}
}

func TestSupplyIsolation(t *testing.T) {
	level := supplies + "9.1.1 = INTEGER: 11\n"
	input := level + supplies + "8.2.1 = INTEGER: 50\n" + marker + "4.1.1 = Counter32: 42\n"
	rows, err := ReadMetrics(strings.NewReader(input))
	if err != nil || len(rows) != 3 || rows[1].Quality != "missing_unit" || rows[2].Quality != "missing_value" {
		t.Fatal(rows, err)
	}
	for _, bad := range []string{level + level, supplies + "6.1.1 = STRING: \"unfinished", supplies + "6.1.1 = INTEGER: 5", supplies + "9.1.1 = INTEGER: -4"} {
		if _, err := ReadMetrics(strings.NewReader(bad)); err == nil {
			t.Error("accepted malformed supply")
		}
	}
}
