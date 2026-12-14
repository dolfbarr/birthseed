# Worldline Post-GA Diagnostics Technical Specification: Vital & Status Causality Inspector (Health, Stress, Bandwidth & Burnout Diagnostics)

- **Status:** Planned (`v1.0.4` — built on top of `v1.0.2` UI-Kit & `v1.0.3` Stitch Design System; integrates Stitch `f_w` `[1] All Pillars` / `Promotion Odds` / 1-click remediation + `[Tab: Minimize]` on live `55/78/95` math)
- **Target Release:** `v1.0.4` (`QoL Upgrades, Vital Causality Inspector & v1.0.0 Dead Hooks` — originally drafted under `V102` identifier; see [`STITCH_DESIGN_SYSTEM_ANALYSIS.md`](STITCH_DESIGN_SYSTEM_ANALYSIS.md))
- **Primary Packages:** `internal/domain/modern`, `internal/systems/household`, `internal/systems/health`, `internal/sim`, `internal/tui`, `packs/modern-2026/locale`
- **Hard Invariants:**
  - Strict acyclic package DAG (`golangci-lint` `depguard`): `internal/systems/*` never import each other, `i18n`, or `sim`; `internal/sim` may call exported read-only helpers in `internal/systems/household` and `internal/domain/modern`.
  - Zero new serialized `WorldState` fields (full `v1.0.0` snapshot backward compatibility, 100% deterministic simulation, zero ledger/SFC impact).
  - Language-agnostic `kernel.TextRef` driver labels rendered strictly at `internal/sim` / `internal/tui` boundaries (never persisted prose in `WorldState`).
  - Bilingual EN/RU `packcheck`, `l10n_audit_test`, and `l10n_ast_test` parity.
  - Per-package statement coverage thresholds (`internal/kernel >= 90%`, `domain`/`systems/*`/`sim`/`packs >= 85%`, `tui >= 75%`).

---

## 1. Verified Root-Cause Audit (7 Compounding Visibility Gaps)

Worldline models `core:stat:health`, `core:stat:stress`, `core:stat:education`, `core:stat:credit_score`, `core:stat:reputation`, and `modern:stat:efficiency` (`packs/core/stats.yaml:1-36`, `packs/modern-2026/stats.yaml:37-43`), with `BandwidthUsed/BandwidthCap` and `StrainLevel` serving as the workload/fatigue axis (there are no separate Happiness, Mood, Energy, or Hygiene stats). Today, players cannot inspect why Health is low or Stress is high because seven architectural and UI gaps obscure almost every causal driver:

