# Changelog

## Unreleased

- Compose now keeps Whisper history in a named volume. The default service runs one binary with native GoSNMP polling, API and dashboard. Stop the old live profile before upgrading. The private configuration supports a single defCommunity directive per device.

- Added optional Prometheus export for temperatures, toner levels, lifetime impressions, sample quality and observation times.

- The collector now reuses catalog slots after all three Whisper tiers release a descriptor.

- The collector now retries interrupted Whisper writes on the next save for the same device.

- Embedded a live device dashboard at / in API mode, including Whisper history, three YAML skins, native CSV and stale-state handling.

- Added an opt-in read-only API for recorded devices, latest metrics and bounded UTC history.

- Added a local Net-SNMP GET collector for fixed AXIS and HP profiles with embedded go-whisper history and a separate metadata archive per series. Restart both processes to use the new empty store.

- Added the Go HTTP service with liveness, readiness and version endpoints.
- Added a local container build, CI checks and an offline AXIS temperature fixture.
- Documented the proposed configuration model and milestones.
- Added an offline AXIS decoder, example walk and optional verified MIB installer.
- Added native gauge and Counter32 JSON output, Printer-MIB unit discovery and printer charts in the offline prototype.
- Decoded Printer-MIB supply columns and displayed a recorded HP CP1518ni snapshot with raw capacity, level and percent.
