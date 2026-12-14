# Worldline Performance, Memory, Startup & SQLite Persistence Specification (`v1.0.1`)

- **Status:** Audited (`2026-12-14`) & Promoted to `v1.0.1` (`Golden Saves, Performance & SQLite Persistence`) — *prerequisite before any simulation or UI schema changes*
- **Target Release:** `v1.0.1` (Companion: [`GOLDEN_SAVE_MIGRATION_SPEC.md`](GOLDEN_SAVE_MIGRATION_SPEC.md))
- **Primary Packages:** `cmd/worldline`, `internal/tui`, `internal/storage`, `internal/kernel`, `internal/sim`, `internal/domain/modern`, `internal/systems/*`, `packs`
- **Hard Invariants:**
  - Zero regressions in bit-exact PRNG determinism (`go test -race -count=5 ./internal/sim -run TestDeterminism`).
  - Zero SFC conservation errors (`VerifyConservation() == nil` every tick).
  - Preserve full load/replay compatibility for `v1.0.0` golden saves and snapshots (`GOLDEN_SAVE_MIGRATION_SPEC.md`).
  - Honor DAG import rules (`golangci-lint` `depguard`) and per-package coverage gates (`kernel >= 90%`, `sim`/`systems`/`storage`/`packs >= 85%`, `tui >= 75%`).

---

## Executive Summary & Live Measured Baselines

All empirical measurements below were captured on `linux/amd64` (AMD Ryzen 9 7945HX, Go `1.27.4` at `/home/dolf/.local/share/mise/installs/go/latest/bin/go`). Projected heap numbers over 100 years / 3 generations are analytical projections derived directly from measured per-snapshot struct sizes and loop multiplicities.

| Benchmark / Probe | Measured Baseline | Target / Reference | Status |
| :--- | :--- | :--- | :--- |
| `BenchmarkScale100RegionsWithSQLite` (`-benchtime=1x`) | `22.71 ms/op` (`22,712,021 ns`), `14.49 MB/op`, `51,339 allocs/op` | `< 10 ms/tick` Day-1 SLA | **FAIL (2.3x over)** |
| `BenchmarkScale100RegionsWithSQLite` (`-benchtime=10x`, 0 keyframes) | `23.18 ms/op` (`23,184,689 ns`), `12.69 MB/op`, `36,449 allocs/op` | `v0.2` baseline: `3.38 ms/op`, `2.05 MB/op`, `6,700 allocs/op` (`docs/playthroughs/v0.2-final.md:36`) | **6.85x CPU / 6.2x alloc regression** |
| `BenchmarkScale100RegionsWithSQLite` (`-benchtime=60x`, 1 keyframe @ t=60) | `24.18 ms/op` (`24,179,430 ns`), `14.88 MB/op`, `43,460 allocs/op` | `< 10 ms/tick` | **FAIL (2.4x over)** |
| `BenchmarkScaleFullEarthSimLOD` (`-benchtime=20x`, 6 active + 186 SimLOD) | `0.603 ms/op` (`603,034 ns`), `332 KB/op`, `2,147 allocs/op` | `< 1 ms/tick` | Healthy for 1 actor; high alloc churn |
| `bin/worldline --headless-sim 1` (`--no-config --log-file off`) | `0.12s` wall (`0.13s` user), `29.3 MiB` Peak RSS | `< 60 ms` cold start target | Startup equals ~500 headless ticks |
| `bin/worldline --headless-sim 1200` (100y world-only) | `0.40s` wall (`0.49s` user), `33.5 MiB` Peak RSS | — | Incremental sim: `~0.23 ms/tick` |
| `go test -v ./packs` (`LoadEmbeddedModern` single call) | `0.13s` (`130 ms`) per call | Cached via `sync.Once` | Dominates ~740 static test call sites & MC loops |
| `TestStratifiedMonteCarloSmokeAndMarkdown` (`./tools/balance`) | `15.34s` wall (`Seeds=2, Workers=2`, ~23 lives) | — | High init + sim overhead under `-race` |
| Static release binary `bin/worldline` (`CGO_ENABLED=0 -trimpath -ldflags="-s -w"`) | `28 MB` (`amd64`), `26 MB` (`arm64`) | `.text` `13.23 MiB` + `.gopclntab` `9.69 MiB` | `modernc.org/sqlite`+`libc` main driver; `x/image` excluded |