1. **Inline destructive `BaseStats` mutation with discarded context:** 14+ simulation systems mutate `ent.BaseStats["core:stat:health"]` and `ent.BaseStats["core:stat:stress"]` directly via `clamp(...)` without recording structured driver rows. `household.System.buildStressContext` (`internal/systems/household/system.go:650-1250`) and `modern.OngoingStressLoad` (`internal/domain/modern/stress.go:342-602`) compute exact stress equilibrium targets, passive buffers, and bandwidth breakdowns every tick and immediately discard them.
2. **Dead/misleading `[i]` Drawer provenance:** `Engine.InspectActorStat` (`internal/sim/queries.go:1486-1527`) only reports `kernel.ModifierStack` entries (`internal/kernel/modifiers.go:175-212`). Zero systems attach modifiers to `core:stat:health`; `core:stat:stress` receives at most 3 opaque entries (`afterglow:<pid>`, `item:ambient:<pid>`, `item_stress_cap:<pid>`) tagged with generic `Source: "modern.delta.stress"`. Illness, injury, burnout, stress, and habit debuffs attach to `modern:stat:efficiency`, which `drawer.go:929-938` omits—causing `[i]` to display `Health: X -> X`, `Stress: Y -> Y`, `No active modifiers` even during severe health wear or burnout.
3. **Invisible `BandwidthUsed/BandwidthCap` & `StrainLevel`:** `Engine.QueryHUD` computes `BandwidthUsed` and `BandwidthCap` (`internal/sim/queries.go:2348-2351`), yet production code in `internal/tui/` has zero references to either field. `PersonComponent.StrainLevel` (`internal/domain/modern/components.go:640`) is never projected to any query DTO.
4. **HUD reads raw `BaseStats` for Health and Stress instead of effective values:** `Engine.QueryHUD` (`internal/sim/queries.go:2335-2336`) reads raw `actor.BaseStats["core:stat:health"]` and `["core:stat:stress"]` instead of evaluating `ws.Modifiers.EvalValue(...)` (unlike `Education` and `Reputation` on lines `2337-2338`), diverging from `ApplyV0102StressTick` (`internal/systems/household/stress_strain.go:150`) and `drawer.go:941-946`.
5. **Hidden somatic & psychological state drivers:** `ActiveTraumas`, `ActiveAfterglows`, `CopingTraits`, `HealthNeglectUntilTick`, `CrisisAdaptation`, `NomadBurnoutActive` (visible only inside `[V]` Mobility Modal at `mobility_modal.go:295`), and the sub-components of `EffectiveBioAge` (`BioAgeOffsetYears`, `HabitBioAgeYears`, `ChronicBioAgeYears`) are omitted from `HUDView`, `CharacterView`, and `HealthSummaryView`.
6. **Static read-only gauges, pills & status rows:** `RenderHUD` (`internal/tui/hud.go:423-559`) registers zero `PaneHit` click targets on Health or Stress gauges. Status pills `ChronicBurnout`, `EmergencyHousing`, `WelfareActive`, `Bankrupt`, and `ActiveDisasterKind` (`hud.go:290-333, 378-391`) declare `onClick: nil`. `[1] Life` `Health:`, `Care:`, and `Habits:` rows (`desk.go:245-339`) register no `PaneHit` regions, and `handleMouse` (`mouse.go:29-54`) ignores `MouseActionMotion` (no hover tooltips).
7. **Dead `TurnDelta` (`Model.LastDelta`):** `Model.LastDelta` (`desk.go:32-39`, `model.go:518,3915-3922`) captures `HealthDiff` and `StressDiff` every step but is never rendered anywhere in `internal/tui/`.

---

## 2. Single-Source-of-Truth Vital Causality Engine (Zero New Persisted State)

Mirror the proven read-only `QueryCashflow` (`internal/sim/queries_cashflow.go:12-523`) projection pattern as `Engine.QueryVitalStatus(lang string) VitalStatusBreakdownView` in `internal/sim/queries_vitals.go`: reconstruct itemized monthly drivers deterministically from live `WorldState` with **zero new persisted simulation state**.

### 2.1 Shared Domain & Household Helpers
- **Shared Breakdown Types (`internal/domain/modern/stress.go`):**
  - Introduce `VitalDriverItem{Key string, Label kernel.TextRef, Delta float64, Unit string, Category string, Severity string}` (or parallel typed breakdown slices) and `OngoingStressLoadWithBreakdown(in OngoingStressInput)`.
  - `OngoingStressLoad` delegates cleanly to `OngoingStressLoadWithBreakdown` so tick execution and UI inspection share 100% identical equilibrium math, bandwidth accounting, trauma floors, and passive buffers with zero drift.
- **Exported Read-Only Context Helper (`internal/systems/household/system.go`):**
  - Export a pure read-only helper `InspectStressContext(...)` (zero mutation, zero RNG) reusing `buildStressContext` so `internal/sim/queries_vitals.go` never duplicates the 600-line household stress/bandwidth accumulator while honoring package DAG rules (`sim -> systems/household -> domain/modern`).

