# Dashboard design review

Open [dashboard.html](dashboard.html) directly in a modern browser. This offline study runs independently of the Go server. It makes no network requests. The selected skin and custom YAML are saved in browser storage when available.

Use the same tasks to compare the Enterprise, Homelab and Operator layouts.

1. Find the hottest Front entrance sensor, open its OID and isolate the line. Verify 43 °C at index 1.3.
2. Select 24h, change units and switch layouts. Confirm the selected series stays visible at 109.4 °F.
3. Open Alerts and select Loading bay. Check that the last 25 minutes are missing and the chart leaves a gap.
4. Export CSV. Look for empty temperature cells for missed polls and check the source column.

The HP panel uses recorded supply and lifetime values. The last three Front entrance readings and OK statuses use the AXIS fixture. Other readings, history, timestamps and alerts are illustrative. The duration controls describe five-minute sample intervals and the CSV includes both endpoints.

This is a disposable HTML design prototype. The production UI, storage and live polling remain separate milestones.

## Skin studio

Select **Skins**, choose a preset, then **Duplicate**. Change a color, click **Preview**, then **Apply & save** or **Cancel**. Press Escape to cancel. Export a YAML file to share it or keep a backup. File-based browser storage may be isolated per file or disabled. See the [skin format](skins/README.md).

Run `python3 sync-skins.py` after editing any built-in YAML. Check for drift with `python3 sync-skins.py --check`. Run `node test.cjs` for the DOM-stub regression tests. The test uses only trusted local dashboard source and never executes imported YAML.

## Counter review

Choose Office printer. Select Impressions or Sheets and compare the lifetime total with the increase during the selected range. Temperature preferences apply only to gauges in Celsius. Both printer counts are synthetic and independent. CSV contains one row per series and sample with kind, value, unit and source.

After building the Go CLI, run `MIBERTY_CHECK_FIXTURE=1 node docs/prototypes/test.cjs` to compare the embedded HP panel with the decoder output.
