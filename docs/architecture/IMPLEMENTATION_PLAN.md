> **[Historical Superseded Document — Marked `2026-12-13`]:** This was the initial pre-Commit-1 `v0.1a`/`v0.1b` bootstrap plan (`6` starter countries / `8` cities). All subsequent architecture, `186`-country SimLOD scaling, and active milestones live in [ROADMAP.md](./ROADMAP.md) and [PRE_V100_STABILIZATION_AND_EXPANSION_SPEC.md](../design/PRE_V100_STABILIZATION_AND_EXPANSION_SPEC.md).

# Implementation Plan: Worldline (Hardened Pure-Go Simulation Kernel + Modern Economy Pack)

## Goal Description

Build **Worldline** at `/home/dolf/Projects/dolfbarr/worldline`: a 100% deterministic, offline, pure-Go simulation engine and bilingual (`en`/`ru`) text sandbox engineered to scale from a soak-proven `v0.1a/v0.1b` vertical slice to **170+ countries, 1,000+ cities, dozens of sectors, tens of thousands of entities, and branching timeline trees** without schema or core rewrites.

This plan integrates every finding from the 6-agent adversarial review ([REVIEW_REPORT.md](./REVIEW_REPORT.md)), closing all kernel determinism, macroeconomic arbitrage, SQLite/Btrfs storage, core-loop scarcity, Russian `i18n`/ЙЦУКЕН input, viewport geometry, and milestone-sequencing gaps.

---

## User Review Required

> [!IMPORTANT]
> **Repository & Starter Geography**:
> - Target repo: `/home/dolf/Projects/dolfbarr/worldline` (`module worldline`, Go `1.27.4` verified locally).
> - Canonical 1:1 6-country / 8-city / 6-currency pack (`packs/modern-2026/geography.yaml`, with explicit `annual_births`, `median_formal_wage`, `income_gini`, `wealth_gini`, and `tz_offset`):
>   - `USA` (`USD`): `New York`, `Austin`
>   - `Germany` (`EUR`): `Berlin`, `Frankfurt`
>   - `Japan` (`JPY`): `Tokyo`
>   - `Singapore` (`SGD`): `Singapore`
>   - `Turkey` (`TRY`): `Istanbul`
>   - `Nigeria` (`NGN`): `Lagos`
> - **Two-Phase Delivery**: `v0.1a` (8 commits: invariants + soak-proven economy + core career/markets/housing + 4-tab bilingual TUI) followed by `v0.1b` (5 commits: owned business levers + rival AI + asymmetric social/dynastic peers + Life Review/2-branch Diff + 6-tab/80x24 reflow/`[i]` drawer/`/` palette).
> - Reply to approve and start **Commit 1** (`v0.1a`).

---

## 1. Acyclic Package Dependency DAG

Strict unidirectional import graph (zero circular dependencies; domain systems never import each other; `storage` never imports `sim`):

```mermaid
flowchart TD
    Kernel["internal/kernel (zero internal deps; defines WorldCatalog, CommandEnvelope, SnapshotEnvelope, ComponentCodec)"]
    I18N["internal/i18n (zero internal deps; CLDR en/ru plurals & TextRef renderer)"]
    Domain["internal/domain/modern (imports: kernel — shared typed components & event payloads)"]
    Stats["internal/statsdb (imports: kernel — wage/wealth samplers & exact uint64 Vose Alias)"]
    Packs["packs (imports: kernel, i18n, yaml.v3 — layered loader, SimPackHash/LocaleHash, packcheck)"]
    Systems["internal/systems/* (imports: kernel, domain/modern, statsdb — NEVER each other, yaml, or i18n)"]
    Storage["internal/storage (imports: kernel, modernc.org/sqlite — timelines.sqlite, Btrfs NOCOW, CTE lineage)"]
    Wire["internal/sim/wire (imports: kernel — multi-client DTOs, string MoneyDTO, sequenced TickDelta)"]
    Sim["internal/sim (orchestrator: kernel, domain/modern, packs, systems/*, storage, statsdb, i18n, wire)"]
    TUI["internal/tui + cmd/worldline (imports: sim, sim/wire, kernel read types, i18n, bubbletea, x/ansi)"]

    Kernel --> Domain
    Kernel --> Stats
    Kernel --> Packs
    I18N --> Packs
    Kernel --> Systems
    Domain --> Systems
    Stats --> Systems
    Kernel --> Storage
    Kernel --> Wire
    Domain --> Sim
    Packs --> Sim
    Systems --> Sim
    Storage --> Sim
    Stats --> Sim
    I18N --> Sim
    Wire --> Sim
    Sim --> TUI
    Wire --> TUI
    I18N --> TUI
```

---

