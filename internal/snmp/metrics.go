package snmp

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Metric retains native integer values. Null and zero have distinct meanings.
// All supported wire values (Integer32 and Counter32) fit exactly in int64.
type Metric struct {
	Description string   `json:"description,omitempty"`
	Capacity    *int64   `json:"capacity,omitempty"`
	Percent     *float64 `json:"percent,omitempty"`
	Name        string   `json:"name"`
	OID         string   `json:"oid"`
	Index       string   `json:"index"`
	Kind        string   `json:"kind"`
	Value       *int64   `json:"value"`
	Unit        string   `json:"unit"`
	UnitCode    *int32   `json:"unit_code,omitempty"`
	Status      *int32   `json:"status,omitempty"`
	Quality     string   `json:"quality"`
}

const marker = "1.3.6.1.2.1.43.10.2.1."

// RFC 3805, PrtMarkerCounterUnitTC. Never infer sheets from impressions.
var markerUnits = map[int32]string{
	3: "tenThousandthsOfInches", 4: "micrometers", 5: "characters", 6: "lines",
	7: "impressions", 8: "sheets", 9: "dotRow", 11: "hours", 16: "feet", 17: "meters",
}

type markerIndex struct{ device, marker int }

func parseIndex(s string) (markerIndex, error) {
	a, b, ok := strings.Cut(s, ".")
	x, err1 := strconv.ParseUint(a, 10, 31)
	y, err2 := strconv.ParseUint(b, 10, 31)
	if !ok || err1 != nil || err2 != nil || x == 0 || y == 0 {
		return markerIndex{}, errors.New("invalid marker index")
	}
	return markerIndex{int(x), int(y)}, nil
}

// ReadMetrics decodes a single device snapshot from numeric Net-SNMP output.
func ReadMetrics(r io.Reader) ([]Metric, error) {
	return decodeMetrics(func(accept func(string, string, string) error) error { return walkLines(r, accept) })
}

func decodeMetrics(read func(func(string, string, string) error) error) ([]Metric, error) {
	var axis []Binding
	table := supplyTable{}
	markers := map[markerIndex]Metric{}
	err := read(func(oid, wire, raw string) error {
		oid = strings.TrimPrefix(oid, ".")
		if strings.HasPrefix(oid, supplies) {
			return table.add(oid, wire, raw)
		}
		if strings.HasPrefix(oid, entry) {
			b, err := integerBinding(oid, wire, raw)
			if err != nil {
				return err
			}
			axis = append(axis, b)
			return nil
		}
		if !strings.HasPrefix(oid, marker) {
			return nil
		}
		col, idx, _ := strings.Cut(strings.TrimPrefix(oid, marker), ".")
		if col != "3" && col != "4" {
			return nil
		}
		key, err := parseIndex(idx)
		if err != nil {
			return err
		}
		m := markers[key]
		if col == "3" {
			if m.UnitCode != nil {
				return errors.New("duplicate marker unit")
			}
			b, err := integerBinding(oid, wire, raw)
			if err != nil {
				return err
			}
			m.UnitCode = &b.Value
			m.Unit = markerUnits[b.Value]
		} else {
			if m.Value != nil || wire != "Counter32:" {
				return errors.New("expected one Counter32 per marker")
			}
			count, err := strconv.ParseUint(raw, 10, 32)
			if err != nil {
				return errors.New("invalid Counter32")
			}
			v := int64(count)
			m.Value = &v
		}
		markers[key] = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	var out []Metric
	if len(axis) > 0 {
		sensors, err := Temperatures(axis)
		if err != nil {
			return nil, err
		}
		for _, s := range sensors {
			idx := fmt.Sprintf("%d.%d", s.Type, s.ID)
			m := Metric{Name: "tempSensorValue", OID: "." + entry + "4." + idx, Index: idx, Kind: "gauge", Unit: "celsius", Status: s.Status, Quality: s.State()}
			if s.Status == nil {
				m.Quality = "missing_status"
			}
			if s.Celsius == nil {
				m.Quality = "missing_value"
			} else {
				v := int64(*s.Celsius)
				m.Value = &v
			}
			out = append(out, m)
		}
	}
	for _, key := range sortedKeys(markers) {
		m := markers[key]
		m.Name = "prtMarkerLifeCount"
		m.Index = fmt.Sprintf("%d.%d", key.device, key.marker)
		m.OID = "." + marker + "4." + m.Index
		m.Kind = "counter32"
		m.Quality = "ok"
		if m.Unit == "" {
			m.Unit = "unknown"
			m.Quality = "unknown_unit"
			if m.UnitCode == nil {
				m.Quality = "missing_unit"
			}
		}
		if m.Value == nil {
			m.Quality = "missing_value"
		}
		out = append(out, m)
	}
	out = table.appendTo(out)
	if len(out) == 0 {
		return nil, errors.New("no supported metrics")
	}
	return out, nil
}

func sortedKeys(markers map[markerIndex]Metric) []markerIndex {
	keys := make([]markerIndex, 0, len(markers))
	for k := range markers {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b markerIndex) int {
		if a.device != b.device {
			return a.device - b.device
		}
		return a.marker - b.marker
	})
	return keys
}
