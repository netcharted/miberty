package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/netcharted/miberty/internal/collector"
	"github.com/netcharted/miberty/internal/httpapi"
	"github.com/netcharted/miberty/internal/snmp"
)

var version = "dev"

func main() {
	syscall.Umask(0077)
	mode := flag.String("mode", "all", "all, api or collector")
	config := flag.String("config", "private/live", "device configuration directory")
	once := flag.Bool("once", false, "collect once without HTTP")
	metrics := flag.Bool("metrics-walk", false, "decode AXIS and Printer-MIB numeric walks as native metrics")
	axis := flag.Bool("axis-walk", false, "decode numeric AXIS temperature walk from stdin as JSON")
	prometheus := flag.Bool("prometheus", false, "serve /metrics from the configured archive")
	db := flag.String("db", "auto", "Whisper directory (auto for local collector)")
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
	if *mode != "all" && *mode != "api" && *mode != "collector" {
		log.Fatal("invalid mode")
	}
	if *once && *mode == "api" || *prometheus && (*mode == "collector" || *once) {
		log.Fatal("incompatible mode and options")
	}
	if *mode != "api" && *db == "" {
		log.Fatal("collection requires -db")
	}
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
	var c *collector.Collector
	if *mode != "api" {
		var err error
		c, err = collector.New(*config, *db)
		if err != nil {
			log.Fatal(err)
		}
		if *once || *mode == "collector" {
			if err = c.Run(ctx, *once); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
	if err := serve(ctx, srv, c); err != nil {
		log.Fatal(err)
	}
}

func serve(parent context.Context, srv *http.Server, c *collector.Collector) error {
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	done := make(chan error, 2)
	workers := 1
	go func() {
		err := srv.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
		cancel()
	}()
	if c != nil {
		workers++
		go func() { done <- c.Run(ctx, false); cancel() }()
	}
	log.Printf("MIBerty %s listening on %s", version, listener.Addr())
	<-ctx.Done()
	shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	err = srv.Shutdown(shutdown)
	for range workers {
		err = errors.Join(err, <-done)
	}
	return err
}
