package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netcharted/miberty/internal/history"
)

func TestReplay(t *testing.T) {
	root := t.TempDir()
	db := history.Store(filepath.Join(root, "archive"))
	now := time.Now().UTC().Truncate(time.Minute)
	script := `#!/bin/sh
test -s "$SNMPCONFPATH/snmp.conf" || exit 1
case "$1" in
-v2c) test "$#" = 15 || exit 2; cat ../../testdata/axis-temperature.snmpwalk ;;
-v1) test "$#" = 27 || exit 3; cat ../../testdata/hp-cp1518ni.txt ../../testdata/hp-cp1518ni-supplies.txt ;;
*) exit 4 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "snmpget"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+":"+os.Getenv("PATH"))
	for _, d := range []device{{"camera", "192.0.2.1", "2c", "axis"}, {"printer", "192.0.2.2", "1", "hp"}} {
		if err := os.Mkdir(filepath.Join(root, d.ID), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, d.ID, "snmp.conf"), []byte("# mock"), 0600); err != nil {
			t.Fatal(err)
		}
		for i := 2; i > 0; i-- {
			metrics, err := poll(context.Background(), root, d)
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
	write("lab/snmp.conf", "# mock")
	if _, err := devices(root); err != nil {
		t.Fatal(err)
	}
	write("devices.json", "["+row+","+row+"]")
	if _, err := devices(root); err == nil {
		t.Fatal("duplicate ID accepted")
	}
}