## 2. Kernel, Serialization & Determinism Invariants (`internal/kernel/`)

1. **Deterministic PRNG & Split Substreams (`rng.go`)**:
   - `kernel.RNG` wraps `*rand.PCG` with **custom `MarshalJSON`/`UnmarshalJSON`** delegating to `pcg.MarshalBinary`/`UnmarshalBinary` and reconstructing `rand.New(pcg)` (preventing `encoding/json` from serializing `{}`).
   - `SplitRNG(worldSeed, domainTag, cityID, tick)` provides deterministic domain-separated substreams for lazy NPC/opportunity generation so world interactions never perturb unrelated macro RNG streams.
2. **Versioned `SnapshotEnvelope` & Typed `ComponentCodec` Registry (`snapshot.go`, `entity.go`)**:
   - `SnapshotEnvelope{FormatVersion, SimVersion, PackSimHash, WorldDataHash, Tick, PRNGState, StatePayload, Checksum}`.
   - Typed `RegisterComponent[T](id, schemaVersion, upcaster)` replaces untyped `map[string]any` (preventing float64 `>2^53` int64 coercion).
   - All stores serialize as **ID-sorted slices**; `WorldState.RebuildIndexes()` deterministically sorts all derived indexes (`EntityStore.ByKind/ByDef`, `ModifierStack.byTarget/byExpiry`, `RelationGraph.outgoing/incoming/byKind`, `ContractStore`).
   - All instantiated economic entities step uniformly on atomic 1-month ticks in `v0.1` (`Entity.LOD` and `Entity.LastTick` remain Day-1 schema hooks for `v0.2` statistical cohorts).
   - **Commit-2 Gate**: whole-graph `Encode -> Decode -> RebuildIndexes -> Encode` byte-identical fixed-point test.
3. **Zero-Alloc 4-Level Hierarchical `ModifierStack` (`modifiers.go`)**:
   - Split hot path `EvalValue(entityID, statID) float64` (zero allocations) from on-demand `InspectStat(entityID, statID) (float64, []BreakdownItem)`.
   - Evaluates 4 hierarchical scopes (`Entity -> City -> Country -> Global`) in canonical phase order (`FlatAdd -> Mult -> Override/Clamp`) sorted by `ModifierID` — avoiding cloning country modifiers onto 1,000 actors.
   - Index slices remain ID-sorted (no swap-delete); `Add` evicts prior ID before insert; empty `byExpiry[tick]` buckets are pruned atomically.
4. **Canonical `RelationGraph` (`graph.go`)**:
   - Symmetric relation kinds (`spouse`, `friend`, `rival`, `trade_pact`, `parallel_peer`) canonicalize endpoints to `(min(A,B), max(A,B))`.
   - `FindBetween(a, b, kind)` returns sorted `[]RelationID` for full multigraph support.
5. **128-Bit `ResourceLedger`, Flow-Tracked `FXLiquidityPool` & Atomic Redenomination (`ledger.go`)**:
   - All fixed-point multiply-divide operations use 128-bit `math/bits.Mul64/Div64` with explicit overflow checks.
   - `FXLiquidityPool` clearing account (`allowOverdraft: true`) books the `0.5%` base spread to `FXSpreadRevenue` and tracks **exponentially decayed rolling net swap flow** (half-life 3–6 ticks, normalized by monthly nominal GDP) + cumulative per-tick FX depth slippage — decoupling FX drift from raw overdraft stock.
   - **Atomic Currency Redenomination**: Triggers at `fx_rate > 10_000` (or CPI epoch `> 1_000`) as an atomic pre-settlement epoch barrier incrementing `CurrencyEpoch[ccy]` and `RedenomFactor`, rescaling `ResourceLedger` (posting exact integer truncation residual `-sum` to `RedenominationRounding` to preserve exact `VerifyConservation()`), `ContractStore`, market prices + 24-tick histories, TTM EBITDA windows, Opportunities, `PendingInterrupts`, and `CPI_Index`.
6. **Inflow-First `ContractStore` & `PayWithAutoFX` (`contracts.go`)**:
   - Accounting splits strictly into **(a) Scheduled Inflows** (dividends, transfers, payroll in ID order) followed by **(b) Priority Outflows** sorted deterministically by `(Priority ASC, CreatedAt ASC, ContractID ASC)` (`1. Taxes -> 2. Essential Living/Family -> 3. Secured Debt -> 4. Unsecured Debt -> 5. Discretionary`).
   - Cross-currency settlement runs an atomic `PayWithAutoFX` pre-check in deterministic currency order (`ContractCcy -> ResidenceCcy -> USD -> sorted remaining`) before transferring, preventing partial spread burn.
   - Tracks `CollateralEntityID`, `MissedStreak`, and `ArrearsAmount`; non-cash equity vesting lives in a separate `VestingSchedule`.