---

## 1. Critical Memory Leak, Snapshot Bloat & Unwired SQLite Persistence

### 1.1 Unbounded `TimelineBranch.History` RAM Leak (`internal/tui/model.go`)
- `TimelineBranch.History map[kernel.Tick][]byte` (`internal/tui/model.go:92-100`) stores **raw uncompressed JSON snapshots** on every turn via `syncActiveTimelineHead()` (`internal/tui/model.go:4052-4069`) with **zero eviction, zero compression, and zero launch-mode guard** — executing on every turn advance (`:3923`), command preview execution (`:2138`), interrupt (`:2213`), opportunity (`:1919`), birth (`:2453`), heir succession (`endscreen.go:79`), fork (`:3991`), switch (`:4034`), and diff open (`diff.go:20`), even in Random Birth mode where timeline branching is disabled.
- `ForkTimeline()` (`model.go:3991-4009`) calls `m.syncActiveTimelineHead()` (1st full `EncodeSnapshot`) and immediately invokes `m.Engine.EncodeSnapshot()` a **2nd time** (`:3992`), then shallow-copies ancestor `History` entries (pinning ancestor byte slices against GC).
- **Root Snapshot Payload Bloat (`SimLODComponent` + Unbounded Personal Chronicle):**
  - `SimLODComponent` (`internal/domain/modern/components.go:1369-1472`) re-serializes 186 `SimLODCountry` structs (~63 populated JSON fields, ~315 KB; only **9 of 69 fields** mutate) and 1,116 `SimLODCity` structs (~19 populated JSON fields, ~550 KB; only **3–5 of 23 fields** mutate) on **every single tick** because `simlod/system.go:136` calls `SetComponent` unconditionally — totaling **~850–900 KB** raw JSON per snapshot (~1.0–1.2 MB full Tick-0 snapshot).
  - `WorldState.AppendChronicle` (`internal/kernel/state.go:183-215`) operates with `MaxChronicle: 0, MaxWorldNews: 200` (`engine.go:462-464`). World news caps at 200 rows, but **personal `Chronicle` entries grow without bound** (+0.3–0.9 MB by Tick 1,200; +0.9–2.8 MB by Tick 3,600), while linearly scanning all entries on every append (`O(N^2)`).
  - **Analytical Projection (1 active branch, uncompressed `History`):**
    - **100 years (1,200 ticks):** `~1.4–1.9 GB` live heap on `1m` cadence (`520–640 MB` on `3m`).
    - **3 generations (3,600 ticks, $O(T^2)$ growth):** `~5.8–9.0 GB` live heap on `1m` cadence (`1.9–3.0 GB` on `3m`), multiplied linearly per diverged Sandbox branch.

### 1.2 Unwired `storage.TimelineStore` & 4 Defects to Fix During Wiring
`storage.TimelineStore` (`internal/storage/timeline.go`, `migrations.go` with SQLite WAL, `synchronous=NORMAL`, Btrfs `FS_NOCOW_FL`, `writer(1)`/`reader(4)` pools, async `gzip.BestSpeed` keyframes, `command_log`, `chronicle_archive`, `telemetry_monthly`, recursive CTE lineage, `FindLCA`) + `Engine.AttachTimelineStore` (`sim/engine.go:79`) + `Engine.DiffStoredTimelines` (`sim/diff.go:127`) exist and pass unit tests, yet are unwired in `cmd/worldline/main.go` and `internal/tui/`.

