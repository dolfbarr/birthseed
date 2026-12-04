# Pre-Engineering Readiness (`v0.10.3`–`v0.10.5`) & Cross-Spec Alignment Audit (`v0.10.2`–`v0.19.2`)

- **Audited Baseline:** `SimVersion = "0.10.1"` (merged `main` after Playtest Hotfix; note `palette.go`, `[2] Career -> [B] used_laptop`, raw-USD audit checks, and unlocalized `ForkTimeline` status are already superseded/fixed on `main`)
- **Purpose:** Consolidate `v0.10.3`–`v0.10.5` codebase readiness, all remaining open alignment decisions across specs, and verified cross-spec contradictions requiring resolution before implementation.

---

## 1. Pre-Engineering Readiness (`v0.10.3` – `v0.10.5`)

### 1.1 `v0.10.4` TUI Craft Pass (`TUI_CRAFT_AND_READABILITY_SPEC.md`)
- **Charmbracelet Cache & `go.mod`:** `lipgloss v1.1.1` (`lipgloss/table`, `lipgloss/list`, `lipgloss/tree`), `bubbles v1.0.1` (`bubbles/viewport`), `bubbletea v1.3.11`, and `x/ansi v0.12.0` are cached locally (`lipgloss`/`bubbles` currently `// indirect` in `go.mod`).
- **`bubbles/progress` Omitted:** depends on uncached `harmonica v0.2.0` and captures `termenv.ColorProfile()` instead of `lipgloss.AdaptiveColor`; implement a deterministic custom `RenderMeter` via `Theme` styles.
- **`ansi.Wrap` Over `ansi.Wordwrap`:** `x/ansi v0.12.0`'s `ansi.Wordwrap` (`wrap.go:128, 206-207`) checks `wordLen < limit`, letting single tokens `>= limit` overflow; `ansi.Wrap` (`wrap.go:276`) enforces exact cell width with SGR preservation. (`ROADMAP.md` synced to `ansi.Wrap`.)
- **Verified TUI Bugs & Callsites to Upgrade:**
  - Modal hit-box centering uses `(width-boxW)/2` instead of `lipgloss.Width(modal)` (`modals.go:408, 533, 639`, `education_modal.go:419`, `journal_graph.go:220`, `endscreen.go:297`).
  - `endscreen.go:324, 331, 337` measures button widths via `len([]rune)` instead of `ansi.StringWidth`.
  - `modals.go:502` renders `"-0%"` when `-0.005 < Delta < 0`.
  - `model.go:2483-2512` footer `joinLeftRight` allows long `StatusMsg` to crush `footerHintsRaw` and shift footer click bounds.
  - `275+` `FitWidth`/`ClampLine`/`WrapText` callsites across `desk.go` (36), `views.go` (52), `modals.go` (38), `diff.go` (43), `items_view.go` (24), `views_v01b.go` (21), `drawer.go` (19), `actions_hub.go` (16), `endscreen.go` (16), `education_modal.go` (13), `journal_graph.go` (11), `job_search_modal.go` (10 + `ansi.Truncate` at `:249`), `mortgage_modal.go` (9), `settings_modal.go` (6), `global_search.go` (5).

### 1.2 `v0.10.3` Whole-Character Autopilot (`AUTOPILOT_SPEC.md`)
- **Zero UI-Loop Mutation Fix:** `Model.advanceTicks()` (`model.go:2177`) invokes `m.runMonthlyAutoInvest()` (`items_view.go:576-597`), calling `m.Engine.Apply(CmdBuyEquity)` directly from TUI `Update`; suppress/bypass when `Autopilot.Enabled == true` (or move into sim tick) so headless and interactive runs match bit-for-bit.
- **Deterministic Hooks:**
  - Add `Autopilot` state struct to `PersonComponent` (`components.go:230-315`) with safe v1 snapshot upcast.
  - Seed strictly via `ctx.TickRNG("autopilot", actor.ID)` with sorted map keys.
  - Suppress legacy `autopilot_guardrail` interrupt (`events/system.go:85-113`) when `Autopilot.Enabled == true`; keep `social`'s `runSimpleActorPolicy` NPC-only.
  - Add `PausedByMilestone` to `AdvanceResult` (`engine.go:33-38`) and `wire.TickDeltaDTO` (`dto.go:86-98`); skip auto-opening unseen `ws.Opportunities` modals in `model.go:2224-2238` while Autopilot is enabled.
  - Bump `config.CurrentSchemaVersion` (`1 -> 2`), add scrollable windowing to `settings_modal.go` (`10 -> 13` rows in `80x24`), reserve `tea.KeyCtrlA` in `keymap.go`, clickable `[Auto...]` HUD pill, and `provideSystemActions` entry.

