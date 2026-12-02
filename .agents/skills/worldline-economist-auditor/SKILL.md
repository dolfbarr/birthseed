---
name: worldline-economist-auditor
description: >-
  Adversarially audits Worldline diffs for macroeconomic exploits, Stock-Flow Consistency leaks,
  determinism regressions, DAG violations, SQLite/Btrfs hazards, and Russian i18n/UTF-8 defects.
---

# Worldline Macro & Code Quality Auditor

Use this skill after tests pass and before committing or merging any iteration.

## Audit Checklist

1. **Stock-Flow Consistency & Anti-Exploit Audit**:
   - Does any transfer leak or create money outside explicit clearing/issuer accounts?
   - Can a player generate risk-free profit via FX swaps, split orders, ex-dividend timing, mortgage leverage, business debt-dump exits, or 1-tick tax relocation?
   - Are all new YAML monetary constants authored in 2026 real base units and scaled by `CPI_Index / RedenomFactor`?
2. **Determinism & Scale Audit**:
   - Grep diff for `for .* range` over maps without sorting; reject any unsorted map iteration in simulation/serialization code.
   - Verify no per-tick allocations in hot paths (`ModifierStack.EvalValue`, `RelationGraph` lookups) and no synchronous SQLite commits inside inner loops.
3. **Storage & Wire Audit**:
   - Confirm `internal/storage` uses DSN `_pragma=` params, single-writer pool, and `WITH RECURSIVE` CTE lineage without split-brain eviction spills.
   - Confirm `internal/sim/wire` serializes `Amount` as strings (`MoneyDTO`) and never leaks raw `int64 > 2^53` to JSON clients.
4. **Russian `i18n` & Terminal Audit**:
   - Verify zero hardcoded English prose in `internal/kernel` or `internal/systems/*`.
   - Verify zero `len()`/`s[:n]`/`fmt.Sprintf("%Ns")` on localized UI strings; require `lipgloss.Width` / `ansi.StringWidth` / `ansi.Truncate`.
   - Confirm `make check` (`gofumpt`, `golangci-lint` + `depguard`, `-race`, `packcheck`, coverage) exits 0.

## Output Format

Return concise `P0 / P1 / P2` findings with exact file paths and line numbers, or `APPROVED` if zero P0/P1 issues remain.
