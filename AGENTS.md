# Birthseed Repository Engineering Rules (`AGENTS.md`)

These rules apply automatically to all agents operating inside this Birthseed repository root.

---

## 1. Strict Acyclic Package DAG (Enforced by `golangci-lint` `depguard`)

Never violate the unidirectional dependency graph:

1. `internal/kernel` — **Zero internal imports**. Defines universal entities, indexes, contracts, 128-bit ledger, PRNG, event bus, `WorldCatalog`, `CommandEnvelope`, `SnapshotEnvelope`, `ComponentCodec`, and `TextRef`.
2. `internal/i18n` — **Zero internal imports**. CLDR `en`/`ru` pluralization, `TextRef` rendering, and pure Metric/Imperial unit formatters (`units.go`).
3. `internal/config` — **Zero internal imports** (stdlib + `gopkg.in/yaml.v3` only). Persistent `~/.config/birthseed/config.yaml` schema, XDG resolution, normalization, and atomic save. Consumed strictly by `cmd/birthseed` and `internal/tui` (never by `kernel`, `systems/*`, or `sim`).
4. `internal/domain/modern` — Imports ONLY `internal/kernel`. Shared typed domain component structs and event payloads.
5. `internal/statsdb` — Imports ONLY `internal/kernel`. Wage/wealth samplers and exact `uint64` Vose Alias.
6. `packs` — Imports ONLY `internal/kernel`, `internal/i18n`, `gopkg.in/yaml.v3`. Layered loader, `SimPackHash`/`LocaleHash`, `packcheck`.
7. `internal/systems/*` — Imports ONLY `internal/kernel`, `internal/domain/modern`, `internal/statsdb`. **Systems NEVER import each other, `yaml.v3`, `i18n`, `storage`, or `sim`.**
8. `internal/storage` — Imports ONLY `internal/kernel`, `modernc.org/sqlite`. **NEVER imports `internal/sim`.**
9. `internal/sim/wire` — Imports ONLY `internal/kernel`. Transport-safe DTOs (`MoneyDTO` strings, sequenced `TickDelta`).
10. `internal/sim` — Orchestrator. Wires `kernel`, `domain/modern`, `packs`, `systems/*`, `storage`, `statsdb`, `i18n`, `wire`.
11. `internal/server` — Headless JSON-RPC 2.0 / WebSocket / Stdio server. Imports ONLY `internal/sim`, `internal/sim/wire`, `internal/kernel` (strictly zero `internal/tui`, `internal/systems/*`, `internal/domain/*`, `internal/storage`, or `packs` imports).
12. `internal/webui` — Thin-client embedded Desktop Companion GUI (`//go:embed assets/*`). Imports ONLY stdlib + `internal/server` (strictly zero `internal/sim`, `internal/tui`, `internal/systems/*`, `internal/domain/*`, `internal/storage`, or `packs` imports).
13. `internal/tui` & `cmd/*` — Imports ONLY `internal/config`, `internal/sim` (incl. `SimClient`, `PackLoadConfig`, and `TimelineArchive` persistence facade), `internal/sim/wire`, `internal/server` / `internal/webui` (`cmd/birthseed` only), `internal/kernel` read types, `internal/i18n`, Bubble Tea / Lipgloss / `x/ansi` (strictly zero `internal/domain/*` or `internal/storage` imports in non-test code).

---

## 2. Determinism & Simulation Invariants

- **Zero unsorted `map` iteration** in any simulation, serialization, or index-rebuild code path. Always iterate ID-sorted slices.
- **Zero global `math/rand` calls**. Route all randomness through `kernel.RNG` (`*rand.PCG` with binary-backed JSON codec) or `SplitRNG(worldSeed, domainTag, cityID, tick)`.
- **128-bit fixed-point arithmetic**: All `Amount` multiply-divide operations use `math/bits.Mul64/Div64` with explicit overflow checks.
- **Ledger Conservation**: Every tick ends with `Ledger.VerifyConservation()`. Integer redenomination residuals post to `RedenominationRounding`.
- **Two-Phase Commands**: Every player mutation implements `Plan(readView) (ActionPlan, error)` (pure read-only, zero RNG touch) and `Execute(state, rng, plan)`. Verified by `Plan.GuaranteedDeltas == Execute` tests.
- **Language-Agnostic State**: Never store translated prose in `WorldState`, `Chronicle`, or `Modifier.Source`. Store `TextRef{Key, Params}` and `DefID`s; render via `internal/i18n` strictly at UI/export boundaries.

---

## 3. UI, Russian `i18n` & Terminal Safety

- **Ban `len()`, `s[:n]`, and `fmt.Sprintf("%Ns")` for terminal layout**. Use `lipgloss.Width`, `ansi.StringWidth`, and `ansi.Truncate` (`github.com/charmbracelet/x/ansi`).
- **Cyrillic ЙЦУКЕН parity**: All single-key hotkeys pass through `keymap.go`'s Cyrillic-to-QWERTY normalizer; critical actions also have layout-independent bindings (`Space`, `Ctrl+P`, `F1`, Arrows/Tab/Enter).
- **Visual Verification Gate**: Any UI change requires headless `internal/tui/layout_test.go` passing AND fresh `make shots` PNGs visually inspected via `read_file`.

