# MIBerty skins · v1

Start with a copy of enterprise.yaml, homelab.yaml or operator.yaml. Change the name, edit the values and import the file in Skins. Select Preview to inspect edits and Apply & save to keep a local copy. To share it, use Export YAML. Each file stands alone.

## Example changes

In homelab.yaml change the name to "Night shift", the accent color to "#ffc857" and sidebar to right. Keep the other fields. If a change makes the view unreadable, press Escape to cancel the preview or choose a preset.

## Format

The offline prototype accepts a deliberately small YAML subset. Use UTF-8, up to 16 KiB, two spaces per level and one field per line. All fields are required. Comments on their own line or after a space are allowed. Use plain lower-case enums and booleans. Use double quotes for names and hex colors. Do not use anchors, tags, multiple documents, scripts, HTML, external resources or secrets.

| Field | Values |
| --- | --- |
| version | 1 |
| name | 1–40 ASCII characters. Start with a letter or digit. Spaces, dots, underscores and hyphens are allowed. Built-in names are reserved. |
| layout.view | report, dashboard, table |
| layout.sidebar | left, right. Narrow screens use the device list above the chart. |
| layout.font | sans, mono |
| layout.radius | 0–24 px |
| layout.padding | 10–30 px |
| chart.height | 160–420 px on desktop |
| chart.stroke | 1–5 px, up to two decimal places |
| chart.area | true or false |
| chart.sparklines | true or false. Available on wide report and dashboard layouts. |
| colors | Keep all 14 keys from the template. Use "#RRGGBB" values. |

Test text contrast, healthy, warning and offline states, and all three sensor lines before sharing. Use distinct colors. The editor validates syntax and allowed fields. It does not guarantee contrast. Up to 30 custom skins are retained per browser profile when storage is available. Existing custom names are case-insensitive.
