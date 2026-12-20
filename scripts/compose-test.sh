#!/bin/sh
# Run on an isolated CI runner with a fresh Compose project.
set -eu
export COMPOSE_PROJECT_NAME=miberty-ci
export MIBERTY_CONFIG="$PWD/testdata"
base=http://127.0.0.1:8161
ready() {
  curl -fsS --retry 15 --retry-connrefused --retry-delay 1 "$base/readyz" | grep -F '"ready"'
}

docker compose --profile live config --quiet
docker compose up -d --build miberty
ready
docker compose --profile live build collector
docker compose run --rm --no-deps -T --entrypoint /bin/sh \
  -v "$PWD/scripts/mock-snmpget.sh:/usr/local/bin/snmpget:ro" collector -eu <<'SH'
test -x /usr/bin/snmpget
test "$(command -v snmpget)" = /usr/local/bin/snmpget
umask 077
mkdir -p /data/whisper/.test/lab
echo '[{"id":"lab","host":"192.0.2.1","version":"2c","profile":"axis"}]' >/data/whisper/.test/devices.json
echo '# offline fixture' >/data/whisper/.test/lab/snmp.conf
exec /miberty-poll -once -config /data/whisper/.test -db /data/whisper
SH

history="$base/api/v1/devices/lab/history"
before=$(curl -fsS "$history" | jq -ce '.samples')
echo "$before" | jq -e 'map(.metric.value) | sort == [20,35,43]'
docker compose down
docker compose up -d miberty
ready
after=$(curl -fsS "$history" | jq -ce '.samples')
test "$before" = "$after"
