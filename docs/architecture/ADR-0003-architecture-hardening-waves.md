# ADR-0003: Three-Wave Architecture Hardening Program (`v1.0.7`, `v1.0.8` & Pre-`v2.0.0`)

- **Status**: Implemented (shipped across `v1.0.7`–`v1.0.9`; extended by `ADR-0005`–`ADR-0007` — historical checklist preserved below)
- **Date**: 2026-12-20
- **Scope**: `Makefile`, `.github/workflows/`, `.golangci.yml`, `internal/kernel`, `internal/sim`, `internal/sim/wire`, `internal/tui`, `internal/systems/*`, `packs`, `tools/tuishot`, `tools/ingest`, `docs/`

---

## 1. Context & Verified Baseline (`v1.0.6`)

A read-only architectural audit of Birthseed at `v1.0.6` (`590` Go files / `269,583` Go LOC + `19` YAML files / `28,558` YAML LOC) surfaced concrete structural bottlenecks across five areas while confirming core simulation determinism (20 phase-sorted systems, zero goroutines and zero non-logging `time.Now()` calls in `kernel`/`systems`/`sim`, WAL-split SQLite `TimelineStore` with Btrfs `FS_NOCOW_FL` and 64 MiB snapshot decompression cap):

1. **Package DAG Drift & God-File Sprawl**
   - `AGENTS.md §1` restricts `internal/tui` to `config`, `sim`, `sim/wire`, `kernel` read types, `i18n`, and Bubble Tea/Lipgloss. In practice, **24 non-test files** in `internal/tui` import `internal/domain/modern`, **3 files** (`model.go:23`, `diff.go:17`, `snapshot_cache.go:8`) import `internal/storage`, and `internal/tui` accesses `Engine.State` directly in **104 call sites** across 15 files (`model.go`: 57).
   - `.golangci.yml` lacks `depguard` rules for `internal/tui`, `cmd/*`, and `packs/`; `systems_isolation` (`L104-L120`) does not deny sibling `birthseed/internal/systems/`, `internal/config`, `internal/chronicle`, or `internal/sim/wire`.
   - **53 non-test Go files** exceed 1,000 LOC: `internal/sim/queries.go` (`7,825`), `internal/sim/commands_modern.go` (`6,191`), `internal/tui/model.go` (`5,315`, `type Model struct` spans `318` lines with **41 `Show* bool` flags** alongside `modal_stack.go` `1,245`), `tools/tuishot/main.go` (`5,276`), `internal/sim/autopilot_surfaces.go` (`3,786`), `internal/sim/queries_actions.go` (`3,338`), and `internal/systems/household/system.go` (`2,882`). `18` copies of `clamp`/`clampFloat`/`clampVal` are duplicated across `internal/systems/*`.
2. **Test Speed, CI Redundancy & Unpinned Supply Chain**
   - `make check` runs `go test -race ./...` and then invokes `scripts/check_coverage.sh`, which re-runs the entire test suite under `-race -covermode=atomic` (invalidating the build cache and running `tools/tuishot` ~220–258s and `tools/balance` ~198s twice; ~9 minutes per local check).
   - Zero `testing.Short()` or `//go:build` gates exist (`0` hits), leaving no fast inner development loop.
   - CI runs `CaptureAllShots()` three times per run (`tuishot_test.go` x2 under `-race` + `make shots`), runs `TestSoak`/`TestDeterminism` twice, builds 6 unused binaries in `verify.yml` then rebuilds all 6 in `release.yml` (including native `macos-latest` builds that timed out on `v1.0.4` despite `CGO_ENABLED=0`).
   - CI invokes unpinned `gofumpt@latest`, `golangci-lint version: latest`, and `govulncheck@latest`; jobs have no `timeout-minutes`; `release.yml` sets `overwrite_files: true` and publishes no build provenance attestation, SBOM, or artifact signatures.
