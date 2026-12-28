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
12. `internal/webui` — Thin-client embedded Desktop Companion GUI (`//go:embed assets/*`, authored in strict TypeScript under `internal/webui/src/**/*.ts` and compiled via Vite 8 into `internal/webui/assets/js/**/*.js` per `ADR-0006`). Imports ONLY stdlib + `internal/server` (strictly zero `internal/sim`, `internal/tui`, `internal/systems/*`, `internal/domain/*`, `internal/storage`, or `packs` imports).
13. `internal/tui`, `cmd/*`, & `tools/*` (`tools/muttest`, `tools/wiregen`, `tools/balance`, `tools/ingest`, `tools/tuishot`) — `internal/tui` & `cmd/*` import ONLY `internal/config`, `internal/sim` (incl. `SimClient`, `PackLoadConfig`, and `TimelineArchive` persistence facade), `internal/sim/wire`, `internal/server` / `internal/webui` (`cmd/birthseed` only), `internal/kernel` read types, `internal/i18n`, Bubble Tea / Lipgloss / `x/ansi` (strictly zero `internal/domain/*` or `internal/storage` imports in non-test code).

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
- Every commit MUST pass `make check` (and `make verify` for full-stack changes) including uniform `>= 90.0%` per-package statement coverage thresholds (`scripts/coverage_thresholds.json`), CI shard completeness (`TestVerifyWorkflowCoversAllGoPackages`), and independent `>= 90%` V8 JS/TS line coverage (`scripts/check_js_coverage.mjs`):
  - **All Go packages** (`internal/*`, `packs`, `cmd/*`, `tools/*`): `>= 90.0%`
  - **WebUI** (`internal/webui/assets/js/**/*.js`, all compiled strict-TS runtime modules recursively from `internal/webui/src/**/*.ts`): `>= 90%`
  - **Electron** (`desktop/electron/dist/**/*.js`, independent per-package floor): `>= 90%`
- Update `CHANGELOG.md` under `[Unreleased]` for every user-visible change.

---

## 5. Strict Empirical & Verified-Data Grounding

- **Mandatory Live Verification**: When reporting project status, subagent progress, test results, coverage, or current game behavior, ALWAYS inspect real local files, git history, transcripts, or live tool outputs first. Never extrapolate, guess, or invent progress, active processes, or unshipped features.
- **Research-First Decision Protocol**: Before proposing mechanics, balance tweaks, or roadmap changes, check `docs/architecture/ROADMAP.md` and the empirical research archive (`docs/research/global_life_simulation/README.md`, incl. the commercial dataset vetting catalog `05_commercial_open_datasets_catalog.md`), inspect relevant codebase files, consult or launch read-only domain research subagents when needed, and ground design choices in real verified data.
- **Empirical Data for Simulation Design**: Every probability, demographic weight, salary curve, tuition ratio, tax bracket, mortality hazard, crime rate, visa refusal rate, or macroeconomic parameter MUST be grounded in verified primary open datasets (UN WPP, ILO, OECD, World Bank, Eurostat, BLS, U.S. Census/CDC/BJS/FRED/NCES) or explicitly marked as a gameplay-calibrated deviation in `docs/engineering/PROBABILITY_CALIBRATION.md` with rationale.
- **Zero Fabrication**: Never invent file paths, CLI flags, APIs, statistics, citations, or URLs. If verified data is unavailable or inconclusive, state that explicitly (`"Insufficient verified data available."`) instead of guessing.
- **Evidence Trail**: Cite exact local file paths (`file://` links with line numbers where relevant) for codebase claims and primary authoritative sources for external domain data.

---

## 6. Focused Companion TUI & Desktop-Only Command Allowlist (`ADR-0010`)

Governed by accepted [`ADR-0010`](docs/architecture/ADR-0010-v5x-tui-parity-and-desktop-allowlist-policy.md):

