# ADR & Wave Execution Plan: Birthseed `v2.1.1` – `v2.5.0`

**Status:** Approved (`2026-12-21`)  
**Baseline:** `v2.1.0` (`HEAD e1f0f884` on `main`, `SimVersion = "2.1.0"`, CI-first release guard `scripts/tag_release.sh` live-verified)

---

## 1. Summary & Context

A 12-dimension empirical audit of Birthseed `v2.1.0` (Gameplay, Balance, Performance, Code Quality, Promo Site & Materials, GitHub Repo, Features, Quality of Life, Stats, Possibilities, Tests, and Real-Life Coverage & Data) identified five systemic improvement axes:

1. **Live P0 Correctness & UX Bugs:** Split-brain `ComplianceRisk` (`PersonComponent` vs `BaseStats`), `CmdPassToHeir` bricking `KindFamilyOffice` and severing assumed mortgages, global `c`/`f` swallowing `Tax & FIRE` and `City Compare` planners, Settings persistence wiping `MemoirVoice`/`DefaultIronman`/`DefaultQuickStart`, 4 `v1.6.0` modals leaking stale mouse hitboxes, filtered Markets/Social cursor mismatch, server chronicle drop on world-news compaction, multi-currency `CapitalTaxLedger` summation without FX, WebUI `$0` debt omission of `KindLoan` liabilities, End Screen labeling `PeakCashUSD` as "Peak", and Homebrew formula `v`-prefix smoke mismatch.
2. **Macroeconomic Balance & Empirical Data Integrity:** Negative expected real returns on global ETFs/Gold/Commodities/Crypto (zero ERP + static `0.024/0.028` macro), 6 untaxed passive/civic income streams, unlimited GM-SaaS cloning + non-dilutive `+35%` IPO cash + uncapped R&D, `50x–106x` remote geo-arbitrage, flat PIT crushing entry urban workers (`-$1,352/mo` NYC Frugal), risk-free VC/PE LP NAV double-counting, corrupted non-Core-6 city capitals/Zipf populations/grid coordinates, and 14 unwired Schema v3 columns in `world_earth.yaml`.
3. **Hot-Path Performance & Verification Blind Spots:** Synchronous full-world `EncodeSnapshot()` on every RPC mutation & TUI turn, redundant JSON marshal+unmarshal round-trip in `Entity.FlushAndValidate`, WebUI double full-bundle + full biography rebuild per tick, `1,879` LOC WebUI with zero JS/Playwright tests, zero Go `Fuzz*` targets, `13/181` (`7.2%`) `Plan()`/`Execute()` command parity coverage, and false-pass future-schema test in `internal/storage/timeline_test.go:327`.
4. **Public Materials, Governance & Platform Parity:** `site/` frozen at `v1.0.6` (TUI-only), `README.md` frozen at `v1.7.0`, empty GitHub `homepageUrl`/`repositoryTopics`, disabled `main` ruleset, missing `SECURITY.md`/`CONTRIBUTING.md`/templates, missing EULA community mod carve-out, WebUI raw-JSON Actions Hub, 9 dead `WorldRuleset` fields + `"usd"`/`12`-month leaks, and unselectable community `kind: locale` packs.
5. **High-Leverage Organic Growth:** Zero-trust deterministic shared-seed challenges (`command_log` replay verification) and a stateless `js/wasm` 10-year browser promo demo.

---

## 2. Resolved Architectural Decisions

