# Design notes

## Current boundary

The Go command manages flags, signals and graceful HTTP shutdown. The HTTP service serves probes, version and optional read-only history. The GoSNMP collector runs in the same process by default. HTTP binds before polling starts. Both workers stop on SIGTERM or interrupt. Configuration ownership, discovery and presentation below are design goals.

## Collection and storage

Resolve symbolic OIDs from locally imported MIBs. Keep numeric OIDs usable without a MIB. Use read-only requests with bounded retries and a per-device schedule. Separate the transport from table decoding so recorded varbinds exercise the same decoder as a real device.

Key each series by device ID, numeric column OID and full instance suffix. Store UTC observation time, typed value and quality. Preserve raw counters for rate calculation and handle discontinuities. The archive directory uses one subdirectory per device. Each full OID maps to a SHA-256 filename stem. Classic Whisper stores the raw integer and a companion archive stores the descriptor index. Last aggregation on both keeps units, quality, capacity and readings paired. A reserved value above Counter32 represents a missing value. Unsupported integers outside the current wire domains are rejected. Counter64 needs a separate precision strategy.

A catalog JSON file holds versioned descriptors and the latest exact observation for each OID. Readers take shared directory locks and the collector takes an exclusive lock. Catalog replacement is atomic. The collector writes pending.json before updating archives and removes it after replacing the catalog. The next save replays any pending batch before assigning new descriptor indexes. History stays unavailable during recovery. This covers process interruptions between writes, not disk corruption or power loss. Use local disk. The collector and HTTP server must share the same directory.

On write, the collector checks each series with multiple descriptors at most once per day. It scans all three metadata tiers, keeps the latest descriptor and every referenced index, then trims trailing gaps. Interior gaps are stored as null and reused for new descriptors. Archive indexes stay unchanged.

The dependency is vendored for offline builds from [go-whisper 251cde0872ec](https://github.com/go-graphite/go-whisper/tree/251cde0872ecfd45f2bc298eec587542934d243a). This embeds the time-series engine without a storage daemon or external database executable. Preserve the [BSD notice](../vendor/github.com/go-graphite/go-whisper/LICENCE.txt) in distributions.

## Configuration ownership

Use a shared validator for UI, REST and YAML. Standalone mode should persist configuration separately from sample archives. In hybrid mode each object has exactly one owner. Reject writes to file-owned objects from the UI or API. In declarative mode all configuration is file-owned. Reject conflicting IDs and resolve secret references before activating a revision. Replace schedules only after successful validation.

## Presentation and delivery

The Go API embeds a same-origin HTML dashboard using native JavaScript and SVG. It reads the existing device endpoints and needs no CDN. Evaluate alert transitions locally and queue Apprise notifications independently of polling. Publish only opted-in readings to Home Assistant through MQTT Discovery. Reconnects must preserve stable IDs. A disconnected broker must never block collection.
