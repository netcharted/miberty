#!/bin/sh
# Isolated Linux CI runner only. The UDP fixture never publishes a host port.
set -eu
export COMPOSE_PROJECT_NAME=miberty-ci
tmp=$(mktemp -d)
export MIBERTY_CONFIG="$tmp/config"
agent=
cleanup(){
  if [ -n "$agent" ]; then docker rm -f "$agent" >/dev/null || true; fi
  docker compose down --volumes
  rm -rf "$tmp"
}
trap cleanup EXIT
mkdir -p "$MIBERTY_CONFIG/lab"
docker compose config --quiet
MIBERTY_TAG=test docker compose -f compose.hub.yaml config --quiet
docker compose create --build miberty
CGO_ENABLED=0 go build -o "$tmp/agent" ./scripts/mock-agent.go
agent=$(docker run -d --network miberty-ci_default --user 0:0 \
  --cap-drop ALL --cap-add NET_BIND_SERVICE --entrypoint /agent \
  -v "$tmp/agent:/agent:ro" "$(docker compose images -q miberty)")
ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$agent")
printf '[{"id":"lab","host":"%s","version":"2c","profile":"axis"}]\n' "$ip" > "$MIBERTY_CONFIG/devices.json"
echo 'defCommunity fixture-only' > "$MIBERTY_CONFIG/lab/snmp.conf"
chmod 600 "$MIBERTY_CONFIG/lab/snmp.conf"
sudo chown 65532:65532 "$MIBERTY_CONFIG/lab/snmp.conf"
for i in $(seq 10); do
  if docker logs "$agent" 2>&1 | grep -q 'fixture ready'; then break; fi
  sleep 1
done
docker logs "$agent" 2>&1 | grep 'fixture ready'
base=http://127.0.0.1:8161
ready(){
  curl -fsS --retry 15 --retry-connrefused --retry-delay 1 "$base/readyz" | grep -F '"ready"'
  curl -fsS "$base/healthz" | grep -F '"ok"'
}
docker compose start miberty
ready
history="$base/api/v1/devices/lab/history"
for i in $(seq 15); do
  if curl -fsS "$history" | jq -e '.samples | length == 3'; then break; fi
  sleep 1
done
before=$(curl -fsS "$history" | jq -ce '.samples')
echo "$before" | jq -e 'map(.metric.value) | sort == [20,35,43]'
docker rm -f "$agent"
agent=
docker compose up -d --no-build --force-recreate miberty
ready
after=$(curl -fsS "$history" | jq -ce '.samples')
test "$before" = "$after"
