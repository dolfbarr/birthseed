# Worldline Golden Save Migration & Forward/Backward Compatibility Specification (`v1.0.1`)

- **Status:** Audited (`2026-12-14`) & Promoted to `v1.0.1` (`Golden Saves, Performance & SQLite Persistence`) — *must freeze canonical `v1.0.0` fixtures first before any `v1.0.2+` sim/UI changes*
- **Baseline Commit:** `v1.0.0` GA (`e0e81f612a926d13968d83f51b4a237af24929cf`, tag `v1.0.0` `f7085d9ca8424cb189cf643b1009bdd3c5bc1ba8`; `main` schema unchanged at `e01746a`)
- **Primary Packages:** `internal/kernel`, `internal/domain/modern`, `internal/sim`, `internal/storage`, `internal/config`, `tools/gen_golden`, `testdata/golden/v1.0.0`
- **Core Rule:** Freeze canonical `v1.0.0` golden fixtures **before** any `v1.0.2+` simulation/UI changes land, and never regenerate golden binaries automatically inside `go test`.

---

## 1. Current Save Architecture & Verified Compatibility Defects

### 1.1 Architecture Summary
- **Snapshot Container (`internal/kernel/snapshot.go:11-29`):** `SnapshotFormatVersion = 3`. `SnapshotEnvelope` stores `FormatVersion`, `SimVersion`, `PackSimHash`, `WorldDataHash`, `Tick`, `PRNGState` (explicit `rand.PCG.MarshalBinary()`), `StatePayload` (`WorldState`), and SHA-256 `Checksum` (`computeSnapshotChecksum` over `"v=%d|sim=%s|pack=%s|wd=%s|t=%d|" + PRNGState + "|" + StatePayload`).
- **Component Registry (`internal/kernel/entity.go:151-360`, `internal/domain/modern/components.go:1568-1598`):** Registers 18 typed components: 17 at `SchemaVersion = 1` (`Upcast = nil`) and 1 at `SchemaVersion = 2` (`modern:item` with `upcastItemV1ToV2` at `components.go:1361-1366`).
- **Engine Load Reconcilers (`internal/sim/engine.go:456-479`):** Runs inline Chronicle limits migration, 11 `reconcile*OnLoad` hooks (5 version-gated `<0.10.5`, `<0.15.0`, `<0.16.0`, `<0.16.1`, `<0.16.2`; 1 hybrid `<0.11.0`; 5 unconditional), and `ensureGlobalBenchmarkMarkets`.
- **SQLite & Config Schemas:** `timelines.sqlite` (`internal/storage/migrations.go:10`) uses `CurrentSchemaVersion = 2` (with forward-version rejection at `:93-95`); `worlddata.sqlite` uses `WorldDataSchemaVersion = 3` (`worlddata.go:20`); `config.yaml` uses `CurrentSchemaVersion = 2` (`internal/config/config.go:14`).

### 1.2 Seven Concrete Load, Versioning & Migration Defects Found in Code

| # | Defect | Exact File & Lines | Impact on `v1.0.0` -> `v1.0.1` / `v1.1.0` / `v1.2.0` Saves |
| :-: | :--- | :--- | :--- |
| 1 | **`e.CapPoolID` is not re-synced in `Engine.LoadSnapshot`** | `internal/sim/engine.go:64, 456-479` (only set at `bootstrap.go:96`) | Loading into a fresh `NewEngine` or entity-ID-shifted world breaks 20+ market/business/equity/SBLOC ledger calls (`CapPoolID == 0` or wrong pool). |
| 2 | **`Engine.engineFromSnapshot` bypasses `LoadSnapshot` reconciliation** | `internal/sim/diff.go:235-248` (`DiffTimelineInputs`) | Diffing older snapshots skips all 11 `reconcile*OnLoad` hooks and `ensureGlobalBenchmarkMarkets`. |
| 3 | **`ensureGlobalBenchmarkMarkets` error silently discarded** | `internal/sim/engine.go:477` (`_ = ensureGlobalBenchmarkMarkets(...)`) | Silent missing ETF/benchmark markets on malformed/old saves. |
| 4 | **6 copy-pasted SemVer parsers with `"v"`-prefix & prerelease bugs** | `commands_modern.go:407`, `commands_health.go:74`, `commands_housing.go:34`, `commands_cola_union.go:15`, `commands_survival.go:29`, `commands_retirement.go:40` | `shouldReconcilePreV0110` (`commands_health.go:74-85`) fails to strip `"v"` (`"v1.0.0"` fails `Atoi("v1")` -> forces legacy country health overwrite!); `0105`/`0161`/`0162` mishandle `-rc1`/`+build` suffixes; zero numeric `<` guard prevents `"1.10.0" < "1.2.0"` traps or silently truncating future-version saves. |
| 5 | **No `SnapshotFormatVersion` upcaster + envelope/validation gaps + untested `upcastItemV1ToV2`** | `snapshot.go:74-86, 115-117, 137`; `entity.go:215-246`; `components.go:1361-1366` | `DecodeSnapshot` hard-rejects `FormatVersion != 3`; `ValidateEnvelope` does not reject `SchemaVersion <= 0` or `nextVer > entry.SchemaVersion`; `e.Components` map iterates unsorted on encode/decode; `upcastItemV1ToV2` has **0 unit test coverage** (`v0105_shop_credentials_test.go:402-452` stamps `v: 2` directly). |
| 6 | **`TimelineStore.LoadCommandsAfter` blocks 0-command continuation on `SimPackHash` mismatch** | `internal/storage/timeline.go:480-487`; `internal/sim/diff.go:158-205` | Checking `meta.PackSimHash != expected` *before* querying `command_log` makes every `v1.0.0` `timelines.sqlite` fail `DiffStoredTimelines` / resume once `v1.1.0`/`v1.2.0` modifies any pack YAML, even when 0 commands remain after the latest keyframe. |
| 7 | **`config.Load` silently overwrites future `schema_version` & downgrades enums** | `internal/config/config.go:184-276, 309-326` | `Normalized()` stamps `SchemaVersion = CurrentSchemaVersion` without checking `parsed.SchemaVersion > CurrentSchemaVersion`. |

