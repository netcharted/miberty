// Package snmp decodes read-only monitoring data.
package snmp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

const entry = "1.3.6.1.4.1.368.4.1.3.1."

type Binding struct {
	OID   string
	Value int32
}

type Sensor struct {
	Type    uint32 `json:"type"`
	ID      uint32 `json:"id"`
	Celsius *int32 `json:"celsius"`
	Status  *int32 `json:"status"`
}

func (s Sensor) State() string {
	if s.Status == nil {
		return "missing"
	}
	switch *s.Status {
	case 1:
		return "ok"
	case 2:
		return "failure"
	case 3:
		return "outOfBoundary"
	default:
		return fmt.Sprintf("unknown(%d)", *s.Status)
	}
}

// Temperatures joins both columns by (tempSensorType, tempSensorId).
func Temperatures(bindings []Binding) ([]Sensor, error) {
	rows := make(map[[2]uint32]Sensor)
	for _, b := range bindings {
		suffix, ok := strings.CutPrefix(strings.TrimPrefix(b.OID, "."), entry)
		if !ok {
			continue
		}
		parts := strings.Split(suffix, ".")
		if parts[0] != "3" && parts[0] != "4" {
			continue
		}
		if len(parts) != 3 {
			return nil, errors.New("invalid temperature index")
		}
		kind, e1 := strconv.ParseUint(parts[1], 10, 32)
		id, e2 := strconv.ParseUint(parts[2], 10, 32)
		if e1 != nil || e2 != nil || kind == 0 || id < 1 || id > 128 {
			return nil, errors.New("invalid temperature index")
		}
		key := [2]uint32{uint32(kind), uint32(id)}
		s := rows[key]
		s.Type, s.ID = key[0], key[1]
		field := &s.Celsius
		if parts[0] == "3" {
			field = &s.Status
		}
		if *field != nil {
			return nil, errors.New("duplicate temperature cell")
		}
		*field = &b.Value
		rows[key] = s
	}
	if len(rows) == 0 {
		return nil, errors.New("no AXIS temperature readings")
	}
	out := make([]Sensor, 0, len(rows))
	for _, row := range rows {
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Type != out[j].Type {
			return out[i].Type < out[j].Type
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// ReadWalk accepts numeric Net-SNMP output from one AXIS temperature walk.
func ReadWalk(r io.Reader) ([]Sensor, error) {
	scan := bufio.NewScanner(r)
	var bindings []Binding
	for line := 1; scan.Scan(); line++ {
		if line > 2048 {
			return nil, errors.New("walk exceeds 2048 lines")
		}
		fields := strings.Fields(scan.Text())
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 4 || fields[1] != "=" || fields[2] != "INTEGER:" {
			return nil, fmt.Errorf("line %d: expected numeric snmpwalk -On -Oe output", line)
		}
		n, err := strconv.ParseInt(fields[3], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer", line)
		}
		bindings = append(bindings, Binding{fields[0], int32(n)})
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	return Temperatures(bindings)
}