### 1.3 `v0.10.5` Shop Catalog & Separated Credentials (`SHOP_ITEMS_AND_CREDENTIALS_AUDIT.md`)
- **8 Engine Defects to Fix:**
  1. `ItemDef.DepreciationPerMonth` is parsed but never copied/applied (`commands_modern.go:1005-1012, 1085-1135`, `world_helpers.go:208-213`).
  2. `sellItemHandler.Execute` removes modifiers & `RelOwns` without stripping non-jurisdictional `actor.Tags` (`commands_modern.go:1122-1126`; fix via `RebuildActorItemTags`).
  3. `systems/household/system.go:680` discards `PayWithAutoFX(..., "item:upkeep")` errors, yielding perpetual free buffs at `$0`.
  4. `sellItemHandler.Plan` rejects `Liquidity <= 0`, leaving `exec_coaching` (`$150/mo`, `Liquidity: 0`) uncancellable.
  5. `"modern:stat:efficiency"` directly multiplies `career.MonthlySalary` (`career/system.go:237-240`).
  6. Raw FX item pricing (`BasePrice * fx`) lacks `PricingModel` (`global_usd_pp` vs `local_wage_adj` vs `fixed_fee`).
  7. Duplicate purchase block only checks `Category == "credential"` (`commands_career_v08.go:89`), `CongLame` is hardcoded to `atpl_pilot_license` (`:119`), and `OR`-pathway lets unrelated majors unlock `cyber_cert` or bypass rung gates on `exec_coaching` (`:199-250`).
  8. `[L]` hotkey conflict: global `case "l"` (`model.go:882-884`) toggles language; guard on `[2] Career` before binding `[L]` to Licenses/Credentials.
- **Migration & `packcheck` Safety:** bump `CompItem` to SchemaVersion `2` + `reconcileOwnedItemsOnLoad`; preserve/alias all `19` live item IDs; review `packs/packcheck.go:298-315` (fails if any `JurisdictionScoped` item tag lacks a career/item consumer) and preserve `packcheck_test.go` / `storylets.yaml:1142` contracts (`drivers_license`, `commuter_car`, `atpl_pilot_license`).

---

## 2. Consolidated Open Alignment Decisions by Release