| # | Decision Branch | Locked Decision | Trade-Off Accepted |
| :-: | :--- | :--- | :--- |
| **D1** | **Wave Cadence** | 6 atomic waves: `v2.1.1` -> `v2.1.2` -> `v2.2.0` -> `v2.3.0` -> `v2.4.0` -> `v2.5.0` | More release cycles, smaller blast radius and first-try green CI releases via `scripts/tag_release.sh`. |
| **D2** | **Repo History, Governance & EULA (`v2.1.1`)** | Keep Git history & signed tags (`v1.0.0–v2.1.0`) intact; add CI tracked-file size gate (`>500 KB`, allowlisting golden fixtures); enable GitHub `main` CI ruleset; refresh repo metadata/`site/`/`README.md`; add EULA `Section 1(e)` Community Mod & Wire Client carve-out + MIT header on `sdk/ts/birthseed-wire.d.ts`. | Keeps historical `364 MB` clone size to preserve signed tag integrity with zero history rewrite risk. |
| **D3** | **CI Verification Stack (`v2.1.2`)** | Run `node --test` JS unit suite, Playwright Chromium WebUI E2E (with `axe-core` a11y), and bounded `10s` Go smoke fuzzing as required parallel jobs in `.github/workflows/verify.yml`. | Adds parallel Node/Playwright shards with zero wall-clock penalty relative to the `~5m17s` balance/playthrough shard. |
| **D4** | **Macroeconomic Balance Policy (`v2.2.0`)** | Strict empirical realism across all systems: positive asset-class ERP, tax all 6 passive/civic streams, 4-bracket progressive PIT (making NYC/FRA/SGP/BER entry workers Frugal-solvent), cap GM-SaaS/IPO/R&D/remote-arbitrage/LP/Prison-GED exploits, recalibrate `tools/balance` + add `ArchOptimizerBot`. | Tightens late-game compounding and changes post-update cashflows on loaded saves for a coherent, exploit-free macroeconomy. |
| **D5** | **Empirical Data Overhaul (`v2.2.0`)** | Full offline open-data ETL via `tools/ingest`: ingest CC-licensed GeoNames `cities15000.txt`, UN WPP 2024 `q_x`/`ASFR`, World Bank WDI/WGI, IMF WEO Debt/GDP, TI CPI, and OWID/Maddison; regenerate `world_earth.yaml` with true 1,116-city coords/capitals/populations/hazards + top-80 hub sector bonuses + wire top Schema v3 columns. | Changes `SimPackHash` in `v2.2.0` and requires synchronized `THIRD_PARTY_NOTICES.md` + `DATA_SOURCES.md` provenance. |
| **D6** | **WebUI Parity Architecture (`v2.3.0`)** | **Hybrid WebUI parity:** bespoke interactive panels for core loops (HUD Vitals, Opportunities, Markets Buy/Sell, Career/Edu/Biz/Housing/Social, Death/Heir, Autopilot, Decision Planners, Timeline Diff, `--web` auto-launch) + auto-generated typed forms from `WireCommandCatalog` JSON Schema for all remaining 181 commands (zero raw-JSON `<textarea>`). | Full 181-command playability without duplicating 37 bespoke hand-coded web modals. |
| **D7** | **Minor Release Decomposition (`v2.2.0`–`v2.4.0`)** | `v2.2.0` (Balance + Real-Life Data + Schema v3), `v2.3.0` (Hybrid WebUI + Wire/Stats/Telemetry + Multi-Era `WorldRuleset`/Locale + TUI Continue/Timeline Manager), `v2.4.0` (Gameplay & Narrative Depth: Childhood/Retirement/Proxy-Fight/NPCs/+50 Storylets/+6 Scenarios/YAML Mod Verbs). | Cleanly isolates balance/data envelope changes from UI/wire refactors and narrative content waves. |
| **D8** | **Committed `v2.5.0` Strategic Bets** | Commit **2** flagship bets to `v2.5.0`: (1) **Deterministic Shared-Seed Weekly Challenges & Cryptographic Command-Log Replay Verifier** (`birthseed export-replay` / `verify-replay`), and (2) **Stateless `js/wasm` 10-Year Browser Promo Demo** (`cmd/birthseed-wasm`, SQLite-free, GitHub Pages & itch.io HTML5). Defer Electron/Steamworks, Official Multi-Era DLC Packs, Mod Hub/Studio, `Birthseed-Gym` AI Bench, and `wazero` scripting to Post-`v2.5.0` R&D Backlog. | High organic discovery and zero external runtime bloat while staying 100% pure-Go. |

---

## 3. Edge Cases, Invariants & Backward-Compatibility Guardrails

1. **Lineage-Safe Annual GC (`v2.1.2`):** Annual deterministic GC (`Tick % Clock.TicksPerYear == 0`) MUST NEVER delete dead `KindPerson` entities referenced in family trees, memorials, parents, children, spouses, or estate heirs. Only dead `KindFirm`, `KindLoan`, matured `KindItem` (bonds/CDs) with zero ledger balance and zero active graph edges, expired contracts older than 12 ticks, and zero-balance dead `Ledger.Accounts` are purged.
2. **Snapshot & Save Upcasting (`v2.1.1`–`v2.5.0`):**
   - `testdata/golden/v1.0.0/` and frozen `testdata/golden/v2.0.0/` MUST pass the 8-point compatibility gate on every release.
   - `v2.1.1` reconciles legacy `ComplianceRisk` on load via `max(pc.ComplianceRisk, BaseStats["core:stat:compliance_risk"])`.
   - `v2.1.2` upcasts `ChronicleEntry.WorldNews` on load inside `internal/sim` using the legacy key table removed from `internal/kernel/bus.go`.
   - `v2.1.2` SQLite migration `v4 -> v5` is strictly additive (Hall of Fame indexes + multi-metric `telemetry_monthly`); `OpenTimelineStore` rejects `schema_meta.version > CurrentSchemaVersion` without mutating the DB.
