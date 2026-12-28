# CI/CD & Code Quality Gates

## 1. Local Quality Gates (`make check` & `make verify`)

Every commit and PR must pass `make check` (and `make verify` for full-stack/UI/pack changes):

1. **Formatting (`make fmt-check`)**: `go tool -modfile=tools.mod gofumpt -l .` must output zero files.
2. **Vet & Linter (`make lint`)**:
   - `go vet ./...`
   - `golangci-lint run ./...` (`v2.16.0` via `mise.toml`) using `.golangci.yml`, including **`depguard`** rules that reject any import violating the 13-layer Acyclic Package DAG and `dupl` (`threshold: 120`).
3. **Determinism Multi-Run (`make determinism`)**: `go test -race -count=5 ./internal/sim -run TestDeterminism`.
4. **Single-Pass Race & Per-Package Coverage Gate (`make cover`)**: Runs `go test -race -covermode=atomic -coverprofile=coverage.out ./...` once via `scripts/check_coverage.sh` against centralized uniform floors in `scripts/coverage_thresholds.json`.
5. **Extended Full-Stack Gate (`make verify`)**: Chains `check` with:
   - `check-no-js` (`scripts/check_no_js_sources.mjs`: enforces strict TypeScript-only sources under `internal/webui/src/`, `desktop/electron/src/`, `sdk/ts/`, `storybook/stories/`, and `allowJs: false` per `ADR-0006`)
   - `check-webui-sync` (`scripts/check_webui_build_sync.mjs`: verifies compiled `internal/webui/assets/js/` matches Vite 8 output from `src/`)
   - `check-deadcode` (`scripts/check_go_deadcode.sh` native + `js/wasm` unreachable Go functions + `knip` unused TS exports/files)
   - `check-duplication` (`jscpd` with `.jscpd.json`: `minLines: 8`, `minTokens: 60`, `threshold: 0.5`)
   - `check-deps` (`dependency-cruiser` over `internal/webui/src` and `desktop/electron/src`)
   - `check-wiregen` (`scripts/check_wiregen_sync.sh`: Go -> TS `sdk/ts/birthseed-wire.d.ts` zero-drift sync)
   - `check-ts-sdk` (`tsc --noEmit` across `internal/webui`, `desktop/electron`, `sdk/ts`, and `storybook`)
   - `check-i18n` (`scripts/check_i18n_parity.mjs`: cross-stack EN/RU parity & zero orphan keys)
   - `check-ast-grep` (`ast-grep test` + `ast-grep scan` using `sgconfig.yml` & `rules/ast-grep/`, `ADR-0005`)
   - `check-css` (`stylelint` + `scripts/check_css_magic_values.mjs` + `<= 250 LOC` Tailwind v4 ceiling, `ADR-0007`)
   - `check-site-sync` (`scripts/check_site_sync.mjs`: promo site & WASM demo zero-drift sync)
   - `check-storybook` (`scripts/check_storybook_coverage.mjs`: `100.0%` Storybook component coverage)
6. **Fast Inner Loop (`make test-fast`), Security (`make vulncheck`), Property & Mutation Gates**: `go test -short ./...` (<30s); `govulncheck ./...`; `make test-property` (`pgregory.net/rapid` + `fast-check`); `make mutate-diff` (`tools/muttest --diff HEAD~1` + `scripts/run_js_mutation.mjs --diff HEAD~1`, zero surviving mutants allowed); `make test-visual` & `make test-a11y-storybook`; `node scripts/check_docs_sync.mjs`.

## 2. Uniform Coverage Thresholds (`v4.8.1`)

Enforced on **every iteration** via `scripts/check_coverage.sh` (`scripts/coverage_thresholds.json`) and `scripts/check_js_coverage.mjs` (`make check-js-cov`, failing immediately if any scope drops below its floor):

| Coverage Scope | Tool / Gate | Minimum Floor |
| :--- | :--- | :---: |
| **All Go packages** (`internal/*`, `packs`, `cmd/*`, `tools/*`, incl. `internal/kernel`) | `scripts/check_coverage.sh` (`"default": 90.0`) | **90.0%** |
| **WebUI compiled TS runtime** (`internal/webui/assets/js/**/*.js`, unit + Chromium E2E) | `scripts/check_js_coverage.mjs --min=90` | **90.0%** |
| **Electron Desktop + WebUI combined** (`desktop/electron/dist/**/*.js` + WebUI, unit + real-Electron E2E) | `scripts/check_js_coverage.mjs --include-electron --min=90` | **90.0%** |

## 3. Build, Soak, Scale, Playthrough & Visual Gates

- **Binary Build Gate (`make build` / `make build-all`)**:
  - `make build`: compiles a static `CGO_ENABLED=0` native binary (`bin/birthseed`) using `-trimpath -ldflags="-s -w -X main.buildCommit=... -X main.buildDate=..."`, with version metadata sourced from `sim.SimVersion`.
  - `make build-all`: cross-compiles release binaries into `dist/` for `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`, and `windows/arm64`.
  - `make run`: compiles and runs `./cmd/birthseed` interactive TUI.