7. **BFS Wave-Tracked `EventBus` & Typed Recursive `TextRef` (`bus.go`, `types.go`)**:
   - `EventBus` drains in BFS wave order with `maxWaveDepth=16`, `maxEvents=100_000` (`ErrEventCycleDetected` in tests/dev); mandatory referential cleanups (clearing `employed_by` on `FirmBankrupt`) run as synchronous phase hooks.
   - `TextRef{Key string, Params map[string]ParamValue}` uses a typed recursive `ParamValue` union (`String`, `Int64`, `Float64`, `Money`, `TextRef`, `EntityRef`); entities store `DefID` + locale-keyed procedural name-pool IDs instead of frozen translated strings.
8. **Tick Atomicity, FIFO `PendingInterrupts` & Two-Phase Commands (`internal/sim/`)**:
   - `Advance{RequestedTicks}` executes atomic 1-month ticks (completing all 7 phases + EventBus drain + `VerifyConservation` + `Clock.Tick`) and surfaces interrupts exclusively at tick boundaries via FIFO `PendingInterrupts` sorted by `(Tick, PhaseOrder, EventSeq, StoryletID)`.
   - `command_log` logs `Advance{TicksExecuted}` and every command keyed by `(timeline_id, seq_no)`. `RemainingFastForward (N-k)` lives strictly in TUI/session state.
   - Every player command implements two-phase **`Plan(readView) (ActionPlan, error)` / `Execute(state, rng, plan)`** (zero mutation/RNG during `Plan`, RWMutex-safe, tested by `Plan.GuaranteedDeltas == Execute`).

---

## 3. Macroeconomic Model, Anti-Exploit Closure & Core Loop

### 3.1 Stock-Flow Consistent (SFC) Macro & Markets
- **Closed Circular Flow**: Per-currency `AggregateHousehold`, `GovernmentTreasury`, and `CapitalMarketsPool` clearing entities close every money flow under `VerifyConservation()`.
- **48–64 Lightweight AI Firms**: Seeded with `>=1` firm per `(City, Sector)` plus endogenous firm birth/recapitalization via `CapitalMarketsPool` and convex scaling costs (preventing market extinction across 100 years).
- **Parity-Coupled FX & Inertial Monetary Policy**:
  - FX log-returns couple to `PPP` (CPI differential) + `UIP` (interest-rate differential) + convex sovereign risk premium + decayed swap flow pressure.
  - Central Banks use an **inertial Taylor Rule** (`0.85 * prev_rate + 0.15 * target_rate`) plus a **ZLB stabilizer** (fiscal/QE floor + downward wage/price rigidity preventing permanent deflation spirals).
  - All YAML prices, wages, and tax brackets are authored in **2026 real base units** and scaled at runtime by `country.CPI_Index / country.RedenomFactor`.
- **4 Distinct Asset Classes**:
  1. **Sovereign Bonds / Money-Market** (`v0.1a`): Low-risk yield tracking local `policy_rate` (critical hedge in high-CPI economies).
  2. **Sector Equities** (`v0.1a`): Cumulative signed per-tick order-flow slippage (`[Q_0, Q_0+q]`) + `0.15%` brokerage fee; ex-dividend drop `P_ex = P_cum - D` with `tick-1` record-date snapshots; fractional `$10` shares for early accessibility.
  3. **Real Estate & Mortgages** (`v0.1a`, live-in/rent 12t lock & vacancy shocks in `v0.1b`): Priced at `policy_rate + bank_spread(150..300 bps) + credit_adj + investor_surcharge(100 bps)`; `30–35%` investor down payment; aggregate `DTI <= 40%` (stress-tested at `+200 bps`); rental `DSCR >= 1.25` (at 75% gross rent); `36-tick` mortgage lockout if `credit_score < 550`; **recourse deficiency arrears** (Priority-4 contract via `CollateralEntityID`); `<=1` Primary Residence in current city with lifestyle-tier rent-savings cap.
  4. **Owned Businesses** (`v0.1b`): 4 operational levers (`Expand`, `Reinvest/Draw Dividends`, `Business Credit`, `Exit/Sell`). Exits valued at **Equity Value** `max(0, TTM_Adj_EBITDA * M(sector, i_t, size) - TotalDebt + ExcessCash) * (1 - exit_haircut)` with 24m anti-spike cap, `Debt/EBITDA <= 3.5` & 3m payroll dividend covenants, and `CapitalMarketsPool` syndicate clearing.

