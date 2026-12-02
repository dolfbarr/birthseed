# ADR-0001: Universal Pure-Go Simulation Kernel & Determinism Contract

- **Status**: Accepted
- **Date**: 2026-12-02
- **Scope**: `internal/kernel`, `internal/domain/modern`, `internal/sim`

## Context

Worldline starts as a modern economic and life sandbox (`v0.1a/v0.1b`) but must scale to 170+ countries, 1,000+ cities, tens of thousands of entities, and non-modern scenario packs without rewriting core simulation primitives or breaking replay determinism across saves, forks, and OS/CPU environments.

## Decision

1. **Zero-Internal-Dependency Kernel (`internal/kernel`)**:
   - All entities share a canonical `EntityID` (`uint64`) and `EntityStore` with ID-sorted `ByKind` and `ByDef` indexes. `LOD` and `LastTick` exist as Day-1 schema hooks; `v0.1` executes all instantiated entities uniformly on atomic 1-month ticks.
   - Typed `ComponentCodec` registry (`RegisterComponent[T]`) serializes complex domain payloads with per-component `SchemaVersion` and upcasters, avoiding untyped `map[string]any` float64 `>2^53` truncation.
2. **PRNG Serialization & Domain Substreams**:
   - `kernel.RNG` wraps `*rand.PCG` with custom `MarshalJSON`/`UnmarshalJSON` delegating to `MarshalBinary`/`UnmarshalBinary` and reconstructing `rand.New(pcg)`.
   - `SplitRNG(worldSeed, domainTag, cityID, tick)` isolates lazy generation from global macro RNG streams.
3. **Zero-Alloc 4-Level Hierarchical `ModifierStack`**:
   - Separates zero-alloc `EvalValue(entityID, statID)` from on-demand `InspectStat` breakdown across `Entity -> City -> Country -> Global` in canonical phase order (`FlatAdd -> Mult -> Override/Clamp`), sorted by `ModifierID`.
4. **Canonical `RelationGraph`**:
   - Symmetric relation kinds canonicalize endpoints to `(min(A,B), max(A,B))`; `FindBetween` returns sorted `[]RelationID` for multigraph support.
5. **128-Bit `ResourceLedger`, Flow-Tracked `FXLiquidityPool` & Atomic Redenomination**:
   - All fixed-point multiply-divide uses `math/bits.Mul64/Div64`.
   - `FXLiquidityPool` is a clearing account (`allowOverdraft: true`) booking spread to `FXSpreadRevenue` and driving FX pressure via exponentially decayed rolling swap flow (not raw overdraft stock).
   - `Redenominate(ccy, 1000)` runs as an atomic pre-settlement epoch barrier at `fx_rate > 10_000`, posting exact truncation residual `-sum` to `RedenominationRounding`.
6. **Inflow-First `ContractStore` & BFS Wave-Tracked `EventBus`**:
   - Scheduled inflows settle before priority outflows `(Priority ASC, CreatedAt ASC, ContractID ASC)` with atomic `PayWithAutoFX` pre-checks.
   - `EventBus` uses BFS wave-depth tracking (`maxWaveDepth=16`, `maxEvents=100_000`).
7. **Two-Phase Commands & Tick Atomicity**:
   - Commands implement `Plan(readView) (ActionPlan, error)` (pure read-only, zero RNG touch) and `Execute(state, rng, plan)`.
   - Multi-month cadences execute as outer loops of atomic 1-month ticks; interrupts surface exclusively at tick boundaries in FIFO `PendingInterrupts`.

## Consequences

- Whole-graph `Encode -> Decode -> RebuildIndexes -> Encode` fixed-point parity is guaranteed from Commit 2.
- Adding new domains (politics, tech waves, legal, sci-fi eras) requires implementing `kernel.System` and registering typed codecs without altering kernel code.
