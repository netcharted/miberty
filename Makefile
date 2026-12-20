.PHONY: run build fmt check test
run:
	go run ./cmd/miberty
build:
	mkdir -p bin
	go build -trimpath -o bin/miberty ./cmd/miberty
fmt:
	gofmt -w cmd internal
test:
	go test -race ./...
check:
	@test -z "$$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
	go vet ./...
	$(MAKE) test build

.PHONY: demo axis-mibs
demo: build
	./bin/miberty -axis-walk < testdata/axis-temperature.snmpwalk
axis-mibs:
	sh scripts/axis-mibs.sh

.PHONY: demo-printer
demo-printer: build
	./bin/miberty -metrics-walk < testdata/printer-walk.txt

.PHONY: demo-hp
demo-hp: build
	cat testdata/hp-cp1518ni.txt testdata/hp-cp1518ni-supplies.txt | ./bin/miberty -metrics-walk

.PHONY: live live-once poll-build
poll-build:
	mkdir -p bin
	go build -trimpath -o bin/miberty-poll ./cmd/miberty-poll
live: poll-build
	./bin/miberty-poll
live-once: poll-build
	./bin/miberty-poll -once

.PHONY: api
api: build
	./bin/miberty -db auto