### 3.2 International Tax, Remote Work, Bandwidth & Pacing
- **3-Rule International Tax Residency**:
  1. `6-month` residency vesting for income tax / `12-month` (or deemed-disposal) vesting for capital gains.
  2. **Situs-country primary taxation** on real estate and domestic business exits (with foreign tax credit floor).
  3. **Exit tax** on unrealized gains above a CPI-indexed real threshold (previewed before `Relocate`).
  - Currency-matched borrowing: foreign-currency loans require local income or `30–50%` FX-haircutted collateral with margin calls.
- **Tiered Remote Geo-Arbitrage**: Remote jobs split into `Domestic`, `Regional`, and rare `Global-COLA` (`-15%` to `-35%` lower-COL pay band), with timezone friction (`|tz_diff| > 4h` -> Stress/promotion penalty), visa eligibility gates (sponsorship, investor capital, or Second Passport + relocation disruption), and local infrastructure/healthcare risk modifiers.
- **2-Layer Scarcity: 100-Slot Bandwidth + Strain**:
  - **Bandwidth (100 slots)**: Full-time Job = `50`, Owned Business = `35` (reducible via hired GM), Rental Property = `5` (reducible via 15% mgmt fee), Young Child = `15`. Exceeding `100` inflicts uncapped **Chronic Burnout** immune to cash/Luxury modifiers.
  - **Strain (Stress)**: Diminishing returns on cash `-Stress`, free early community/rest relief, temporary `-25%` productivity debuff at max Stress instead of hard action lockout.
- **Canonical Quarter Cadence & Onboarding**:
  - `3m` (1 Quarter) is the canonical decision cycle for `Quarterly Focus`, `0–2` state/Focus-gated `Opportunities` (`6-tick` lifetime on major deals + `[Pin / Earnest Deposit]`), and Stress budgets. `1m` is Tactical Zoom; `12m` is Auto-Pilot with mandatory auto-pause guardrails (`MissedPayment==1`, `Cash < 2x obligations`, `Stress >= 85`, `JobLoss`).
  - New runs start cleanly with a demographic birth draw (`random_birth`) or city selector (`custom_birth`) and grow progressively through childhood, adolescence, and adulthood.
  - **Playable Bankruptcy** (3-year restructuring arc); `Life Review` triggers only on Death or voluntary Retirement (`>=55`).
  - **Capital Visibility Friction (`v0.1a`)**: Compliance overhead + tax-audit storylets above `$2M` real net worth.
  - **Statistical Samplers (`internal/statsdb`)**: Separate city wage sampler (`LogNormal` anchored to city `median_formal_wage` & clamped Income Gini `[0.20, 0.65]`) and 3-part family wealth sampler (debt/zero mass + core Log-Normal + top-5% Pareto tail calibrated to Wealth Gini); exact `uint64` Vose Alias over `annual_births` verified by chi-square tests.

---

## 4. Branching SQLite Storage, Btrfs Hygiene, `i18n`, `packcheck` & TUI

- **SQLite & Btrfs Storage (`internal/storage/`)**:
  - Partition `~/.local/share/worldline/` into `state/` (apply Btrfs `FS_NOCOW_FL` on empty dir before creating `timelines.sqlite`) and `worlddata/` (immutable `worlddata.sqlite`, `mode=ro&immutable=1`).
  - Configure `modernc.org/sqlite` strictly via DSN `_pragma=` params (`WAL`, `NORMAL`, `busy_timeout=5000`, `foreign_keys=ON`, `temp_store=MEMORY`, `journal_size_limit=64MB`), separate `writer` (`SetMaxOpenConns(1)`) and `reader` (`mode=ro`) pools, and `wal_checkpoint(TRUNCATE)` on shutdown.
  - Persist `TickResult.NewChronicle` and fixed monthly `telemetry_monthly` inside ONE `BEGIN IMMEDIATE` transaction per turn; query forked lineage via `WITH RECURSIVE` CTEs (`O(1)` forks, zero duplicates).
  - Compress keyframes asynchronously (`gzip.BestSpeed`) every 60–120 ticks and on `ForkTimeline`/`Save`.
- **Multi-Client Wire Contract (`internal/sim/wire/`)**:
  - `CommandEnvelope{IdempotencyKey, TimelineID, ExpectedSeq, Type, Payload}`, string-encoded `MoneyDTO` (preventing JS `>2^53` truncation), server-resolved `LocalizedText` + `GetLocaleCatalog(lang)`, and sequenced `TickDelta{FromSeq, ToSeq, ...}` supporting gap resync for future Web/Godot clients.