---

## 4. Iteration Workflow, Coverage & Git Hygiene

- Use repo-local role skills under `.agents/skills/` (`worldline-orchestrator`, `worldline-blind-tester`, `worldline-kernel-dev`, `worldline-economist-auditor`, `worldline-playthrough-qa`, `worldline-tui-screenshot`).
- Operate in isolated feature branches / Git worktrees (`.worktrees/<branch>`) for all code and pack work; keep commits small, atomic, and formatted with Conventional Commits (zero AI attribution trailers).
- **Direct `main` Persistence for Roadmap & Design Docs**: Whenever the user requests adding, updating, or reorganizing items in `docs/architecture/ROADMAP.md` (or archiving verified design/research specifications under `docs/`), commit and push those documentation updates directly on `main` immediately so zero decisions are lost; resolve any rare doc conflicts when merging active feature branches.
- **CI-First Two-Step Release Tagging (Zero Superseded Tags / No Backports)**: NEVER push `main` and a release tag `vX.Y.Z` simultaneously. Always push `main` first (`git push origin main`), wait for remote `CI (main)` (`ci.yml`) to finish `success` on that exact commit SHA, and only then create and push the signed tag via `./scripts/tag_release.sh vX.Y.Z --push` (which refuses to tag unless GitHub `CI` is green on `HEAD`, `SimVersion` and `CHANGELOG.md` match, and the tag does not already exist). Keep release history strictly forward-only (`vX.Y.Z` -> next minor/patch) without rewriting published tags or backporting superseded tags.
- Every commit MUST pass `make check` including per-package statement coverage thresholds and CI shard completeness (`TestVerifyWorkflowCoversAllGoPackages`):
  - `internal/kernel`: `>= 90%`
  - `internal/config`, `internal/statsdb`, `internal/i18n`, `internal/storage`, `packs`, `internal/systems/*`, `internal/sim`, `internal/server`, `internal/webui`: `>= 85%`
  - `internal/tui`: `>= 75%`
  - `cmd/birthseed`: `>= 70%`
- Update `CHANGELOG.md` under `[Unreleased]` for every user-visible change.

---

## 5. Strict Empirical & Verified-Data Grounding

- **Mandatory Live Verification**: When reporting project status, subagent progress, test results, coverage, or current game behavior, ALWAYS inspect real local files, git history, transcripts, or live tool outputs first. Never extrapolate, guess, or invent progress, active processes, or unshipped features.
- **Research-First Decision Protocol**: Before proposing mechanics, balance tweaks, or roadmap changes, check `docs/architecture/ROADMAP.md`, inspect relevant codebase files, consult or launch read-only domain research subagents when needed, and ground design choices in real verified data.
- **Empirical Data for Simulation Design**: Every probability, demographic weight, salary curve, tuition ratio, tax bracket, mortality hazard, crime rate, visa refusal rate, or macroeconomic parameter MUST be grounded in verified primary open datasets (UN WPP, ILO, OECD, World Bank, Eurostat, BLS, U.S. Census/CDC/BJS/FRED/NCES) or explicitly marked as a gameplay-calibrated deviation in `docs/engineering/PROBABILITY_CALIBRATION.md` with rationale.
- **Zero Fabrication**: Never invent file paths, CLI flags, APIs, statistics, citations, or URLs. If verified data is unavailable or inconclusive, state that explicitly (`"Insufficient verified data available."`) instead of guessing.
- **Evidence Trail**: Cite exact local file paths (`file://` links with line numbers where relevant) for codebase claims and primary authoritative sources for external domain data.

---

## 6. Strict TUI ↔ Desktop Feature Parity Rule (Zero Single-Client Drift)

- **Mandatory Dual-Client Delivery**: Every player-facing feature, tab/subtab, modal, interactive control, simulation command (`sim.Cmd*`), query view (`query.*`), `LaunchOptions` field, or user preference (`config.Config` / `wire.SessionPrefsDTO`) MUST be implemented and tested in **BOTH** the TUI (`internal/tui`) and Desktop/WebUI (`internal/server` + `internal/webui` + `desktop/electron`) within the same release iteration.
- **Explicit Allowlist Only for Platform-Native Exceptions**: Only strictly platform-native capabilities (e.g., terminal ASCII/Nerd-Font/mouse toggles in TUI; WebAudio procedural soundscape, Electron native file/PDF dialogs, and Steamworks bridge in Desktop) may exist in a single client, and each exception MUST be documented in `docs/engineering/TUI_DESKTOP_PARITY_AND_PLAYTEST_MASTER_LOG.md` (and the automated parity test allowlist once `v2.23.2` lands).
- **No Read-Only Stubs or Raw JSON Fallbacks**: Never ship a feature as interactive controls in one client and a read-only summary or raw `{}` JSON textarea in the other. Every actionable domain panel must expose direct, localized, form-driven controls in both clients.
- **Dual-Client Verification Gate**: Any PR adding or modifying player-facing mechanics MUST pass Go tests (`make check`), TUI tests/screenshots, WebUI JS unit + Chromium E2E (`>= 80%` V8 line coverage), and real-Electron Desktop E2E tests before merging.