- **Two-Tier Client Surface Contract:**
  - **Tier-A (Core Playability & Systemic Loops):** Every core lifecycle, launch/quick-start/ironman/era, playback/autopilot, storylet/interrupt/opportunity, finance/tax/migration/legal/crime/politics/almanac command, `LaunchOptions` field, or `config.Config`/`wire.SessionPrefsDTO` setting MUST be implemented and tested in **BOTH** Desktop/WebUI (`internal/server` + `internal/webui/src/` + `desktop/electron`) and Terminal TUI (`internal/tui`, via direct modal or categorized Actions Hub `/` backed by `wiregen`).
  - **Tier-B (Visual-First / Multi-Pane Spatial Workstations):** Complex visual workstations (e.g., Stitch 5-tab Business Command Center micro-levers, 6-class Non-Residential CRE builder, interactive World Atlas overlays, pan/zoom virtualized `100+` Family Tree, Living-Town spatial inspector, `PortraitDNA` renderer) are Desktop-first and MUST be registered in the explicit machine-checked `DesktopOnlyCommands` allowlist with a non-empty rationale (`internal/server/parity_contract_test.go`, `TestTUIAndDesktopCommandParity` + `TestLaunchOptionsFieldParity` + `TestSettingsPrefsParity`).
- **Zero Accidental Drift & No Raw JSON Fallbacks:** Every non-internal production command MUST be reachable in Desktop WebUI with direct, localized, form-driven controls (never read-only stubs or raw `{}` JSON textareas). Any command missing from TUI without an explicit `DesktopOnlyCommands` entry (or any stale allowlist entry) is a CI failure.
- **Verification Gate:** Any PR adding or modifying player-facing mechanics MUST classify new commands as Tier-A or Tier-B (`DesktopOnlyCommands`) and pass Go tests (`make check`), TUI tests/golden frames (`>= 90.0%` coverage), WebUI JS unit + Chromium E2E (`>= 90%` V8 line coverage), and real-Electron Desktop E2E (`>= 90%` V8 line coverage) before merging.

---

## 7. Human-Readable Errors & Pre-Click Availability Contract (`UP-71`)

- **Zero Developer Error Leaks in Player UI**: Never surface raw Go `fmt.Errorf` strings, `err.Error()`, `sim:` prefixes, snake_case internal IDs (e.g. `unknown transition step`, `civic_party_not_found_or_banned`), or unlocalized English messages in player-facing UI (Desktop, WebUI, or TUI). Unexpected internal or protocol failures MUST return a friendly localized message to the UI while logging technical details strictly to `os.Stderr` or diagnostics logs.
- **Structured `ActionBlockedError` Codes**: Every `ActionBlockedError` MUST carry a pack-backed `Code` (`modern.err.*` present in both `en` and `ru` locale packs) or structured metadata (`Status`, `MinAge`/`MaxAge`, `RequiredMinor`/`RequiredCcy`, `CooldownMonths`, `PrereqKey` / bilingual `PrereqTextEN`+`PrereqTextRU`). Never rely on raw passthrough `unavailable_detail` strings.
- **Pre-Click Availability Gating (`T1` / `T2`)**: Gate interactive buttons and actions before the player clicks using `Engine.Preview` / shared availability projections:
  - **T1 (Hide)**: Hide structurally irrelevant controls (e.g., underage adult actions, inapplicable regimes, zero-land homestead controls).
  - **T2 (Disable + Localized Reason)**: When an action is relevant but blocked by an actionable resource, cooldown, or prerequisite, render it disabled with the exact localized reason (`Need $X`, `Retake in 4m`, `Coastal city required`) rather than letting the user click into an error toast.

---

## 8. Bidirectional Action Reachability Rule (`UP-69`)

- **Universal Command Palette / Action Center Discovery**: Every non-sandbox player-facing simulation command (`sim.Cmd*`) MUST be discoverable and executable through the Action Center / Command Palette in both Desktop and TUI (with typed, localized controls — never raw JSON payloads).
- **Semantic Direct-UI Home**: Every Action Center / Command Palette item MUST also have a semantic direct-UI home in its domain panel or modal (where reasonable) across BOTH Desktop and TUI so players never have to hunt through a flat command list for core life, finance, world, or social interactions.
- **Zero Orphan Drift**: Adding a new player command requires wiring both its Action Center entry and its direct-UI home (plus dual-client parity test coverage) in the same PR.

---

## 9. Stitch-First 1:1 Design & Display-First Modal Forms (`UP-19`, `UP-72`)

