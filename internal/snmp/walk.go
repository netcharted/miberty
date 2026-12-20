package snmp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func integerBinding(oid, wire, raw string) (Binding, error) {
	n, err := strconv.ParseInt(raw, 10, 32)
	if wire != "INTEGER:" || err != nil {
		return Binding{}, errors.New("invalid INTEGER")
	}
	return Binding{oid, int32(n)}, nil
}

func walkLines(r io.Reader, accept func(string, string, string) error) error {
	scan := bufio.NewScanner(r)
	for line := 1; scan.Scan(); line++ {
		if line > 2048 {
			return errors.New("walk exceeds 2048 lines")
		}
		text := strings.TrimSpace(scan.Text())
		if oid, rest, ok := strings.Cut(text, " = STRING: "); ok {
			if err := accept(oid, "STRING:", rest); err != nil {
				return fmt.Errorf("line %d: %w", line, err)
			}
			continue
		}
		fields := strings.Fields(text)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 4 || fields[1] != "=" {
			return fmt.Errorf("line %d: expected numeric snmpwalk -On -Oe output", line)
		}
		if err := accept(fields[0], fields[2], fields[3]); err != nil {
			return fmt.Errorf("line %d: %w", line, err)
		}
	}
	return scan.Err()
}
