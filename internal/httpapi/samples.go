package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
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

// Limit simultaneous CLI processes and avoid loading user SQLite startup scripts.
func (s *store) read(w http.ResponseWriter, r *http.Request, sql string) json.RawMessage {
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		fail(w, 503, "database busy")
		return nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sqlite3", "-batch", "-bail", "-readonly", "-init", "/dev/null", s.path, sql)
	out, err := cmd.Output()
	if err != nil || !json.Valid(out) {
		fail(w, 503, "samples unavailable")
		return nil
	}
	return out
}

func (s *store) ready(w http.ResponseWriter, r *http.Request) {
	if s.read(w, r, "SELECT EXISTS(SELECT device,ts,oid,metric FROM samples LIMIT 1);") != nil {
		reply(w, 200, map[string]string{"status": "ready"})
	}
}

func (s *store) devices(w http.ResponseWriter, r *http.Request) {
	data := s.read(w, r, `SELECT json_group_array(json_object('id',device,'last_seen',last_seen,'series',n))
 FROM (SELECT device,max(ts) AS last_seen,count(distinct oid) AS n FROM samples GROUP BY device ORDER BY device);`)
	if data != nil {
		reply(w, 200, map[string]json.RawMessage{"devices": data})
	}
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
	history := strings.HasSuffix(r.URL.Path, "/history")
	p, ok := parseWindow(r.URL.RawQuery, history)
	if !ok || !deviceID.MatchString(id) {
		fail(w, 400, "invalid device or query")
		return
	}
	// Only allowlisted IDs, numeric OIDs, normalized UTC times and integers enter SQL.
	where := "device='" + id + "'"
	if p.OID != "" {
		where += " AND oid='" + p.OID + "'"
	}
	var rows string
	if history {
		rows = fmt.Sprintf("SELECT ts,metric FROM samples WHERE %s AND ts>='%s' AND ts<'%s' ORDER BY ts DESC,oid LIMIT %d", where, p.From, p.To, p.Limit+1)
	} else {
		rows = fmt.Sprintf(`SELECT s.ts,s.metric FROM samples s JOIN
 (SELECT device,oid,max(ts) AS ts FROM samples WHERE %s GROUP BY device,oid)
 USING(device,oid,ts) ORDER BY s.oid LIMIT %d`, where, p.Limit+1)
	}
	data := s.read(w, r, fmt.Sprintf(`SELECT CASE WHEN EXISTS(SELECT 1 FROM samples WHERE device='%s')
 THEN (SELECT json_group_array(json_object('ts',ts,'metric',json(metric))) FROM (%s))
 ELSE 'null' END;`, id, rows))
	if data == nil {
		return
	}
	var samples []json.RawMessage
	if err := json.Unmarshal(data, &samples); err != nil {
		fail(w, 503, "invalid samples")
		return
	}
	if samples == nil {
		fail(w, 404, "device not found")
		return
	}
	truncated := len(samples) > p.Limit
	if truncated {
		samples = samples[:p.Limit]
	}
	if history {
		slices.Reverse(samples)
	}
	reply(w, 200, struct {
		Device string `json:"device"`
		window
		Truncated bool              `json:"truncated"`
		Samples   []json.RawMessage `json:"samples"`
	}{id, p, truncated, samples})
}