- **Bilingual `i18n` & Hardened `packcheck` (`internal/i18n/`, `packs/`)**:
  - CLDR pluralization (`en`: `one/other`; `ru`: `one/few/many/other`), colon/label-structured Russian templates (or case maps) with gender-neutral phrasing.
  - Split `SimPackHash` (canonical sorted gameplay defs) from `LocaleHash` (presentation only — fixing a typo never breaks saved replays).
  - `packcheck` enforces `yaml.Decoder.KnownFields(true)`, 100% `en`/`ru` key/placeholder/plural parity, per-slot terminal cell-width budgets (`tab.*.short <= 9`, `hud.* <= 8`), economic domain bounds, pack DAG cycles, and QBN critical-interrupt soft-lock checks.
- **TUI Craft, Input Stack & Automated Geometry Tests (`internal/tui/`)**:
  - Strict **Input Dispatch Stack** (`TextInput/Modal > Fullscreen Gate > PendingInterrupt Lock > Overlay > Focused Pane > Global Nav`) with **Cyrillic-to-QWERTY shortcut normalizer** (`keymap.go`) + layout-independent keys (`Space`, `Ctrl+P`/`Ctrl+K`, `F1`, Arrows/Tab/Enter). Visually dim/lock Opportunities while `PendingInterrupts` is non-empty.
  - Ban `len()`/`s[:n]`/`fmt.Sprintf` column widths; enforce `lipgloss.Width` and `charmbracelet/x/ansi` (`ansi.StringWidth`, `ansi.Truncate`).
  - Borderless 2-line HUD + 1 rule (compact SI money, 4-cell gauges), 3-part debounced Action Preview modal (50–75ms), 8-level clamped sparklines (`▁▂▃▄▅▆▇█`) + `--ascii`/`TERM=dumb` fallback + numeric anchors, `lipgloss.AdaptiveColor`/`NO_COLOR`, Desk Last-Turn Delta Strip, and headless `internal/tui/layout_test.go` matrix in CI.

---

## 5. In-Repo Documentation, Pipelines, Quality Gates, Role Skills & Visual QA Loop

All plans, ADRs, engineering standards, CI/CD pipelines, role skills, playthrough logs, and TUI screenshots live **inside `/home/dolf/Projects/dolfbarr/worldline`** under Git version control.

### 5.1 Repository Documentation Tree (`docs/`)
- `AGENTS.md` — Repo-root operational rules auto-loaded by Antigravity (package DAG rules, determinism invariants, Go conventions, worktree/branch discipline, coverage gates).
- `CHANGELOG.md` — Keep-a-Changelog `[Unreleased]` log updated on every user-visible iteration.
- `docs/architecture/IMPLEMENTATION_PLAN.md` — Living copy of this approved plan.
- `docs/architecture/REVIEW_REPORT.md` — Archived 6-specialist adversarial review synthesis.
- `docs/architecture/ADR-0001-universal-kernel.md` — Kernel, determinism, `ComponentCodec`, 128-bit ledger, and redenomination contract.
- `docs/architecture/ADR-0002-storage-i18n-wire.md` — SQLite/Btrfs `TimelineStore`, CLDR `en`/`ru` `TextRef`, and multi-client `sim/wire` contract.
- `docs/engineering/TECH_STACK.md` — Verified stack (`Go 1.27.4`, `bubbletea`, `lipgloss`, `bubbles`, `x/ansi`, `yaml.v3`, `modernc.org/sqlite`), dependency policy, and architectural patterns.
- `docs/engineering/GIT_AND_GH_WORKFLOW.md` — Isolated Git worktrees (`.worktrees/<branch>`), semantic branches (`feat/`, `fix/`, `test/`, `docs/`), Conventional Commits (zero AI attribution trailers), atomic PR sizing (`<= 400–600 LOC` logic per PR), and `gh pr create` / `gh pr checks` workflow.
- `docs/engineering/CICD_AND_QUALITY_GATES.md` — Local `Makefile` targets and GitHub Actions CI gates.
- `docs/engineering/DATA_SOURCES.md` — Authoritative open data attributions (World Bank CC BY 4.0, BIS Open Data, OWID/Maddison CC BY 4.0, GeoNames) and `tools/ingest` spec.
- `docs/playthroughs/` — Timestamped automated playthrough reports & visual galleries per milestone.