- **Soak Gate (`make soak`)**: `TestSoak100Years` and `TestSoakActiveBot100Years` (10 seeds x 1,200 ticks, zero panics, zero NaNs/Infs, strict `VerifyConservation()`, forced hyperinflation redenomination).
- **Scale Benchmark (`make bench`)**: `BenchmarkScale100RegionsWithSQLite` targeting `< 10ms/tick` with 100 regions, 1,000 actors, 10,000 active modifiers, batched SQLite writes, and async keyframes.
- **Empirical Calibration & Balance Gates (`make calibrate-ci`, `make balance-strict`)**: 10,000-seed Monte Carlo demographic/economic calibration checks (`tools/balance -calibrate-ci`, `13` empirical population moments), 7-macro-region & `BaseFX > 10,000` stratification, 5-preset Autopilot MC (incl. `underworld`), and strict ceiling verification.
- **Offline Data ETL Gate (`make ingest`)**: Builds and verifies `worlddata.sqlite` Schema v3 against pack data (`tools/ingest --verify --strict-sync`).
- **Playthrough Gate (`make playthrough`)**: Scripted 19-scenario multi-year QA suite (`cmd/playthrough`) outputting telemetry under `docs/playthroughs/`.
- **Visual TUI Regression & Capture Gates (`TestTUIGoldenFrames`, `make shots`)**: Fast deterministic ANSI golden frame diffs run in `internal/tui` (`testdata/tui_golden/*.ansi`); `make shots` runs headless `tools/tuishot` to generate real-app PNG captures into gitignored `docs/playthroughs/screenshots/` (uploaded as CI workflow artifacts).
- **WebUI Strict TypeScript, Tailwind CSS v4, Storybook 100% & Modularity Gates (`v4.8.1`):**
  - `make check-css` & `node scripts/check_design_system.mjs`: Zero-violation gates validating Tailwind v4 stylesheets (`design/tailwind.input.css <= 250 LOC`), `design/tokens.json` WCAG AA/AAA contrast matrices, CSS class/icon symbol integrity, UI kit reuse, and zero arbitrary values or hardcoded hexes across `internal/webui/src/**/*.ts` and compiled `internal/webui/assets/js/**/*.js`.
  - `make check-storybook` (`node scripts/check_storybook_coverage.mjs`): Enforces **100.0% Storybook component coverage** across all exported WebUI UI components and `storybook/stories/**/*.stories.ts` (following barrel re-exports into `panels/*.ts`).
  - `node --test webui-tests/unit/*.test.mjs` + `make test-property` + Playwright Chromium & Electron E2E (`axe-core`, Storybook visual/a11y suites, command schema contract parity against `internal/sim/command_schema_gen.go`, EN/RU localization parity, and Electron shell/launchability contracts via `scripts/verify_desktop_package.mjs`).
  - Go server query/action parity: `internal/server/queries_actions*.go` split handlers validated alongside `internal/webui` `embed.FS` compilation via `go test -race ./internal/server/... ./internal/webui/...`.

## 4. GitHub Actions CI & Release Supply Chain (`.github/workflows/verify.yml`, `.github/workflows/release.yml`)

Stages with explicit `needs:` dependencies and job timeouts (`timeout-minutes`):
- `lint` (`gofumpt`, `go vet`, tracked file size budget `<= 512 KiB`, `check_go_deadcode.sh`, `check_wiregen_sync.sh`, `check_no_js_sources.mjs`, `check_css_magic_values.mjs`, `check_site_sync.mjs`, `check_i18n_parity.mjs`, `js/wasm` compile check, pinned `golangci-lint v2.16.0` + `depguard`)
- `vulncheck` (`go tool -modfile=tools.mod govulncheck ./...`)
- 7 sharded race & coverage jobs (`test-core`, `test-sim-heavy`, `test-sim-rest`, `test-tui-cmd`, `test-balance-mc`, `test-balance-rest`, `test-tools-misc`) + `coverage-gate` (merges coverage shards and enforces uniform `>= 90.0%` via `scripts/coverage_thresholds.json`)
- `determinism-and-soak` (`-count=5` determinism; soak runs in `test-sim-heavy`)
- `balance-and-playthrough` (`tools/ingest --verify --strict-sync` + `tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -strict`)
- `fuzz-smoke` (5 Go fuzz targets × 10s across `kernel`, `i18n`, `packs`, `server`, `sim`)
- `webui-e2e` (WebUI unit tests, 100% Storybook coverage & static build, `tsc`, `knip`, `jscpd`, `ast-grep`, `fast-check`, `depcruise`, `check:css`, `check_site_sync`, Storybook a11y, Playwright Chromium E2E + `axe-core`, `>= 90%` V8 coverage)
- `electron-e2e` (pure-Go sidecar build, Electron `dist/` build/typecheck, unit + 12-test real-Electron Playwright E2E under `xvfb-run`, Linux unpacked launchability via `scripts/verify_desktop_package.mjs`, `>= 90%` combined V8 coverage)
- `tui-visual-shots` (generates headless TUI PNG artifacts and uploads via `actions/upload-artifact`)
- `build-and-smoke` (3-OS `ubuntu`/`macos`/`windows` native smoke checks for `--version`, `--licenses`, `--headless-sim`, `packcheck`, and `--serve stdio`)
- `packaging-dry-run` (`bash packaging/dry_run.sh` validating Homebrew, Scoop, Winget, AUR, itch.io, and SteamPipe generators)
- `release.yml`: cross-compiles all 6 platform archives + Electron desktop packages + Mod SDK bundle, runs native OS smoke checks, generates CycloneDX SBOMs, signs `SHA256SUMS.txt` keyless with Cosign, attaches `actions/attest-build-provenance`, and publishes immutable release assets (`overwrite_files: false`).
