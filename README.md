# MIBerty

**Do one thing. Do it well.**

MIBerty is a self-hosted SNMP monitoring project by Netcharted. The goal is to let you import a vendor MIB, explore a device, select a few readings, and see their history without running a separate database or dashboard service.

**Pre-alpha.** The current build decodes AXIS and Printer-MIB walks and serves a read-only metrics API. A separate local collector supports two fixed profiles and SQLite. Use `make api` to read the collector database. There is no published container image yet.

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

## Local collector (macOS and Linux)

Install Net-SNMP (snmpget) and sqlite3 with JSON support. The development collector uses these local tools to keep the Go service dependency-free. It runs separately from the HTTP server, container and offline dashboard.

Create a private directory named `private/live` with a `devices.json` array. Use your own IPv4 addresses in place of the documentation addresses.

```json
[
  {"id":"lab-camera","host":"192.0.2.1","version":"2c","profile":"axis"},
  {"id":"lab-printer","host":"192.0.2.2","version":"1","profile":"hp"}
]
```

For each ID, create `private/live/<id>/snmp.conf` with mode 600 and a Net-SNMP defCommunity directive containing the read-only community. Keep this directory outside cloud sync where possible. Use `./bin/miberty-poll -config /absolute/private/directory` after `make poll-build` for a separate config location.

Run `make live-once` for a single pass or `make live` for continuous collection until Ctrl-C. The collector issues one GET per device with a two-second timeout and one retry, then waits 60 seconds after the round. The fixed AXIS profile reads status and temperature for 1.1 through 1.3. The HP profile reads marker 1.1 and supplies 1.1 through 1.4. These indexes match the fixtures. A failed GET leaves a gap.

Successful snapshots append to the SQLite WAL database in the user configuration directory under `MIBerty/samples.sqlite` (on macOS, `~/Library/Application Support/MIBerty/samples.sqlite`). Override with `-db`. The samples table stores UTC timestamps, device IDs, OIDs, values, units, quality and full metric JSON. There is no automatic retention yet.

## Local REST API

Keep the collector running and start `make api` in another terminal. This runs the HTTP server on loopback with `-db auto`. For a custom database use `./bin/miberty -db /absolute/path/to/samples.sqlite`. The API uses the local sqlite3 CLI in read-only mode. Keep it on loopback because it has no authentication. The offline HTML prototype still uses embedded data.

```sh
curl -fsS http://127.0.0.1:8161/api/v1/devices
curl -fsS http://127.0.0.1:8161/api/v1/devices/lab-camera/latest
curl -fsS 'http://127.0.0.1:8161/api/v1/devices/lab-camera/history?limit=60&oid=.1.3.6.1.4.1.368.4.1.3.1.4.1.1'
```

- `GET /api/v1/devices` lists recorded IDs, UTC last_seen and distinct series counts.
- `GET /api/v1/devices/{id}/latest` returns the last sample for each full OID. Check each sample's own ts for freshness.
- `GET /api/v1/devices/{id}/history` defaults to the last hour. Pass RFC 3339 from (inclusive) and to (exclusive), up to seven days apart. The newest limit rows (1–10000, default 10000) across series are returned oldest first. Narrow the window if truncated is true.
- Both sample routes accept an optional numeric oid with its leading dot. Each samples entry contains ts and the original metric object. Missing polls leave gaps. An empty result for a known device is an empty array.
- Invalid filters return 400, unknown devices 404 and unavailable storage 503. With a database configured, /readyz checks the samples table. /healthz stays independent. Without -db the server only exposes its original service endpoints.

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
