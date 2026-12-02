# Deep Fan-Out Plan Review Report: Worldline

> [!CAUTION]
> **Overall Verdict: REVISE BEFORE MILESTONE 1**
> All 6 independent specialist reviewers returned **`REVISE`**. The core thesis (pure-Go offline determinism, double-entry ledger, explicit package DAG, headless engine, bilingual TUI, branching SQLite timelines) is sound, but unpatched P0 failures exist across every layer. All 12 patches and the **v0.1a / v0.1b** phased split have been integrated into [IMPLEMENTATION_PLAN.md](./IMPLEMENTATION_PLAN.md).

---

## 1. Specialist Panel Summary

| Reviewer | Verdict | Counts | Primary Blind Spot Identified |
| :--- | :--- | :--- | :--- |
| **Kernel & Determinism Architect** | `REVISE` | 4 P0, 3 P1 | Treating determinism as a single unbroken run while missing stateful boundary bugs (`encoding/json` zeroing `rand.PCG`, `RebuildIndexes()` map order, non-atomic mid-tick interrupts, redenomination rounding dust, `SimLOD` RNG observer effect). |
| **Macroeconomist & Quant Modeler** | `REVISE` | 4 P0, 3 P1 | Enforcing software double-entry while omitting Stock-Flow Consistency (SFC) and no-arbitrage closure (FX overdraft attack, EV-vs-Equity exit dump, split-order slippage bypass, 1-tick tax washing, unindexed nominal YAML constants). |
| **Storage, Scale & Evolution Engineer** | `REVISE` | 4 P0, 3 P1 | Conflating in-memory Go structs with versioned, multi-branch storage & wire contracts (missing `SnapshotEnvelope`/`ComponentCodec`, chronicle RAM-spill fork split-brain, SQLite/Btrfs/DSN hygiene, p99 sync-commit/gzip stalls, JS `>2^53` `int64` wire truncation). |
| **Lead Game Designer** | `REVISE` | 4 P0, 3 P1 | Missing a unified Time, Bandwidth & Mobility Scarcity Model: conflates UI cadence (`1m/3m/12m`) with sim ticks, replaces human bandwidth with a cash-solvable Stress bar, and allows a dominant NYC-remote/Lagos-CoL meta by Turn 25 followed by a Turn 60+ endgame vacuum. |
| **TUI / UX & `i18n` Craft Designer** | `REVISE` | 3 P0, 4 P1 | Treating Russian `i18n`, ЙЦУКЕН Cyrillic keyboard input, and `80x24` viewport math as Commit-7 polish instead of upstream kernel, linter, and input-stack invariants. |
| **Principal Delivery & Scope Realist** | `REVISE` | 3 P0, 3 P1, 1 P2 | Packing ~12k–18k LOC + 2k–3k YAML into a 7-commit waterfall that delays runnable engine & 100-year soak verification until Commit 6 and omits autonomous Peer AI despite promising `SwitchActor`. |

---

## 2. Deduplicated P0 Blockers (All Resolved in `IMPLEMENTATION_PLAN.md`)

1. **Currency Redenomination Conservation, Cross-Store Desync & `int64` Overflow** -> Lowered trigger to `fx_rate > 10_000`, 128-bit `math/bits.Mul64/Div64`, `RedenominationRounding` residual account, atomic pre-settlement epoch barrier across all stores (`CurrencyEpoch`, `RedenomFactor`).
2. **Keyframe Serialization Breaking DAG, Zeroing `rand.PCG` & Corrupting Typed Components** -> Custom `MarshalJSON`/`UnmarshalJSON` on `kernel.RNG`, versioned `SnapshotEnvelope`, typed `ComponentCodec` registry, ID-sorted serialization & `RebuildIndexes()`, `internal/domain/modern`, `CommandEnvelope`, `DiffTimelines` in `internal/sim`, Commit-2 fixed-point gate.
3. **Non-Atomic `PendingInterrupt` Mid-Tick Halt, Missing `Advance` Log & Cadence Mismatch** -> Outer loop of atomic 1-month ticks, FIFO `PendingInterrupts` at tick boundaries, `Advance{TicksExecuted}` in `command_log`, split `SimPackHash` vs `LocaleHash`, `3m` canonical Quarter (`1m` zoom / `12m` auto-pilot guardrails), `RemainingFastForward` in TUI/session only.
4. **Chronicle Fork Split-Brain & `<10ms/tick` Tail-Latency** -> Append-only `chronicle_archive` + `telemetry_monthly` in one `BEGIN IMMEDIATE` tx/turn, `WITH RECURSIVE` CTE lineage for `O(1)` forks, Btrfs `FS_NOCOW_FL` `state/` partition, DSN `_pragma` WAL hygiene + `writer(1)`/`reader` pools, async keyframes, zero-alloc 4-level `ModifierStack.EvalValue`, Focus-only `on_tick` QBN.
5. **Four Economic & Gameplay Arbitrage Loops** -> Decayed flow-driven FX + PPP/UIP/sovereign risk + depth slippage; Equity-Value exits w/ 24m anti-spike cap + debt covenants + `CapitalMarketsPool`; cumulative per-tick equity slippage + ex-dividend drop; 3-rule international tax + tiered remote COLA/timezone/visa gates; hardened mortgages; 48–64 AI firms + SFC clearing accounts + Sovereign Bonds + CPI-indexed real YAML; 2-layer 100-slot Bandwidth + Strain; Age-18 launch fork & playable Bankruptcy.
6. **Russian `i18n`, Dead ЙЦУКЕН Hotkeys & `80x24` Viewport Collapse** -> Typed recursive `TextRef.ParamValue`, `DefID`-backed names, CLDR Slavic plurals, `lipgloss.Width`/`ansi.StringWidth`/`ansi.Truncate`, Input Dispatch Stack + Cyrillic-to-QWERTY normalizer, `packcheck` width/plural/parity lints, automated headless `internal/tui/layout_test.go`.
7. **Monolithic 7-Commit Waterfall & Inverted Verification Order** -> Reordered into `v0.1a` (9 commits including docs/skills + screenshot harness) and `v0.1b` (5 commits) with minimal Engine and 100-year Soak Gate moved ahead of Character/UI work and unified two-phase `Plan/Execute` commands.