### 1.3 Release-Specific Forward Migration Traps (`v1.0.1` – `v1.2.0`)
- **`v1.0.1`:** `PersonComponent.DeathTick` (`omitempty`) deserializes `0` on `v1.0.0` deceased contacts (`Clock.Year(0) == 2026`); `QuerySocial` must guard `DeathTick > 0` and handle empty `DeathCauseKey`. `config.yaml` must clamp explicit zero `auto_invest_pct` (`0`) to defaults.
- **`v1.0.2`:** Live `ModifierStack` entries on `v1.0.0` saves store legacy `Source: "modern.delta.stress"`; Vital Diagnostics & Drawer must map legacy sources cleanly until overwritten on next tick.
- **`v1.1.0` (Highest Schema Risk):**
  - Must grandfather active `v1.0.0` R3+ doctors (`attending_physician`, `senior_surgeon`, etc.) and bar-admitted lawyers via `reconcileV110ProfessionsOnLoad` so mid-career actors retain promotion/board rights without `ResidencyProgress == 0` soft-locks.
  - Must preserve or alias shipped `CareerDef.ID`, `TrackID` (`"medicine"` vs `"allied_health"`), `FacultyDef.ID` (`medicine_clinical` Bachelor's enrollees/graduates), and `ItemDef.ID` across `CareerComponent`, `CareerHistory`, `JobBoardDefIDs`, `ActiveInterview`, `PendingLayoff`, `PendingPromotionFork`, and `AncestorRecord`.
- **`v1.2.0`:**
  - `LatentAptitudes` (7 axes `1..20`) deserialize to `0` on pre-`v1.2.0` saves -> must deterministically backfill via `kernel.SplitRNG(ws.Seed, "latent_aptitudes_v120", entityID, 0)` (NEVER touching global `ws.RNG`) so migrated actors do not suffer spurious misaligned-vocation stress.
  - Store aptitude discovery states (`Undiscovered`/`Hinted`/`Observed`) in fixed `[7]uint8` or value structs rather than nil `omitempty` maps.

---

## 2. Immutable `v1.0.0` Golden Fixture Corpus

Confirmed via `fd -H testdata` that **zero frozen golden fixtures exist in the repo today** (all existing migration tests serialize live structs dynamically). Before `v1.0.1` code merges, freeze **7 canonical immutable artifacts** under `testdata/golden/v1.0.0/` + `MANIFEST.json` (generated by an opt-in `tools/gen_golden` CLI run once against `v1.0.0` `e0e81f6`/`e01746a`, never auto-regenerated during `go test`):

1. **`v1.0.0_fresh_newborn.json.gz`** — Newborn Tick `0` / Tick `12` from `NewPlayableModernEngine`: parents, family wealth class, heritage/religion, 186-country / 1,116-city `SimLODComponent`, 36 domestic + 8 benchmark markets, maximum `omitempty` / nil-map surface.
2. **`v1.0.0_mid_career_family.json.gz`** — Adult clinician/attorney (`medicine_clinical` / `law_jurisprudence` degrees + licenses), `CareerHistory`, `JobBoardDefIDs`, union/COLA/pension contributions, owned `KindProperty` + `LoanKindMortgage` + mortgage `Contract`, equities, `CompBond`, `CompDeposit`, `CompItem` v2 + subscriptions, active `ModifierStack` entries (`afterglow:*`, `item:ambient:*`), `RelSpouse`, `RelChild`, **both** a deceased contact with `DeathCauseKey != ""` and one with `DeathCauseKey == ""`, `HealthComponent`, `HobbiesComponent`, `BucketList`.
3. **`v1.0.0_uhnw_founder_syndicate_civic.json.gz`** — Self-owned `FirmComponent` (`CapTable`, co-founder/VC, IPO `PublicMarketID` with active `FounderLockupUntil`), commercial + vacation `KindProperty`, active `LoanKindSBLOC`, `OffshoreBalanceUSD`, `PrivateFoundationAccount`, angel/LP holdings, `CompSyndicate`, `CivicOfficeState`, `ActiveCivilCases`, `CriminalRecord`, high-FX currency (`CurrencyEpoch >= 1`, `RedenomFactor > 1`), active `MacroRegime` shock, `TechWaves`.
4. **`v1.0.0_dynasty_3gen_heirlooms.json.gz`** — Gen 3 dynasty (`DynastyGeneration == 3`, `len(DynastyLineage) == 2`), `IsHeirloom: true` (`HeirloomGenCount == 3`), extended kin edges (`RelGrandparent`/`RelGrandchild`/`RelCousin`/`RelInLaw`), trust funds, accumulated personal `Chronicle` + bounded `WorldNews`, visas/citizenships/fluencies/conscription.
5. **`v1.0.0_item_v1_upcast.json.gz`** — Valid `SnapshotFormatVersion = 3` save carrying a raw `modern:item` `ComponentEnvelope{v: 1}` (`SimVersion: "0.10.4"`) to exercise `upcastItemV1ToV2` and legacy item reconciliation.
6. **`v1.0.0_timeline.sqlite`** — Self-contained (`PRAGMA wal_checkpoint(TRUNCATE)`) `TimelineStore` DB (`schema_meta.version = 2`) with root `"main"` + forked `"fork-1"`, keyframes, `command_log`, `chronicle_archive` (`actor_id = 0` & `actor_id != 0`), and `telemetry_monthly`.
7. **`v1.0.0_config.yaml`** — `config.Save` output (`schema_version: 2`) with non-default settings (`language: ru`, `display_currency: eur`, `auto_invest_mode: index`, custom `autopilot_milestones`, `pronoun_policy: historical`).
8. **`MANIFEST.json`** — Records `{git_commit, sim_version, snapshot_format_version, pack_sim_hash, world_data_hash, sqlite_schema_version, config_schema_version}` plus expected entity/contact/asset/debt/degree/loan baselines and SHA-256 digests of every fixture file.

---

## 3. Required Engine, Kernel & Storage Hardening

1. **Central Numeric SemVer Parser (`internal/kernel/semver.go`):**
   - Implement `SemVer{Major, Minor, Patch int}`, `ParseSemVer(raw string) (SemVer, error)` (trim whitespace and `"v"`, split `+build` and `-prerelease`, strict numeric parse), `CompareSemVer(a, b SemVer) int`, and `SemVerLess(simVersion, target string) bool`.
   - Replace all 6 ad-hoc `shouldReconcilePreV*` helpers (`commands_modern.go:407`, `commands_health.go:74`, `commands_housing.go:34`, `commands_cola_union.go:15`, `commands_survival.go:29`, `commands_retirement.go:40`).
   - Add a future-`SimVersion` check in `Engine.LoadSnapshot` returning a structured error when loading a save whose `Major`/`Minor` exceeds the running binary's `SimVersion`.
2. **Envelope Upcaster Pipeline & Canonical Component Ordering (`internal/kernel/snapshot.go`):**
   - Define `MinSupportedSnapshotFormatVersion = 3` and `SnapshotEnvelopeUpcaster` registry (`3 -> 4`, `4 -> 5`, ...).
   - Verify SHA-256 `computeSnapshotChecksum` against the **original raw envelope** before running envelope upcasters (`FormatVersion < SnapshotFormatVersion`), decode `WorldState` + `RNG`, `RebuildIndexes()`, and validate components in **sorted `compID` order**.
3. **`ComponentRegistry.ValidateEnvelope` Hardening (`internal/kernel/entity.go:215-246`):**
   - Reject `env.SchemaVersion <= 0` before entering the upcast loop, and reject `nextVer > entry.SchemaVersion` after each `Upcast` step.
   - Add unit tests in `internal/domain/modern/components_test.go` directly exercising `upcastItemV1ToV2` on raw `v: 1` envelopes.
4. **`Engine.LoadSnapshot`, `diff.go` & Pack ID Immutability (`internal/sim/engine.go`, `internal/sim/diff.go`, `packs/`):**
   - Resync `e.CapPoolID` from `ws.Entities.ByDef("modern:pool:capital_markets")` inside `Engine.LoadSnapshot`.
   - Return (never discard) errors from `ensureGlobalBenchmarkMarkets`.
   - Route `Engine.engineFromSnapshot` (`diff.go:235-248`) through `LoadSnapshot` reconciliation.
   - Add an ID-preservation guard in `packs/packcheck.go` / golden tests preventing unaliased deletion/renaming of shipped `v1.0.0` `CareerDef`, `FacultyDef`, `ItemDef`, and `StoryletDef` IDs.
5. **Safe `SimPackHash` Continuation Policy (`internal/storage/timeline.go:480-529`, `internal/sim/diff.go`):**
   - Separate **Keyframe Continuation** (safe across pack upgrades when `0` pending commands follow the keyframe) from **Historical Command Replay** (strictly hash-locked via `ErrPackHashMismatch`).
   - In `TimelineStore.LoadCommandsAfter`: query matching commands after `afterSeq` first; if `len(cmds) == 0`, return `(nil, nil)` even if `meta.PackSimHash != expected`; if `len(cmds) > 0` and hashes differ, return `ErrPackHashMismatch`. On resume after an upgrade, write a boundary keyframe with the new `PackSimHash`.
6. **`config.Load` Future-Schema Guard (`internal/config/config.go:184-326`):**
   - Capture incoming `parsed.SchemaVersion` before `Normalized()` normalizes to `CurrentSchemaVersion`; surface `LoadNewerSchema` warning/status when `parsed.SchemaVersion > CurrentSchemaVersion` to avoid silently clobbering newer settings.

---

## 4. 8-Point Golden Compatibility CI Verification Contract

Every PR and release (`make test` / `make check`) executes `internal/sim/golden_migration_test.go`, `internal/storage/golden_timeline_test.go`, and `internal/config/golden_config_test.go` verifying all 7 immutable fixtures:
1. **Manifest Integrity:** SHA-256 of every file in `testdata/golden/v1.0.0/` matches `MANIFEST.json`.
2. **Clean Decode & Pool Sync:** `LoadSnapshot` succeeds with zero panics and `e.CapPoolID` matches `ws.Entities.ByDef("modern:pool:capital_markets")[0]`.
3. **Zero Data Loss:** Living/deceased contacts, equity shares, `KindProperty`, `KindBusiness`, `KindItem` (incl. heirloom generation counts), `CompBond`, `CompDeposit`, offshore/foundation/retirement balances, degrees, `CareerHistory`, active licenses, `KindLoan` + `RemainingPrincipal`, and active `ContractStore` counts match `MANIFEST.json` baselines, with `ws.Ledger.VerifyConservation() == nil`.
4. **Migration Fixed Point:** Encoding -> reloading -> re-encoding produces byte-identical snapshots (`bytes.Equal(b1, b2)`).
5. **120-Tick Post-Load Simulation:** Advances 120 atomic ticks cleanly with `VerifyConservation() == nil` every tick and zero `NaN`/`Inf`.
6. **Deterministic Dual-Load Replay:** Two independent loads of each fixture remain byte-identical after 120 simulated ticks.
7. **Bilingual `en`/`ru` Query Sweep:** Exercises `QueryHUD`, `QueryDesk`, `QueryCharacter`, `QuerySocial`, `QueryItems`, `QueryCredentials`, `QueryMarkets`, `QueryBusinesses`, `QueryLoans`, `QueryCashflow`, `QueryWorld`, `QueryRetirement`, `QueryCrimeLegal`, `QueryCivilLegal`, `QueryCivicOffice`, `QueryBucketList`, `QueryFamilyTree`, `QueryLifeBook`, and `QueryActionsHub` in both `en` and `ru` with zero panics, zero `{{` template leaks, and zero raw `modern.` key leaks.
8. **SQLite & Config Golden Gates:** `OpenTimelineStore` migrates/opens `v1.0.0_timeline.sqlite`, validates keyframe continuation across pack hashes vs mid-stream `ErrPackHashMismatch`, validates `QueryChronicle`/`QueryTelemetry`/`FindLCA`, and verifies `v1.0.0_config.yaml` round-trip fidelity.