When wiring `TimelineStore`, fix 4 verified defects:
1. `FlushAsyncKeyframes()` (`internal/storage/timeline.go:171-177`) reads `kfLastErr` without draining `kfCh`; inject an explicit `flushAck chan struct{}` barrier message into `kfCh` so fork/switch/diff/exit waits reliably for in-flight gzip/SQLite writes.
2. `ListTimelines()` (`timeline.go:413-440`) issues an `N+1` query (`SELECT id` then `GetTimeline` per row); collapse into one sorted `SELECT` query.
3. `queryChronicle()` (`timeline.go:544-611`) ignores `limit` in SQL, unmarshaling all rows before slicing in Go; push `ORDER BY ca.entry_seq DESC LIMIT ?` into SQL.
4. `replayStoredBranchToTick()` (`internal/sim/diff.go:195`) invokes full `NewModernEngine(1, kernel.CadenceMonthly)` (`~120 ms`) per branch; initialize a lightweight replay engine sharing `e.Bundle` & `e.Components`.

### 1.3 Snapshot Serialization Churn (`internal/kernel/snapshot.go`, `entity.go`, `sim/engine.go`)
1. **Unnecessary full-world validation on `EncodeSnapshot` (`snapshot.go:74-86`, `entity.go:194-200`):** Unmarshals every component (clean or dirty) into a discarded temporary struct `var v T` even after `FlushComponents()` just serialized typed Go structs.
2. **Triple unmarshal on `DecodeSnapshot` (`snapshot.go:135-145`, `entity.go:340-350`):** `WorldState` unmarshals component raw envelopes -> `ValidateEnvelope` unmarshals into discarded `var v T` -> first `GetComponent` unmarshals again.
3. **11 unconditional load reconcilers + dataset rebuild (`engine.go:466-477`, `worlddata_v3_bridge.go:560-573`):** Every `LoadSnapshot` rebuilds `DefaultFullEarthDataset()` and scans 186 countries / 1,116 cities even when `env.SimVersion == SimVersion && env.WorldDataHash == storage.DefaultWorldDataDigest()`.

### 1.4 Engine `StepOneTick()` Hot-Path Regressions (`23.18 ms/op`)
Verified bottlenecks explaining the 6.85x regression vs `v0.2` (`3.38 ms/op`) in `BenchmarkScale100RegionsWithSQLite` (`internal/sim/scale_bench_test.go`):
1. **`FindMacroRegime` $O(P \times \text{Pools})$ / $O(F \times \text{Pools})$ linear scan (`internal/domain/modern/macro_shocks.go:20-35`):** Scans `ByKind(KindPool)` (~105 pools) per entity instead of `ws.Entities.ByDef(MacroRegimePoolDefID)` inside `agents/system.go:118` (600 firms), `household/system.go:1426` (1,000 persons), `career/system.go:653`, and `business/system.go:266`.
2. **Repeated `EstimateNetWorthUSD` / `ComputeLiquidUSD` (`world_helpers.go:125,155`):** Called 2x–4x per person per tick (`household/system.go:611,612,1077,1505`, `tax_visibility.go:64`), repeatedly sorting `FXRates` keys and scanning all `KindProperty` & `KindLoan` entities.
3. **Repeated `AggregateActorItemEffects` (`pricing.go:392`):** Called 3x–5x per person per tick (`career:291`, `household:799`, `health:86`, `social:138`, `hobbies:84`), allocating multiple maps and `Graph.Outgoing` slices even when owning `0` items.
4. **Full-book `ContractStore` & `RelationGraph` scans:** `household/system.go:1063` and `modern/bankruptcy.go` call `ActiveOutflows()`/`ActiveInflows()` (allocating & scanning all contracts) inside the 1,000-person loop; `Graph.Outgoing`/`Incoming` (`graph.go:163-173`) allocates `make([]*Relation, 0, len(ids))` even on 0 matching edges (~20+x/person/tick); `social/system.go:76-94,307` runs `O(P \times F)` firm scans & ~24 `FindBetween` scans/person on quarterly ticks; `household/system.go:2025` scans `FindBetween(ActiveActorID, ent.ID, RelChild)` per person.
5. **Heap-allocating `kernel.SplitRNG` (`internal/kernel/rng.go:34-46`):** ~6 heap allocations per call across `3,000–5,000` calls/tick.
6. **Duplicate `VerifyConservation()` (`accounting/system.go:367` & `sim/engine.go:226`):** Sorts and verifies all `1,700+` ledger accounts twice every single tick.
7. **Unconditional `ModifierStack` / `HydrateSimLODGovernance` / `SetComponent` churn:** `household/system.go:1085` formats & removes `"item:ambient:%d"` on all 1,000 persons every tick; `ModifierStack.Add` (`modifiers.go:78`) shifts `allIDs` (`O(M)` on 10,000 modifiers); `simlod/system.go:49` runs `HydrateSimLODGovernance` on all 186 countries every tick with no early return; 5 systems unconditionally dirty unchanged components via `SetComponent`.

