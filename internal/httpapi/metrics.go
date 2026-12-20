package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/netcharted/miberty/internal/history"
)

var instanceIndex = regexp.MustCompile(`^[0-9]{1,10}(\.[0-9]{1,10}){0,15}$`)

type family struct {
	name, kind, help string
	lines            strings.Builder
}

func (f *family) add(labels string, value any) {
	fmt.Fprintf(&f.lines, "%s{%s} %v\n", f.name, labels, value)
}

func (s *store) metrics(w http.ResponseWriter, r *http.Request) {
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		fail(w, 503, "store busy")
		return
	}
	db := history.Store(s.path)
	devices, err := db.Devices()
	if err != nil {
		fail(w, 503, "samples unavailable")
		return
	}
	temperature := family{name: "miberty_temperature_celsius", kind: "gauge", help: "Sensor temperature in degrees Celsius."}
	toner := family{name: "miberty_toner_ratio", kind: "gauge", help: "Fraction of toner remaining."}
	impressions := family{name: "miberty_impressions_total", kind: "counter", help: "Lifetime printer impressions."}
	observed := family{name: "miberty_sample_timestamp_seconds", kind: "gauge", help: "Unix time of the last observation."}
	quality := family{name: "miberty_sample_ok", kind: "gauge", help: "One if the last observation has good quality, zero otherwise."}
	for _, d := range devices {
		rows, err := db.Read(d.ID, "", time.Time{}, time.Time{})
		if err != nil {
			fail(w, 503, "samples unavailable")
			return
		}
		for _, row := range rows {
			m := row.Metric
			if !instanceIndex.MatchString(m.Index) {
				continue
			}
			labels := fmt.Sprintf(`device="%s",index="%s"`, d.ID, m.Index)
			var metric string
			ok := m.Quality == "ok" && m.Value != nil
			switch {
			case m.Name == "tempSensorValue" && m.Unit == "celsius":
				metric = "temperature"
				if ok {
					temperature.add(labels, *m.Value)
				}
			case m.Name == "prtMarkerSuppliesLevel":
				metric = "toner"
				ok = ok && m.Percent != nil && *m.Percent >= 0 && *m.Percent <= 100
				if ok {
					toner.add(labels, *m.Percent/100)
				}
			case m.Name == "prtMarkerLifeCount" && m.Unit == "impressions":
				metric = "impressions"
				if ok {
					impressions.add(labels, *m.Value)
				}
			default:
				continue
			}
			labels += `,metric="` + metric + `"`
			observed.add(labels, row.TS.Unix())
			if ok {
				quality.add(labels, 1)
			} else {
				quality.add(labels, 0)
			}
		}
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	for _, f := range []*family{&temperature, &toner, &impressions, &observed, &quality} {
		fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n%s", f.name, f.help, f.name, f.kind, f.lines.String())
	}
}