3. **Repo Bloat & Documentation Drift**
   - **375 generated PNGs** are tracked in `docs/playthroughs/screenshots/` (~50 MB at HEAD, 63 commits; `.git` ~855 MiB) and read by zero tests.
   - `graphify-out/`, `skills/`, and `.graphifyignore` are missing from `.gitignore`; a stray `~/` directory exists at the repo root; 58 specs in `docs/design/` have no index; ~59 docs, `AGENTS.md`, `CICD_AND_QUALITY_GATES.md`, and `.agents/skills/worldline-*` still reference `Worldline` / `cmd/worldline`.
4. **Data-Flow Inversion & `SimPackHash` Blind Spot**
   - Over 8,000 LOC of world/reference tables live as Go literals (`fullearth*.go` `2,722`, `heritage.go` `1,805`, `tuition_tiers.go` `1,781`, `names.go` `1,669`, `religion.go` `1,010`). `tools/ingest` generates `worlddata.sqlite` *from* Go memory (`DefaultFullEarthDataset`), `packs/packcheck_sync.go` (`748 LOC`) guards duplicate drift against `geography.yaml`, and `SimPackHash` hashes YAML only.
5. **Hardcoded Bilingual Prose & Substring Error Matching**
   - **7,927 Go lines** contain Cyrillic across 122 non-test files, **575** inline `if ru` / `lang == "ru"` branches span 88 files, `bilingualRef(en, ru)` hardcodes strings in `internal/sim/commands.go:39`, and `internal/sim/error_l10n.go` (`1,436 LOC`) relies on **512 `strings.Contains(lower, ...)`** matches against English error strings—bypassing `LocaleHash` and blocking additional languages.

---

## 2. Resolved Architectural Decisions

All six decision branches were aligned interactively before implementation:

### D1. Phased ROI Rollout & Roadmap Sequencing
- **Wave 1 (`v1.0.7`)** and **Wave 2 (`v1.0.8`)** execute immediately before `v1.1.0` (`Medicine, Surgery & Law`) so all `v1.1.0+` feature work benefits from fast single-pass verification, strict DAG enforcement, `SimClient`, the typed modal stack, and decomposed `sim`/`tui` files.
- **Wave 3 (`v1.0.9` / Pre-`v2.0.0`)** runs as the preparatory cycle before `v2.0.0` (Mod Pack SDK & Wire JSON-RPC/WS Server), or may be pulled forward earlier if desired.

### D2. Wave 1.1 — Retiring 375 Tracked PNGs + Adding ANSI/Text Golden Diffs
- Remove the 375 generated PNGs from `docs/playthroughs/screenshots/` via `git rm` and ignore that directory in `.gitignore` **without rewriting Git history** (preserving existing SSH-signed `v1.0.0`–`v1.0.6` tags and avoiding public force-pushes).
- Keep `make shots` for local visual QA and CI artifact uploads; keep only the 8 curated frameless PNGs under `site/assets/shots/`.
- Add **10–20 canonical lightweight ANSI/text golden frames** (`testdata/tui_golden/`) verified in `go test` so TUI layout regressions are caught deterministically with readable line diffs instead of uninspected binary PNG bloat.

### D3. Wave 1.2 — Test Velocity, CI Deduplication, Tool Pinning & Supply-Chain Hardening
- **Single-pass `make check`**: Run `go test -race -covermode=atomic -coverprofile=coverage.out ./...` once and feed `coverage.out` directly to `scripts/check_coverage.sh` (eliminating double execution of the full suite).
- **Fast inner loop**: Add `testing.Short()` skips to heavy Monte Carlo / calibration / full-shot tests and expose `make test-fast` (`go test -short ./...`). Shrink `tools/tuishot` unit tests to a focused representative subset without `-race` (keeping full capture in the dedicated `shots` CI job), and drop the duplicate `TestSoak`/`TestDeterminism` invocation from `verify.yml`.
- **Reproducible toolchain**: Pin `gofumpt` and `govulncheck` via Go `tool` directives in `go.mod`, pin an explicit `golangci-lint` release version in `verify.yml`, and commit `mise.toml` for local/CI parity.
- **Supply-chain hardened `release.yml`**:
  - Cross-compile all 6 targets once on `ubuntu-latest` (`CGO_ENABLED=0`), injecting commit SHA and build timestamp via `-ldflags`.
  - Run native OS smoke tests (`linux`, `darwin`, `windows`) against the built artifacts with explicit `timeout-minutes: 20` on every job.
  - Set `overwrite_files: false` to make published release assets immutable.
  - Publish GitHub native `actions/attest-build-provenance`, CycloneDX SBOM, and keyless Sigstore Cosign signatures on `SHA256SUMS.txt` (via GitHub OIDC `id-token: write`, requiring zero stored secrets or paid certificates).

