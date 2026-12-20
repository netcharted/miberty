# MIBerty

**Do one thing. Do it well.**

MIBerty is a self-hosted SNMP monitoring project by Netcharted. The goal is to let you import a vendor MIB, explore a device, select a few readings, and see their history without running a separate database or dashboard service.

**Pre-alpha.** The current build decodes AXIS and Printer-MIB walks and serves a read-only metrics API. A separate collector supports two fixed profiles and embedded go-whisper. Use `make api` to read the collector archives. There is no published container image yet.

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

Expect `{"status":"ok"}`, `{"status":"ready"}` and `{"version":"dev"}`. With no archive configured, readiness covers HTTP only. Without storage the root URL returns 404. Stop with Ctrl-C or `docker compose down`. Keep the unauthenticated development service on loopback.

## Local collector (macOS and Linux)

Install Net-SNMP (snmpget). The collector uses vendored go-whisper for storage and runs separately from the HTTP server.

Create a private directory named `private/live` with a `devices.json` array. Use your own IPv4 addresses in place of the documentation addresses.

```json
[
  {"id":"lab-camera","host":"192.0.2.1","version":"2c","profile":"axis"},
  {"id":"lab-printer","host":"192.0.2.2","version":"1","profile":"hp"}
]
```

For each ID, create `private/live/<id>/snmp.conf` with mode 600 and a Net-SNMP defCommunity directive containing the read-only community. Keep this directory outside cloud sync where possible. Use `./bin/miberty-poll -config /absolute/private/directory` after `make poll-build` for a separate config location.

Run `make live-once` for a single pass or `make live` for continuous collection until Ctrl-C. The collector issues one GET per device with a two-second timeout and one retry, then waits 60 seconds after the round. The fixed AXIS profile reads status and temperature for 1.1 through 1.3. The HP profile reads marker 1.1 and supplies 1.1 through 1.4. These indexes match the fixtures. A failed GET leaves a gap.

## Docker Compose storage

Compose starts the API and dashboard with read-only access to the named `history` volume. The dashboard is empty until the collector writes samples. Readiness checks the archive directory and device catalogs.

To collect from configured devices, prepare the private directory above and run `docker compose --profile live up -d --build`. Set `MIBERTY_CONFIG` to use a different directory. The collector mounts it read-only at `/config`. On Linux, give UID 65532 access to the directory and ownership of each mode-600 `snmp.conf`. Only the collector can write to the volume.

Stop both services with `docker compose --profile live down`. The volume survives container replacement. Adding `--volumes` deletes the history. Host and Compose archives are separate.

## Local history

The collector creates a private `MIBerty/whisper` directory under the user configuration directory (on macOS, `~/Library/Application Support/MIBerty/whisper`). Use a local filesystem that supports advisory locks. Stop any earlier collector and API before rebuilding both. The new store starts empty. Previous database files remain untouched and are not imported.

If collection stops between archive writes, the next save for that device replays the pending readings. Until then, history for that device is unavailable.

Once a day at most, the collector removes unused metadata versions from active series. Existing archives need no migration.

For each full OID the last observation in a minute wins. Retention is one minute for seven days, five minutes for 90 days and one hour for 365 days. Both archives per series use Last and a 50% coverage threshold for rollups. Each pair takes about 1.025 MiB plus a device catalog. See [storage details](docs/architecture.md).

## Live dashboard

Run `make live` and `make api` in separate terminals. Open [MIBerty](http://127.0.0.1:8161/) on the API server. The Go binary embeds the HTML, CSS, SVG chart code and skin editor. No frontend build, CDN or browser credentials are needed. Restart the API after rebuilding the binary.

- Select a device, then select a metric card or legend item to isolate its history. Click it again to reset. For printers, choose the lifetime counter to switch from toner percentages to impressions.
- Inspect points by hovering or using the arrow keys. The time windows span 15 minutes to 24 hours. UTC gaps remain blank. Readings older than 150 seconds are marked stale. The dashboard refreshes every 30 seconds while visible and labels cached data if the API fails.
- Switch Celsius and Fahrenheit for display. CSV exports all measurements in the selected device window using original units. Use OID for full instance details.
- Choose Enterprise, Homelab or Operator. Skins opens the YAML editor with import, preview and local save. Edit built-ins in [skins](docs/prototypes/skins/README.md) and run `python3 docs/prototypes/sync-skins.py` to update both dashboards.
- Run `node scripts/dashboard-test.cjs` for offline interaction tests.

## Local REST API

Keep the collector running and start `make api` in another terminal. This runs the HTTP server on loopback with `-db auto`. For a custom directory pass the same `-db /absolute/path/to/whisper` to both binaries. The API opens the archives read-only. Keep it on loopback because it has no authentication. Open [the dashboard](http://127.0.0.1:8161/) on this server. The standalone design prototype remains separate.

```sh
curl -fsS http://127.0.0.1:8161/api/v1/devices
curl -fsS http://127.0.0.1:8161/api/v1/devices/lab-camera/latest
curl -fsS 'http://127.0.0.1:8161/api/v1/devices/lab-camera/history?limit=60&oid=.1.3.6.1.4.1.368.4.1.3.1.4.1.1'
```

- `GET /api/v1/devices` lists recorded IDs, UTC last_seen and distinct series counts.
- `GET /api/v1/devices/{id}/latest` returns the last sample for each full OID. Check each sample's own ts for freshness.
- `GET /api/v1/devices/{id}/history` defaults to the last hour. Pass RFC 3339 from (inclusive) and to (exclusive), up to seven days apart. The newest limit rows (1–10000, default 10000) across series are returned oldest first. Narrow the window if truncated is true.
- Both sample routes accept an optional numeric oid with its leading dot. Each entry includes ts and metric. History uses UTC bucket starts. Latest retains exact observation timestamps. A query spanning tiers uses the coarsest required resolution. Missing polls leave gaps. An empty result for a known device is an empty array.
- Invalid filters return 400, unknown devices 404 and unavailable storage 503. With storage configured, `/readyz` checks directory and catalog access. `GET /healthz` returns HTTP 200 and `{"status":"ok"}` even if storage is unavailable. Without -db the server only exposes its original service endpoints.

## Prometheus

Run `make build` and start `./bin/miberty -db auto -prometheus` instead of `make api`. The optional endpoint reads local snapshots without polling devices or contacting a remote service.

```yaml
scrape_configs:
  - job_name: miberty
    static_configs:
      - targets: ["127.0.0.1:8161"]
```

`GET /metrics` exports `miberty_temperature_celsius`, `miberty_toner_ratio` (0–1) and `miberty_impressions_total` by device ID and full numeric index. Use synthetic device IDs. Missing or invalid readings have no measurement line. Check `miberty_sample_ok` for quality and `time() - miberty_sample_timestamp_seconds` for age in seconds. Both include a metric label. If collection stops, the last snapshot remains available. Unavailable storage returns HTTP 503.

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