### 1.5 Per-Frame TUI Query & Render Churn
- **`ActionsHub` 2x–4x full-world sweep per keystroke (`actions_hub.go:80-204,539-544`):** Both `handleActionsHubKey` and `RenderActionsHubModal` call `currentHubActions()`, which runs 6 full queries + `QueryActionsHub` (`Preview` across all 8 categories) — and runs it a 2nd time in `FilterHubActions` when `HubQuery != ""`.
- **`Diff` double snapshot decode per scroll event (`internal/tui/diff.go:162`, `sim/diff.go:71-110`):** Re-decodes both Branch A & B full snapshots on every scroll tick.
- **Duplicate `QueryHUD` per frame & per keystroke:** Rendered in `RenderFrame`, re-queried in `RenderCareerTab` (`views.go:679`), `RenderBusinessTab` (`views_v01b.go:39`), `RenderInspectDrawerDocked` (`drawer.go:706`), 12 branches of `handleSocialKey` (`model.go:3547-3716`), and `isAutopilotRunningUnpaused` (`model.go:1298`).
- **Double-render overflow pattern (`views.go:281,608`, `views_v01b.go:227`)**, uncached `QueryWorld` city distance scans (`queries.go:5586`, 16 × 1,116 scans + `Preview(CmdRequestICT)`/frame), and `viewport.New` + full `ClampLine` re-wrapping across off-screen lines in `viewport_pane.go:55-63`.

---

## 2. Prioritized Implementation Plan (`P0` / `P1` / `P2`)

All optimizations strictly preserve **bit-exact PRNG sequences**, **deterministic sorted iteration**, and **exact 128-bit SFC ledger conservation**.

### P0 — Critical (RAM Leak Elimination, `< 10 ms/tick` SLA & CI Runtime)

