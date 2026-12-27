.PHONY: all build build-all build-wasm build-webui check-webui-sync check-no-js check-deadcode check-duplication build-css build-site-css check-css sync-site-demo check-site-sync check-deps check-wiregen check-ts-sdk check-i18n check-ast-grep build-desktop-sidecar package-desktop-linux verify-desktop-package storybook storybook-build check-storybook test-property mutate-all mutate-diff test-visual test-visual-update test-a11y-storybook run playtest fmt fmt-check vet lint vulncheck test test-fast test-pkg determinism cover check-js-cov soak bench playthrough shots balance calibrate-ci balance-strict ingest check verify clean

GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOFUMPT ?= $(GO) tool -modfile=tools.mod gofumpt
GOVULNCHECK ?= $(GO) tool -modfile=tools.mod govulncheck
BUILD_COMMIT ?= dev
BUILD_DATE ?= unknown
LDFLAGS ?= -s -w -X main.buildCommit=$(BUILD_COMMIT) -X main.buildDate=$(BUILD_DATE)
COVERAGE_FILE ?= coverage.out
BIN_DIR ?= bin
DIST_DIR ?= dist

all: check

build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/birthseed ./cmd/birthseed

build-wasm:
	@mkdir -p $(DIST_DIR)
	GOOS=js GOARCH=wasm $(GO) build -trimpath -ldflags="-s -w" -o $(DIST_DIR)/birthseed.wasm ./cmd/birthseed-wasm

build-all:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-linux-amd64 ./cmd/birthseed
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-linux-arm64 ./cmd/birthseed
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-darwin-amd64 ./cmd/birthseed
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-darwin-arm64 ./cmd/birthseed
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-windows-amd64.exe ./cmd/birthseed
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/birthseed-windows-arm64.exe ./cmd/birthseed

run:
	$(GO) run ./cmd/birthseed $(ARGS)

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

vulncheck:
	$(GOVULNCHECK) ./...

test:
	$(GO) test -race -timeout=20m ./...

test-fast:
	$(GO) test -short -timeout=10m ./...

test-pkg:
	$(GO) test -race -v $(PKG)

determinism:
	$(GO) test -race -timeout=20m -count=5 ./internal/sim -run TestDeterminism

cover:
	./scripts/check_coverage.sh $(COVERAGE_FILE)

# Enforce >= 90% V8 JS/TS line coverage. Populate the dirs first:
#   NODE_V8_COVERAGE=/tmp/js-cov-unit node --test webui-tests/unit/*.test.mjs
#   JS_COVERAGE_DIR=/tmp/js-cov-e2e npm --prefix webui-tests run test:e2e
#   NODE_V8_COVERAGE=/tmp/elec-cov-unit node --test desktop/electron/test/*.test.mjs
#   JS_COVERAGE_DIR=/tmp/elec-cov-e2e ELECTRON_MAIN_COV_DIR=/tmp/elec-cov-main npm --prefix desktop/electron run test:e2e
JS_COV_MIN ?= 90
check-js-cov:
	node scripts/check_js_coverage.mjs --dir=/tmp/js-cov-unit --dir=/tmp/js-cov-e2e --min=$(JS_COV_MIN)
	node scripts/check_js_coverage.mjs --dir=/tmp/js-cov-unit --dir=/tmp/elec-cov-unit --dir=/tmp/elec-cov-e2e --dir=/tmp/elec-cov-main --include-electron --min=$(JS_COV_MIN)

soak:
	$(GO) test -race -timeout=20m -v ./internal/sim -run TestSoak

bench:
	$(GO) test -bench=BenchmarkScale100Regions -benchmem ./internal/sim

playthrough:
	$(GO) run ./cmd/playthrough --out docs/playthroughs/latest.md

shots:
	$(GO) run ./tools/tuishot --out docs/playthroughs/screenshots

balance:
	$(GO) run ./tools/balance --out docs/design/BALANCE_CURVES_AND_CEILINGS.md

