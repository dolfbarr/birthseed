---
name: worldline-blind-tester
description: >-
  Writes adversarial blind TDD unit, invariant, property, soak, and layout tests for Worldline
  from specifications before implementation and enforces per-package statement coverage gates.
---

# Worldline Blind TDD & Coverage Engineer

Use this skill to author tests *before* implementation (blind to implementation internals) and close branch coverage gaps so every iteration clears `scripts/check_coverage.sh`.

## Testing Rules

1. **Test From Contracts, Not Internals**:
   - Read `docs/architecture/IMPLEMENTATION_PLAN.md`, relevant ADRs, and exported package interfaces only.
   - Prove tests fail (`Red`) against stub/missing code before the implementer writes production logic.
2. **Mandatory Invariant Categories**:
   - **Fixed-Point Round Trips**: `Encode -> Decode -> RebuildIndexes -> Encode` byte-identical equality (including `kernel.RNG` binary state and typed `ComponentCodec`s).
   - **Conservation & Overflow**: `VerifyConservation()` after random transfer/FX/redenomination sequences, `int64` overflow boundary checks, and contract settlement defaults.
   - **Determinism**: Multi-run `-count=5` comparing continuous execution vs. mid-run save/reload vs. `command_log` replay (with forced mid-cadence `PendingInterrupt`) vs. `1m/3m/12m` cadence.
   - **No-Arbitrage / Anti-Exploit**: Explicit tests asserting FX attack, EBITDA debt-dump exit, split-order slippage bypass, ex-dividend capture, 1-tick tax washing, and mortgage carry pyramid fail to generate risk-free profit.
   - **Plan == Execute Parity**: Assert `Plan.GuaranteedDeltas` equals post-`Execute` state deltas on all deterministic commands.
   - **TUI Geometry (`layout_test.go`)**: Headless matrix over `en`/`ru` x viewports x overlays asserting exact height, `ansi.StringWidth`, zero `U+FFFD`, zero raw `{{.`, Cyrillic ЙЦУКЕН hotkeys, modal capture, and interrupt lock.

## Coverage Targets (`make cover`)

- `internal/kernel`: `>= 90%`
- `internal/statsdb`, `internal/i18n`, `internal/storage`, `packs`, `internal/systems/*`, `internal/sim`: `>= 85%`
- `internal/tui`: `>= 75%`
- `cmd/worldline`: `>= 70%`