- **Stitch-First 1:1 Workflow**: Every new or redesigned Desktop screen, panel, modal, or control primitive MUST be designed and approved in **Google Stitch** for BOTH **Light Editorial** and **Obsidian Dark** themes using the canonical `design/tokens.json` / `design/tailwind.theme.css` / `design/DESIGN.md` design system BEFORE writing production TypeScript/Tailwind/HTML, and then implemented 1:1 in strict TypeScript (`internal/webui/src/**/*.ts`) using shared `ui_kit.ts` primitives and `tw_classes.ts` Tailwind v4 tokens (zero raw hexes, zero ad-hoc inline styles, zero layout shift).
- **Display-First Canvas, Modal/Drawer Forms (`UP-72` Hard Invariant):** Primary workspace panels (`.center-panel`) are strictly for scannable status display, KPIs, and clear primary CTAs — NEVER embed mutation `<select>`, `<input>`, `<textarea>`, or `<input type="range">` controls inline outside `<dialog>` modals (only explicitly marked read-only search/filter/sort controls carrying `data-filter-control="true"` are permitted inline). Open all multi-field mutation forms on demand inside focused, fixed-height modals or drawers (`scrollbar-gutter: stable`, right-aligned `[Cancel] [Primary]` footer).
- **Single-Source `ui_kit.ts` Control Reuse (`SYS-01`):** Always build KPI tiles (`kpi()`), badges (`badge()`), buttons (`button()`), compact disabled actions (`lockedAction()`), backend-gated actions (`gatedActionButton()`), empty tables/states (`emptyState()`), segmented controls (`segmentedControl()`), financial horizon bars (`horizonBar()`), info popovers (`infoPopover({ label, what, formula, improve })`), confirmation dialogs (`confirmDialog({ title, message })`), and `LocalizedText` unwrapping (`resolveText()`) via `internal/webui/src/ui_kit.ts` (compiled to `internal/webui/assets/js/ui_kit.js`) — never hand-roll divergent markup, legacy `2y` horizon bars, or raw `esc(x.label)` interpolation on `{ key, text }` DTOs.
- **Zero-Error Enabled Button Invariant (`PT-40` / CI Gate 10):** Every visible enabled action button across all 5 workspace domains MUST pass `sim.preview` precondition validation without emitting red error toasts. Structurally inapplicable actions (underage, zero debt, no parental leave, no sabbatical, no condition) MUST be hidden via `gatedActionButton()`; temporarily unaffordable or cooling-down actions MUST render disabled via `lockedAction()` with a concise non-overflowing label and full localized reason tooltip. Enforced permanently by `scripts/check_design_system.mjs`, `webui-tests/unit/command_payload_contract.test.mjs`, and `webui-tests/e2e/v310_ci_gates.spec.mjs`.

---

## 10. Storybook Component Catalog & Mandatory 100% Coverage Rule

- **Single Living Catalog (`storybook/`):** The authoritative visual reference and usage catalog for all Birthseed Desktop / WebUI primitives, tokens, icons, charts, shell chrome, modals, and domain panels lives in `storybook/` (`@storybook/html-vite`, rendering directly from compiled `internal/webui/assets/styles.css`, `icons.svg`, `design/tokens.json`, and WebUI modules authored in `internal/webui/src/{ui_kit,render_*}.ts` with live 8-theme, EN/RU locale, and font-scale toolbar switchers).
- **Inspect & Reuse First:** Before creating any new WebUI control, card, KPI tile, modal, SVG chart, or domain panel, inspect existing stories under `storybook/stories/` (or run `make storybook`) and reuse canonical `ui_kit.ts` / `render_viz.ts` primitives instead of hand-rolling divergent markup.
- **100% Export Coverage Invariant:** Every exported component, renderer, visual builder, or modal launcher in `internal/webui/src/{ui_kit,render_viz,render_hud,render_panels,render_money,render_profile,render_capital,render_power,render_launch,render_tools,render_center}.ts` (and their `panels/*.ts` barrel targets) MUST have a matching Storybook story (`tags: ['autodocs']`) under `storybook/stories/**/*.stories.ts`.
- **Same-PR Maintenance Requirement:** Any PR that adds a component, modifies component parameters/markup, adds an SVG icon to `icons.svg`, or changes design tokens in `design/tokens.json` / `design/tailwind.theme.css` MUST update or add the corresponding `.stories.ts` file in the same commit/PR — covering both EN and RU locales, Light and Obsidian Dark themes, and empty/locked/error states.
- **Automated CI Enforcement:** Every UI PR MUST pass:
  1. `make check-storybook` (`node scripts/check_storybook_coverage.mjs` — enforces `100.0%` coverage across all WebUI component modules and Foundations).
  2. `make storybook-build` (static `@storybook/html-vite` production build with zero errors).
  3. `make check-css` + `node scripts/check_design_system.mjs` (`0` baseline violations).