3. **Multi-Era Determinism (`v2.3.0`):** Zero hardcoded `"usd"`, `"USA"`, `/12`, `%12`, or `+216` in simulation/query paths; all systems honor `ws.ReserveCurrency()`, `ws.Clock`, and `ActiveRuleset`.
4. **Stateless `js/wasm` Isolation (`v2.5.0`):** `cmd/birthseed-wasm` uses `//go:build js,wasm` with an in-memory `TimelineArchive = nil` stub (zero `internal/storage` / `modernc.org/sqlite` imports) and a 120-tick (10-year) demo cap bridging `internal/webui/assets/*` via `window.birthseedWasmRPC`.
5. **CI-First Forward-Only Release Policy:** Every wave merges signed into `main`, pushes `main` first, waits for remote `CI (main)` `success`, and tags via `./scripts/tag_release.sh vX.Y.Z --push`.

---

## 4. Wave-by-Wave Implementation Checklist

### Wave 1 — `v2.1.1`: P0 Bug Fixes, QoL Integrity, Promo Site & Repo Refresh
- [ ] Unify `ComplianceRisk` onto `pc.ComplianceRisk` across `v1.4`/`v1.5` (`G1`) with legacy reconciliation and regression tests.
- [ ] Fix `CmdPassToHeir` to transfer/merge `KindFamilyOffice` and preserve assumed mortgage `prop.LoanEntityID` (`G2`).
- [ ] Fix `handleSimApplyLocked` chronicle archival to track `ChronSeqCounter` instead of `len(Chronicle)` (`CQ3`).
- [ ] Convert multi-currency `CapitalTaxLedger` values via `ConvertToReserve` in `queries_markets.go` (`CQ7`).
- [ ] Fix `QueryLifeSummary`/`endscreen.go` Peak Net Worth (`S4`) and `WirePortfolio` `KindLoan` liabilities + asset breakdown (`S3`).
- [ ] Fix global `"c"`/`"f"` planner pass-through (`Q1`), Settings `MemoirVoice`/`DefaultIronman`/`DefaultQuickStart` wipe (`Q2`), 4 `v1.6.0` modal hitboxes/Cyrillic `%-Ns` alignment/raw enums (`Q3`/`Q7`), filtered Markets/Social cursor indexing (`Q5`), Status Inspector `1..5`/`h`/`l`/scroll collisions (`Q9`), Interrupt `1..9` & `keymap.go`/`help.go` fixes (`Q10`).
- [ ] Fix WebUI `Space` behind open `<dialog>`, `BigInt` precision & `cf-net` currency formatting, `e.code` Cyrillic hotkeys, WS disconnect rejection + backoff reconnect, and chronicle `seq` dedup (`Q6`/`T1`).
- [ ] Fix Homebrew smoke assertion `birthseed #{version}` (`GH2`); update `site/` (`v2.1.0`, GUI+TUI showcase, Apple Silicon `arm64`, Cosign/SBOM, SEO/OG, scoped `PRIVACY.md`) (`PM1–PM6`); rewrite `README.md` + sync 8 stale docs + add `SECURITY.md`/`CONTRIBUTING.md`/`CODE_OF_CONDUCT.md`/templates/`CODEOWNERS` (`GH1`/`GH4`/`GH7`); wire `check_sbom_licenses.py`, `packcheck`, `--serve`, SDK asset & `>500 KB` file guard (`GH5`/`GH6`); add EULA `Section 1(e)` Mod & Wire Client carve-out + MIT `sdk/ts/birthseed-wire.d.ts` (`GH8`); configure live GitHub metadata & enable `main` CI ruleset (`GH3`).

