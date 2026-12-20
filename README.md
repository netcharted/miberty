# MIBerty

**Do one thing. Do it well.**

MIBerty is a self-hosted SNMP monitoring project by Netcharted. The goal is to let you import a vendor MIB, explore a device, select a few readings, and see their history without running a separate database or dashboard service.

**Pre-alpha.** The current build decodes AXIS and Printer-MIB walks and serves three HTTP endpoints. SNMP polling, persistence, configuration loading and the web UI are planned. There is no published container image yet.

## Run locally

With Go 1.25 or later and Make, run `make run`. Alternatively, build from source with Docker Compose.

```sh
docker compose up -d --build
```

Both options use port 8161 on localhost. In another terminal, check the service.

```sh
curl -fsS http://127.0.0.1:8161/healthz
curl -fsS http://127.0.0.1:8161/readyz
curl -fsS http://127.0.0.1:8161/api/v1/version
```

Expect `{"status":"ok"}`, `{"status":"ready"}` and `{"version":"dev"}`. Readiness currently covers HTTP only. The root URL returns 404. Stop with Ctrl-C or `docker compose down`. Keep the unauthenticated development service on loopback.

## Try the AXIS decoder

Run `make demo` to build the executable and decode the supplied walk. Expect three JSON readings at 35, 20 and 43 °C with status 1. No network or credentials are required. See [AXIS instructions](docs/axis.md) for live Net-SNMP input and optional MIB installation.

## Try a printer

Run `make demo-printer` to decode two simulated lifetime counters. See [Native metrics](docs/metrics.md) for a read-only Net-SNMP example. The [offline dashboard prototype](docs/prototypes/dashboard.html) opens on a recorded CP1518ni snapshot. Select Office printer for separate simulated impression and sheet counters. Run `make demo-hp` to replay the five captured HP readings.

## First milestone

An AXIS camera reports three temperatures and three status codes. The first milestone is to collect all six readings, preserve their table indexes and plot the temperatures together. The [sample walk](testdata/axis-temperature.snmpwalk) lets contributors work offline.

## Project guide

- [Roadmap](ROADMAP.md) and [next tasks](TODO.md)
- [Design](docs/architecture.md) and [proposed YAML](examples/miberty.example.yaml)
- [Contributing](CONTRIBUTING.md), [agent instructions](AGENTS.md) and [security](SECURITY.md)
- [Changelog](CHANGELOG.md) and [Apache 2.0 license](LICENSE)
