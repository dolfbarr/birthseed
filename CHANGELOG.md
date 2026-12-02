# Changelog

All notable user-visible changes to Worldline are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Repository foundation, architecture ADRs, engineering pipeline docs, CI/CD workflow, `depguard` DAG lint rules, per-package coverage gate script, and 6 repo-local agent role skills under `.agents/skills/`.
- Universal deterministic simulation kernel (`internal/kernel`): 128-bit `MulDiv` + overflow-checked `Amount`, `PCG` binary-backed JSON `RNG` + `SplitRNG`, `Clock`/`CalendarDef`, ID-sorted `EntityStore` + typed `ComponentCodec` registry, canonical symmetric multigraph `RelationGraph`, zero-alloc 4-level `ModifierStack`, inflow-first `ContractStore`, double-entry `ResourceLedger` with flow-tracked `FXLiquidityPool` clearing + `PayWithAutoFX` + conservation-exact `RedenominateAll`, BFS wave-tracked `EventBus`, and checksum-verified `SnapshotEnvelope` (`92.2%` statement coverage).
- Core domain schemas (`internal/domain/modern`), CLDR `en`/`ru` `internal/i18n` (`95.8%`), layered strict-YAML `packs/core` + `packcheck` with separated `SimPackHash`/`LocaleHash` (`90.9%`), multi-client `internal/sim/wire` DTOs (`100%`), minimal headless `internal/sim` engine with atomic stepping, FIFO `PendingInterrupts`, and two-phase `Plan/Execute` commands (`89.2%`), and `--headless-sim`/`--sim-batch` CLI.
- Branching pure-Go SQLite `TimelineStore` (`internal/storage`, `85.4%`): Btrfs `FS_NOCOW_FL` `state/` partition, DSN `_pragma` WAL writer/reader pools, versioned migrations, async `gzip.BestSpeed` keyframes, single-tx `RecordTurn`, `O(1)` `ForkTimeline`, `FindLCA`, and `WITH RECURSIVE` CTE lineage for commands, chronicles, and monthly telemetry.
- Stock-Flow Consistent modern-2026 autonomous world economy (`packs/modern-2026`, `internal/systems/{macro,policy,markets,agents,accounting}`, `internal/sim/bootstrap.go`): 6 countries, 8 cities, 6 currencies, 6 sectors, 36 sector equity markets with quarterly ex-dividend drops, 48 autonomous AI firms with SFC circular payroll/revenue/tax flows and endogenous firm birth, Taylor-rule central banks with ZLB floor and fiscal-dominance cap, Sovereign Bonds, atomic 1,000:1 currency redenomination barrier, Inflow-First / Priority-Outflow `PayWithAutoFX` settlement with non-crashing foreclosure, and verified 10-seed x 100-year soak gate.
