// Package collector polls configured SNMP devices and records observations.
package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
	"github.com/netcharted/miberty/internal/history"
	"github.com/netcharted/miberty/internal/snmp"
)

type device struct{ ID, Host, Version, Profile string }

var validID = regexp.MustCompile("^[a-z][a-z0-9_-]{0,47}$")

func devices(dir string) ([]device, error) {
	data, err := os.ReadFile(filepath.Join(dir, "devices.json"))
	if err != nil {
		return nil, errors.New("cannot read devices.json")
	}
	var list []device
	if json.Unmarshal(data, &list) != nil || len(list) == 0 {
		return nil, errors.New("invalid devices.json")
	}
	seen := map[string]bool{}
	for _, d := range list {
		addr, e := netip.ParseAddr(d.Host)
		if e != nil || !addr.Is4() || !addr.IsGlobalUnicast() && !addr.IsLoopback() || !validID.MatchString(d.ID) || seen[d.ID] || (d.Version != "1" && d.Version != "2c") || (d.Profile != "axis" && d.Profile != "hp") {
			return nil, errors.New("invalid device or duplicate ID")
		}
		seen[d.ID] = true
		if _, err := community(dir, d.ID); err != nil {
			return nil, err
		}

	}
	return list, nil
}

func oids(profile string) []string {
	var out []string
	add := func(base string, first, last, count int) {
		for col := first; col <= last; col++ {
			for i := 1; i <= count; i++ {
				out = append(out, fmt.Sprintf("%s.%d.1.%d", base, col, i))
			}
		}
	}
	if profile == "axis" {
		add(".1.3.6.1.4.1.368.4.1.3.1", 3, 4, 3)
	} else {
		add(".1.3.6.1.2.1.43.10.2.1", 3, 4, 1)
		add(".1.3.6.1.2.1.43.11.1.1", 6, 9, 4)
	}
	return out
}

// Only the per-device defCommunity directive is supported. Never log file contents.
func community(dir, id string) (string, error) {
	invalid := errors.New("expected a private snmp.conf with one defCommunity directive")
	path := filepath.Join(dir, id, "snmp.conf")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16384 || info.Mode().Perm()&0077 != 0 {
		return "", invalid
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", invalid
	}
	secret := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || !strings.EqualFold(fields[0], "defCommunity") || secret != "" {
			return "", invalid
		}
		secret = fields[1]
	}
	if secret == "" {
		return "", invalid
	}
	return secret, nil
}

type Collector struct {
	dir   string
	list  []device
	store history.Store
	poll  func(context.Context, string, device) ([]snmp.Metric, error)
}

func New(dir, db string) (*Collector, error) {
	list, err := devices(dir)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(db, 0700); err != nil {
		return nil, errors.New("cannot create Whisper directory")
	}
	return &Collector{dir: dir, list: list, store: history.Store(db), poll: poll}, nil
}

func poll(ctx context.Context, dir string, d device) ([]snmp.Metric, error) {
	secret, err := community(dir, d.ID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	client := &gosnmp.GoSNMP{Target: d.Host, Port: 161, Transport: "udp4", Community: secret, Version: gosnmp.Version2c, Context: ctx, Timeout: 2 * time.Second, Retries: 1}
	if d.Version == "1" {
		client.Version = gosnmp.Version1
	}
	if err := client.Connect(); err != nil {
		return nil, errors.New("cannot connect to SNMP device")
	}
	defer client.Close()
	conn := client.Conn
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	names := oids(d.Profile)
	packet, err := client.Get(names)
	if err != nil {
		return nil, errors.New("SNMP GET failed or timed out")
	}
	if packet == nil || packet.Version != client.Version || packet.Community != secret {
		return nil, errors.New("unexpected SNMP response")
	}
	return snmp.DecodeResponse(packet, names)
}

func (c *Collector) Run(ctx context.Context, once bool) error {
	for {
		next := time.Now().Add(time.Minute)
		failed := false
		for _, d := range c.list {
			if ctx.Err() != nil {
				return nil
			}
			metrics, err := c.poll(ctx, c.dir, d)
			if err == nil {
				err = c.store.Save(d.ID, time.Now(), metrics)
			}
			if ctx.Err() != nil {
				return nil
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, d.ID, err)
				failed = true
				continue
			}
			for _, m := range metrics {
				v := "unknown"
				if m.Value != nil {
					v = fmt.Sprintf("%d %s", *m.Value, m.Unit)
				}
				if m.Percent != nil {
					v = fmt.Sprintf("%.0f%%", *m.Percent)
				}
				fmt.Println(d.ID, m.Name, m.Index, v, m.Quality)
			}
		}
		if once {
			if failed {
				return errors.New("incomplete collection")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Until(next)):
		}
	}
}