### 5.2 CI/CD, Static Analysis & Per-Iteration Coverage Gates
Verified local toolchain: `go 1.27.4`, `git`, `gh`, `golangci-lint`, `gofumpt`, `python3`, `/usr/bin/convert` (ImageMagick), `/usr/bin/spectacle`.
- **`.github/workflows/ci.yml`** + **`Makefile`** (`make check`, `make lint`, `make test`, `make cover`, `make soak`, `make bench`, `make playthrough`, `make shots`):
  1. **Formatting & Static Analysis**: `gofumpt -l .` (zero diff), `go vet ./...`, `golangci-lint run` (`.golangci.yml` enables `errcheck`, `staticcheck`, `revive`, `gosec`, `ineffassign`, `unconvert`, `exhaustive`, and **`depguard`** to **statically enforce the Section 1 Acyclic Package DAG at lint time**!).
  2. **Pack Linter**: `go test ./packs/...` running `packcheck` (`KnownFields(true)`, 100% `en`/`ru` parity, cell-width budgets, bounds, soft-lock checks).
  3. **Race & Determinism**: `go test -race ./...` and `go test -race -count=5 ./internal/sim -run TestDeterminism`.
  4. **Per-Iteration Coverage Gate (`scripts/check_coverage.sh`)** — enforced on **every commit/PR**:
     - `internal/kernel`: `>= 90%` statement coverage
     - `internal/statsdb`, `internal/i18n`, `internal/storage`, `packs`: `>= 85%`
     - `internal/systems/*`, `internal/sim`: `>= 85%`
     - `internal/tui`: `>= 75%` (via headless model + `layout_test.go`)
  5. **Soak & Scale**: `TestSoak100Years`, `TestSoakActiveBot100Years`, `BenchmarkScale100RegionsWithSQLite`.
  6. **TUI Screenshot Artifact Upload**: CI runs `tools/tuishot` headlessly and uploads PNG screenshots as workflow artifacts on every UI PR.

### 5.3 Repo-Local Antigravity Role Skills (`.agents/skills/`)
Discovered automatically by Antigravity whenever operating inside `/home/dolf/Projects/dolfbarr/worldline`:
1. **`.agents/skills/worldline-orchestrator/SKILL.md` (`Orchestrator`)**:
   - Owns atomic iteration execution. Breaks each milestone into small, reviewable slices, creates an isolated worktree branch, dispatches subagents in order (**Blind Tester -> Implementer -> Quality Gate -> Playthrough QA / TUI Screenshot QA -> Adversarial Auditor**), blocks merge until all gates + coverage pass, and writes clean Conventional Commits + `gh pr` descriptions.
2. **`.agents/skills/worldline-kernel-dev/SKILL.md` (`Kernel & Systems Implementer`)**:
   - Enforces determinism checklist (ID-sorted iteration, `SplitRNG`, 128-bit `MulDiv`, `RebuildIndexes()`, `TextRef` only, `Plan/Execute` parity, `depguard` DAG rules).
3. **`.agents/skills/worldline-blind-tester/SKILL.md` (`Blind TDD & Coverage Engineer`)**:
   - Writes adversarial tests strictly from interfaces/specs *before* implementation (proving Red -> Green) and closes branch/edge-case gaps to clear per-package coverage gates (`>= 85–90%`).
4. **`.agents/skills/worldline-economist-auditor/SKILL.md` (`Macro & Code Quality Auditor`)**:
   - Reviews every diff for SFC conservation leaks, arbitrage exploits, `int64` overflow, `golangci-lint` issues, and `en`/`ru` `i18n` / ЙЦУКЕН regressions.
5. **`.agents/skills/worldline-playthrough-qa/SKILL.md` (`Automated Playthrough Tester`)**:
   - Runs scripted multi-year playthrough scenarios (`cmd/playthrough` / `make playthrough`) on every major change (Commits 5, 6, 8, 9, 10, 11, 12, 13, 14):
     1. *Lagos Bootstrap Survival* (Age 18 low-wealth start -> micro-venture / job -> 10 years)
     2. *Berlin-NYC Remote Geo-Arbitrage & Mortgage Stress* (3-rule tax, rate hike shock)
     3. *Istanbul High-Inflation & Redenomination* (Sovereign Bonds, FX, 1,000:1 redenomination)
     4. *Fork & Divergence* (Year-5 fork, divergent decisions, 2-branch Diff, retroactive `--lang ru` switch)
   - Evaluates both hard invariants and pacing/fun telemetry, writing structured reports to `docs/playthroughs/`.
6. **`.agents/skills/worldline-tui-screenshot/SKILL.md` (`TUI Screenshot & Visual QA Engineer`)**:
   - Executes `tools/tuishot` against the real Bubble Tea app to capture pixel-accurate PNGs across key screens (`Coming-of-Age Dossier`, `Desk`, `Markets w/ Sparklines`, `Action Preview`, `Interrupt Lock`, `World/Timelines`, `2-Branch Diff`, `[i]` Drawer, `/` Palette) in both `en` and `ru` across `120x36`, `100x30`, and `80x24`, and **visually inspects every PNG via `read_file`** before approving any UI change.

