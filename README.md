# MIBerty

**Do one thing. Do it well.**

MIBerty is a self-hosted SNMP monitoring project by Netcharted. The goal is to let you import a vendor MIB, explore a device, select a few readings, and see their history without running a separate database or dashboard service.

**Pre-alpha.** One Go executable polls two fixed SNMP profiles, stores Whisper history and serves the dashboard, REST API and optional Prometheus endpoint.

## Run locally

With Go 1.25 or later and Make, run `make run` for a probe-only server. For the complete service, configure devices below and run `make live`.

Both options use port 8161 on localhost. In another terminal, check the service.

```sh
curl -fsS http://127.0.0.1:8161/healthz
curl -fsS http://127.0.0.1:8161/readyz
curl -fsS http://127.0.0.1:8161/api/v1/version
```

Expect `{"status":"ok"}`, `{"status":"ready"}` and `{"version":"dev"}`. With no archive configured, readiness covers HTTP only. Without storage the root URL returns 404. Stop with Ctrl-C or `docker compose down`. Keep the unauthenticated development service on loopback.

## Local collector (macOS and Linux)

GoSNMP provides native read-only SNMPv1 and v2c GETs. Both GoSNMP and go-whisper are vendored. A normal build needs no external SNMP tools.

Create a private directory named `private/live` with a `devices.json` array. Use your own IPv4 addresses in place of the documentation addresses.

```json
[
  {"id":"lab-camera","host":"192.0.2.1","version":"2c","profile":"axis"},
  {"id":"lab-printer","host":"192.0.2.2","version":"1","profile":"hp"}
]
```

For each ID, create `private/live/<id>/snmp.conf` with mode 600 and exactly one `defCommunity` directive followed by a single unquoted read-only community token. Blank lines and full-line # comments are allowed. Keep this directory outside cloud sync where possible. Use `./bin/miberty -config /absolute/private/directory` after `make build` for a separate config location.

Run `make live-once` for a single pass or `make live` for continuous collection with HTTP until Ctrl-C. The collector issues one GET per device with a two-second timeout and one retry, starting a round every minute without overlap. The fixed AXIS profile reads status and temperature for 1.1 through 1.3. The HP profile reads marker 1.1 and supplies 1.1 through 1.4. These indexes match the fixtures. A failed GET leaves a gap.

## Docker Compose storage

Prepare the private configuration above. The container runs as UID 65532 with a read-only root filesystem. Give that UID access to the mounted directory and ownership of each mode-600 snmp.conf. Set MIBERTY_CONFIG to override the read-only configuration mount. The named history volume at /data survives container replacement and is separate from host archives.

Stop any old live profile with the old Compose file before switching. Keep the same project name to reuse history. Never run two collectors against the same archive.

```sh
docker compose up -d --build
# Stop later with docker compose down.
```

### Docker Hub

One tag covers linux/amd64 and linux/arm64. Set the GitHub Actions variable DOCKERHUB_USERNAME to the Docker ID and secret DOCKERHUB_TOKEN to a write token. After checks pass, manual CI dispatch on main publishes a sha- prefixed tag. Pushing a version tag such as v0.1.0 from main history publishes 0.1.0. Ordinary branch pushes only run checks.

After publication, set MIBERTY_TAG to the published tag and run `docker compose -f compose.hub.yaml up -d`. The default repository is netcharted/miberty. Override DOCKERHUB_NAMESPACE for a different Docker ID.

## Local history

The collector creates a private `MIBerty/whisper` directory under the user configuration directory (on macOS, `~/Library/Application Support/MIBerty/whisper`). Use a local filesystem that supports advisory locks. Stop earlier processes before starting the combined service. Existing Whisper archives are reused.

If collection stops between archive writes, the next save for that device replays the pending readings. Until then, history for that device is unavailable.

Once a day at most, the collector removes unused metadata versions from active series. Existing archives need no migration.

For each full OID the last observation in a minute wins. Retention is one minute for seven days, five minutes for 90 days and one hour for 365 days. Both archives per series use Last and a 50% coverage threshold for rollups. Each pair takes about 1.025 MiB plus a device catalog. See [storage details](docs/architecture.md).

## Live dashboard

Run `make live`. Open [MIBerty](http://127.0.0.1:8161/) on the API server. The Go binary embeds the HTML, CSS, SVG chart code and skin editor. No frontend build, CDN or browser credentials are needed. Restart the API after rebuilding the binary.

- Select a device, then select a metric card or legend item to isolate its history. Click it again to reset. For printers, choose the lifetime counter to switch from toner percentages to impressions.
- Inspect points by hovering or using the arrow keys. The time windows span 15 minutes to 24 hours. UTC gaps remain blank. Readings older than 150 seconds are marked stale. The dashboard refreshes every 30 seconds while visible and labels cached data if the API fails.
- Switch Celsius and Fahrenheit for display. CSV exports all measurements in the selected device window using original units. Use OID for full instance details.
- Choose Enterprise, Homelab or Operator. Skins opens the YAML editor with import, preview and local save. Edit built-ins in [skins](docs/prototypes/skins/README.md) and run `python3 docs/prototypes/sync-skins.py` to update both dashboards.
- Run `node scripts/dashboard-test.cjs` for offline interaction tests.

## Local REST API

The default mode runs both services. For independent operation use `make api` (read-only) or `make collector`. Both use the same executable and default storage path. Override storage with `-db /absolute/path/to/whisper`. Keep the unauthenticated HTTP listener on loopback.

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

Run `make build` and start `./bin/miberty -db auto -prometheus` for the combined service or add `-mode api` for read-only access. The optional endpoint reads local snapshots without polling devices or contacting a remote service.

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
