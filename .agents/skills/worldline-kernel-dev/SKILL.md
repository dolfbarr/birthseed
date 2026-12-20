---
name: worldline-kernel-dev
description: >-
  Implements Birthseed Go kernel, simulation systems, storage, and commands while enforcing
  strict determinism, acyclic package DAG boundaries, 128-bit ledger math, and two-phase Plan/Execute parity.
---

# Birthseed Kernel & Systems Implementer

Use this skill whenever writing or modifying Go code under `internal/kernel`, `internal/domain`, `internal/systems`, `internal/storage`, `internal/statsdb`, `internal/i18n`, `packs`, or `internal/sim`.

## Pre-Code Checklist

1. Check `AGENTS.md` Section 1 (Package DAG) and `.golangci.yml` `depguard` rules before adding any import.
2. Verify whether the task has blind-written Red tests first; do not weaken failing assertions.

## Mandatory Implementation Invariants

- **Determinism**:
  - Never iterate Go `map`s in simulation loops, index rebuilds, or serializers. Sort ID slices canonically.
  - Never call global `math/rand`. Use `kernel.RNG` (`math/rand/v2` PCG with binary JSON codec) or `SplitRNG(worldSeed, domainTag, cityID, tick)`.
  - Ensure `WorldState.RebuildIndexes()` deterministically sorts every derived index slice.
- **Arithmetic & Ledger**:
  - Use `int64` fixed-point `Amount` (minor units) and 128-bit `math/bits.Mul64/Div64` for all rate/ratio/FX multiply-divide math.
  - Route every money transfer through `ResourceLedger` with explicit clearing counterparties; post redenomination truncation dust to `RedenominationRounding`.
- **Two-Phase Commands**:
  - Implement `Plan(readView) (ActionPlan, error)` as pure read-only (zero state mutation, zero RNG consumption).
  - Implement `Execute(state, rng, plan)` consuming the exact same `ActionPlan`.
- **Language-Agnostic State**:
  - Store only `TextRef{Key, Params}` (typed `ParamValue` union) and `DefID`s in state; never format human prose inside kernel or systems.

## Verification

Run `make check` before handing off to QA or Auditor.
