# ADR-0002: Branching SQLite Storage, Bilingual CLDR i18n & Multi-Client Wire Contract

- **Status**: Accepted
- **Date**: 2026-12-02
- **Scope**: `internal/storage`, `internal/i18n`, `packs`, `internal/sim/wire`, `internal/tui`

## Context

Worldline must support Git-like branching timelines (`ForkTimeline`, `DiffTimelines`), 100-year searchable chronicles, `<10ms/tick` interactive latency under 100-region scale, seamless retroactive `--lang en|ru` switching, and future Web (HTTP/WS) and Godot frontends.

## Decision

1. **Dual-Tier Storage & Btrfs Hygiene**:
   - Mutable state lives under `~/.local/share/worldline/state/timelines.sqlite` (applying Btrfs `FS_NOCOW_FL` to empty `state/` prior to DB creation on Linux).
   - Compiled historical datasets live separately under `worlddata/worlddata.sqlite` (immutable, `mode=ro&immutable=1`, `DELETE` journal mode).
   - `modernc.org/sqlite` (zero CGO) configured exclusively via DSN `_pragma=` parameters (`journal_mode=WAL`, `synchronous=NORMAL`, `busy_timeout=5000`, `foreign_keys=ON`, `temp_store=MEMORY`, `journal_size_limit=67108864`), split into a 1-connection writer pool and a read-only reader pool, with `wal_checkpoint(TRUNCATE)` on clean shutdown.
2. **O(1) Timeline Forking & Append-Only Chronicle Lineage**:
   - `TickResult.NewChronicle` and `telemetry_monthly` persist append-only in one `BEGIN IMMEDIATE` transaction per turn.
   - Forked branches store `(parent_id, fork_tick, fork_seq)` and reconstruct full history via `WITH RECURSIVE` lineage CTEs over immutable ancestor rows (zero split-brain, zero duplicate rows).
   - Keyframes (`SnapshotEnvelope`, `gzip.BestSpeed`) write asynchronously every 60–120 ticks and synchronously on `Save`/`ForkTimeline`.
3. **Pack Hash Separation & Strict Linting**:
   - `SimPackHash` (canonical sorted gameplay YAML defs) is separated from `LocaleHash` (presentation strings) so fixing translations never invalidates saved timeline replays.
   - `packs/packcheck.go` enforces `KnownFields(true)`, 100% `en`/`ru` key/placeholder/plural parity, terminal cell-width budgets, economic bounds, and QBN interrupt soft-lock checks.
4. **Language-Agnostic Core & CLDR `en`/`ru` `i18n`**:
   - Core state stores `TextRef{Key, Params}` with a typed recursive `ParamValue` union and `DefID`-backed entity names.
   - `internal/i18n` implements CLDR plural rules (`en`: `one/other`; `ru`: `one/few/many/other`) and renders strictly at UI/export boundaries.
5. **Transport-Safe `internal/sim/wire`**:
   - Defines `CommandEnvelope{IdempotencyKey, TimelineID, ExpectedSeq, Type, Payload}`, string-encoded `MoneyDTO` (preventing JS `>2^53` precision loss), server-resolved `LocalizedText` + `GetLocaleCatalog(lang)`, and sequenced `TickDelta{FromSeq, ToSeq, ...}`.

## Consequences

- Switching `--lang en` <-> `--lang ru` retroactively translates all chronicles, modifiers, and entity names on saved timelines.
- Future HTTP/WS Web and Godot frontends bind directly to `internal/sim/wire` without touching simulation packages.