### 2.2 Four Structured Diagnostic Pillars in `VitalStatusBreakdownView`
1. **Health (`core:stat:health`) & Effective Bio-Age:**
   - Effective vs base Health, `LastDelta.HealthDiff` recent shift, and estimated monthly net HP trend (`+/− per mo`).
   - Itemized ongoing drivers: post-45 `MonthlyAgingHealthWear`, `Acute` severity penalty vs public (`+1.2`) / private (`+2.4`) care offset, uncontrolled somatic `Chronics` (`-0.30/mo` each), `HabitToleranceStressAndWear` somatic wear, high-stress/burnout wear tiers (`stress >= 70/85/95`, `ChronicBurnout -1.2/mo`, `HealthNeglectUntilTick` `1.5x`/`-0.35/mo`), `EmergencyHousing` wear, `FocusRecover` (`+0.5/mo` when `stress < 70`), item `HealthRegenMonthly`, active hobby/sport regen (`+0.15..+0.20/mo`), horse upkeep (`+0.25/mo`), prison/pretrial wear, conscription (`+0.5/mo`), and `Physique` `HealthWearMult` scaling note.
   - `EffectiveBioAge` decomposition: `ChronologicalAge + BioAgeOffsetYears + HabitBioAgeYears + ChronicBioAgeYears`.
2. **Stress (`core:stat:stress`), Equilibrium & Resilience:**
   - Effective vs base Stress and `LastDelta.StressDiff`.
   - Live **Equilibrium Target (`EffectiveTarget`)** decomposed into `WorkLifeAmbient`, `NonSuppressibleFloor` (incarceration floor `62`, emergency housing `+9`, trauma floor), `PassiveStressBuffer` attenuation %, and `Willpower` (`StressGainMult` / `StressRecoverMult`).
   - Itemized active stressors: career rung/branch, self-managed & GM-managed businesses, concurrent switching penalty, side hustle, enrolled degree, job search / unemployment stigma, lifestyle tier, housing / overcrowding / upkeep shortfall / arrears, minor dependents, `MentalHealthAmbientStressOffset`, LDR stress, `NomadBurnoutActive` (`+1.0/mo`), active affairs, workplace/business rivals, identity stigma, hobbies, elder parent care, conscription, legal/prison ambient load, and social/item/vacation relief buffers.
   - Active psychological state: decaying `ActiveTraumas` (current load + remaining months), active `ActiveAfterglows`, `CopingTraits`, `CrisisAdaptation`, and proximity to next Stress Break threshold (`55 / 78 / 95`).
3. **Bandwidth (`BandwidthUsed / BandwidthCap`) & Burnout Strain:**
   - Exact `BandwidthUsed / BandwidthCap` utilization and headroom/overload delta.
   - Itemized BW consumers: job, self/GM businesses, concurrent hybrid switching penalty, side hustle, enrolled degree, children, hobbies, social circles & VIP contact pins, plus injury / mental-health / trauma BW penalties.
   - Live `StrainLevel` (`0..3+` ticks toward `ChronicBurnout`) and convex `BandwidthOverloadStress` (`+1.4..+14.5/mo`, `-10%` ergonomic relief) whenever `Used > Cap`.
4. **Efficiency (`modern:stat:efficiency`), Conditions & Recent Shock Log:**
   - Effective efficiency multiplier (`1.00x -> effective`) itemizing active `ModifierStack` debuffs (`burnout_debuff`, `stress_debuff`, `acute_eff`, `injury_eff`, `habit_eff`).
   - Active somatic & mental health conditions, `SocialIsolationMonths` tracker (`depression` onset risk at `>= 6m`), localized `MentalHealthHints`, and direct Wellness action pointers.
   - Recent Health/Stress personal Chronicle shock entries (e.g., bankruptcy layoff, bereavement grief, childbirth complication, exam shock, or natural disaster injury) so one-off step drops are explained alongside continuous monthly equilibrium trends.

---

## 3. Parity Fixes (HUD, Modifier Provenance & Dead State Wiring)

