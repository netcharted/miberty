package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/netcharted/miberty/internal/history"
)

type store struct {
	path  string
	slots chan struct{}
}

var deviceID = regexp.MustCompile("^[a-z][a-z0-9_-]{0,47}$")
var numericOID = regexp.MustCompile(`^\.[0-9]+(\.[0-9]+)+$`)

const stamp = "2006-01-02T15:04:05.000000000Z"

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func (s *store) ready(w http.ResponseWriter, r *http.Request) {
	if _, err := history.Store(s.path).Devices(); err != nil {
		fail(w, 503, "samples unavailable")
		return
	}
	reply(w, 200, map[string]string{"status": "ready"})
}

func (s *store) devices(w http.ResponseWriter, r *http.Request) {
	data, err := history.Store(s.path).Devices()
	if err != nil {
		fail(w, 503, "samples unavailable")
		return
	}
	reply(w, 200, map[string]any{"devices": data})
}

type window struct {
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Limit int    `json:"limit"`
	OID   string `json:"oid,omitempty"`
}

func parseWindow(raw string, history bool) (window, bool) {
	q, err := url.ParseQuery(raw)
	var p window
	if err != nil {
		return p, false
	}
	for k, v := range q {
		if len(v) != 1 || v[0] == "" || !(k == "oid" || history && (k == "from" || k == "to" || k == "limit")) {
			return p, false
		}
	}
	p.OID = q.Get("oid")
	if p.OID != "" && (len(p.OID) > 512 || !numericOID.MatchString(p.OID)) {
		return p, false
	}
	p.Limit = 10000
	if !history {
		return p, true
	}
	if q.Has("limit") {
		p.Limit, err = strconv.Atoi(q.Get("limit"))
		if err != nil || p.Limit < 1 || p.Limit > 10000 {
			return p, false
		}
	}
	to := time.Now().UTC()
	if q.Has("to") {
		to, err = time.Parse(time.RFC3339Nano, q.Get("to"))
		if err != nil {
			return p, false
		}
	}
	from := to.Add(-time.Hour)
	if q.Has("from") {
		from, err = time.Parse(time.RFC3339Nano, q.Get("from"))
		if err != nil {
			return p, false
		}
	}
	if !from.Before(to) || to.Sub(from) > 7*24*time.Hour || from.UTC().Year() < 1 || to.UTC().Year() > 9999 {
		return p, false
	}
	p.From = from.UTC().Format(stamp)
	p.To = to.UTC().Format(stamp)
	return p, true
}

func (s *store) samples(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	historical := strings.HasSuffix(r.URL.Path, "/history")
	p, ok := parseWindow(r.URL.RawQuery, historical)
	if !ok || !deviceID.MatchString(id) {
		fail(w, 400, "invalid device or query")
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		fail(w, 503, "store busy")
		return
	}
	var from, to time.Time
	if historical {
		from, _ = time.Parse(stamp, p.From)
		to, _ = time.Parse(stamp, p.To)
	}
	samples, err := history.Store(s.path).Read(id, p.OID, from, to)
	if errors.Is(err, history.ErrUnknown) {
		fail(w, 404, "device not found")
		return
	}
	if err != nil {
		fail(w, 503, "samples unavailable")
		return
	}
	truncated := len(samples) > p.Limit
	if truncated {
		samples = samples[len(samples)-p.Limit:]
	}
	reply(w, 200, struct {
		Device string `json:"device"`
		window
		Truncated bool             `json:"truncated"`
		Samples   []history.Sample `json:"samples"`
	}{id, p, truncated, samples})
}
