# Native metrics

Build with `make build`. Run `make demo-printer` for a synthetic Printer-MIB example or pass a numeric AXIS walk to `./bin/miberty -metrics-walk`. The existing `-axis-walk` format remains available.

## Try a printer

Use an authorized device and a private read-only Net-SNMP profile. Set PRINTER to the device hostname. Request only the unit and lifetime columns to avoid collecting names, serial numbers or print jobs. The following command runs once in Bash or zsh.

```bash
(
  set -eo pipefail
  {
    for column in 3 4; do
      snmpwalk -On -Oe -OU -t 3 -r 1 "${PRINTER:?Set PRINTER}" \
        ".1.3.6.1.2.1.43.10.2.1.${column}" || exit 1
    done
  } | ./bin/miberty -metrics-walk
)
```

The decoder accepts up to 2,048 lines of numeric output per device snapshot. Pass selected numeric columns and optionally quoted supply descriptions. A failed walk, unsupported device or incomplete response must not be treated as zero.

## Reading the results

- A gauge is an instantaneous reading. AXIS values stay in Celsius, even when the dashboard displays Fahrenheit. Status and quality remain separate from the value.
- A counter32 is an unsigned cumulative count from 0 to 4,294,967,295. Its native unit comes from the device. No temperature conversion applies.
- Join `prtMarkerCounterUnit` (column 3) and `prtMarkerLifeCount` (column 4) by the complete pair of host device and marker indexes. Never assume a fixed suffix or add rows together automatically.
- Code 7 denotes impressions and code 8 denotes sheets. A two-sided sheet can carry two impressions. Neither count gives the total number of source document pages in every print mode. A device may expose just one unit.
- A missing value is null. Unknown unit codes are preserved. A decrease can indicate a reset, replacement or wrap. The prototype suppresses the increase across a decrease or a gap. It never infers a wrap from two samples alone.

[Printer MIB v2, RFC 3805](https://www.rfc-editor.org/rfc/rfc3805.html) defines the marker group and PrtMarkerCounterUnitTC. The demo models two independent marker indexes for comparison. Historical data and devices in the standalone dashboard are illustrative. The CLI consumes standard input and does not schedule polls.

## HP Color LaserJet CP1518ni

The [sanitized SNMPv1 capture](../testdata/hp-cp1518ni.txt) contains one marker at index 1.1. Unit 7 and lifetime count 4591 mean 4,591 impressions. Neither a sheet count nor a color breakdown was returned by these two walks. This validates the offline decoder. The live transport was Net-SNMP.

Replay with `./bin/miberty -metrics-walk < testdata/hp-cp1518ni.txt`.

## Printer supplies

The [supply snapshot](../testdata/hp-cp1518ni-supplies.txt) adds columns 6–9 of prtMarkerSuppliesEntry. Match descriptions, unit codes, capacities and levels by device index and supply index. Use the same read-only walk procedure as above with columns 6 7 8 9 under .1.3.6.1.2.1.43.11.1.1. Redact private text before sharing captures.

For positive capacities, calculate 100 × level / capacity. A native percent (19) is already scaled. Raw negative sentinels are retained with explicit quality and no derived percentage. A negative, missing or zero capacity never supplies a denominator. This ratio describes remaining supply for a cartridge and remaining space for a waste receptacle. Capture column 4 before assuming the class of an unfamiliar supply.

The offline HP preview shows a sample warning threshold of 10%. It has no depletion forecast. A current level alone cannot predict remaining pages.
