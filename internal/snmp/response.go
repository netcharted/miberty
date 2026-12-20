package snmp

import (
	"errors"
	"strconv"

	"github.com/gosnmp/gosnmp"
)

// DecodeResponse shares the table decoders with the offline walk importer.
// A GET must return the requested instances in order, without substitutions.
func DecodeResponse(p *gosnmp.SnmpPacket, names []string) ([]Metric, error) {
	invalid := errors.New("invalid SNMP response")
	if p == nil || p.PDUType != gosnmp.GetResponse || p.Error != gosnmp.NoError || len(p.Variables) != len(names) {
		return nil, invalid
	}
	return decodeMetrics(func(accept func(string, string, string) error) error {
		for i, b := range p.Variables {
			if b.Name != names[i] {
				return invalid
			}
			var wire, raw string
			switch b.Type {
			case gosnmp.Integer:
				n, ok := b.Value.(int)
				if !ok {
					return invalid
				}
				wire, raw = "INTEGER:", strconv.Itoa(n)
			case gosnmp.Counter32:
				n, ok := b.Value.(uint)
				if !ok {
					return invalid
				}
				wire, raw = "Counter32:", strconv.FormatUint(uint64(n), 10)
			case gosnmp.OctetString:
				v, ok := b.Value.([]byte)
				if !ok || len(v) > 1024 {
					return invalid
				}
				wire, raw = "STRING:", strconv.Quote(string(v))
			default:
				return invalid
			}
			if err := accept(b.Name, wire, raw); err != nil {
				return err
			}
		}
		return nil
	})
}
