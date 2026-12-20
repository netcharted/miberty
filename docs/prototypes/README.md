# Dashboard design review

Open [dashboard.html](dashboard.html) directly in a modern browser. This offline study runs independently of the Go server. It makes no requests and stores no preferences.

Use the same tasks to compare the Enterprise, Homelab and Operator layouts.

1. Find the hottest Front entrance sensor, open its OID and isolate the line. Verify 43 °C at index 1.3.
2. Select 24h, change units and switch layouts. Confirm the selected series stays visible at 109.4 °F.
3. Open Alerts and select Loading bay. Check that the last 25 minutes are missing and the chart leaves a gap.
4. Export CSV. Look for empty temperature cells for missed polls and check the source column.

Only the last three Front entrance readings and OK statuses use the AXIS fixture. Device names, other devices, history, timestamps and alerts are illustrative. The duration controls describe five-minute sample intervals and the CSV includes both endpoints.

This is a disposable HTML design prototype. The production UI, storage and live polling remain separate milestones.