### 5.4 Real-App TUI Screenshot Pipeline (`tools/tuishot/`)
- **Headless Deterministic PNG Renderer** (zero X11/Wayland focus stealing, runs identically locally and in CI):
  - Drives the real `internal/tui.Model` with real `Lipgloss` true-color ANSI output (`termenv.TrueColor`) through scripted keystrokes (including Cyrillic ЙЦУКЕН keys and window resize messages).
  - Parses real ANSI/SGR escape sequences into a styled monospace SVG grid (using installed system monospace font with full Cyrillic + Unicode block-element `▁▂▃▄▅▆▇█` coverage) and rasterizes crisp PNGs via `/usr/bin/convert` (verified installed locally).
- **Live Terminal Verification**: Also supports capturing the live terminal window via `/usr/bin/spectacle -b -n -o <path>.png` during interactive checks.
- Every UI milestone saves canonical reference frames under `docs/playthroughs/screenshots/` and visually inspects every PNG with `read_file` before closing the commit.

---

## 6. Phased Execution Plan (14 Atomic Commits via Orchestrator)

Repository: `/home/dolf/Projects/dolfbarr/worldline`

### Phase `v0.1a` — Foundation, Playable Economic Core, Day-1 Invariants & 4-Tab TUI (9 Commits)

1. **`chore: initialize repo docs, ci/cd, quality gates, and agent role skills`**
   - `git init`, `.gitignore`, `go.mod`, `Makefile`, `.golangci.yml` (with `depguard` DAG rules), `.github/workflows/ci.yml`, `scripts/check_coverage.sh`, `AGENTS.md`, `CHANGELOG.md`, `README.md`, full `docs/architecture/*` & `docs/engineering/*`, all 6 `.agents/skills/*/SKILL.md`, empty `cmd/worldline/main.go`.
   - **Gate**: `make lint && make test` passes on Commit 1.
2. **`feat(kernel): implement deterministic kernel, 128-bit ledger, codecs, and contracts`**
   - `internal/kernel/{types,rng,clock,entity,graph,modifiers,contracts,ledger,bus,snapshot,state}.go` + blind-written `*_test.go`.
   - **Hard Gate**: whole-graph `Encode -> Decode -> RebuildIndexes -> Encode` fixed-point test + `>= 90%` coverage.
3. **`feat(core): add domain schemas, minimal engine, wire DTOs, CLDR i18n, and packcheck`**
   - `internal/domain/modern/`, minimal `internal/sim/{engine,commands,wire/dto}.go`, headless `cmd/worldline` (`--headless-sim`, `--sim-batch`), `internal/i18n/` (CLDR `en`/`ru`), `packs/{embed,loader,packcheck}.go`, `packs/core/`.
   - **Hard Gate**: `packcheck` + `>= 85%` coverage.
4. **`feat(storage): implement branching sqlite timeline store with Btrfs NOCOW and CTE lineage`**
   - `internal/storage/{timeline,migrations,nocow_linux,nocow_other}.go` + `timeline_test.go`.
   - **Hard Gate**: keyframe/fork/replay equivalence test with forced mid-cadence `PendingInterrupt` + `>= 85%` coverage.
5. **`feat(economy): implement SFC macro, policy, markets, 48-64 AI firms, bonds, and accounting`**
   - `internal/systems/{macro,policy,markets,agents,accounting}/` + `packs/modern-2026/{pack,resources,stats,geography,sectors}.yaml` + `locale/{en,ru}.yaml`.
   - **Hard Gate**: `TestSoak100Years` + forced-hyperinflation atomic `Redenominate` conservation test + `>= 85%` coverage **before** character systems start.
6. **`feat(character): implement statsdb samplers, career, bandwidth, opportunities, and storylets`**
   - `internal/statsdb/` + `internal/systems/{career,household,opportunities,events}/` + `packs/modern-2026/{items,careers,storylets}.yaml` + `locale/{en,ru}.yaml` + `cmd/playthrough` runner.
   - **Hard Gate**: `>= 85%` coverage + first headless **Playthrough QA** report (`docs/playthroughs/`).
7. **`test(sim): add active-bot 100y soak, plan-execute parity, determinism, and sqlite scale bench`**
   - `internal/sim/{engine_test,soak_test,scale_bench_test}.go`: `TestSoakActiveBot100Years`, `Plan == Execute`, `TestDeterminism -count=5`, `BenchmarkScale100RegionsWithSQLite` (`<10ms/tick`).
8. **`feat(tui): implement 4-tab bilingual bubble tea client, Cyrillic keymap, and geometry tests`**
   - `internal/tui/{model,keymap,hud,views,desk,modals,sparkline,styles,help,layout_test}.go`: `>=100x30` layout + `<100x30` guard, Coming-of-Age Dossier (`[L]` EN/RU toggle), borderless 2-line HUD, 4 tabs, 3-part debounced Action Preview, Interrupt lock, `[?]` Help, Input Dispatch Stack + Cyrillic normalizer, `>= 75%` coverage.