| ID | Optimization | Exact Target Files & Symbols | Target Impact |
| :--- | :--- | :--- | :--- |
| **P0.1** | **`sync.Once` cache `packs.LoadEmbeddedModern`/`Core` & `storage.DefaultFullEarthDataset`** (clone `Storylets` map or isolate `v0210_qbn_disasters_storylets_test.go:296`; add read-only `DefaultFullEarthDatasetRef` + prebuilt ISO/City maps) | `packs/loader.go` (`LoadEmbeddedModern`, `LoadEmbeddedCore`); `internal/storage/fullearth.go`; `internal/sim/{bootstrap,simlod,worlddata_v3_bridge}.go`; `v0210_qbn_disasters_storylets_test.go:296` | **-80% to -90% CI test CPU** across `~740` call sites; drops duplicate dataset build in `NewModernEngine` & `LoadSnapshot` |
| **P0.2** | **Wire `storage.TimelineStore` (`--data-dir`) into `cmd/worldline` + `internal/tui`; replace `TimelineBranch.History` with WAL `RecordTurn` + async gzip keyframes + bounded `<= 16 MiB` gzip LRU cache** (fix `FlushAsyncKeyframes` drain barrier, `ListTimelines` N+1, `queryChronicle` SQL `LIMIT`, `ForkTimeline` double encode, and `replayStoredBranchToTick` lightweight engine) | `cmd/worldline/main.go:149-214`; `internal/tui/model.go:92-100,219,3923,3986-4069`; `internal/storage/timeline.go:171-177,413-440,544-611`; `internal/sim/diff.go:184-233` | **RAM over 3 generations drops from `~2–9 GB` to `< 25 MiB`**; removes per-turn 1–4 MB JSON encode/SHA-256 stall |
| **P0.3** | **Fast-path `EncodeSnapshot` & `DecodeSnapshot`:** Track schema-validated bit on `Entity` (`SetComponent`/`DecodeSnapshot`) to skip redundant `json.Unmarshal` in `EncodeSnapshot`; populate `compCache` during `DecodeSnapshot` validation; skip legacy reconcilers on `LoadSnapshot` when `env.SimVersion == SimVersion && env.WorldDataHash == digest` | `internal/kernel/snapshot.go:74-86,134-145`; `internal/kernel/entity.go:194-200,340-350`; `internal/sim/engine.go:466-477` | **2.5x–3.5x faster `EncodeSnapshot`/`DecodeSnapshot`**; -60% snapshot temp heap allocs |
| **P0.4** | **Eliminate `StepOneTick` $O(N^2)$ regressions:**<br>1. `FindMacroRegime` use `ws.Entities.ByDef(MacroRegimePoolDefID)`<br>2. Per-tick `TickContext` cache for `AggregateActorItemEffects`, `EstimateNetWorthUSD`/`ComputeLiquidUSD`, sorted `FXRates` keys<br>3. Index active contracts by `Payer`/`Payee` in `ContractStore`<br>4. Stack zero-alloc `SplitRNG` (`sha256.Sum256` on `[128]byte` buffer + value `rand.PCG`)<br>5. Drop duplicate `VerifyConservation()` in `accounting/system.go:367` (`StepOneTick:226` already enforces it)<br>6. Early-return guard in `HydrateSimLODGovernance` (`governance.go:274`) | `internal/domain/modern/{macro_shocks,world_helpers,pricing,governance}.go`; `internal/kernel/{rng,contracts,state}.go`; `internal/systems/{accounting,household,agents,career}/system.go` | **`BenchmarkScale100RegionsWithSQLite` drops `23.18 ms` -> `~4–6 ms/tick`** (`< 10 ms/tick` SLA restored); -65%–75% allocs/tick |

### P1 — High Value (Sub-Millisecond TUI & `-70–80%` Snapshot Size)

| ID | Optimization | Exact Target Files & Symbols | Target Impact |
| :--- | :--- | :--- | :--- |
| **P1.1** | **Tick/Seq-Keyed TUI View-Model Memoization & Fix Actions Hub / Diff / Double-Render:** Cache `QueryHUD`/`Desk`/`Markets`/`Social`/`World`/`Cashflow`/`ActionsHub`/`DiffTimelineInputs` on `(ActiveTimelineID, Tick, cmdSeq, Lang, Currency, Units)`; dedupe `FilterHubActions`; avoid `QueryHUD` in `isAutopilotRunningUnpaused` & `handleSocialKey`; avoid double-render overflow passes | `internal/tui/{model,actions_hub,diff,views,views_v01b,drawer,viewport_pane}.go` | **10x–50x faster UI keystrokes/scroll**; zero-decode Timeline Diff scrolling |
| **P1.2** | **Split Static vs Dynamic `SimLODComponent` Snapshots (`SchemaVersion 1 -> 2`):** Serialize only dynamic fields + `Promoted`/`EntityID`; rehydrate 58 static country + 18 static city fields from cached `DefaultFullEarthDatasetRef` on decode (with v1->v2 upcaster) | `internal/domain/modern/components.go:1369-1472`; `internal/sim/simlod.go:136-263`; `internal/kernel/snapshot.go` | **-70% to -80% snapshot payload** (`~1.1 MB` -> `~200–250 KB`), shrinking WAL, keyframes & RAM cache proportionally |
| **P1.3** | **Fix `WorldState.AppendChronicle` $O(N^2)$ & Archive Offload:** Maintain `worldNewsCount` O(1) counter instead of full-slice scan; cap in-memory personal `ws.Chronicle` ring buffer when `TimelineStore` is attached (`chronicle_archive` holds full multi-generation biography) | `internal/kernel/state.go:183-215`; `internal/sim/chronicle_bridge.go`; `internal/storage/timeline.go:544-611` | Eliminates $O(N^2)$ append CPU; $O(1)$ snapshot size over 3+ generations |
| **P1.4** | **Zero-Alloc `RelationGraph.ForEachOutgoing` & O(1) `QueryWorld` City Lookup:** Avoid empty-match slice allocs in `Graph.Outgoing`/`Incoming`; index `SimLODCity` by ID in `QueryWorld` and skip non-selected `Preview(CmdRequestICT)` | `internal/kernel/graph.go:163-195`; `internal/systems/*`; `internal/sim/queries.go:5586-5630` | -30%–45% remaining per-tick heap allocs; removes ~18k scans/frame on World tab |

