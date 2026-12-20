package history

import (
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
