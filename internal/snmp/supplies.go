package snmp

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const supplies = "1.3.6.1.2.1.43.11.1.1."

// PrtMarkerSuppliesSupplyUnitTC uses a different enumeration from marker counts.
var supplyUnits = map[int32]string{
	1: "other", 2: "unknown", 3: "tenThousandthsOfInches", 4: "micrometers", 7: "impressions",
	8: "sheets", 11: "hours", 12: "thousandthsOfOunces", 13: "tenthsOfGrams",
	14: "hundredthsOfFluidOunces", 15: "tenthsOfMilliliters", 16: "feet", 17: "meters", 18: "items", 19: "percent",
}

type supplyTable map[markerIndex]Metric

func (table supplyTable) add(oid, wire, raw string) error {
	col, idx, _ := strings.Cut(strings.TrimPrefix(oid, supplies), ".")
	if col != "6" && col != "7" && col != "8" && col != "9" {
		return nil
	}
	key, err := parseIndex(idx)
	if err != nil {
		return err
	}
	m := table[key]
	if col == "6" {
		desc, err := strconv.Unquote(raw)
		if wire != "STRING:" || !strings.HasPrefix(raw, "\"") || err != nil || desc == "" || len(desc) > 1024 || m.Description != "" {
			return errors.New("expected one quoted supply description")
		}
		m.Description = desc
	} else {
		b, err := integerBinding(oid, wire, raw)
		if err != nil {
			return err
		}
		n := int64(b.Value)
		switch col {
		case "7":
			if m.UnitCode != nil {
				return errors.New("duplicate supply unit")
			}
			m.UnitCode = &b.Value
			m.Unit = supplyUnits[b.Value]
		case "8":
			if m.Capacity != nil || n < -2 {
				return errors.New("invalid or duplicate supply capacity")
			}
			m.Capacity = &n
		case "9":
			if m.Value != nil || n < -3 {
				return errors.New("invalid or duplicate supply level")
			}
			m.Value = &n
		}
	}
	table[key] = m
	return nil
}

// Negative Printer-MIB sentinels are retained as raw values, never percentages.
func (m *Metric) supplyQuality() string {
	if m.Value == nil {
		return "missing_value"
	}
	n := *m.Value
	switch n {
	case -1:
		return "other"
	case -2:
		return "unknown"
	case -3:
		return "some_remaining"
	}
	if m.UnitCode == nil {
		return "missing_unit"
	}
	if m.Unit == "unknown" || m.Unit == "other" {
		return "unknown_unit"
	}
	max := int64(100)
	if m.Unit != "percent" {
		if m.Capacity == nil {
			return "missing_capacity"
		}
		max = *m.Capacity
		if max < 0 {
			return "unknown_capacity"
		}
		if max == 0 {
			return "invalid_capacity"
		}
	}
	if n > max {
		return "out_of_range"
	}
	pct := 100 * float64(n) / float64(max)
	m.Percent = &pct
	return "ok"
}

func (table supplyTable) appendTo(out []Metric) []Metric {
	for _, key := range sortedKeys(table) {
		m := table[key]
		m.Index = fmt.Sprintf("%d.%d", key.device, key.marker)
		m.OID = "." + supplies + "9." + m.Index
		m.Name = "prtMarkerSuppliesLevel"
		m.Kind = "gauge"
		if m.Unit == "" {
			m.Unit = "unknown"
		}
		m.Quality = m.supplyQuality()
		out = append(out, m)
	}
	return out
}