calibrate-ci:
	$(GO) run ./tools/balance -calibrate-ci -n 10000 -workers 8 -strict

balance-strict:
	$(GO) run ./tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -workers 8 -strict

ingest:
	$(GO) run ./tools/ingest --out worlddata.sqlite --verify

packaging-dry-run:
	bash packaging/dry_run.sh

build-desktop-sidecar:
	@mkdir -p desktop/electron/resources/bin
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o desktop/electron/resources/bin/birthseed ./cmd/birthseed
	chmod +x desktop/electron/resources/bin/birthseed

package-desktop-linux: build-desktop-sidecar
	pnpm --dir desktop/electron run build
	pnpm --dir desktop/electron exec electron-builder --linux AppImage --x64 --publish never
	node scripts/verify_desktop_package.mjs --release-dir=desktop/electron/release

verify-desktop-package:
	node scripts/verify_desktop_package.mjs --release-dir=desktop/electron/release

storybook:
	pnpm --dir storybook run storybook

storybook-build:
	pnpm --dir storybook run build-storybook

check-storybook:
	node scripts/check_storybook_coverage.mjs

test-property:
	$(GO) test -race -v ./internal/kernel ./internal/domain/modern ./internal/sim -run ^TestProperty
	npm --prefix webui-tests run test:property

mutate-all:
	$(GO) run ./tools/muttest --all --workers 4 --report-md docs/engineering/MUTATION_TESTING_BASELINE.md
	node scripts/run_js_mutation.mjs --all

mutate-diff:
	$(GO) run ./tools/muttest --diff HEAD~1
	node scripts/run_js_mutation.mjs --diff HEAD~1

test-visual:
	npm --prefix webui-tests run test:visual

test-visual-update:
	npm --prefix webui-tests run test:visual:update

test-a11y-storybook:
	npm --prefix webui-tests run test:a11y:storybook

build-webui:
	node internal/webui/build_webui.mjs

check-webui-sync:
	node scripts/check_webui_build_sync.mjs

check-no-js:
	node scripts/check_no_js_sources.mjs

check-deadcode:
	bash scripts/check_go_deadcode.sh
	./webui-tests/node_modules/.bin/knip --config knip.json --no-progress

check-duplication:
	./webui-tests/node_modules/.bin/jscpd --config .jscpd.json --exit-code 1

build-css:
	npm --prefix design run build:css

build-site-css:
	npm --prefix design run build:site-css

check-css:
	npm --prefix design run check:css

sync-site-demo:
	node scripts/sync_site_demo.mjs --write

check-site-sync:
	node scripts/check_site_sync.mjs

check-deps:
	cd webui-tests && ./node_modules/.bin/depcruise --config ../.dependency-cruiser.cjs ../internal/webui/src ../desktop/electron/src

check-wiregen:
	bash scripts/check_wiregen_sync.sh

check-ts-sdk:
	./webui-tests/node_modules/.bin/tsc -p internal/webui/tsconfig.json --noEmit
	./webui-tests/node_modules/.bin/tsc -p desktop/electron/tsconfig.json --noEmit
	./webui-tests/node_modules/.bin/tsc -p sdk/ts/tsconfig.json --noEmit
	./webui-tests/node_modules/.bin/tsc -p storybook/tsconfig.json --noEmit

check-i18n:
	node scripts/check_i18n_parity.mjs

check-ast-grep:
	npx --prefix webui-tests ast-grep test --config sgconfig.yml
	npx --prefix webui-tests ast-grep scan --config sgconfig.yml

check: lint determinism cover

verify: check check-no-js check-webui-sync check-deadcode check-duplication check-deps check-wiregen check-ts-sdk check-i18n check-ast-grep check-css check-site-sync check-storybook

clean:
	rm -rf $(BIN_DIR) $(DIST_DIR) $(COVERAGE_FILE) coverage.html
