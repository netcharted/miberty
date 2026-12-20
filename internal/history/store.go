// Package history stores native SNMP measurements in classic Whisper archives.
package history

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	wsp "github.com/go-graphite/go-whisper"
	"github.com/netcharted/miberty/internal/snmp"
)

type Store string
type Sample struct {
	TS     time.Time   `json:"ts"`
	Metric snmp.Metric `json:"metric"`
}
type Device struct {
	ID       string    `json:"id"`
	LastSeen time.Time `json:"last_seen"`
	Series   int       `json:"series"`
}
type series struct {
	Latest      Sample
	Variants    []*snmp.Metric
	CompactedAt int64 `json:",omitempty"`
}
type catalog map[string]*series

var idPattern = regexp.MustCompile("^[a-z][a-z0-9_-]{0,47}$")
var ErrUnknown = errors.New("unknown device")
var errInvalid = errors.New("invalid Whisper data")

// Directory locks coordinate separate API and collector processes, including
// catalog replacement. Readers never create files or acquire a write handle.
func (s Store) lock(write bool) (*os.File, error) {
	if write {
		if err := os.MkdirAll(string(s), 0700); err != nil {
			return nil, err
		}
	}
	f, err := os.Open(string(s))
	if err != nil {
		return nil, err
	}
	mode := syscall.LOCK_SH
	if write {
		mode = syscall.LOCK_EX
	}
	for i := 0; i < 100; i++ {
		err = syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (s Store) load(id string) (catalog, error) {
	if !idPattern.MatchString(id) {
		return nil, ErrUnknown
	}
	b, err := os.ReadFile(filepath.Join(string(s), id, "catalog.json"))
	if os.IsNotExist(err) {
		return nil, ErrUnknown
	}
	if err != nil {
		return nil, err
	}
	var c catalog
	if json.Unmarshal(b, &c) != nil || len(c) == 0 {
		return nil, errInvalid
	}
	for oid, x := range c {
		if x == nil || x.Latest.Metric.OID != oid || len(x.Variants) == 0 {
			return nil, errInvalid
		}
	}
	return c, nil
}

func (s Store) Devices() ([]Device, error) {
	f, err := s.lock(false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := os.ReadDir(string(s))
	if err != nil {
		return nil, err
	}
	result := []Device{}
	for _, e := range entries {
		if !e.IsDir() || !idPattern.MatchString(e.Name()) {
			continue
		}
		c, err := s.load(e.Name())
		if err != nil {
			return nil, err
		}
		d := Device{ID: e.Name(), Series: len(c)}
		for _, v := range c {
			if v.Latest.TS.After(d.LastSeen) {
				d.LastSeen = v.Latest.TS
			}
		}
		result = append(result, d)
	}
	return result, nil
}

func archive(dir, oid string) string {
	return filepath.Join(dir, fmt.Sprintf("%x", sha256.Sum256([]byte(oid))))
}

func update(path string, ts time.Time, value float64) error {
	w, err := wsp.Open(path)
	if os.IsNotExist(err) {
		tiers := wsp.NewRetentionsNoPointer([]wsp.Retention{wsp.NewRetention(60, 10080), wsp.NewRetention(300, 25920), wsp.NewRetention(3600, 8760)})
		w, err = wsp.Create(path, tiers, wsp.Last, 0.5)
	}
	if err != nil {
		return err
	}
	return errors.Join(w.Update(value, int(ts.Unix())), w.Close())
}

// The companion archive points to a versioned descriptor. Both use Last so
// capacity, quality and units always refer to the same retained observation.
func (x *series) record(dir string, ts time.Time, m snmp.Metric) error {
	desc := m
	desc.Value = nil
	desc.Percent = nil
	idx := slices.IndexFunc(x.Variants, func(v *snmp.Metric) bool { return reflect.DeepEqual(v, &desc) })
	if idx < 0 {
		idx = slices.Index(x.Variants, nil)
		if idx < 0 {
			idx = len(x.Variants)
			x.Variants = append(x.Variants, &desc)
		} else {
			x.Variants[idx] = &desc
		}
	}
	base := archive(dir, m.OID)
	value := float64(missing)
	if m.Value != nil {
		value = float64(*m.Value)
	}
	if err := update(base+".wsp", ts, value); err != nil {
		return err
	}
	if err := update(base+".meta.wsp", ts, float64(idx)); err != nil {
		return err
	}
	x.Latest = Sample{ts.UTC(), m}
	now := time.Now()
	if len(x.Variants) > 1 && now.Sub(time.Unix(x.CompactedAt, 0)) >= 24*time.Hour {
		return x.compact(base+".meta.wsp", now, idx)
	}
	return nil
}

func (x *series) validIndex(key float64) bool {
	return key >= 0 && key < float64(len(x.Variants)) && math.Trunc(key) == key && x.Variants[int(key)] != nil
}

// Scan each tier separately. A single year-long fetch misses descriptors
// that exist only in the minute or five-minute archive.
func (x *series) compact(path string, now time.Time, latest int) error {
	mode := os.O_RDONLY
	w, err := wsp.OpenWithOptions(path, &wsp.Options{OpenFileFlag: &mode, Now: func() time.Time { return now }})
	if err != nil {
		return err
	}
	defer w.Close()
	used := make([]bool, len(x.Variants))
	used[latest] = true
	for _, tier := range w.Retentions() {
		end := int(now.Unix())
		points, err := w.Fetch(end-tier.MaxRetention(), end)
		if err != nil {
			return err
		}
		if points == nil || points.Step() != tier.SecondsPerPoint() || len(points.Values()) != tier.NumberOfPoints() {
			return errInvalid
		}
		for _, key := range points.Values() {
			if math.IsNaN(key) {
				continue
			}
			if !x.validIndex(key) {
				return errInvalid
			}
			used[int(key)] = true
		}
	}
	// Keep live indexes stable so only the catalog needs replacing.
	n := 0
	for i, keep := range used {
		if keep {
			n = i + 1
		} else {
			x.Variants[i] = nil
		}
	}
	x.Variants = x.Variants[:n]
	x.CompactedAt = now.Unix()
	return nil
}

// Outside the supported Integer32 and Counter32 domain.
const missing = int64(math.MaxUint32) + 1

type batch struct {
	TS      time.Time     `json:"ts"`
	Metrics []snmp.Metric `json:"metrics"`
}

func (b batch) valid() bool {
	if b.TS.IsZero() || len(b.Metrics) == 0 {
		return false
	}
	for _, m := range b.Metrics {
		if m.OID == "" || (m.Value != nil && (*m.Value < math.MinInt32 || *m.Value > math.MaxUint32)) {
			return false
		}
	}
	return true
}

func (s Store) Save(id string, ts time.Time, metrics []snmp.Metric) error {
	next := batch{ts.UTC(), metrics}
	if !idPattern.MatchString(id) || !next.valid() {
		return errInvalid
	}
	f, err := s.lock(true)
	if err != nil {
		return err
	}
	defer f.Close()
	dir := filepath.Join(string(s), id)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	c, err := s.load(id)
	if errors.Is(err, ErrUnknown) {
		c = make(catalog)
	} else if err != nil {
		return err
	}
	pending := filepath.Join(dir, "pending.json")
	// Replay before assigning new descriptor indexes. Rewriting the same
	// minute is safe even if the catalog rename already succeeded.
	if data, err := os.ReadFile(pending); err == nil {
		var prev batch
		if json.Unmarshal(data, &prev) != nil || !prev.valid() {
			return errInvalid
		}
		if err := prev.apply(dir, c); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := replaceJSON(dir, "pending.json", next); err != nil {
		return err
	}
	if err := next.apply(dir, c); err != nil {
		return err
	}
	return os.Remove(pending)
}

func (b batch) apply(dir string, c catalog) error {
	for _, m := range b.Metrics {
		if c[m.OID] == nil {
			c[m.OID] = &series{}
		}
		if err := c[m.OID].record(dir, b.TS, m); err != nil {
			return err
		}
	}
	return replaceJSON(dir, "catalog.json", c)
}

func replaceJSON(dir, name string, data any) error {
	tmp, err := os.CreateTemp(dir, ".snapshot-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err = errors.Join(json.NewEncoder(tmp).Encode(data), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, name))
}

func fetch(path string, from, to, now time.Time) (ts *wsp.TimeSeries, err error) {
	mode := os.O_RDONLY
	w, err := wsp.OpenWithOptions(path, &wsp.Options{OpenFileFlag: &mode, Now: func() time.Time { return now }})
	if err != nil {
		return nil, err
	}
	defer w.Close()
	// Whisper uses (from, until]. Filter timestamps again for [from, to).
	return w.Fetch(int(from.Unix())-1, int(to.Add(-time.Nanosecond).Unix()))
}

func (x *series) history(dir string, from, to, now time.Time) ([]Sample, error) {
	base := archive(dir, x.Latest.Metric.OID)
	values, err := fetch(base+".wsp", from, to, now)
	if err != nil || values == nil {
		return nil, err
	}
	meta, err := fetch(base+".meta.wsp", from, to, now)
	if err != nil {
		return nil, err
	}
	if meta == nil || values.Step() != meta.Step() || values.FromTime() != meta.FromTime() || len(values.Values()) != len(meta.Values()) {
		return nil, errInvalid
	}
	var rows []Sample
	for i, v := range values.Values() {
		ts := time.Unix(int64(values.FromTime()+i*values.Step()), 0).UTC()
		if ts.Before(from) || !ts.Before(to) || math.IsNaN(v) {
			continue
		}
		key := meta.Values()[i]
		if !x.validIndex(key) {
			return nil, errInvalid
		}
		m := *x.Variants[int(key)]
		if v != float64(missing) {
			n := int64(v)
			m.Value = &n
			if m.Name == "prtMarkerSuppliesLevel" && m.Quality == "ok" {
				max := int64(100)
				if m.Unit != "percent" {
					if m.Capacity == nil || *m.Capacity <= 0 {
						return nil, errInvalid
					}
					max = *m.Capacity
				}
				pct := 100 * v / float64(max)
				m.Percent = &pct
			}
		}
		rows = append(rows, Sample{ts, m})
	}
	return rows, nil
}

// A zero start selects the exact latest readings instead of aligned history.
func (s Store) Read(id, oid string, from, to time.Time) ([]Sample, error) {
	f, err := s.lock(false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	c, err := s.load(id)
	if err != nil {
		return nil, err
	}
	if !from.IsZero() {
		if _, err := os.Stat(filepath.Join(string(s), id, "pending.json")); err == nil {
			return nil, errInvalid
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	now := time.Now()
	rows := []Sample{}
	for key, x := range c {
		if oid != "" && oid != key {
			continue
		}
		if from.IsZero() {
			rows = append(rows, x.Latest)
			continue
		}
		part, err := x.history(filepath.Join(string(s), id), from, to, now)
		if err != nil {
			return nil, err
		}
		rows = append(rows, part...)
	}
	slices.SortFunc(rows, func(a, b Sample) int {
		if !from.IsZero() && !a.TS.Equal(b.TS) {
			return a.TS.Compare(b.TS)
		}
		return strings.Compare(a.Metric.OID, b.Metric.OID)
	})
	return rows, nil
}
