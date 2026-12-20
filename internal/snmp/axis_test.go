package snmp

import (
	"os"
	"strings"
	"testing"
)

func TestCamera(t *testing.T) {
	f, err := os.Open("../../testdata/axis-temperature.snmpwalk")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := ReadWalk(f)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	for i, want := range []int32{35, 20, 43} {
		row := rows[i]
		if row.Type != 1 || row.ID != uint32(i+1) || row.Celsius == nil || *row.Celsius != want || row.State() != "ok" {
			t.Errorf("unexpected sensor %d: %+v", i, row)
		}
	}
}

func TestSparseColumns(t *testing.T) {
	rows, err := Temperatures([]Binding{
		{entry + "4.2.1", -6}, {"1.3.6.1.2.1.1.3.0", 42}, {entry + "3.1.2", 2},
		{entry + "3.1.1", 99}, {entry + "4.1.1", 0}, {entry + "3.3.1", 3},
	})
	if err != nil || len(rows) != 4 {
		t.Fatalf("rows=%v err=%v", rows, err)
	}
	if rows[0].State() != "unknown(99)" || *rows[0].Celsius != 0 || rows[1].Celsius != nil || rows[1].State() != "failure" || rows[2].State() != "missing" || *rows[2].Celsius != -6 || rows[3].State() != "outOfBoundary" {
		t.Fatal("incorrect join")
	}
}

func TestBadWalk(t *testing.T) {
	valid := entry + "4.1.1 = INTEGER: 35\n"
	for _, input := range []string{"", valid + valid, "sensitive-input", entry + "3.1 = INTEGER: 1", entry + "4.1.129 = INTEGER: 1", valid + "malformed", valid + "1 = INTEGER: 9999999999999"} {
		if _, err := ReadWalk(strings.NewReader(input)); err == nil || strings.Contains(err.Error(), "sensitive-input") {
			t.Error("expected sanitized error")
		}
	}
}
