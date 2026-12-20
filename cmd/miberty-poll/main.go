// Command miberty-poll runs a local, read-only collector using Net-SNMP and SQLite.
package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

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
		conf, e := os.Stat(filepath.Join(dir, d.ID, "snmp.conf"))
		if e != nil || !conf.Mode().IsRegular() || conf.Size() == 0 || conf.Mode().Perm()&0077 != 0 {
			return nil, errors.New("each device needs a private snmp.conf (mode 600)")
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

func poll(ctx context.Context, dir string, d device) ([]snmp.Metric, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	args := []string{"-v" + d.Version, "-On", "-Oe", "-OU", "-t", "2", "-r", "1", d.Host}
	cmd := exec.CommandContext(ctx, "snmpget", append(args, oids(d.Profile)...)...)
	cmd.Env = []string{"LC_ALL=C", "MIBS=", "SNMPCONFPATH=" + filepath.Join(dir, d.ID)}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		if strings.Contains(stderr.String(), "Operation not permitted") {
			return nil, errors.New("network operation denied")
		}
		if strings.Contains(stderr.String(), "Timeout") {
			return nil, errors.New("SNMP timeout")
		}
		return nil, errors.New("SNMP GET failed")
	}
	metrics, err := snmp.ReadMetrics(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("invalid SNMP response")
	}
	return metrics, nil
}

func save(ctx context.Context, path, id string, metrics []snmp.Metric) error {
	if !validID.MatchString(id) || len(metrics) == 0 {
		return errors.New("invalid snapshot")
	}
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sqlite3", "-batch", "-bail", "-init", "/dev/null", path)
	cmd.Stdin = strings.NewReader(fmt.Sprintf(`PRAGMA busy_timeout=3000;
PRAGMA journal_mode=WAL;
BEGIN IMMEDIATE;
CREATE TABLE IF NOT EXISTS samples (
 device TEXT NOT NULL, ts TEXT NOT NULL, oid TEXT NOT NULL,
 value INTEGER, unit TEXT NOT NULL, quality TEXT NOT NULL, metric TEXT NOT NULL,
 PRIMARY KEY(device,oid,ts)
);
INSERT INTO samples(device,ts,oid,value,unit,quality,metric)
 SELECT '%s','%s',json_extract(value,'$.oid'),json_extract(value,'$.value'),
 json_extract(value,'$.unit'),json_extract(value,'$.quality'),value
 FROM json_each(CAST(X'%s' AS TEXT));
COMMIT;
`, id, time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z"), hex.EncodeToString(data)))
	if cmd.Run() != nil {
		return errors.New("SQLite write failed")
	}
	return nil
}

func run(ctx context.Context) error {
	once := flag.Bool("once", false, "collect one snapshot and exit")
	dir := flag.String("config", "private/live", "device configuration directory")
	db := flag.String("db", "", "local SQLite path")
	flag.Parse()
	root, err := filepath.Abs(*dir)
	if err != nil || strings.Contains(root, ":") {
		return errors.New("invalid config directory")
	}
	list, err := devices(root)
	if err != nil {
		return err
	}
	for _, name := range []string{"sqlite3", "snmpget"} {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("missing %s", name)
		}
	}
	if *db == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		*db = filepath.Join(base, "MIBerty", "samples.sqlite")
	}
	if err := os.MkdirAll(filepath.Dir(*db), 0700); err != nil {
		return err
	}
	for {
		failed := false
		for _, d := range list {
			if ctx.Err() != nil {
				return nil
			}
			metrics, err := poll(ctx, root, d)
			if err == nil {
				err = save(ctx, *db, d.ID, metrics)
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
		if *once {
			if failed {
				return errors.New("incomplete collection")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Minute):
		}
	}
}
func main() {
	syscall.Umask(0077)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
