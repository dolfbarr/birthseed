# CI/CD & Code Quality Gates

## 1. Local Quality Gate (`make check`)

Every commit and PR must pass `make check`, which executes in a clean single pass:

1. **Formatting (`make fmt-check`)**: `go tool -modfile=tools.mod gofumpt -l .` must output zero files.
2. **Vet & Linter (`make lint`)**:
   - `go vet ./...`
   - `golangci-lint run ./...` (`v2.16.0` via `mise.toml`) using `.golangci.yml`, including **`depguard`** rules that reject any import violating the Acyclic Package DAG.
3. **Determinism Multi-Run (`make determinism`)**: `go test -race -count=5 ./internal/sim -run TestDeterminism`.
4. **Single-Pass Race & Per-Package Coverage Gate (`make cover`)**: Runs `go test -race -covermode=atomic -coverprofile=coverage.out ./...` once via `scripts/check_coverage.sh` against centralized floors in `scripts/coverage_thresholds.json`.
5. **Fast Inner Loop (`make test-fast`) & Security (`make vulncheck`)**: `go test -short ./...` skips heavy MC/calibration/capture tests (<30s); `go tool -modfile=tools.mod govulncheck ./...` checks Go advisories.

## 2. Per-Iteration Statement Coverage Thresholds

Enforced on **every iteration** via `scripts/check_coverage.sh` and `scripts/coverage_thresholds.json` (failing immediately if any package drops below its floor):

| Package Scope | Minimum Coverage |
| :--- | :--- |
| `birthseed/internal/kernel` | **90.0%** |
| `birthseed/internal/config` | **85.0%** |
| `birthseed/internal/i18n` | **85.0%** |
| `birthseed/internal/chronicle` | **85.0%** |
| `birthseed/internal/domain/modern` | **85.0%** |
| `birthseed/internal/statsdb` | **85.0%** |
| `birthseed/internal/storage` | **85.0%** |
| `birthseed/packs` | **85.0%** |
| `birthseed/internal/systems/...` | **85.0%** |
| `birthseed/internal/sim` | **85.0%** |
| `birthseed/internal/server` | **85.0%** |
| `birthseed/internal/webui` | **85.0%** |
| `birthseed/internal/tui` | **75.0%** |
| `birthseed/cmd/birthseed` | **70.0%** |
| `birthseed/tools/...` | **60.0%** |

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
- **WebUI Design-System, Storybook 100% & Modularity Gates (`v4.0.0`)**:
  - `node scripts/check_design_system.mjs`: Zero-violation gate validating `design/tokens.json` WCAG AA/AAA contrast matrices, CSS class/icon symbol integrity, UI kit reuse, and zero hardcoded hex/dingbats recursively across `internal/webui/assets/js/**/*.js` (including split `panels/*.js` and `actions/*.js`).
  - `node scripts/check_storybook_coverage.mjs`: Enforces **100.0% Storybook component coverage** (`>= 120/120` exported UI components across 34 story files, following ES module barrel re-exports in `render_center.js` and `render_profile.js` into `panels/*.js`).
  - `node --test webui-tests/unit/*.test.mjs`: Runs the full WebUI unit test suite, including `<800 LOC` decomposition guards on `panels/*.js` and `actions/*.js`, command schema contract parity against `internal/sim/command_schema_gen.go`, EN/RU localization parity, and `v4.0.0` security/protocol/Electron shell contracts (`onSidecarStatus`, `onMaximizedChange`, canceled `saveTextFile`/`exportPDF` handling).
  - Go server query/action parity: `internal/server/queries_actions*.go` split handlers validated alongside `internal/webui` `embed.FS` compilation via `go test -race ./internal/server/... ./internal/webui/...`.

## 4. GitHub Actions CI & Release Supply Chain (`.github/workflows/verify.yml`, `.github/workflows/release.yml`)

Stages with explicit `needs:` dependencies and job timeouts (`timeout-minutes`):
- `lint` (`gofumpt`, `go vet`, pinned `golangci-lint v2.16.0` + `depguard`)
- `vulncheck` (`go tool -modfile=tools.mod govulncheck ./...`)
- Sharded race & coverage matrix + `coverage-gate` (merges coverage shards and enforces `scripts/coverage_thresholds.json`)
- `determinism-and-soak` (`-count=5` determinism; soak runs once in `test-sim-heavy`)
- `tui-visual-shots` (generates headless TUI PNG artifacts and uploads via `actions/upload-artifact`)
- `build-and-smoke` (3-OS native smoke checks for `--version`, `--licenses`, and `--headless-sim=24`)
- `release.yml`: `build-all` cross-compiles all 6 platform archives once on `ubuntu-latest`, `smoke` validates native execution on Linux/macOS/Windows, and `publish-release` generates CycloneDX SBOM, signs `SHA256SUMS.txt` keyless with Cosign, attaches `actions/attest-build-provenance`, and publishes immutable release assets (`overwrite_files: false`).