### P2 — Polish (Cold Startup, Bulk Modifiers & Package Cleanliness)

| ID | Optimization | Exact Target Files & Symbols | Target Impact |
| :--- | :--- | :--- | :--- |
| **P2.1** | **Embedded Pack Cold-Start Fast Path:** Skip redundant `packs.Check` on compile-time embedded production loads (keep for `--pack-dir` mods & `packs` tests) + optional precomputed embedded hashes | `packs/loader.go:505-540`; `packs/packcheck.go` | Cold CLI/TUI startup `~120 ms` -> `~40–60 ms` |
| **P2.2** | **Guard Unchanged `SetComponent` Writes & Lazy `ModifierStack.allIDs`:** Skip dirty marks when unchanged in `migration`/`career`/`household`/`health`; lazy-sort `ModifierStack.allIDs` instead of O(M) `slices.Insert` shifts | `internal/kernel/modifiers.go:78`; `internal/systems/{migration,career,household,health}/system.go` | Faster bulk `10,000`-modifier add/expire and fewer dirty flushes |
| **P2.3** | **Decouple `internal/worlddata` from SQLite (`internal/storage`):** Extract `fullearth*.go` static tables out of `internal/storage` so non-SQLite packages/tests avoid linking `modernc.org/sqlite` | `internal/storage/fullearth*.go` -> `internal/worlddata/`; `internal/sim/*`; `tools/balance/*` | Cleaner DAG & faster compile/link for headless balance/sim tools |
| **P2.4** | **TUI `textwrap` Width Cache & `social` Firm Index:** Small per-resize LRU for `WrapPlain` + pre-group firms by `(CityID, SectorID)` once/tick in `social.runSimpleActorPolicy` (`social/system.go:307`) | `internal/tui/textwrap.go`; `internal/systems/social/system.go:307` | Smoother 120 FPS resize & O(1) NPC firm matching |

---

## 3. Verification Contract & Performance SLAs

1. **Scale Benchmark SLA:** `BenchmarkScale100RegionsWithSQLite` (`internal/sim/scale_bench_test.go`) MUST measure **`< 10.0 ms/op`** (`ns/op < 10_000_000`) on reference `linux/amd64` hardware, with zero skipped SQLite WAL/keyframe steps.
2. **Long-Horizon Memory SLA:** A 3-generation (`3,600`-tick) automated TUI session soak with `TimelineStore` enabled must maintain bounded snapshot cache memory **`<= 16 MiB`** and stable Peak RSS (**`< 25 MiB` growth** over Tick-0 baseline).
3. **Byte-Exact Determinism & Conservation:** Every `P0`–`P2` change must pass `make check` (`golangci-lint`, `go test -race ./...`, `TestDeterminism -count=5`, per-package coverage thresholds), `TestSoak`, `TestTimelineForkReplayEquivalence`, and load all frozen `testdata/golden/v1.0.0/` fixtures cleanly (`GOLDEN_SAVE_MIGRATION_SPEC.md`).
4. **CI Bench Tracking:** Add a non-blocking benchmark timing check for `BenchmarkScale100RegionsWithSQLite -benchtime=10x` and `BenchmarkScaleFullEarthSimLOD` in release verification logs so future CPU/allocation regressions are caught early.