---

## 11. Testing Integrity & Read-Only Existing Tests

- **Existing Tests Are Read-Only:** All existing test files (`*_test.go`, `*.test.mjs`, `*.spec.mjs`, and Storybook visual baselines) are strictly read-only during bug fixes, optimizations, and refactorings.
- **Red Test = Fix Production Code, Never the Test:** Never modify, weaken, skip, or delete an existing failing (red) test to make it green. Fix the production implementation until the red test passes.
- **Explicit Spec-Change Gate:** An existing test may only be edited when the user explicitly requests a breaking specification change; document the specification change clearly in the commit message and corresponding ADR.

---

## 12. Property-Based & Mutation Testing Protocol

- **Property-Based Invariants (`pgregory.net/rapid` + `fast-check`):** Core arithmetic/ledger conservation (`internal/kernel`), log-odds/hazard/tax/clamping invariants (`internal/domain/modern`), tick/date/seed determinism (`internal/sim`), and DOM-free WebUI XSS/formatting invariants (`webui-tests/property/*.test.mjs`) are verified via property-based testing. Keep `webui-tests/unit/*.test.mjs` strictly zero-dependency; place `fast-check` suites under `webui-tests/property/`.
- **One-Time Full Mutation Baseline:** Run a full mutation baseline across core Go (`tools/muttest --all`) and pure-logic WebUI JS (`scripts/run_js_mutation.mjs --all`) packages upon introducing mutation testing and record verified metrics in `docs/engineering/MUTATION_TESTING_BASELINE.md`.
- **Periodic Diff-Scoped Mutation Runs:** During routine feature development, refactors, and bug fixes, do not run slow full-repo mutation sweeps on every commit. Run targeted diff-scoped mutation checks (`go run ./tools/muttest --diff HEAD~1` and `node scripts/run_js_mutation.mjs --diff HEAD~1`) periodically, and always on security, finance, probability, persistence, or critical domain changes.
- **Zero Surviving Mutants Policy:** Any surviving mutant (`Survived > 0`) produced by `make mutate-diff` (`tools/muttest --diff` / `scripts/run_js_mutation.mjs --diff`) is a blocking defect and MUST be killed by adding a targeted test (never leave surviving mutants unaddressed; mathematically equivalent mutants must be explicitly refactored or documented with proof). Baseline survivors in `docs/engineering/MUTATION_TESTING_BASELINE.md` are tracked as debt to be burned down to `0` whenever those files are touched or during dedicated hardening passes.
- **ADR-First for Architectural Changes (`.agents/rules/adr-first.md`):** Any architectural change (new subsystem/package, DAG/boundary change, wire protocol or schema change, storage migration, or build/bundling/tooling shift) MUST author and commit an Architecture Decision Record (`docs/architecture/ADR-NNNN-<slug>.md`) BEFORE writing implementation code.
- **`ast-grep`-First Structural Rules (`.agents/rules/ast-grep-first.md`):** Encode recurring Go/JS/TS defects and anti-patterns as millisecond YAML rules under `rules/ast-grep/` (`sgconfig.yml`, `make check-ast-grep`) with matching tests under `rules/ast-grep-tests/` instead of expanding prose reminders.
- **Promo-Site & WASM Demo Sync (`.agents/rules/promo-site-sync.md`):** Keep `site/` and `site/demo/` synced 1:1 with `design/tailwind.theme.css`, `internal/webui/assets/{icons,favicon}.svg`, `internal/webui/assets/index.html` (`make sync-site-demo`), `SimVersion`, real `.github/workflows/release.yml` download assets, and fresh `<= 512 KiB` Light/Dark screenshots (`make check-site-sync` + `make check-css`).
