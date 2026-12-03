.PHONY: all fmt fmt-check vet lint test determinism cover soak bench playthrough shots ingest check clean

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOFUMPT ?= gofumpt
COVERAGE_FILE ?= coverage.out

all: check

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
	$(GO) test -race ./...

determinism:
	@if [ -d internal/sim ]; then \
		$(GO) test -race -count=5 ./internal/sim -run TestDeterminism; \
	else \
		echo "internal/sim not present yet; skipping determinism gate"; \
	fi

cover:
	./scripts/check_coverage.sh $(COVERAGE_FILE)

soak:
	@if [ -d internal/sim ]; then \
		$(GO) test -race -v ./internal/sim -run TestSoak; \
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

ingest:
	$(GO) run ./tools/ingest --out worlddata.sqlite --verify

check: lint test determinism cover

clean:
	rm -f $(COVERAGE_FILE) coverage.html