9. **`feat(qa): add headless real-app TUI screenshot tool and run v0.1a visual & playthrough QA`**
   - `tools/tuishot/` (ANSI -> SVG -> PNG via `/usr/bin/convert`), capture `en`/`ru` screenshots across `120x36` & `100x30`, visually inspect every PNG via `read_file`, fix any visual polish defects, and archive `v0.1a` playthrough report.

### Phase `v0.1b` — Owned Businesses, Social Depth, Dynastic Peers & Power-User TUI (5 Commits)

10. **`feat(business): add owned businesses, equity-value exits, rival AI, and rental locks`**
    - `internal/systems/business/` + rival reactions + 12-tick rental lock & vacancy shocks + `>= 85%` coverage + Playthrough QA run.
11. **`feat(social): add asymmetric social graph, autonomous peers, switch-actor, and heir succession`**
    - `internal/systems/social/` + `~150-LOC` `SimpleActorPolicy` + `SwitchActor` + Age `25/40/60/75` milestone cards + `PassToHeir`.
    - **Hard Gate**: `TestSoak100Years` w/ active peers + `>= 85%` coverage + Playthrough QA run.
12. **`feat(timelines): add life review markdown export and 2-branch visual diff`**
    - `internal/sim/{lifereview,diff}.go` + TUI Diff view + `tuishot` visual inspection.
13. **`feat(tui): expand to 6 tabs, cross-tab [i] inspect drawer, and 80x24 compact reflow`**
    - 6 tabs, 3-tier viewport (`120x36`, `80x24`, `<80x24`), `[i]` Drawer, extended `layout_test.go`, `tuishot` screenshots at `80x24` & `120x36` (`en`/`ru`) inspected via `read_file`.
14. **`feat(tui): add localized fuzzy command palette routed through action previews`**
    - `internal/tui/palette.go` + final `v0.1b` Playthrough QA + visual screenshot audit + `CHANGELOG.md` update.

---

## 7. Verification Matrix (CI, Coverage, Playthrough & Visual Gates)

### Automated CI (`make check` / `.github/workflows/ci.yml`)
1. **Lint & DAG**: `gofumpt -l .`, `go vet ./...`, `golangci-lint run` (enforcing `depguard` acyclic package boundaries).
2. **Pack Integrity**: `go test ./packs/...` (`packcheck` strict fields, `en`/`ru` parity, cell widths, bounds, QBN soft-locks).
3. **Coverage Gate**: `scripts/check_coverage.sh` (`>=90%` kernel, `>=85%` systems/sim/storage/statsdb/i18n/packs, `>=75%` tui) on **every iteration**.
4. **Determinism & Soak**:
   - `go test -race -count=5 ./internal/sim -run TestDeterminism`
   - `go test -race ./internal/sim -run TestSoak` (100-year passive + active-bot + forced-hyperinflation redenomination)
   - `go test -bench=BenchmarkScale100RegionsWithSQLite -benchmem ./internal/sim` (`<10ms/tick`)
5. **TUI Geometry**: Headless `internal/tui/layout_test.go` (`en`/`ru` × viewports × overlays + ЙЦУКЕН hotkeys + interrupt lock).

### Playthrough & Visual Verification (Per Major Milestone)
1. `make playthrough` — runs the 4 scripted multi-year scenarios and writes `docs/playthroughs/<milestone>.md`.
2. `make shots` — renders real-app PNG screenshots via `tools/tuishot` (`en`/`ru` × `120x36` / `100x30` / `80x24`); every PNG is visually inspected via `read_file` before closing any UI commit (plus optional `/usr/bin/spectacle` live terminal check).

---

## 8. Post-v0.1 Roadmap (Zero Kernel Rewrites)

- **v0.2 — Deep World & Full-Earth Data**: `internal/systems/politics` (elections, dynamic tax/capital controls, lobbying), `internal/systems/techwaves` (structural sector shifts & biotech longevity), `internal/systems/legal` (offshores, compliance, incarceration), `tools/ingest` offline ETL (World Bank CC BY 4.0, BIS Open Data, OWID/Maddison CC BY 4.0, GeoNames -> `worlddata.sqlite`), and `SimLOD` statistical cohorts for 170+ countries / 1,000+ cities.
- **v0.3+ — Multi-Client & Emergent Intelligence**: `internal/systems/secrets` (fog-of-war/espionage), `internal/systems/brain` (Utility AI), HTTP/WebSocket Web client and Godot client over `internal/sim/wire`, and historical (`1990`, `2008`) / Sci-Fi (`2150`) layered packs.
