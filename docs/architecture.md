# Design notes

## Current boundary

The Go command manages flags, signals and graceful HTTP shutdown. The internal HTTP package serves probes and a build version. All components below are proposed.

## Collection and storage

Resolve symbolic OIDs from locally imported MIBs. Keep numeric OIDs usable without a MIB. Use read-only requests with bounded retries and a per-device schedule. Separate the transport from table decoding so recorded varbinds exercise the same decoder as a real device.

Key each series by device ID, numeric column OID and full instance suffix. Store UTC observation time, typed value and quality. Preserve raw counters for rate calculation and handle discontinuities. Batch SQLite writes and cap query ranges. Persist raw readings first. Add rollups only after measuring retention costs.

## Configuration ownership

Use a shared validator for UI, REST and YAML. Standalone mode stores objects in SQLite. In hybrid mode each object has exactly one owner. Reject writes to file-owned objects from the UI or API. In declarative mode all configuration is file-owned. Reject conflicting IDs and resolve secret references before activating a revision. Replace schedules only after successful validation.

## Presentation and delivery

Serve embedded Svelte assets and ECharts from the same process. No CDN. Evaluate alert transitions locally and queue Apprise notifications independently of polling. Publish only opted-in readings to Home Assistant through MQTT Discovery. Reconnects must preserve stable IDs. A disconnected broker must never block collection.
