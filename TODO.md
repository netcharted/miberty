# Engineering backlog

- [x] Run polling, dashboard and API in one executable with native SNMP GETs.
- [ ] Verify the multi-platform release on a Docker host and both physical device profiles.

## Implemented — decode the AXIS table offline

- [x] Add a table decoder in `internal/snmp` that consumes typed OID/value pairs. Test the numeric CLI importer with the [walk fixture](testdata/axis-temperature.snmpwalk).
- [x] Join columns 3 and 4 by their complete index. Verify 1.1 = 35 °C, 1.2 = 20 °C and 1.3 = 43 °C. Each status is 1 (OK).
- [x] Test shuffled rows, a missing status, an unknown enum, a negative temperature and an unrelated subtree. Never turn a missing value into zero.
- [x] Demonstrate that 1.1 and 2.1 remain distinct. Keep physical component names unknown.

## Native measurements

- [x] Preserve full indexes, native units, quality and raw values for AXIS gauges and printer Counter32 snapshots.
- [x] Keep counter units independent of temperature preferences and suppress increases across uncertain intervals in the prototype.
- [x] Confirm the HP Color LaserJet CP1518ni marker from a physical SNMPv1 walk. See [test evidence](docs/metrics.md#hp-color-laserjet-cp1518ni).
- [ ] Define storage and display rules for Counter64, rate calculation, discontinuities and unit changes before implementing those metric types.

## First live graph

- [ ] Validate the [draft configuration](examples/miberty.example.yaml) and reject duplicate IDs or missing secret files.
- [ ] Evaluate GoSNMP against cross-compilation and licensing requirements.
- [x] Add a cancellable read-only poller with timeouts, bounded retries and no overlapping polls per device.
- [x] Persist samples in Whisper with UTC buckets, units and quality. Test reopen and gaps.
- [x] Verify /healthz stays available when the archive directory is missing.
- [x] Test recovery between Whisper archive and catalog writes (TestInterruptedWrite).
- [x] Compact unused descriptor versions across all retention tiers (TestCompactDescriptors and TestCompactKeepsRollups).
- [x] Serve recorded devices, latest readings and bounded history from the local Whisper collector.
- [x] Serve live charts with gaps and stale indicators from the API binary using native SVG.
- [ ] Evaluate Svelte and ECharts for larger dashboards after measuring the embedded UI.
- [x] Persist Compose history and check archive readiness. [CI verified the same samples after container recreation](https://github.com/netcharted/miberty/actions/runs/50584770262).
- [ ] Verify the chart with an opt-in lab test. Document CPU, memory and bytes written over 24 hours.

## Metrics export

- [x] Add an opt-in Prometheus /metrics scrape endpoint with HELP and TYPE, stable metric names and bounded device and instance labels. Keep credentials, addresses and free-form descriptions out of labels.
- [x] Export temperatures in Celsius, toner as a ratio and lifetime impressions as a counter. Publish observation freshness and quality separately. Never emit zero for missing readings.
- [ ] Validate exposition with promtool and test scraping with Prometheus, Grafana Alloy (prometheus.scrape) and Telegraf (inputs.prometheus). Document sample configurations and offline behavior. Evaluate remote write only if push is required.

## Before public release

- [ ] Confirm repository namespace and private disclosure channel.
- [ ] Verify MIB redistribution rights, dependency licenses and secret redaction.
- [ ] Run CI on a clean checkout and test the published images on both target architectures.
