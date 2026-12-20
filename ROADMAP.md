# Roadmap

Milestones describe acceptance criteria. Dates and version numbers may change.

| Target | What a user can do |
| --- | --- |
| 0.1 · First graph | Configure one SNMPv2c device by numeric OID, persist indexed samples in Whisper and plot three temperature series across a restart. |
| 0.2 · MIB explorer | Import local SMIv1/v2 modules, identify missing imports, browse a bounded read-only walk and select table columns by name. |
| 0.3 · Reusable configuration | Apply a template to a second device. Edit UI-owned objects via API, validate YAML changes live and keep the last valid configuration on failure. Add SNMPv3 authPriv. |
| 0.4 · Alerts | Send one incident and one recovery through Apprise. Test hysteresis, maintenance windows and retries. |
| 0.5 · Home Assistant | Opt individual series into MQTT Discovery. Verify stable IDs, availability and reconnect behavior. |
| 0.6 · History | Compare devices, zoom charts and retain extrema through downsampling. Measure disk writes on NAS hardware. |
| 1.0 · Distribution | Verify backup and restore, migrations, access control and upgrades on amd64 and arm64. Publish versioned images and operating instructions. |

## Scope

Keep the core usable offline, with no telemetry or license-based device limits. Network-wide discovery, traps and legacy SNMPv1 support need separate design decisions. Syslog collection, device configuration writes and general-purpose infrastructure management are outside the core.
