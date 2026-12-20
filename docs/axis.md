# AXIS camera temperatures

The decoder accepts the integer columns of one numeric Net-SNMP walk. It does not need MIB files. Run `make demo` for an offline check. For a real camera, set CAMERA to an authorized hostname and use a read-only profile in your private Net-SNMP configuration. Do not put secrets in command arguments.

```bash
set -o pipefail
snmpwalk -On -Oe -t 3 -r 1 "${CAMERA:?Set CAMERA}" .1.3.6.1.4.1.368.4.1.3 | ./bin/miberty -axis-walk
```

Each JSON row preserves the two-part index and raw integers. Missing cells become null. Sensor types are common (1), housing (2), rack (3) and CPU (4). The sample only reports common sensors. Status codes are OK (1), failure (2) and out of boundary (3). Temperatures are signed degrees Celsius.

## Optional local MIB installation

The [AXIS OS knowledge base](https://help.axis.com/en-us/axis-os-knowledge-base) describes the temperature table. The [LibreNMS mirror](https://github.com/librenms/librenms/tree/master/mibs/axis) hosts the AXIS-ROOT-MIB and AXIS-VIDEO-MIB modules. This checkout keeps them outside version control.

Run `make axis-mibs` from the repository root with curl, shasum and Net-SNMP installed. The tested modules import SNMPv2-SMI, SNMPv2-CONF and SNMP-FRAMEWORK-MIB. Install the standard MIBs supplied by your OS first. The installer requires matching SHA-256 checksums and verifies both column OIDs before installation. A changed upstream file requires review. To use previously downloaded copies offline, run `sh scripts/axis-mibs.sh /path/to/directory` with both module names ending in .txt.

```sh
snmptranslate -M "+$PWD/mibs/axis" -m AXIS-VIDEO-MIB -On AXIS-VIDEO-MIB::tempSensorValue.1.1
```

Expected result is `.1.3.6.1.4.1.368.4.1.3.1.4.1.1`.