1. **`QueryHUD` Effective Value Parity (`internal/sim/queries.go:2335-2336`):** Evaluate `ws.Modifiers.EvalValue` for `core:stat:health` and `core:stat:stress` matching `Education`/`Reputation` (`:2337-2338`) and `ApplyV0102StressTick` (`stress_strain.go:150`).
2. **Explicit Modifier `Source` Keys (`internal/systems/household/stress_strain.go:165-204`, `system.go:1085-1097`):** Replace generic `Source: "modern.delta.stress"` on `afterglow:<pid>`, `item:ambient:<pid>`, and `item_stress_cap:<pid>` with distinct `TextRef` keys (`modern.mod.afterglow`, `modern.mod.item_stress_ambient`, `modern.mod.item_stress_cap`).
3. **Surface `BandwidthUsed/Cap` & `Model.LastDelta`:** Render compact `BW Used/Cap` (amber/red when overloaded) and subtle last-turn signed change indicators (`▲`/`▼` when `|Diff| >= 0.5`) in HUD / `[1] Life` with clean responsive truncation at `80x24`.

---

## 4. Interactive TUI Surfaces (`internal/tui/`)

1. **`StatusInspectorModal` (`internal/tui/status_modal.go`):**
   - Opened via hotkey `[W]` (layout-normalized for Cyrillic ЙЦУКЕН in `keymap.go`), clicking HUD `Health` / `Stress` / `BW` gauges, clicking HUD `Burnout` / `Emergency` / `Welfare` / `Bankrupt` / `Disaster` pills, clicking `[1] Life` `Health:` / `Care:` / `Habits:` rows, or pressing `Enter` on the status summary in `[i]` Drawer.
   - Scrollable `bubbles/viewport` with 4 navigable sections (`[1] Health & Bio-Age`, `[2] Stress & Buffers`, `[3] Bandwidth & Strain`, `[4] Efficiency & Care`), color-coded signed contributor chips (`+`/`−`), `Tab` Minimize to Dock, `Esc` close, mouse click/wheel, and clean geometry at `80x24`, `100x30`, and `120x36`.
2. **Clickable HUD & Desk Entry Points (`hud.go`, `desk.go`, `model.go`):**
   - Register `PaneHit` hit-boxes on HUD Line 2 `Health`, `Stress`, and `BW` gauges (`hud.go:423-559`).
   - Replace `onClick: nil` on `ChronicBurnout`, `EmergencyHousing`, `WelfareActive`, `Bankrupt`, and `ActiveDisasterKind` pills (`hud.go:290-333, 378-391`) with direct jumps into the matching `StatusInspectorModal` section.
   - Register clickable `PaneHit` rows on `Health:`, `Care:`, and `Habits:` in `[1] Life` (`desk.go:245-339`).
3. **Upgraded `[i]` Inspect Drawer (`drawer.go:697-1001`):**
   - Replace the empty `Health: X -> X / No active modifiers` dead section (`drawer.go:929-962`) with compact top-3 signed drivers for Health, Stress (`Current -> Target`), Bandwidth (`Used/Cap`, `StrainLevel`), and `Efficiency`, plus a `[W: Full Status Diagnostics]` cue.

---

## 5. Verification Contract

- **Formula & Query Parity:** Automated tests verifying `QueryVitalStatus` `EffectiveTarget`, `BandwidthUsed`, `PassiveStressBuffer`, and monthly Health wear match `OngoingStressLoad` and `ApplyV0102StressTick` across sick, overloaded, burned-out, grieving, addicted, and recovering states.
- **HUD vs Sim Parity:** Test verifying `QueryHUD` reflects active `ModifierStack` stress/health adjustments identically to `InspectActorStat` and `ApplyV0102StressTick`, and asserting distinct `TextRef` keys (never generic `modern.delta.stress`).
- **TUI & L10n Gates:** Interaction and `layout_test` coverage across `80x24`, `100x30`, and `120x36` (HUD gauge clicks, pill clicks, Desk row clicks, `[W]` hotkey + Cyrillic ЙЦУКЕН parity, minimize dock, upgraded `[i]` Drawer), EN/RU `l10n_audit_test` + `l10n_ast_test` + `packcheck`, `make check` (`domain`/`systems/*`/`sim`/`packs >= 85%`, `tui >= 75%`), and fresh `tuishot` PNG visual inspection via `read_file`.
