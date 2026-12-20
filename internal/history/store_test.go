package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/netcharted/miberty/internal/snmp"
)

func TestReopenAndRetention(t *testing.T) {
	dir := t.TempDir()
	start := time.Now().UTC().Truncate(time.Minute).Add(-5 * time.Minute)
	m := snmp.Metric{OID: ".1.2.3", Name: "prtMarkerSuppliesLevel", Quality: "ok", Unit: "items"}
	for _, sample := range []struct {
		offset          int
		value, capacity int64
	}{
		{0, 5, 100}, {0, 10, 100}, {2, 10, 200}, {3, -3, 200},
	} {
		m.Value = &sample.value
		m.Capacity = &sample.capacity
		if sample.value < 0 {
			m.Quality = "some_remaining"
		}
		if err := Store(dir).Save("lab", start.Add(time.Duration(sample.offset)*time.Minute), []snmp.Metric{m}); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := Store(dir).Read("lab", "", start, start.Add(5*time.Minute))
	if err != nil || len(rows) != 3 {
		t.Fatalf("%v %v", rows, err)
	}
	if *rows[0].Metric.Percent != 10 || *rows[1].Metric.Percent != 5 || rows[2].Metric.Percent != nil || rows[2].Metric.Quality != "some_remaining" || !rows[1].TS.Equal(start.Add(2*time.Minute)) {
		t.Fatal(rows)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "lab", "*.wsp"))
	if len(files) != 2 {
		t.Fatal(files)
	}
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil || info.Size() != 16+12*3+12*(10080+25920+8760) {
			t.Fatal(file, info, err)
		}
	}
}

// Advance the reader clock to select a lower-resolution archive without
// waiting a week. A partial five-minute window must have at least 3 points.
func TestRollup(t *testing.T) {
	s := Store(t.TempDir())
	start := time.Now().UTC().Truncate(5 * time.Minute).Add(-15 * time.Minute)
	for _, i := range []int64{0, 1, 2, 5, 6} {
		value := int64(4294967293) + i%5
		m := snmp.Metric{OID: ".1.2", Unit: "impressions", Value: &value, Quality: "ok"}
		if err := s.Save("lab", start.Add(time.Duration(i)*time.Minute), []snmp.Metric{m}); err != nil {
			t.Fatal(err)
		}
	}
	c, err := s.load("lab")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := c[".1.2"].history(filepath.Join(string(s), "lab"), start, start.Add(10*time.Minute), start.Add(8*24*time.Hour))
	if err != nil || len(rows) != 1 || !rows[0].TS.Equal(start) || *rows[0].Metric.Value != 4294967295 {
		t.Fatalf("%v %v", rows, err)
	}
}

func TestInterruptedWrite(t *testing.T) {
	for _, suffix := range []string{".meta.wsp", "catalog.json"} {
		t.Run(suffix, func(t *testing.T) {
			s := Store(t.TempDir())
			dir := filepath.Join(string(s), "lab")
			start := time.Now().UTC().Truncate(time.Minute).Add(-4 * time.Minute)
			value := int64(12)
			m := snmp.Metric{OID: ".1.2", Unit: "items", Quality: "ok", Value: &value}
			save := func(offset time.Duration) error { return s.Save("lab", start.Add(offset), []snmp.Metric{m}) }
			if err := save(0); err != nil {
				t.Fatal(err)
			}
			path := archive(dir, m.OID) + ".meta.wsp"
			if suffix == "catalog.json" {
				path = filepath.Join(dir, suffix)
			}
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			value = 13
			m.Quality = "unknown"
			if err := save(time.Minute); err != nil {
				t.Fatal(err)
			}
			// Restore the file as it stood before the interrupted replacement.
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "pending.json"), pendingData(t, start.Add(time.Minute), m), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Read("lab", "", start, start.Add(3*time.Minute)); err == nil {
				t.Fatal("read partial history")
			}
			value = 14
			m.Quality = "ok"
			if err := save(2 * time.Minute); err != nil {
				t.Fatal(err)
			}
			rows, err := s.Read("lab", "", start, start.Add(3*time.Minute))
			if err != nil || len(rows) != 3 || *rows[1].Metric.Value != 13 || rows[1].Metric.Quality != "unknown" || *rows[2].Metric.Value != 14 {
				t.Fatal(rows, err)
			}
		})
	}
}

func pendingData(t *testing.T, ts time.Time, m snmp.Metric) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{"ts": ts, "metrics": []snmp.Metric{m}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCompactDescriptors(t *testing.T) {
	s := Store(t.TempDir())
	now := time.Now().UTC().Truncate(time.Minute).Add(-2 * time.Minute)
	value := int64(7)
	m := snmp.Metric{OID: ".1.2.3", Value: &value, Quality: "ok"}
	save := func(unit string, ts time.Time) {
		t.Helper()
		m.Unit = unit
		if err := s.Save("lab", ts, []snmp.Metric{m}); err != nil {
			t.Fatal(err)
		}
	}
	save("obsolete", now)
	save("items", now)
	c, err := s.load("lab")
	if err != nil {
		t.Fatal(err)
	}
	if c[m.OID].Variants[0] != nil {
		t.Fatal("overwritten descriptor retained")
	}
	save("sheets", now.Add(time.Minute))
	c, err = s.load("lab")
	if err != nil {
		t.Fatal(err)
	}
	v := c[m.OID].Variants
	if len(v) != 2 || v[0].Unit != "sheets" || v[1].Unit != "items" {
		t.Fatal("descriptor slot was not reused")
	}
	rows, err := s.Read("lab", "", now, now.Add(2*time.Minute))
	if err != nil || len(rows) != 2 || rows[0].Metric.Unit != "items" || rows[1].Metric.Unit != "sheets" {
		t.Fatal(rows, err)
	}
}

func TestCompactKeepsRollups(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	x := series{}
	for i, age := range []time.Duration{100 * 24 * time.Hour, 10 * 24 * time.Hour, time.Minute} {
		value := int64(i)
		m := snmp.Metric{OID: ".1.2", Value: &value, Capacity: &value, Quality: "ok"}
		if err := x.record(dir, now.Add(-age), m); err != nil {
			t.Fatal(err)
		}
	}
	x.Variants = append(x.Variants, &snmp.Metric{OID: ".1.2", Quality: "obsolete"})
	if err := x.compact(archive(dir, ".1.2")+".meta.wsp", now, 2); err != nil {
		t.Fatal(err)
	}
	if len(x.Variants) != 3 {
		t.Fatal("unused tail retained")
	}
	for i, v := range x.Variants {
		if v == nil || *v.Capacity != int64(i) {
			t.Fatalf("lost descriptor %d", i)
		}
	}
}
