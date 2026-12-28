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
| `internal/webui` (pure stdlib `//go:embed` + strict TypeScript + Vite 8 + Tailwind CSS v4) | Embedded Desktop Companion SPA (`--web`) authored in strict TypeScript (`internal/webui/src/**/*.ts`, `allowJs: false`, `ADR-0006`), dual-pass compiled via Vite 8 into `internal/webui/assets/js/`, and styled via utility-first Tailwind CSS v4 (`design/tailwind.input.css <= 250 LOC` + `design/tailwind.theme.css` + `tw_classes.ts`, `ADR-0007`) | `internal/webui`, `design/`, `cmd/birthseed` |
| `desktop/electron` (Strict TypeScript + Vite 8 + Electron 35) | Native Desktop Workstation shell with strict loopback-only CSP, ephemeral 256-bit bearer auth, `preload.ts` typed IPC (`onSidecarStatus`, `onMaximizedChange`, `saveTextFile`, `exportPDF`), and `electron-builder` packaging verified by `scripts/verify_desktop_package.mjs` | `desktop/electron` |
| `storybook/` (Storybook 11 `@storybook/html-vite` + TypeScript) | Live component catalog (`storybook/stories/**/*.stories.ts`) covering `100.0%` of WebUI exported components with 8-theme, EN/RU, and font-scale switchers plus `@storybook/addon-a11y` | `storybook/` |
| `tools/wiregen` (pure stdlib `reflect`) | Generates MIT TypeScript wire & error contracts (`sdk/ts/birthseed-wire.d.ts`, `sdk/ts/birthseed-errors.ts`) and command schemas (`internal/sim/command_schema_gen.go`) | `tools/wiregen`, `sdk/ts/` |
| `github.com/charmbracelet/lipgloss` | Terminal layout, borders, `AdaptiveColor`, `Width` | `internal/tui`, `tools/tuishot` |
| `github.com/charmbracelet/bubbles` | Text inputs, viewports, spinners | `internal/tui` |
| `github.com/charmbracelet/x/ansi` | ANSI-aware `StringWidth` and `Truncate` (UTF-8/Cyrillic safe) | `internal/tui`, `packs/packcheck`, `tools/tuishot` |
| `github.com/muesli/termenv` | TrueColor terminal profile setup in headless captures | `tools/tuishot` |
| `golang.org/x/image` | Pure-Go TrueType monospace PNG rasterization (`png_render.go`) | `tools/tuishot` |

## Local Development & QA Toolchain

| Tool | Purpose |
| :--- | :--- |
| `go` (`1.27.5`, `mise.toml`) | Build, race detector (`-race`), fuzzing, coverage, benchmarks |
| `gofumpt` & `govulncheck` (`tools.mod`) | Strict canonical Go formatting and vulnerability scanning |
| `golangci-lint` (`v2.16.0`, `mise.toml`) | Static analysis, `depguard` compile-time package DAG enforcement, `dupl` (`threshold: 120`) |
| `pgregory.net/rapid` & `fast-check` | Property-based invariant testing across Go (`kernel`/`domain`/`sim`) and DOM-free WebUI logic (`make test-property`) |
| `tools/muttest` & `@stryker-mutator/core` | Go AST & compiled WebUI JS mutation testing (`make mutate-all`, `make mutate-diff`, zero surviving mutants policy) |
| `typescript` + `vite` (`v8`) + `tailwindcss` (`v4`) + `stylelint` | Strict TypeScript compilation (`ADR-0006`) and utility-first CSS compilation/linting (`ADR-0007`) |
| `storybook` (`v11`, `@storybook/html-vite`) | 100% WebUI component catalog, visual regression (`make test-visual`), and `axe-core` a11y (`make test-a11y-storybook`) |
| `ast-grep` (`@ast-grep/cli`), `knip`, `jscpd`, `dependency-cruiser` | Structural AST lint rules (`rules/ast-grep/`), dead-code/unused-export checks, copy-paste duplication (`0.5%` cap), and TS import boundary checks |
| `playwright` + `@axe-core/playwright` | Chromium WebUI E2E, real-Electron Desktop E2E, and automated accessibility verification |
| `git` + `gh` | `.worktrees/` isolation, Conventional Commits, SSH signing, GitHub PR & CI-first release automation |
| Pure-Go `golang.org/x/image` (`tools/tuishot/png_render.go`) | Headless ANSI -> SVG & pure-Go PNG rasterization in `tools/tuishot` |
| `/usr/bin/spectacle` | Optional live desktop visual capture on KDE Plasma Wayland |

## Engineering Approaches

1. **Interface-Per-Boundary & Acyclic DAG**: Enforced statically via `.golangci.yml` `depguard`.
2. **Blind TDD Red-Green-Refactor**: Interface contracts and adversarial tests written before implementations; every fixed defect ships with a regression test proven to fail against broken code.
3. **Whole-Graph Round Trips**: Serialization codecs and index rebuilds verified for byte-identical fixed-point idempotency.
4. **Stock-Flow Consistency (SFC)**: All economic systems close money flows against explicit clearing entities (`AggregateHousehold`, `GovernmentTreasury`, `CapitalMarketsPool`, `FXLiquidityPool`, `RedenominationRounding`).
5. **Two-Phase Commands (`Plan` / `Execute`)**: Previews and executions share identical pure calculators with contract tests verifying parity, exposed via schema-driven WebUI forms (`renderCommandSchemaForm` supporting `int`, `float`, `money_minor`, `entity_id`, `enum`, and `bool`).
6. **Strict TypeScript, Tailwind CSS v4 & Modular Decomposition (`v4.4.0`–`v4.8.1`)**: Go server handlers (`internal/server/queries_actions*.go`) and strict-TS WebUI modules (`internal/webui/src/panels/*.ts`, `actions/*.ts`, compiled via dual-pass Vite 8 to `internal/webui/assets/js/`) are split into cohesive single-responsibility files behind `depcruise`, `knip`, `jscpd`, and `ast-grep` guards, paired with Tailwind CSS v4 (`ADR-0007`), Electron `contextIsolation`, loopback-only CSP/Origin checks, sidecar crash-recovery notifications, and explicit save/export confirmation checks.