### Wave 2 — `v2.1.2`: Performance, Persistence & Verification Hardening
- [ ] Remove eager pre-mutation `EncodeSnapshot()` in `internal/server/dispatcher.go` & per-turn TUI snapshot/gzip in `model_timelines_render.go`; `sync.Pool` `gzip.Writer` (`P1`).
- [ ] Skip redundant `ValidateEnvelope` re-unmarshal on freshly marshaled dirty typed cache entries in `Entity.FlushAndValidate` (`P2`).
- [ ] Deduplicate WebUI WS push vs RPC `refreshBundle()`, lazy-load `LifeBook`/`Countries`/`Markets`, deduplicate `QueryMarkets` (`P3`).
- [ ] Add server `PruneArchivedPersonalChronicle`, lineage-safe annual GC (`P4`), `O(k)` backward `appendChronicleSince` + `WorldNews` hysteresis (`P5`).
- [ ] Harden SQLite `TimelineStore` (`_txlock=immediate`, `cache_size`, prepared statements, `IN (?, 0)`, v5 HoF indexes) (`P6`) and hot-loop allocation sweep (`BorrowComponent`, `SimLOD`, `EventBus.Drain`, `Ledger.Recent`, `ContractStore`, `minExpiry`, immutable `LoadedBundle`, coalesced WS writes) (`P7`/`P8`).
- [ ] Eliminate global singletons in `hydrate.go` (`CQ1`), move 35 `modern.chron.*` keys out of `kernel/bus.go` + tighten `.golangci.yml` (`CQ2`/`CQ9`), extract shared `sim.TimelineSession` (`CQ4`), propagate silent `_ =` errors (`CQ6`), split `app.js` into native ES modules (`CQ9`).
- [ ] Add `node --test` + Playwright Chromium E2E + `axe-core` + `/ws` test (`T1`), 5 Go `Fuzz*` targets with 10s CI fuzzing (`T2`), 181-command `Plan()`/`Execute()` parity harness (`T3`), server `-race` concurrency & rollback stress tests (`T4`), fix `timeline_test.go:327` false pass + `v3->v4->v5`/corruption tests (`T5`), freeze `testdata/golden/v2.0.0/` (`T6`), AST wire safety & `wiregen` golden drift checks (`T7`), Mod SDK quota & live server tests (`T8`), styled SGR TUI golden & 37-modal matrix (`T9`), expanded determinism/soak (`T10`), ratchet coverage & deduplicate CI playthroughs/shard symmetry (`T11`).

### Wave 3 — `v2.2.0`: Macroeconomic Balance & Real-Life 186-Country / 1,116-City Data Overhaul
- [ ] Add asset-class ERP & live macro aggregation to global benchmarks & equities (`B1`); tax all 6 passive/civic income streams (`B2`); cap GM-SaaS/IPO dilution/R&D (`B3`), remote geo-arbitrage (`B4`), LP NAV double-count (`B6`), Prison GED/workshop (`B7`), CMNN double-count (`B10`); add 4-bracket progressive PIT (`B5`), MD/PhD/Law ROI rebalance (`B8`), PPP storylet scaling (`B9`), and `ArchOptimizerBot` in `tools/balance` (`B11`).
- [ ] Re-ingest all 1,116 cities from GeoNames `cities15000.txt` + Haversine USGS/IBTrACS/WRI Aqueduct ETL + top-80 hub sector bonuses (`D1`); wire top Schema v3 columns + CI column-consumer check (`D2`); re-ingest UN WPP 2024 `q_x`/`ASFR`, OWID/Maddison, WDI/WGI, IMF WEO Debt/GDP, TI CPI + audited statutory tax table + anti-constant-ratio `packcheck` guard (`D3`/`D4`/`D6`).

