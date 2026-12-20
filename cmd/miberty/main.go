package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/netcharted/miberty/internal/httpapi"
	"github.com/netcharted/miberty/internal/snmp"
)

var version = "dev"

func main() {
	metrics := flag.Bool("metrics-walk", false, "decode AXIS and Printer-MIB numeric walks as native metrics")
	axis := flag.Bool("axis-walk", false, "decode numeric AXIS temperature walk from stdin as JSON")
	prometheus := flag.Bool("prometheus", false, "serve /metrics from the configured archive")
	db := flag.String("db", "", "read-only Whisper directory (auto for local collector)")
	addr := flag.String("listen", "127.0.0.1:8161", "HTTP listen address")
	showVersion := flag.Bool("version", false, "print build version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if flag.NArg() != 0 || (*axis && *metrics) {
		flag.Usage()
		os.Exit(2)
	}

	if *axis || *metrics {
		var rows any
		var err error
		if *metrics {
			rows, err = snmp.ReadMetrics(os.Stdin)
		} else {
			rows, err = snmp.ReadWalk(os.Stdin)
		}
		if err != nil {
			log.Fatal(err)
		}
		if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
			log.Fatal(err)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if *prometheus && *db == "" {
		log.Fatal("-prometheus requires -db")
	}
	handler := httpapi.New(version)
	if *db != "" {
		if *db == "auto" {
			base, err := os.UserConfigDir()
			if err != nil {
				log.Fatal("cannot locate user configuration directory")
			}
			*db = filepath.Join(base, "MIBerty", "whisper")
		}
		if *prometheus {
			handler = httpapi.WithMetrics(version, *db)
		} else {
			handler = httpapi.WithSamples(version, *db)
		}
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	log.Printf("MIBerty %s starting on %s", version, *addr)
	select {
	case err := <-done:
		log.Fatal(err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Fatal(err)
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}
