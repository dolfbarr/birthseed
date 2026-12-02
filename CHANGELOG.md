# Changelog

All notable user-visible changes to Worldline are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Repository foundation, architecture ADRs, engineering pipeline docs, CI/CD workflow, `depguard` DAG lint rules, per-package coverage gate script, and 6 repo-local agent role skills under `.agents/skills/`.
- Universal deterministic simulation kernel (`internal/kernel`): 128-bit `MulDiv` + overflow-checked `Amount`, `PCG` binary-backed JSON `RNG` + `SplitRNG`, `Clock`/`CalendarDef`, ID-sorted `EntityStore` + typed `ComponentCodec` registry, canonical symmetric multigraph `RelationGraph`, zero-alloc 4-level `ModifierStack`, inflow-first `ContractStore`, double-entry `ResourceLedger` with flow-tracked `FXLiquidityPool` clearing + `PayWithAutoFX` + conservation-exact `RedenominateAll`, BFS wave-tracked `EventBus`, and checksum-verified `SnapshotEnvelope` (`92.2%` statement coverage).