### Wave 4 — `v2.3.0`: Hybrid WebUI Parity, Full Stats/Telemetry, Multi-Era & Localization Parity
- [ ] Auto-generate JSON Schema + localized titles in `WireCommandCatalog` (`tools/wiregen`) + typed schema forms in WebUI Actions Hub (`F2`); replace count-only `WireQueryGenericView` shims + add missing RPCs (`F2`/`S1`).
- [ ] Build custom interactive WebUI panels (HUD Vitals, Opportunities, Markets Buy/Sell, Career/Edu/Biz/Housing/Social, Death/Heir, Play/Pause/Autopilot, Planners, Memoir, Timeline Diff, `CHF`/`CNY`, responsive/`high_contrast`, `--web` auto-launch + WS idle-exit) (`F1`/`F6`/`Q6`).
- [ ] Wire 9 dead `WorldRuleset` fields & eliminate `"usd"`/`"USA"`/`12`-month leaks (`F3`); dynamic `bundle.Languages()` pickers + WebUI `locale.catalog` + `pickLang` ratchet (`F4`/`CQ8`); TUI Continue Saved Life + Timeline Branch Manager (`Q4`), 3-tab Launch Screen (`Q8`), `visa_matrix` search (`Q10`), stage onboarding (`Q11`).
- [ ] Activate 12-metric SQLite `telemetry_monthly` (`S1`), hydrate WebUI `WealthTrajectory` (`S2`), itemize 8 BW drivers + habituation + Pillar 5 (`S5`), unify Cashflow & Desk (`S6`), surface Capital Tax/EBITDA/R&D/ICL/Frozen Escrow (`S7`), extend `JournalPoint` (`S8`), enrich Hall of Fame (`S9`), add `QueryCharacterBenchmarks` percentiles (`S10`), and encapsulate TUI modals / split monoliths (`CQ5`).

### Wave 5 — `v2.4.0`: Gameplay & Narrative Depth + Modding Expressiveness
- [ ] Childhood Activity loop (`6–17`) & active Retirement (`65+`) (`G3`); `CmdLaunchProxyFight` & `CmdTakePrivateLBO` (`G4`); orientation-aware NPC autonomy + bidirectional NPC interrupts (`G5`); `+40–50` UHNW/Dynasty/Civic/Syndicate/Secrets + `25–35` regional storylets + regional MNCs/top-60 mobility (`G3`/`D5`); `+6` scenarios & expanded `ScenarioObjectiveDef` (`G7`); Autopilot `v1.3–v1.5` parity (`G6`); YAML storylet tag/chain/wage-scaled verbs, `worlddata.sqlite_path` resolution, `birthseed pack init` & Pack Manager (`F5`).

### Wave 6 — `v2.5.0`: Shared-Seed Challenges & Zero-Install `js/wasm` Browser Demo
- [ ] Challenge Seed Code encoder/decoder (`BS25-...`) in TUI & WebUI + `birthseed export-replay` / `verify-replay` (`POS4`).
- [ ] Stateless `cmd/birthseed-wasm` (`//go:build js,wasm`, SQLite-free, 120-tick cap) bridging `internal/webui/assets/*` on GitHub Pages `/demo/` & itch.io HTML5 (`POS6`).

### Post-`v2.5.0` R&D Backlog (Deferred)
- Electron + Steamworks GA Desktop Shell (`POS1-B`); Official Multi-Era Expansion Packs (`Sol Belt 2240`, `1991 Post-Soviet`, `1920s Interwar`) (`POS2`); Community Mod Hub, Browser Pack Studio & Steam Workshop (`POS3`); `Birthseed-Gym` AI Agent Benchmark & BYOK Narrator (`POS5`); Pure-Go `wazero` Procedural Mod Scripting (`POS7`).

---

## 5. Verification & Acceptance Contract

- **Universal Gate:** `make check` green (all package coverage floors + `TestVerifyWorkflowCoversAllGoPackages`) -> signed merge to `main` -> `git push origin main` -> remote `CI (main)` `success` -> `./scripts/tag_release.sh vX.Y.Z --push` -> remote `Release` & `Deploy Promo Site` `success`.
- **Wave-Specific Gates:** `v2.1.1` (all P0 bug regression tests + fresh `site/` GUI/TUI screenshot inspection + live GitHub metadata/ruleset check); `v2.1.2` (`>=50%` benchmark latency/alloc reduction + `node --test` + Playwright/axe-core + 5x `10s` fuzz + 181-command parity + server `-race` + `v1.0.0`/`v2.0.0` golden gates); `v2.2.0` (`make balance-strict` with `ArchOptimizerBot` + `make playthrough` + `packcheck` anti-constant-ratio & Schema v3 consumer checks); `v2.3.0` (Playwright WebUI parity E2E + `scifi-sol-starter` multi-system 120-tick test + `locale-de-starter` UI selection + 37-modal TUI matrix); `v2.4.0` (expanded playthroughs + YAML tag/chain mod tests); `v2.5.0` (`export-replay`/`verify-replay` bit-exact test + `GOOS=js GOARCH=wasm` build & Playwright demo E2E).
