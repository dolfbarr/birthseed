# CI/CD & Code Quality Gates

## 1. Local Quality Gate (`make check`)

Every commit and PR must pass `make check`, which executes in strict order:

1. **Formatting (`make fmt-check`)**: `gofumpt -l .` must output zero files.
2. **Vet & Linter (`make lint`)**:
   - `go vet ./...`
   - `golangci-lint run ./...` using `.golangci.yml`, including **`depguard`** rules that reject any import violating the Acyclic Package DAG.
3. **Race Tests (`make test`)**: `go test -race ./...`.
4. **Determinism Multi-Run (`make determinism`)**: `go test -race -count=5 ./internal/sim -run TestDeterminism` (when `internal/sim` exists).
5. **Per-Package Coverage Gate (`make cover`)**: Runs `scripts/check_coverage.sh` over `go test -coverprofile=coverage.out ./...`.

## 2. Per-Iteration Statement Coverage Thresholds

Enforced on **every iteration** via `scripts/check_coverage.sh` (only packages present in the repo are evaluated, failing immediately if any existing package drops below its floor):

| Package Scope | Minimum Coverage |
| :--- | :--- |
| `worldline/internal/kernel` | **90.0%** |
| `worldline/internal/i18n` | **85.0%** |
| `worldline/internal/statsdb` | **85.0%** |
| `worldline/internal/storage` | **85.0%** |
| `worldline/packs` | **85.0%** |
| `worldline/internal/systems/...` | **85.0%** |
| `worldline/internal/sim` | **85.0%** |
| `worldline/internal/tui` | **75.0%** |
| `worldline/cmd/worldline` | **70.0%** |

## 3. Soak, Scale, Playthrough & Visual Gates

- **Soak Gate (`make soak`)**: `TestSoak100Years` and `TestSoakActiveBot100Years` (10 seeds x 1,200 ticks, zero panics, zero NaNs/Infs, strict `VerifyConservation()`, forced hyperinflation redenomination).
- **Scale Benchmark (`make bench`)**: `BenchmarkScale100RegionsWithSQLite` targeting `< 10ms/tick` with 100 regions, 1,000 actors, 10,000 active modifiers, batched SQLite writes, and async keyframes.
- **Playthrough Gate (`make playthrough`)**: Scripted 4-scenario multi-year QA suite outputting telemetry and diaries under `docs/playthroughs/`.
- **Visual TUI Screenshot Gate (`make shots`)**: Headless `tools/tuishot` generates real-app PNGs across `en`/`ru` and `120x36`/`100x30`/`80x24`; every PNG is visually inspected before closing any UI PR.

## 4. GitHub Actions CI (`.github/workflows/ci.yml`)

Stages with explicit `needs:` dependencies (nothing built twice):
- `lint` (`gofumpt`, `go vet`, `golangci-lint` + `depguard`)
- `test-and-coverage` (`go test -race`, `packcheck`, `scripts/check_coverage.sh`)
- `determinism-and-soak` (`-count=5` determinism, 100-year soak)
- `tui-visual-shots` (generates headless TUI PNG artifacts on UI changes and uploads via `actions/upload-artifact`)