### D4. Wave 1.3 — `depguard` Hardening & Repository Hygiene
- Close all clean DAG rules immediately in `.golangci.yml`:
  - `systems_isolation`: deny `birthseed/internal/systems/`, `birthseed/internal/config`, `birthseed/internal/chronicle`, and `birthseed/internal/sim/wire`.
  - Add `packs_isolation`, harden `domain_modern_isolation` (deny `i18n`, `tui`, `config`, `statsdb`, `yaml.v3`, `sqlite`), and add `cmd_isolation`.
- **TUI ratchet in Wave 1 (`v1.0.7`)**: Remove all 3 `internal/storage` imports from `internal/tui` (`model.go`, `diff.go`, `snapshot_cache.go`) behind `internal/sim` facade methods immediately; add `tui_isolation` in `.golangci.yml` banning `storage`, `systems`, `packs`, `yaml.v3`, and `sqlite`; add an AST ratchet test capping the 24 existing `internal/domain/modern` imports in `internal/tui` (zero new files allowed) until Wave 2 deletes the remaining 24 and bans `internal/domain/modern` in `depguard`.
- **Repo & doc hygiene**: Add `graphify-out/`, `skills/`, and `.graphifyignore` to `.gitignore`; delete the stray `~/` root directory; add `docs/design/INDEX.md` with spec status tracking; sweep stale `Worldline`/`cmd/worldline` references across `AGENTS.md`, `CICD_AND_QUALITY_GATES.md`, and `.agents/skills/`.

### D5. Wave 2 (`v1.0.8`) — `SimClient` Wire Boundary & In-Package Decomposition
- **Strict `SimClient` facade**: Introduce a narrow `SimClient` interface (with an in-process adapter wrapping `*sim.Engine`) consumed by `internal/tui`. Eliminate all **104 direct `Engine.State` accesses** and all **24 `internal/domain/modern` imports** in `internal/tui`; all queries, previews, commands, and turn advances exchange only `internal/sim/wire` DTOs and read-only `internal/kernel` types. Lift `internal/domain/modern` into `tui_isolation` deny list in `.golangci.yml` and remove the temporary Wave 1 ratchet test.
- **In-package decomposition (preserving public APIs)**:
  - `internal/tui`: Replace the 41 `Show* bool` flags and scattered modal cursors on `tui.Model` with a typed `Overlay` stack (`ID()`, `HandleKey`, `HandleWheel`, `Render`) and split `model.go` (`5,315 LOC`) into cohesive files (`model_update.go`, `model_keys.go`, `model_commands.go`, `model_launch.go`); migrate `tools/tuishot` and TUI tests to explicit `OpenModal`/`CloseModal` helpers.
  - `internal/sim`: Split `queries.go` (`7,825 LOC`) and `commands_modern.go` (`6,191 LOC`) into `<800 LOC` domain-sliced files inside `package sim`; eliminate `json.Unmarshal` in hot query paths (`EstimateCommandExtraMonths` and peers) by using typed query/plan helpers.
  - `internal/kernel`: Add `internal/kernel/math.go` (`Clamp`, `ClampInt`) and remove all 18 duplicated `clamp*` helpers across `internal/systems/*`.
- **Measure-first conservation optimization**: Benchmark `Ledger.VerifyConservation()` via `make bench` (100 regions / 1,000 actors / 10,000 modifiers); optimize only if it exceeds 5% of tick time, while unconditionally preserving per-tick conservation verification.

