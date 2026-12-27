# Tech Stack & Architectural Approaches

## Runtime & Language

- **Language**: Go `1.27+` (pinned via `go.mod` & `mise.toml`), zero CGO (`CGO_ENABLED=0`) for single-binary cross-platform portability.
- **PRNG**: Standard library `math/rand/v2` (`*rand.PCG`) with binary state marshaling.
- **Compression & Hashing**: Standard library `compress/gzip` (`BestSpeed`), `crypto/sha256`, `math/bits` (128-bit arithmetic).

## Core Dependencies (Minimal & Audited)

| Package | Role | Boundary |
| :--- | :--- | :--- |
| `gopkg.in/yaml.v3` | Strict YAML scenario pack & user config decoding (`KnownFields(true)`) | `packs`, `internal/i18n`, `internal/config` only |
| `modernc.org/sqlite` | Pure-Go SQLite (WAL, CTE lineage, migrations, zero CGO) | `internal/storage` only |
| `github.com/charmbracelet/bubbletea` | Elm-architecture TUI runtime | `internal/tui`, `cmd/birthseed`, `tools/tuishot` |
| `internal/server` (pure stdlib) | JSON-RPC 2.0, RFC 6455 WebSocket & NDJSON Stdio server (split `queries_actions*.go` query/action handlers, strict Origin/bearer auth) | `internal/server`, `cmd/birthseed` |
| `internal/webui` (pure stdlib `//go:embed`) | Embedded `1440x900` Desktop Companion SPA (`--web`, zero-bundler ES modules decomposed into `<800 LOC` `panels/*.js` + `actions/*.js` behind thin barrels) | `internal/webui`, `cmd/birthseed` |
| `desktop/electron` (TypeScript + Electron) | Native Desktop Workstation shell with strict loopback-only CSP, ephemeral 256-bit bearer auth, `preload.ts` typed IPC (`onSidecarStatus`, `onMaximizedChange`, `saveTextFile`, `exportPDF`) | `desktop/electron` |
| `tools/wiregen` (pure stdlib `reflect`) | Generates MIT TypeScript wire contracts (`sdk/ts/birthseed-wire.d.ts`) | `tools/wiregen` |
| `github.com/charmbracelet/lipgloss` | Terminal layout, borders, `AdaptiveColor`, `Width` | `internal/tui`, `tools/tuishot` |
| `github.com/charmbracelet/bubbles` | Text inputs, viewports, spinners | `internal/tui` |
| `github.com/charmbracelet/x/ansi` | ANSI-aware `StringWidth` and `Truncate` (UTF-8/Cyrillic safe) | `internal/tui`, `packs/packcheck`, `tools/tuishot` |
| `github.com/muesli/termenv` | TrueColor terminal profile setup in headless captures | `tools/tuishot` |
| `golang.org/x/image` | Pure-Go TrueType monospace PNG rasterization (`png_render.go`) | `tools/tuishot` |

## Local Development & QA Toolchain

| Tool | Purpose |
| :--- | :--- |
| `go` (`1.27+`, `mise.toml`) | Build, race detector (`-race`), coverage, benchmarks |
| `gofumpt` | Strict canonical Go formatting |
| `golangci-lint` | Static analysis + `depguard` compile-time package DAG enforcement |
| `git` + `gh` | Worktree isolation, Conventional Commits, GitHub PR automation |
| Pure-Go `golang.org/x/image` (`tools/tuishot/png_render.go`) | Headless ANSI -> SVG & pure-Go PNG rasterization in `tools/tuishot` |
| `node` + `npm` (`scripts/check_design_system.mjs`, `scripts/check_storybook_coverage.mjs`) | Zero-violation design-system gate, 100% Storybook component coverage gate (120/120 components), and WebUI/Electron unit & Playwright E2E suites |
| `/usr/bin/spectacle` | Optional live desktop terminal capture on KDE Plasma Wayland |

## Engineering Approaches

1. **Interface-Per-Boundary & Acyclic DAG**: Enforced statically via `.golangci.yml` `depguard`.
2. **Blind TDD Red-Green-Refactor**: Interface contracts and adversarial tests written before implementations; every fixed defect ships with a regression test proven to fail against broken code.
3. **Whole-Graph Round Trips**: Serialization codecs and index rebuilds verified for byte-identical fixed-point idempotency.
4. **Stock-Flow Consistency (SFC)**: All economic systems close money flows against explicit clearing entities (`AggregateHousehold`, `GovernmentTreasury`, `CapitalMarketsPool`, `FXLiquidityPool`, `RedenominationRounding`).
5. **Two-Phase Commands (`Plan` / `Execute`)**: Previews and executions share identical pure calculators with contract tests verifying parity, exposed via schema-driven WebUI forms (`renderCommandSchemaForm` supporting `int`, `float`, `money_minor`, `entity_id`, `enum`, and `bool`).
6. **Modular Decomposition (`<800 LOC`) & Protocol Hardening (`v4.0.0`)**: Giant Go server handlers (`internal/server/queries_actions*.go`) and WebUI modules (`panels/*.js`, `actions/*.js` behind thin barrels `render_center.js`, `render_profile.js`, `actions.js`) are split into cohesive single-responsibility files, paired with Electron `contextIsolation`, loopback-only CSP/Origin checks, sidecar crash-recovery notifications, and explicit save/export confirmation checks.
