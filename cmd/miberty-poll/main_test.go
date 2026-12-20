package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReplay(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 CLI unavailable")
	}
	root := t.TempDir()
	db := filepath.Join(root, "test.sqlite")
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
		for range 2 {
			metrics, err := poll(context.Background(), root, d)
			if err != nil {
				t.Fatal(err)
			}
			if err := save(context.Background(), db, d.ID, metrics); err != nil {
				t.Fatal(err)
			}
		}
	}
	out, err := exec.Command("sqlite3", "-init", "/dev/null", db, `pragma journal_mode; select count(*),count(distinct ts),sum(unit='impressions' and value=4591),sum(round(json_extract(metric,'$.percent'))=6),sum(device='camera') from samples where quality='ok';`).CombinedOutput()
	if err != nil || string(out) != "wal\n16|4|2|2|6\n" {
		t.Fatalf("%s %v", out, err)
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