| Release | Spec | Open Decisions (Recommended Defaults) |
| :--- | :--- | :--- |
| **`v0.10.2`** | `FAMILY_WEALTH_AND_SUPPORT_SPEC.md` §7 | 1) Sandbox Family Background selector (Rec: Yes); 2) `Pay via Parents` gift vs loan (Rec: Non-repayable gift); 3) `TrustFundAccount` reveal Age 16 vs Age 0 (Rec: Age 16). |
| **`v0.10.3`** | `AUTOPILOT_SPEC.md` | 1) `config.yaml` Schema v2 + `[F2]` scroll windowing (Rec: Yes); 2) Reserve `[Ctrl+A]` / `[Ctrl+Shift+A]` (Rec: Yes); 3) Gate Surface 4 calls on `ItemDef.Surface` and treat `CmdHaveChild` as `v0.13.2`-superseded stub (Rec: Yes). |
| **`v0.12.2`** | `EXPANDED_RELATIONSHIPS_SPEC.md` §6 | Lock §6 as overriding `ROMANCE_AND_SOCIAL_SPEC.md` §1.4 (`0.30x/mo` `3m` counseling, `RelFling`, `Partner-Supported`, `CmdResolveDispute`, `v0.13.2` pregnancy lock). |
| **`v0.13.0`** | `NETWORKING_AND_SOCIAL_CAPITAL_SPEC.md` | Unify Circle #5 into `Useful & Business` (`Biz`) and strip stale `v0.15.1` Trade Union notes. |
| **`v0.13.1`** | `ETHNICITY_HERITAGE_SPEC.md` §5.3 | 1) GCC citizen-only birth in `v0.13.1`, expat birth in `v0.14.0` (Rec); 2) Adaptive 1-line heritage summary + full Drawer/Dossier (Rec); 3) Optional newborn surname selector for player children (Rec). |
| **`v0.13.1`** | `RELIGION_BELIEF_SPEC.md` §6 | 1) Auto-enroll taxable expats into church tax + instant `CmdChurchTaxOptOut` (Rec); 2) Always fire Age 18–22 worldview beat once (Rec); 3) Optional Sandbox Religion/Religiosity override (Rec). |
| **`v0.14.3`** | `GLOBAL_186_EDU_CONSCRIPTION_SPEC.md` §5 | 1) Cap extreme conscription terms (`PRK`/`MOZ`/`UKR`) at `36m` (Rec); 2) Single Age 18–19 Tier-3 registration Chronicle beat + `v0.16.0` crisis hook (Rec). |
| **`v0.15.0`–`v0.16.0`** | `HOUSING_CREDIT_MACRO_SPEC.md` §5 | 1) Mortgage Refinancing: Rate-and-Term only vs Cash-Out; 2) Macro Shock Cadence: scale with Wave preset vs Launch toggle. |
| **`v0.16.2`** | `GLOBAL_186_TAX_PENSION_SPEC.md` §5 | 1) Per-ISO3 `PensionContribMonthsByISO` + EU/OECD totalization (Rec); 2) Enforce locked `Triage A1` expat tax auto-apply vs §5 Q2 opt-in; 3) Strict Forced Heirship/*Faraid* with `ARE` opt-out + Sandbox toggle (Rec). |
| **`v0.17.1`** | `ORGANIZED_CRIME_SPEC.md` §10 (`Q1–Q4`) | Q1: Strict `KindBusiness` front binding for rackets + laundering (Opt A); Q2: Hybrid `O(1)` crew `<=12` + `<=2` lieutenants (Opt A); Q3: WITSEC forfeit dirty + liquidate fronts at 65% + carry clean assets (Opt A); Q4: Shared `v0.17.2` corruption escalation (Opt A). |
| **`v0.17.2` / `v0.12.1`** | `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` §8 | 1) Optional high-risk Opposition Challenger path in `MDP` regimes (Rec); 2) Lock `-0.35/mo` language decay down to `35` floor (`GLOBAL_MOBILITY_NOMAD_SPEC:268`); 3) Enforce `PHL` `civil_banned` divorce (Rec). |

---

## 3. Verified Cross-Spec Contradictions (`v0.11.0` – `v0.18.1`)

1. **`v0.11.0` Healthcare Regimes (`3` vs `4`) & Removed Item Buffs:** `HEALTH_HABITS_HOBBIES_SPEC.md` uses 3 regime names (`universal`/`mixed_employer`/`out_of_pocket`), omits `PaidSickTier`, and depends on flat `health_plan_plus (+8 HP)`/`commuter_car (-4 Stress)`/`solar_backup (-6 Stress)` `ModifierStack` entries, whereas `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md` specifies 4 regimes (`UTF`/`USI`/`MEP`/`HOP`) + 3 `PaidSickTier` levels and `SHOP_ITEMS_AND_CREDENTIALS_AUDIT.md` removes those flat modifiers in `v0.10.5`.
2. **`v0.12.1` & `v0.13.2` Schema Split:** `Partner-Supported` finance mode, `ActiveDisputes`/`CmdResolveDispute`, and the `v0.13.2` single-pregnancy concurrency lock (`PregnancyMonthsLeft`, `3m` postpartum cooldown, T1–T3 load, prenatal prep) live strictly in `EXPANDED_RELATIONSHIPS_SPEC.md` §6, absent from `ROMANCE_AND_SOCIAL_SPEC.md`.
3. **`v0.13.3` Wills, Child Trusts & Term Life Drift:** `ROADMAP.md:38` cites `4` will presets while `ROMANCE_AND_SOCIAL_SPEC.md` leaves `3` (`charity_legacy` deferred); `CmdCreateChildTrust` (`FAMILY_WEALTH_AND_SUPPORT_SPEC.md:378`) is omitted from `ROADMAP.md:38`; Term Life differs between `ROMANCE_AND_SOCIAL_SPEC` (`CmdManageTermLife` `2x/5x/10x`, ages `18–60`) and `SHOP_ITEMS_AND_CREDENTIALS_AUDIT` (`term_life_policy` flat `$55/mo` `5x`, ages `18–64`).
4. **`v0.13.1` / `v0.14.1` Superseded Tables:** `GLOBAL_186_IDENTITY_FAMILY_LAW_SPEC.md` supersedes `ROMANCE_AND_SOCIAL_SPEC` §2.2–2.3/§4.1 & `GLOBAL_MOBILITY_NOMAD_SPEC` §2.4/§2.6; `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md` overrides `GLOBAL_MOBILITY_NOMAD_SPEC:117` on `NOR` and `CHE` tuition.
5. **`v0.14.2` `Triage A1` Conflict:** `GLOBAL_186_TAX_PENSION_SPEC.md` §5 Q2 recommends manual opt-in vs locked `Triage A1` auto-apply on arrival.
6. **`v0.15.0`–`v0.16.1` `Triage A2 / A3` Drift:** `HOUSING_CREDIT_MACRO_SPEC.md` and `SHOP_ITEMS_AND_CREDENTIALS_AUDIT.md` still cite cut features (`v0.15.1`/`v0.15.2` splits, BNPL, Youth Shop, `CmdToggleAssetLease`, item wear, 3-tier homelessness, and 3-tier `WelfareTier` vs 5-tier).
7. **`v0.17.0` vs `v0.17.1` Crime Collisions:** `underground_racket`/`launder_proceeds` haircut & target pools diverge (`e.CapPoolID` vs `cc.HouseholdPoolID`); `v0.17.0` reads `CorruptionIndex` slated for `v0.17.1`/`v0.19.0`; `Bucket B6` cap (`<=4` edges) collides when adding `RelCorruptOfficial`.
8. **`v0.18.0`–`v0.18.1` `RU_GRAMMAR_AND_CHRONICLE_SPEC.md` Drift:** written against `v0.6.0` (`AssignedSex`/`GrammaticalGender`/`Culture` conflict with `BiologicalSex`/`GenderIdentity`/`Heritage`, §3 mislabeled `v0.15.0`, validates `180/1,080` instead of `186/1,116`).
