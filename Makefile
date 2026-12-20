.PHONY: run build fmt check test
run:
	go run ./cmd/miberty -mode api -db ''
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

.PHONY: live live-once api collector
live: build
	./bin/miberty
live-once: build
	./bin/miberty -once
api: build
	./bin/miberty -mode api
collector: build
	./bin/miberty -mode collector