### D6. Wave 3 (Pre-`v2.0.0`) — YAML Single Source of Truth & Two-Stage `l10n` Ratchet
- **YAML Single Source of Truth + Complete `SimPackHash`**:
  - Migrate world and reference tables (`fullearth*.go`, `religion.go`, `tuition_tiers.go`, `heritage.go`, `names.go`) into `//go:embed` YAML files under `packs/modern-2026/`.
  - Include all migrated tables in `SimPackHash` so every simulation-affecting table change updates the deterministic fingerprint.
  - Remove Go literal duplicates and retire `packs/packcheck_sync.go`; flip `tools/ingest` so ETL generates/updates the canonical YAML files (with `worlddata.sqlite` as an optional derived artifact).
- **Two-stage `l10n` ratchet**:
  - **Wave 3a**: Replace all 512 `strings.Contains(lower, ...)` branches in `internal/sim/error_l10n.go` with typed error codes (`ActionBlockedError.Code` / sentinel codes) mapped to `packs/*/locale/*.yaml`, remove `bilingualRef(en, ru)` from `commands.go`, and add an AST test forbidding new Cyrillic string literals or `bilingualRef` calls in Go (exempting `internal/i18n/rumorph` morphology tables).
  - **Wave 3b**: Migrate the remaining 575 inline `if ru` / `lang == "ru"` prose branches across `internal/sim` and `internal/tui` file-by-file into `packs/modern-2026/locale/{en,ru}.yaml`, tightening the AST ratchet list to zero.

---

## 3. Edge Cases, Guardrails & Compatibility Contracts

- **Immutable Golden Save Compatibility (`testdata/golden/v1.0.0/`)**: Never modify `testdata/golden/v1.0.0/*`. When Wave 3 expands `SimPackHash` to cover migrated world/reference YAML tables, `LoadSnapshot` and golden-migration tests must keep loading `v1.0.0` snapshots cleanly across version boundaries (explicitly verifying cross-version `SimPackHash` migration policy without weakening same-version replay hash enforcement).
- **No History Rewrites**: Signed release tags `v1.0.0`–`v1.0.6` stay intact; PNG retirement uses forward `git rm` + `.gitignore` only.
- **No Dual Modal Authority**: During Wave 2 (`v1.0.8`), delete all 41 `Show* bool` fields rather than mirroring them beside the `Overlay` stack, preventing Z-order and close-state desynchronization.
- **Cosign & Provenance Failure Modes**: Keyless Cosign signing requires `id-token: write` scoped strictly to the release publishing job; `verify.yml` keeps read-only permissions.
- **Rollback**: Each wave lands on an isolated feature worktree/branch (`feat/v1.0.7-...`, `feat/v1.0.8-...`, `feat/v1.0.9-...`), keeping every release independently revertible without breaking prior saves.

---

## 4. Implementation Checklist

### Wave 1 — `v1.0.7`: Test/CI Velocity, Supply-Chain Hardening, `depguard` & Repo Hygiene
- [ ] Unify `make check` into a single `-race -covermode=atomic` pass feeding `scripts/check_coverage.sh`; centralize coverage thresholds.
- [ ] Add `testing.Short()` gates to heavy MC/calibration/capture tests and add `make test-fast` (`go test -short ./...`).
- [ ] Shrink `tools/tuishot` unit tests to a fast subset; remove duplicate `TestSoak`/`TestDeterminism` runs and unused build artifacts from `verify.yml`.
- [ ] Pin `gofumpt` and `govulncheck` via `go.mod` `tool` directives, pin exact `golangci-lint` version in `verify.yml`, and commit `mise.toml`.
- [ ] Refactor `release.yml`: single `ubuntu-latest` `CGO_ENABLED=0` build for all 6 targets with `-ldflags` commit/date, native smoke tests (`timeout-minutes: 20`), `overwrite_files: false`, `actions/attest-build-provenance`, CycloneDX SBOM, and keyless Cosign signing of `SHA256SUMS.txt`.
- [ ] Remove 375 tracked PNGs from `docs/playthroughs/screenshots/` via `git rm` + `.gitignore`; add 10–20 canonical ANSI/text golden frames under `testdata/tui_golden/` with regression diff tests.
- [ ] Harden `.golangci.yml` `depguard` rules (`systems_isolation`, `packs_isolation`, `domain_modern_isolation`, `cmd_isolation`, `tui_isolation`), remove the 3 `internal/storage` imports from `internal/tui` via `internal/sim`, and add an AST ratchet capping the 24 existing `internal/domain/modern` imports in `internal/tui`.
- [ ] Update `.gitignore` (`graphify-out/`, `skills/`, `.graphifyignore`), remove stray `~/`, add `docs/design/INDEX.md`, and complete the `Worldline` -> `Birthseed` sweep in `AGENTS.md`, `CICD_AND_QUALITY_GATES.md`, and `.agents/skills/`.

