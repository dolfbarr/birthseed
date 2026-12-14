.PHONY: all build build-all run playtest fmt fmt-check vet lint test determinism cover soak bench playthrough shots balance calibrate-ci balance-strict ingest check clean

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOFUMPT ?= gofumpt
COVERAGE_FILE ?= coverage.out
BIN_DIR ?= bin
DIST_DIR ?= dist

all: check

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/worldline ./cmd/worldline

build-all:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-linux-amd64 ./cmd/worldline
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-linux-arm64 ./cmd/worldline
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-darwin-amd64 ./cmd/worldline
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-darwin-arm64 ./cmd/worldline
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-windows-amd64.exe ./cmd/worldline
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/worldline-windows-arm64.exe ./cmd/worldline

run:
	$(GO) run ./cmd/worldline $(ARGS)

playtest:
	./scripts/playtest.sh $(ARGS)

fmt:
	$(GOFUMPT) -w .

fmt-check:
	@unformatted=$$($(GOFUMPT) -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted Go files (run 'make fmt'):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	$(GO) vet ./...

lint: fmt-check vet
	$(GOLANGCI_LINT) run ./...

test:
	$(GO) test -race -timeout=20m ./...

determinism:
	@if [ -d internal/sim ]; then \
		$(GO) test -race -timeout=20m -count=5 ./internal/sim -run TestDeterminism; \
	else \
		echo "internal/sim not present yet; skipping determinism gate"; \
	fi

cover:
	./scripts/check_coverage.sh $(COVERAGE_FILE)

soak:
	@if [ -d internal/sim ]; then \
		$(GO) test -race -timeout=20m -v ./internal/sim -run TestSoak; \
	else \
		echo "internal/sim not present yet; skipping soak gate"; \
	fi

bench:
	@if [ -d internal/sim ]; then \
		$(GO) test -bench=BenchmarkScale100Regions -benchmem ./internal/sim; \
	else \
		echo "internal/sim not present yet; skipping scale benchmark"; \
	fi

playthrough:
	@if [ -d cmd/playthrough ]; then \
		$(GO) run ./cmd/playthrough --out docs/playthroughs/latest.md; \
	else \
		echo "cmd/playthrough not present yet (added in Commit 6)"; \
	fi

shots:
	@if [ -d tools/tuishot ]; then \
		$(GO) run ./tools/tuishot --out docs/playthroughs/screenshots; \
	else \
		echo "tools/tuishot not present yet (added in Commit 9)"; \
	fi

balance:
	$(GO) run ./tools/balance --out docs/design/BALANCE_CURVES_AND_CEILINGS.md

calibrate-ci:
	$(GO) run ./tools/balance -calibrate-ci -n 10000 -workers 8 -strict

balance-strict:
	$(GO) run ./tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -workers 8 -strict

ingest:
	$(GO) run ./tools/ingest --out worlddata.sqlite --verify

check: lint test determinism cover

clean:
	rm -rf $(BIN_DIR) $(DIST_DIR) $(COVERAGE_FILE) coverage.html