### Wave 2 — `v1.0.8`: `SimClient` Wire Boundary, Typed Modal Stack & `sim`/`tui` Decomposition
- [ ] Define narrow `SimClient` interface and in-process `*sim.Engine` implementation using only `internal/sim/wire` DTOs and read-only `internal/kernel` types.
- [ ] Migrate `internal/tui` onto `SimClient`, removing all 104 direct `Engine.State` accesses and all 24 `internal/domain/modern` imports; add `birthseed/internal/domain/` to `tui_isolation` deny rules and delete the temporary Wave 1 ratchet test.
- [ ] Replace the 41 `Show* bool` flags on `tui.Model` with a typed `Overlay` stack, split `internal/tui/model.go` by concern, and migrate `tools/tuishot` + TUI tests to explicit `OpenModal`/`CloseModal` helpers.
- [ ] Split `internal/sim/queries.go` and `internal/sim/commands_modern.go` into `<800 LOC` domain files inside `package sim` and eliminate `json.Unmarshal` in hot query paths (`EstimateCommandExtraMonths`).
- [ ] Extract `Clamp`/`ClampInt` into `internal/kernel/math.go` and remove the 18 duplicated `clamp*` copies across `internal/systems/*`.
- [ ] Benchmark `Ledger.VerifyConservation()` via `make bench` and optimize only if >5% of tick time while preserving per-tick conservation verification.

### Wave 3 — `v1.0.9` (Pre-`v2.0.0`): YAML Single Source of Truth & Two-Stage `l10n` Ratchet
- [ ] Migrate `fullearth*.go`, `religion.go`, `tuition_tiers.go`, `heritage.go`, and `names.go` into `//go:embed` YAML files under `packs/modern-2026/`, include them in `SimPackHash`, remove Go duplicates & `packs/packcheck_sync.go`, and update `tools/ingest` to emit canonical YAML.
- [ ] Verify `testdata/golden/v1.0.0` forward load compatibility across the expanded `SimPackHash`.
- [ ] **Wave 3a**: Replace all 512 `strings.Contains` matches in `internal/sim/error_l10n.go` with typed error codes mapped to `locale/*.yaml`, eliminate `bilingualRef(en, ru)`, and enforce an AST test blocking new Cyrillic literals in Go (excluding `internal/i18n/rumorph`).
- [ ] **Wave 3b**: Migrate the remaining 575 inline `if ru` / `lang == "ru"` prose branches in `internal/sim` and `internal/tui` into `packs/modern-2026/locale/{en,ru}.yaml` and tighten the AST ratchet to zero.

---

## 5. Verification & Acceptance Contract

Every wave must pass before merge and tag:
- **Fast loop (Wave 1+)**: `make test-fast` completes in `<30s` with zero failures.
- **Full quality & coverage gate**: `make check` (single-pass race + coverage thresholds across all 40 packages + `golangci-lint` with hardened `depguard` = `0 issues` + `gofumpt -l` empty).
- **Security & determinism**: `make vulncheck` (`No vulnerabilities found`), `go test -count=5 ./internal/sim -run TestDeterminism`, and `testdata/golden/v1.0.0` migration tests PASS.
- **TUI regression**: `testdata/tui_golden/` ANSI/text diff tests PASS + `internal/tui/layout_test.go` PASS + fresh visual check on `site/assets/shots/` if UI changed.
- **Balance & performance (Wave 2–3)**: `make bench` (`<10 ms/tick` SLA), `make calibrate-ci`, `make balance-strict`, and `make playthrough` PASS.
- **Release supply chain (Wave 1+)**: `release.yml` produces all 6 platform archives + `SHA256SUMS.txt` + Cosign signature + CycloneDX SBOM + GitHub provenance attestation (`gh attestation verify`).
