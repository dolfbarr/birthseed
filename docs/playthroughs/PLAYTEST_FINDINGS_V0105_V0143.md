# Worldline Pre-`v0.15.0` Playtest Findings (`v0.10.5`–`v0.14.3`)

- **Branch:** `feat/v0144-playtest-hotfixes-i18n-narrative` *(post-merge of `playtest/v0105-v0143` at `9347637`)*
- **Version:** `worldline 0.15.0` (resolved `v0.14.4` batch & `PT-008` real-estate/insurance slice in `v0.15.0`; `PT-007` Desire Deck & `PT-008(b)` store catalog overhaul scheduled for `v0.15.1`)
- **Worktree:** `/home/dolf/Projects/dolfbarr/worldline/.worktrees/feat-v0144-playtest-hotfixes-i18n-narrative`
- **Status Legend:** `[Open]` | `[Triaged]` | `[Scheduled]` | `[Partial]` | `[Fixed]`

---

## Findings

### PT-001 [Fixed in v0.14.4] — Untranslated `granted_tags` fallback (`term_life_insured`) in Term Life purchase/plans UI
- **Category:** Localization / UI (`en` and `ru` raw internal tag leak)
- **Reported:** `"term life insured"` (`term_life_insured`) displayed untranslated in Russian locale in Term Life Insurance purchase/plans view.
- **Verified Code References:**
  - `packs/modern-2026/items.yaml:735-748` (`term_life_policy` defines `surface: "subscription"`, `slot: "life_ins"`, `granted_tags: ["term_life_insured"]`, `granted_modifiers: []`, and no `effects`)
  - `internal/sim/queries.go:1996-2122` (`formatItemBonusesText` populates `BonusesText` for `QueryItems` at `:2272,2360`, `QueryCredentials` at `:2480,2548`, and `QuerySubscriptions` at `:2664,2719`; when `len(parts) == 0 && len(def.GrantedTags) > 0` at `:2110`, it only special-cases `"drivers_license"` at `:2111-2116` and otherwise falls through to raw `strings.Join(def.GrantedTags, ", ")` at `:2118`)
  - `internal/tui/plans_modal.go:211-214,263,307-308,323-324` (renders `BonusesText` directly under plan rows and in the detail rail card)
  - `internal/sim/commands_estate_v133.go:625-647` (`activeTermLifeCoverage` grants active `term_life_policy` holders a `5x` median-wage fallback death payout until age 65, which is not summarized in `formatItemBonusesText`)
- **Tag Localization Helper / Locale Key Check:**
  - `packs/modern-2026/locale/{en,ru}.yaml` and `packs/core/locale/{en,ru}.yaml` contain no tag localization keys (`modern.tag.*` or similar); `modern.item.*` keys only translate item names (`def.NameKey`).
  - `internal/sim/queries.go` has no general tag localization helper: `:2111-2116` hardcodes `"drivers_license"` (`"Legal motor driving permit"` / `"Допуск к вождению"`), and `:3883-3902` (`buildJobSearchFilterHint`) resolves `RequiredCredTag` via the granting item's `NameKey` (falling back to raw `missingLicTag`). `internal/sim/commands_career_v08.go:227-233` and `internal/sim/error_l10n.go:499-502` also special-case `"drivers_license"` inline.
- **Sibling / Blast Radius (all 36 items in `packs/modern-2026/items.yaml` audited):**
  - **Active fallthrough (1/36):**
    - `term_life_policy` (`packs/modern-2026/items.yaml:735-748`, `surface: "subscription"`, live in `v0.14.3`) -> `granted_tags: ["term_life_insured"]`, no `effects`, `granted_modifiers: []` -> emits raw `"term_life_insured"` in both `en` and `ru`.
  - **Latent feature-gated fallthrough (1/36):**
    - `renter_home_insurance` (`packs/modern-2026/items.yaml:720-733`, `surface: "subscription"`, `feature_gate: "v0.15.1"`) -> `granted_tags: ["property_insured"]`, no `effects`, `granted_modifiers: []`. Currently filtered out by `def.FeatureGate != ""` in `QuerySubscriptions` (`internal/sim/queries.go:2676`), `QueryItems` (`:2308`), and `QueryCredentials` (`:2490`), and blocked in `evaluateItemEligibility` (`internal/sim/commands_career_v08.go:77-82`); will emit raw `"property_insured"` immediately when `v0.15.1` unlocks or if `formatItemBonusesText` is invoked directly.
  - **Remaining 34/36 items (non-empty `parts` prevents reaching `queries.go:2110`):**
    - 14 store items (`used_laptop` `:7-26` through `luxury_watch` `:279-297`): each defines >= 2 numeric `effects` rendered by `formatItemBonusesText`.
    - 10 statutory licenses (`drivers_license` `:304-322` through `atpl_pilot_license` `:484-504`): each defines `granted_modifiers` (`core:stat:reputation` `+1`..`+5`), so `len(parts) == 1` (`"Reputation +N"` / `"Репутация +N"`); as a result, even the `"drivers_license"` special case at `internal/sim/queries.go:2111-2116` is currently shadowed and unreachable for pack items.
    - 6 industry certifications (`cyber_cert` `:507-529` through `clinical_specialty_cert` `:621-642`): each defines `granted_modifiers` and >= 1 numeric `effects`.
    - 4 other subscriptions (`basic_health_plan` `:647-661`, `health_plan_plus` `:663-678`, `exec_coaching` `:680-702`, `tax_legal_retainer` `:704-718`): each defines >= 1 numeric `effects`.
- **Fix Scope:**
  - `internal/sim/queries.go:2110-2120` (`formatItemBonusesText`): eliminate the raw `strings.Join(def.GrantedTags, ", ")` fallthrough; provide localized `en`/`ru` summaries for `term_life_insured` (reflecting `term_life_policy`'s 5x-wage <65 fallback coverage) and `property_insured` (`renter_home_insurance`), and route any tag fallback through an explicit bilingual tag table or `Engine.RenderTextRef` locale keys covering all `knownNonJurisdictionItemTags` (`internal/domain/modern/pricing.go:519-544`) and license tags.
  - `packs/modern-2026/locale/{en,ru}.yaml` + `packs/packcheck.go` (optional if using YAML `modern.tag.*` keys instead of Go `switch`, matching existing inline `en`/`ru` strings in `formatItemBonusesText` vs locale-backed `RenderTextRef`).
  - `internal/sim/queries_test.go`: add a test iterating over every item in `modern.Items` (`packs/modern-2026/items.yaml`) in both `"en"` and `"ru"` to assert `formatItemBonusesText` / `QuerySubscriptions` `BonusesText` never returns raw `snake_case` `GrantedTags`.


---

### PT-002 [Fixed in v0.14.4] — Excessive layoff frequency during normal play
- **Category:** Balance / Simulation (`agents`, `career`, `modern`)
- **Reported:** Layoffs occur noticeably too frequently during routine career progression.
- **Run-Log Corroboration (`/home/dolf/.local/share/worldline/logs/latest.log`):** Logged `22` `career_layoff_notice` events across `31.25` career years (`3` in Klaipeda at ticks `258`, `262`, `270`; `19` in Berlin across ticks `374`–`633`, including `1–2m` tenures `261->262`, `386->387`, `408->410`, and `569->571`).
- **Verified Code References (All Layoff & Job-Loss Paths):**
  1. **Monthly Restructuring Layoff Roll (`career.System.Tick` -> `modern.LayoffHazard`):**
     - `internal/domain/modern/education.go:458-474` (`LayoffHazard`), `internal/domain/modern/aptitude.go:212-222` (`LuckOddsBias`), `internal/domain/modern/mobility_v142.go:289-303` (`TimezoneDesyncPenalty`)
     - `internal/systems/career/system.go:450-462,481-535` (computes monthly `hazard`, rolls `SplitRNG(ws.Seed, "career_layoff", pid, ws.Clock.Tick).Float64() < hazard`; active actor enters `enqueueLayoffNotice` at `internal/systems/career/job_search.go:13-95`, non-active NPCs take immediate silent `clearCareerFields` + `EventJobLost` at `:511-532`)
     - `internal/sim/commands_career_v08.go:982-1135` (`resolveCareerLayoffNotice`; `negotiate_transfer` saves job at `-10%` pay with `pSave` in `[0.08, 0.72]` when `!isBankrupt`)
     - **Guards:** skipped only while `onSabbatical` (sabbatical or full-time conscription `JobPausedForService`, `career/system.go:266-267,297-306`), `onMedicalLeave || onParentalLeave` (`:268-269,466-474`), or `pc.PendingLayoff != nil` (`:482`). **No new-hire tenure grace period and no post-layoff cooldown exist.**
     - **Dead metadata:** `CareerDef.LayoffRisk` (`0.01..0.05` across all 80 roles in `packs/modern-2026/careers.yaml`, `internal/domain/modern/defs.go:92`) is never read by `LayoffHazard`, `career.System`, or `agents.System`.
  2. **AI Employer Distress & Bankruptcy Layoffs (`agents.System.Tick` -> `EventFirmBankrupt` -> `career.System.onFirmBankrupt`):**
     - `internal/kernel/state.go:13-20` & `internal/sim/engine.go:158-165` (`PhaseAIAgents` + `Bus.Drain` execute before `PhasePlayer` / `career.System`)
     - `internal/systems/agents/system.go:115-228` (each AI firm draws monthly `noise = 1 + clamp(N(0, 0.06), -0.18, 0.18)` and `revMult = (1.08 + gdp*2.2 + bonus - float64(fc.Headcount)*0.0004) * noise`; if `ebitda < 0 || avail < payroll`, `fc.DistressStreak++`, `Headcount--`, and `statUnemployment += 0.0005`; if `!fc.PlayerOwned && fc.DistressStreak >= 4`, entity dies and emits `EventFirmBankrupt`; `spawnReplacementFirm` at `:263-304` replaces extinct `(city, sector)` firms)
     - `internal/systems/career/system.go:63-122` (`onFirmBankrupt` immediately executes `clearCareerFields(&cc)`, removes `RelEmployedBy`, forfeits unvested RSUs, adds `bankruptcy_layoff` stress/trauma, emits `EventJobLost`, and queues `career_layoff_notice` with `isBankrupt = true`, disabling `negotiate_transfer` and `take_lump_sum` in `job_search.go:66-77`)
     - `internal/sim/bootstrap.go:342-399` (seeds 1 AI firm per `City x Sector`, `Headcount: 15`, `seedCap = 40 * MedianFormalWage`)
     - `packs/modern-2026/geography.yaml:122-264` & `packs/modern-2026/sectors.yaml:1-73` (each city only assigns `sector_bonuses` to 2 of 8 sectors, leaving **6 of 8 sectors (`75%` of firms)** — including `healthcare`, `legal`, and most `consumer` roles — at `bonus = 0.0`)
     - `internal/systems/macro/system.go:73-96` (oscillating `cycle = 0.008*sin(...)`, real-rate drag, `gdpShock`, and Okun's-law `nextUnemp`)
     - **Hiring hazard:** `apply_job` (`internal/sim/commands_modern.go:1932-1953`) and `findHiringFirmForRole` (`internal/systems/career/job_search.go:664-692`) select the first alive firm in `(city, sector)` without checking `fc.DistressStreak == 0`, allowing immediate placement into firms at `DistressStreak == 2` or `3`.
  3. **Non-Restructuring Silent Job-Loss / Suspension Paths (Verified):**
     - **Pro athlete cut:** `internal/systems/career/system.go:318-367` (`Age >= 37 || (Age >= 30 && Performance < 25) || HasMobilityLimitation` -> silent `clearCareerFields`, `EventJobLost`, `modern.chron.pro_athlete_aging_cut`).
     - **WHV 6-month single-employer cap:** `internal/systems/migration/system.go:741-756` (`WHVCurrentEmployerMonths >= 6` on `>6m` WHV -> silent `CareerComponent{}` clear, no `EventJobLost`).
     - **Visa deportation / repatriation:** `internal/systems/migration/system.go:495-524` (`repatriatePerson` clears `CareerComponent{}` silently, no `EventJobLost`).
     - **Incarceration:** `internal/systems/legal/system.go:72-82` (suspends/clears `CareerComponent{}` while incarcerated).
     - **Intentional / non-layoff transitions:** voluntary resignation (`internal/sim/commands_career_v08.go:1228-1307`), voluntary retirement (`internal/sim/lifereview.go:99-106`), onsite/domestic/incompatible-TZ relocation or study-abroad/exchange (`internal/sim/commands_modern.go:2346-2379,3052-3060`, `internal/sim/commands_education.go:1288-1296`), and NPC parent retirement (`internal/systems/household/wealth_family.go:98-116`).
     - **Verified non-triggers:** `health.System` (`internal/systems/health/system.go`, `habits.go`), `events.System` / `packs/modern-2026/storylets.yaml`, `resolveStressBreak` (`internal/sim/commands_modern.go:3779-3846`), and full-time conscription (`internal/systems/household/conscription_v143.go`) do not terminate jobs directly (`Alcohol`/`Substance` dependent habits feed `+0.015`/`+0.04` into `career.System:490-497`).
- **Exact Formulas & Estimated Cumulative Annual Layoff Rates:**
  - **Routine monthly layoff roll (`career/system.go:483-498`, `education.go:458-474`):**
    - `base = 0` when `firmDistress < 2 && unemp < 0.10`; otherwise `base = clamp((1_{D>=2} * 0.03*(D-1) + 1_{U>=0.10} * (U-0.09)*0.25) * (0.80 if Rung>=4) - LuckOddsBias*0.20, 0, 0.18)`, where `LuckOddsBias` is in `[-0.12, +0.12]` (`+/-0.024/mo`).
    - Additive surcharges applied unconditionally on top (even when `D == 0 && U < 0.10`, clamped `[0, 0.95]`):
      - `+0.025/mo` (`26.2%/yr`) if cross-border `RemoteRegional`/`RemoteGlobal` with `|tzDiff| > 9` (`TimezoneDesyncPenalty`).
      - `+0.020/mo` if `Performance < 45 && D > 0 && TenureMonths >= 6`.
      - `+0.015/mo` (`16.6%/yr`) if `HabitAlcohol` is `dependent`; `+0.040/mo` (`38.7%/yr`) if `HabitSubstance` is `dependent`.
  - **Typical healthy worker (`D = 0`, `U < 0.10`, matched TZ, no dependent habits):**
    - Routine roll is **`0%/mo` (`0%/yr`)**.
    - In `NGA` (`natural_unemp: 0.12`, `init_unemployment: 0.13`, `D = 0`), baseline routine roll is `0.010/mo` (**`11.4%/yr`** cumulative, or up to `0.034/mo` = **`34.0%/yr`** at `LuckOddsBias = -0.12`); `TUR` (`natural_unemp: 0.095`) frequently crosses `0.10` during cycle dips.
  - **Root cause of high layoff frequency — AI firm fragility (`agents/system.go:117-196`):**
    - Because `Headcount++` triggers whenever `ebitda > payroll/8` (`revMult > 1.125`) while `Headcount--` triggers only when `ebitda < 0` (`revMult < 1.0`), any firm with `bonus = 0` (`75%` of all firms: `6/8` sectors per city) expands headcount (dragging `revMult` down by `0.0004 * Headcount`) until hitting dynamic equilibrium around `M = (1 + 1.125)/2 = 1.0625` (e.g., `Headcount ~ 176` in `USA`, `~121` in `DEU`, `~99` in `JPN` at potential GDP).
    - At $M = 1.0625$ with `sd = 0.06`, single-month negative EBITDA probability is $P(Z < (1/1.0625 - 1)/0.06) \approx \mathbf{16.3\%/\text{mo}}$ even at trend GDP (`~23%/yr` chance of hitting `DistressStreak >= 2`).
    - Under a modest cyclical slowdown (e.g., `gdp` `-0.015` -> $M \approx 1.03$), negative-EBITDA probability jumps to **~31.6%/mo**: hitting `DistressStreak >= 2` occurs at **~10%/mo** (triggering `3.0%/mo` at `D=2` [`30.6%/yr` annualized] and `6.0%/mo` at `D=3` [`52.4%/yr` annualized]), and 4 consecutive loss months (`DistressStreak == 4` -> **100% deterministic `onFirmBankrupt` layoff**) occur at **~1.0%/mo (`~11%/yr`)**, rising to **~3.4%/mo (`~34%/yr`)** during mild negative-GDP recessions (`gdp ~ -0.01`).
    - Furthermore, `apply_job` / `findHiringFirmForRole` can hire players directly into an already-distressed firm (`D = 2` or `3`), compounding back-to-back layoffs.
- **Concise Tuning Options (No Edits Applied Yet):**
  1. **Stabilize AI firm margin & hiring (`internal/systems/agents/system.go:132,181-196`):** Raise base margin / lower noise (`sd` `0.06 -> 0.035`), widen expansion threshold (`ebitda > payroll/8 -> payroll/4` or stronger headcount saturation), and require `DistressStreak >= 6` (or trailing negative cash reserve) before AI firm bankruptcy (`!PlayerOwned`).
  2. **Gate hiring away from distressed firms (`internal/sim/commands_modern.go:1941`, `internal/systems/career/job_search.go:670`):** Prefer `fc.DistressStreak == 0` when picking an employer (or spawn a healthy competitor if the sole sector firm is distressed).
  3. **Add tenure/cooldown protection & wire `CareerDef.LayoffRisk` (`internal/systems/career/system.go:481-535`, `internal/domain/modern/education.go:458-474`):** Skip routine restructuring rolls during a post-hire probation/grace window (e.g., `TenureMonths < 6`) and after a resolved layoff notice; scale `LayoffHazard` by `CareerDef.LayoffRisk` (`0.01..0.05` -> e.g. `0.4x..1.5x`) so regulated/low-risk careers (`medicine`, `education`, `legal`) are actually buffered; gate `tzLayoffFriction` / low-perf penalties appropriately and reduce `onFirmBankrupt` shock/frequency.
  4. **Align `onFirmBankrupt` with `LayoffHazard` UX (`internal/systems/career/system.go:78-108`):** Decide whether `onFirmBankrupt` should wipe `CareerComponent` immediately before `enqueueLayoffNotice` or let `resolveCareerLayoffNotice` complete the transition cleanly.



---

### PT-003 [Fixed in v0.14.4] — Family Planning modal (`[H]`) UX issues, Spacebar mismatch, static prenatal cost preview, and silent tier upgrade
- **Category:** UI / Reproduction (`family_plan_modal`, `queries_reproduction_v132`, `commands_reproduction_v132`)
- **Reported:** Player tested pregnancy planning (`toggle_ttc`) and toggling/cancelling prenatal care inside the Family Planning modal (`[H]`).
- **Verified Code References:**
  1. **Modal interaction & Spacebar mismatch (`internal/tui/family_plan_modal.go:18-23,103-114,136-144,269`, `internal/tui/keymap.go:37-38,58-59,72-73`):**
     - `familyPlanPrepCycle` (`:18-23`) exposes only two states: `PrenatalPrepStandard` (`"Standard Care"`) and `PrenatalPrepComprehensive` (`"Comprehensive NIPT Care"`). There is no option to represent or revert to `"none"` (cancel prenatal care).
     - `cycleFamilyPlanOption` (`:103-114`, bound to `left`/`h`/`right`/`l` at `:136-143`) cycles `m.FamilyPlanPrepIdx` across `< Standard Care >` and `< Comprehensive NIPT Care >` even when there is no active pregnancy, and does not apply the selection on cycle (`Enter` is required).
     - Line `:144` matches `case "enter", " ":`, so Spacebar fails to activate any Family Planning row because `NormalizeKey` (`internal/tui/keymap.go:37-38,58-59,72-73`) normalizes `tea.KeySpace`, rune `' '`, and string `" "` to `"space"` (never returning `" "`).
     - Row 1 (`:269`) renders `ov.PrenatalCostText` identically regardless of whether `< Standard Care >` or `< Comprehensive NIPT Care >` is selected.
  2. **Static prenatal cost & empty preview (`internal/sim/queries_reproduction_v132.go:60-205`):**
     - `QueryFamilyPlanOverview` (`:158-162`) computes a single static `out.PrenatalCostText` (`18%` of `scaledWage` when `prepTier == modern.PrenatalPrepNone`, else `45%`) independent of the player's selected tier. When `prepTier == none` (including outside pregnancy), `< Comprehensive NIPT Care >` still displays the `18%` fee; when `prepTier == standard`, it displays `45%` even though `familyPlanHandler.Plan` actually charges `30%` for the `Standard -> Comprehensive` upgrade. (Note `:155` also passes `nil` for `carPtr` into `AggregateActorItemEffects`.)
     - Line `:188` computes `CanUpgradePrenatal` / `PrenatalUpgradeReason` via `previewFlag(FamilyPlanPayload{Kind: "set_prenatal_prep"})` with an empty `PrepTier`.
  3. **Silent `Standard -> Comprehensive` upgrade (`internal/sim/commands_reproduction_v132.go:248-309`):**
     - `familyPlanHandler.Plan` (`set_prenatal_prep`) requires `hasPreg` (`:249-252`), blocks if `curTier == PrenatalPrepComprehensive` (`:257-259`), defaults empty `targetTier` (`:260-267`), and at `:268-270` silently promotes `targetTier = modern.PrenatalPrepComprehensive` whenever `curTier == modern.PrenatalPrepStandard && targetTier == modern.PrenatalPrepStandard` (charging `pct = 30` at `:273-274`, vs `18` for `none -> standard` and `45` for `none -> comprehensive`). Pressing `Enter` on `< Standard Care >` after already buying Standard Care therefore upgrades to Comprehensive NIPT Care instead of re-selecting Standard Care or reporting a no-op.
  4. **Verified working TTC flow (`internal/sim/commands_social.go:1112-1209`, `internal/systems/social/reproduction_v132.go:12-98`):**
     - Confirming `toggle_ttc` through Action Preview delegates to `haveChildHandler` (`commands_social.go:1112-1209`), setting `TryingToConceive = true` and `ContraceptionStance = modern.ContraceptionNone`, and `tickPlannedTTCV132` (`reproduction_v132.go:12-98`) handles monthly conception rolls.
- **Sibling / Blast Radius (`case "enter", " ":` Spacebar mismatch across TUI modals):**
  - `internal/tui/family_plan_modal.go:144`
  - `internal/tui/estate_modal.go:264`
  - `internal/tui/mobility_modal.go:191`
  - `internal/tui/identity_modal.go:128`
- **Fix Scope:**
  - Replace `" "` with `"space"` in all 4 modals (`family_plan_modal.go:144`, `estate_modal.go:264`, `mobility_modal.go:191`, `identity_modal.go:128`).
  - Remove the silent `Standard -> Comprehensive` promotion in `commands_reproduction_v132.go:268-270` (reject redundant selection explicitly or require selecting `< Comprehensive NIPT Care >`), expose per-tier costs (`18%`, `45%`, and `30%` upgrade) in `FamilyPlanOverviewDTO`, gate/lock prenatal tier cycling when `!hasPreg` or `curTier == comprehensive`, and define explicit UX semantics if prenatal care cancellation/downgrade is intended.


---

### PT-004 [Fixed in v0.14.4] — Untranslated `"peer_role"` and raw `CareerDefID` fallbacks in contact/character occupation display
- **Category:** Localization / UI (`social`, `queries`, `career`)
- **Reported:** Contact occupation displays the raw internal identifier `"peer_role"` instead of a localized occupation name.
- **Verified Code References:**
  - `internal/systems/social/system.go:328`: peer job-search routine assigns synthetic `CareerDefID: "peer_role"` alongside a real `EmployerID` and `SectorID`.
  - `packs/modern-2026/careers.yaml` & `packs/modern-2026/locale/{en,ru}.yaml`: no `"peer_role"` career entry exists in `careers.yaml` and no `"modern.career.peer_role"` locale key exists (contrast `modern.career.direct_offer` at `locale/{en,ru}.yaml:580`).
  - `internal/sim/queries.go:1113-1122` (`QuerySocial`): when `tCar.EmployerID != 0 && tCar.CareerDefID != ""`, looks up `e.Bundle.Careers[tCar.CareerDefID]` and falls back to raw `occupationText = tCar.CareerDefID` (`:1118`, or `:1121` if `RenderTextRef` returns empty). `"direct_offer"` is not special-cased here, and employed contacts with `CareerDefID == ""` skip this branch and produce an empty `OccupationText` unless matched as Mentor/Boss/etc. at `:1123-1128`.
- **Sibling / Blast Radius:**
  - **Employed NPCs with empty `CareerDefID` (`""`):**
    - `internal/systems/social/dating_funnels.go:527-529` (dating-app matches assigned `SectorID` with empty `CareerDefID`) and `:849-856` (workplace contacts assigned `EmployerID` + `SectorID` with empty `CareerDefID`).
    - `internal/systems/migration/system.go:854-866` (`tickAccompanyingSpouseJobSearch` hires spouse with `EmployerID` + `SectorID`, `CareerDefID: ""`).
  - **Raw `CareerDefID` fallback sites:**
    - `internal/sim/queries.go:3549-3554` (`QueryCharacter` current role: special-cases `"direct_offer"`, otherwise falls back to raw `v.RoleName = car.CareerDefID` at `:3553`).
    - `internal/sim/queries.go:3650-3661` (`QueryCharacter` peak role: initializes `peakRoleName := peakRoleID` at `:3650`, special-cases `"direct_offer"`, otherwise retains raw `peakRoleID` if absent from `e.Bundle.Careers`).
    - `internal/sim/queries.go:3382` (`ActiveInterviewRole` remains empty if `CareerDefID` is missing from catalog).
  - **Reference siblings already handling synthetic IDs:**
    - `internal/systems/career/job_search.go:46-49` (`enqueueLayoffNotice`) and `internal/sim/commands_career_v08.go:995-998,1167-1174` (`resolveCareerLayoffNotice`, `resignJobHandler`) map `""` or `"direct_offer"` to `"modern.career.direct_offer"`.
    - `internal/sim/commands_modern.go:2742-2769` (`headhunter_pitch`) defaults empty `roleID` to `"software_engineer"`, and `:3106-3130` (`job_offer`) uses `"direct_offer"` when `!hasDef`.
- **Fix Scope:**
  - Replace `"peer_role"` in `internal/systems/social/system.go:328` (and empty `CareerDefID` assignments in `dating_funnels.go` / `migration/system.go`) with deterministic catalog roles matching `SectorID`, or add localized keys (`modern.career.peer_role` / `modern.career.employed_sector`) and route `QuerySocial` (`queries.go:1113-1122`) and `QueryCharacter` (`:3549-3554,3650-3661`) through a single shared role-label resolver that handles `"direct_offer"`, `"peer_role"`, and `CareerDefID == ""`.


---

### PT-005 [Fixed in v0.14.4] — Children's names and surnames mismatching parents' names, gender inflection, heritage, adoption, and chronicle phrasing
- **Category:** Simulation / Localization (`bootstrap`, `reproduction_v132`, `commands_social`, `statsdb`)
- **Reported:** Children's names and surnames do not match parents' names.
- **Verified Code References (Compounding Causes):**
  1. **Feminine surname leaks onto male relatives and sons (`internal/statsdb/names.go:1033-1083`, `internal/sim/bootstrap.go:591-603,997-1044`, `internal/systems/social/reproduction_v132.go:351-376`):**
     - `InflectSurnameEN` (`names.go:1033-1057`) and `InflectSurnameRU` (`names.go:1060-1083`) return `s` unchanged whenever `!female || s == ""` (`:1035,1062`). Neither function can de-inflect an already-feminized surname (`-a`/`-aya`/`-ova`/`-skaya` or `-а`/`-ая`/`-ова`/`-ская`) back to masculine form.
     - `internal/sim/bootstrap.go:598-603` overwrites `lineage.FamilySurEN` and `lineage.FamilySurRU` using `InflectSurname*(ident.LastName*, lineage.ChildDecl, false)`. When the starting protagonist is female (e.g., `"Иванова"` / `"Ivanova"`), the feminine form is written into `lineage.FamilySur*` (clobbering the male base computed in `internal/sim/bootstrap_v131.go:88-96`) and propagated via `spawnBirthFamily` (`bootstrap.go:997-1044`) to her father, brothers, uncles, and grandfathers.
     - `spawnDeliveredChildren` (`internal/systems/social/reproduction_v132.go:351-376`) hits the same one-way inflection defect when a son inherits `surnameEN`/`surnameRU` from a female parent (`parentAPC`, e.g., single mother, same-sex female couple without a male `parentBPC`, or `CountrySurnameNorm == "matrilineal"`): `GenerateRelativeIdentityForPool(..., &femaleChild)` with `femaleChild == false` returns the mother's feminine surname unaltered.
  2. **Marriage never updates spouse surnames (`internal/sim/commands_social.go:464-597`, `internal/domain/modern/heritage.go:170-205`):**
     - Although `CountrySurnameNorm` distinguishes `"retain_own"`, `"matrilineal"`, and `"shared_family"` (`heritage.go:170-205`), `marryHandler.Execute` (`commands_social.go:464-597`) forms `RelSpouse` without changing or aligning either spouse's `FullNameEN`/`FullNameRU`.
     - Because `spawnDeliveredChildren` (`reproduction_v132.go:353-362`) unconditionally assigns `parentBPC`'s surname when `parentBPC` is male (and norm != `"matrilineal"`), children born to a married female protagonist take the husband's surname rather than matching the protagonist's surname, while pre-marital/solo children keep the mother's surname.
  3. **Heritage pool (`chPool`/`chDecl`) vs surname source mismatch and empty-pool fallback (`internal/systems/social/reproduction_v132.go:340-378`):**
     - `reproduction_v132.go:340-350` resolves `chPool` and `chDecl` from `PrimaryEthnicity(BlendParentHeritage(parentAPC.Heritage, parentBPC.Heritage))`, independently of which parent (`parentBPC` vs `parentAPC`) provides `surnameEN`/`surnameRU` (`:351-362`). In mixed-heritage families, `chPool`/`chDecl` can select given names from one culture while pairing them with the other parent's surname, or switch `chDecl` away from `"slavic"` and skip feminine/masculine inflection on a Slavic surname.
     - When `chPool == ""`, `:375` falls back to `statsdb.GenerateRelativeIdentity` (which performs no surname inflection).
  4. **Adoption generates unrelated identities (`internal/sim/commands_reproduction_v132.go:891-930`):**
     - `welcome_child_home` calls `statsdb.GenerateIdentityForSex(chRNG, childISO, chSex)` at `:905`, creating an independent random surname instead of inheriting or optionally applying the adoptive parent(s)' surname.
  5. **Naive surname extraction and fixed word order (`internal/statsdb/names.go:893-910,1117-1174`):**
     - `ExtractSurname` (`names.go:904-910`) splits solely on `strings.LastIndex(trimmed, " ")` and returns `trimmed[idx+1:]`, dropping leading particles of multi-word surnames (e.g., `"De La Cruz"`, `"van der Berg"`) during parent-to-child extraction.
     - Name assembly (`names.go:893,896,1117,1120,1171,1174`) always concatenates `"FirstName LastName"`.
  6. **Birth chronicle text sibling (`internal/systems/social/expanded_v122.go:666-669`, `packs/modern-2026/locale/{en,ru}.yaml:350,3425-3428`):**
     - `deliverNewbornV122` (`expanded_v122.go:666-669`) emits `modern.chron.child_born_v122` unconditionally with `"Target": EntityParam(otherDisplayID)` and `"Count": IntParam(int64(count))`. Unlike `modern.chron.child_born` (`locale/{en,ru}.yaml:350`, which formats `{{.Child}}`), `modern.chron.child_born_v122` (`locale/ru.yaml:3427-3428`) reads `"Родился ребёнок ({{.Count}}) от связи с {{.Target}}."` even for married spouses and passes `otherDisplayID == 0` when no co-parent ID is present.
- **Fix Scope:**
  - Add canonical/masculine base-surname extraction or `DeinflectSurnameEN` / `DeinflectSurnameRU` in `internal/statsdb/names.go`; remove the feminine overwrite in `bootstrap.go:598-603` when deriving `lineage.FamilySur*` from a female actor (use canonical/masculine form from `bootstrap_v131.go:88-96` or de-inflect before inflecting per relative sex).
  - Fix `spawnDeliveredChildren` (`reproduction_v132.go:340-378`) to normalize inherited surnames to canonical form before inflecting by child sex, derive declension from the surname's own origin when inflecting, and handle `chPool == ""`.
  - Support surname alignment on marriage (per `CountrySurnameNorm` / player choice) in `commands_social.go` and adoptive surname inheritance in `commands_reproduction_v132.go:905`; preserve multi-word surnames structurally rather than `strings.LastIndex(..., " ")`; clean up `modern.chron.child_born_v122` phrasing for spouses and single-parent births.


---

### PT-006 [Fixed in v0.14.4] — Bereavement event (`"Утрата близкого человека"`) omits who died and relationship
- **Category:** UI / Localization (`household/stress_strain`, `locale`)
- **Reported:** Blocking bereavement modal (`"Утрата близкого человека"` / `"Family Bereavement"`) displays generic loss copy with no indication of which family member died or their relationship.
- **Run-Log Corroboration (`/home/dolf/.local/share/worldline/logs/latest.log`):** `family_bereavement_estate` and `bereavement_mourning` interrupts logged at ticks `508`, `524`, and `891`.
- **Verified Code References:**
  - `internal/systems/household/stress_strain.go:295-380` (`HandlePersonDied`):
    - Resolves exact `matchedKind` (`RelChild`, `RelSpouse`, `RelCivilPartner`, `RelParent`, `RelSibling`, etc.) and receives deceased `p.PersonID` + `p.AgeYears` (`:314-332`).
    - Records Chronicle entry `modern.chron.relative_died` at `:358-361` WITH `"Name": kernel.EntityParam(p.PersonID)` and `"Age": kernel.IntParam(int64(p.AgeYears))` (`packs/modern-2026/locale/en.yaml:2144-2145`, `ru.yaml:2146-2147`).
    - Enqueues blocking interrupt `StoryletBereavementMourning` immediately below at `:363-378` with **`nil` params** on both `Title` (`kernel.NewTextRef("modern.story.bereavement.title", nil)`) and `Body` (`kernel.NewTextRef("modern.story.bereavement.body", nil)`), and **no `TargetID`**.
  - `packs/modern-2026/locale/en.yaml:2038-2041` & `packs/modern-2026/locale/ru.yaml:2040-2043`:
    - `en`: `"Family Bereavement"` / `"The loss of someone close weighs heavily on you and your family."`
    - `ru`: `"Утрата близкого человека"` / `"Потеря близкого человека стала тяжёлым испытанием для вас и вашей семьи."`
    - Neither key interpolates `{{.Name}}` or relationship parameters.
  - `internal/tui/modals.go:765-781` (`RenderInterruptModal`):
    - Renders only `intr.Title` and `intr.Body` via `Engine.RenderTextRef` (`:770-771`); `intr.TargetID` is never surfaced in the modal UI.
- **Sibling / Blast Radius (Audit of all production `EnqueueInterrupt` death/bereavement/estate storylets):**
  - **Broken sibling (`nil` params, same pattern):**
    - `StoryletFamilyBereavementEstate` (`internal/systems/household/stress_strain.go:602-619`, `packs/modern-2026/storylets.yaml:2291-2326`): line `:602-605` passes `"Parent": kernel.EntityParam(deceasedParentID)` and `"Amount"` to `RecordChronicle("finance", "modern.chron.parent_estate_settled", ...)`, while lines `:612-613` enqueue `Title: kernel.NewTextRef("modern.story.family_bereavement_estate.title", nil)` and `Body: kernel.NewTextRef("modern.story.family_bereavement_estate.body", nil)` with `nil` params and static text (`packs/modern-2026/locale/en.yaml:4069-4072`, `ru.yaml:4071-4074` — neither names which parent died).
  - **Working reference sibling:**
    - `StoryletPetMourningBeat` (`internal/systems/health/system.go:934-945`, `packs/modern-2026/locale/en.yaml:2564-2567`, `ru.yaml:2566-2569`) passes `map[string]kernel.ParamValue{"Name": nameParam}` into `Title` (`"Remembering {{.Name}}"` / `"Прощание с {{.Name}}"`); `StoryletPetCareWarning` (`health/system.go:952-959`) likewise passes `Name` into `Title`/`Body`.
  - Audited all remaining production `StoryletID` enqueue sites across `internal/systems/` and `internal/sim/`: no other death/bereavement/funeral/estate storylets exist.
- **Fix Scope:**
  - Pass `Name: kernel.EntityParam(p.PersonID)` (and localized `Relation` param derived from `matchedKind`, plus `Age: kernel.IntParam(int64(p.AgeYears))`) and set `TargetID: p.PersonID` in `StoryletBereavementMourning` (`internal/systems/household/stress_strain.go:364-377`).
  - Pass `Name: kernel.EntityParam(deceasedParentID)` and `TargetID: deceasedParentID` in `StoryletFamilyBereavementEstate` (`stress_strain.go:606-619`).
  - Update `modern.story.bereavement.{title,body}` (`packs/modern-2026/locale/en.yaml:2038-2041`, `ru.yaml:2040-2043`) and `modern.story.family_bereavement_estate.body` (`en.yaml:4071-4072`, `ru.yaml:4073-4074`) to display the deceased person's name (and relationship/age).


---

### PT-007 [Partial in v0.14.4; Deck Scheduled v0.15.1] — Missing organic character-desire / feature-discovery storylets & pet UI discoverability
- **Category:** UI / Narrative / Discoverability (`desk`, `drawer`, `queries_actions`, `events`, `opportunities`, `storylets`)
- **Reported:** Mechanics shipped across `v0.10.5`–`v0.14.3` feel hidden unless the player actively explores `/` Actions Hub, and the game lacks spontaneous character-desire or discovery narrative events (e.g., wanting to adopt a dog/cat, take up a hobby, try dating, start a side venture, or move out).
- **Verified Code References:**
  1. **Pet UI entrypoints & visibility asymmetry:**
     - `internal/tui/desk.go:274-280`: `[1] Life` guards the `Pets` / `Питомцы` line behind `if len(ch.Health.Pets) > 0` (`:274`), hiding pet existence completely until an animal is already owned.
     - `internal/tui/drawer.go:611-621`: the Character Drawer renders `ui.health.pets` (`"None"` when empty), with no interactive adopt action attached.
     - `internal/sim/queries_actions.go:774-795`: `wellness:adopt_dog` (`:775-784`) and `wellness:adopt_cat` (`:786-795`) sit at `Order: 100` and `Order: 110` inside `ActionCatWellness` of `QueryActionsHub` (`/` Actions Hub) and have no other primary-tab CTA.
  2. **Storylet & Wave Storyteller coverage gaps (`packs/modern-2026/storylets.yaml`, `internal/systems/events/system.go`):**
     - `events.System.Tick` (`internal/systems/events/system.go:124-207`) enforces `sc.NarrativeGapTicks` (`18m` calm / `12m` balanced / `7m` intense, `internal/domain/modern/world_helpers.go:32-68`) via `globalNarrativeCooldownKey` (`events/system.go:22,141-143,176-178`) for non-crisis/non-health critical interrupts (`isCrisisOrHealthStorylet`, `:430-432`), and skips all entries marked `manual_trigger: true` (`:129,448-450`).
     - In `packs/modern-2026/storylets.yaml:1-2446`:
       - Non-manual adult storylets (`:1-371,899-945,996-1176`) consist strictly of crisis beats (`stress_insomnia`, `stress_overwork_crisis`, `burnout_warning`, `health_scare`, `tax_audit_notice`, `bankruptcy_restructure`, `traffic_citation`) and generic stat-delta crossroads (`mentor_referral`, `windfall_consulting`, `young_adult_crossroads`, `midlife_reflection`, `community_recognition`, `elder_legacy`).
       - All 31 feature-linked storylets (`:1343-2446`, starting with `romance_first_spark` at `:1343` across romance, affairs, rivals, worldview/identity, reproduction, estate, and migration), plus `personal_relationship_spark` (`:946-995`) and `family_poverty_work_pressure` (`:1177-1222`), set `manual_trigger: true` — they fire only *reactively* after the player has already engaged the subsystem externally.
       - `storyletEvalCtx` (`events/system.go:43-71,214-306`) does not track pet count, active hobbies, dating-app/romance state, or residential property/housing status, and `StoryletChoiceDef` / `applyStoryletChoiceWithInterrupt` (`internal/sim/commands_modern.go:55-160`, `events/system.go:562-622`) has no action-launching primitive for adopting a pet, joining a hobby, initiating dating, or opening housing/venture flows (only `spawn_friend: true` on `personal_relationship_spark`).
     - `opportunities.System` (`internal/systems/opportunities/system.go:110-113,190-525`) generates `career` (`job_offer`, `headhunter_pitch`, `research_fellowship`), `university` (`skill_grant`, `uni_scholarship`, `lab_exchange`), `business` (`micro_venture`, `cofounder_pitch`, `franchise_buyout`, `discount_property`), and `life` (`community_project`, `cultural_exchange`, `expat_posting`, `business_trip`) cards (plus youth `school_club`), with zero desire/discovery cards for pets, adult hobbies, dating, or residential upgrades.
- **Fix Scope & Lightweight Wave Storyteller Integration Hooks:**
  - **UI discoverability:** Surface un-adopted pet / hobby / dating affordances in Health/Drawer or `[1] Life` rather than hiding `Pets` completely when `len == 0` in `desk.go:274`.
  - **Non-spammy Wave Storyteller discovery beats (`events/system.go` + `storylets.yaml`):**
    - Extend `storyletEvalCtx` (`events/system.go:43-71`) with lightweight state flags (`petCount`, `hobbyCount`, `hasPartnerOrDating`, `ownsPrimaryHome`, `hasBusiness`).
    - Add `one_shot: true`, long-cooldown (`60–120m`) organic desire/discovery storylets gated behind `globalNarrativeCooldownKey` (`NarrativeGapTicks`: `7m / 12m / 18m` in `world_helpers.go:32-68`) so non-crisis discovery prompts cannot spam back-to-back ticks (e.g., stray pet / friend's litter -> adopt dog/cat or pass; evening hobby invitation -> start a hobby or decline; independence / dating / weekend venture prompts for unengaged actors).
    - Wire choice resolution in `commands_modern.go:55-160` (`applyStoryletChoiceWithInterrupt`) to invoke the corresponding domain effect cleanly (respecting affordability and bandwidth checks).
    - **Proposed packaging (`Shop Catalog & Housing Tiers Researcher` alignment, pending user approval before editing `ROADMAP.md`):** deliver this as an `8`-beat `one_shot: true` Wave Storyteller Desire & Discovery deck inside a new `v0.15.1` milestone alongside the store/housing hook wiring.


---

### PT-008 [Partial: Real Estate / Insurance Fixed in v0.15.0; Store Catalog Scheduled v0.15.1] — Single-tier home purchase UI (`MortgageModal`) & odd `v0.10.5` consumer store catalog (no catalog rework on `ROADMAP.md`)
- **Category:** UI / Economy / Roadmap (`mortgage_modal`, `items_view`, `commands_modern`, `items.yaml`, `ROADMAP.md`, `HOUSING_CREDIT_MACRO_SPEC.md`)
- **Reported:**
  - (a) Home purchase exists, but the player cannot choose *which* specific property or housing tier/size to buy in `[5] Items` / `MortgageModal`.
  - (b) The 14 `v0.10.5` consumer store items (`packs/modern-2026/items.yaml:7-298`) feel odd and incomplete, and `docs/architecture/ROADMAP.md` lists no follow-up consumer store rework after `v0.10.5`.
- **Run-Log Corroboration (`/home/dolf/.local/share/worldline/logs/latest.log`):** At `tick=533`, `type=buy_item status=err` failed with `slot "transport" already occupied by "city_bicycle"`.
- **Verified Code & Spec References:**
  1. **(a) No property type/tier selection in purchase flow:**
     - `EstimateCityHomeQuote` (`internal/sim/commands_modern.go:3542-3605`) computes **one** uniform residential home price per city (`60.0 * scaledWage * clamp(PropertyIndex, 0.45, 3.50)` at `:3557-3561`) and **one** estimated floor area (`estimateCityUnitFloorAreaSqm(city.PropertyIndex)` at `:3562`), returning only 3 down-payment presets (`20%`, `30%`, `50%` at `:3569`).
     - `[5] Items -> Homes & Real Estate` (`internal/tui/items_view.go:280-305`) renders a single `+ Buy Home · <City> (<Price> · <Area> · 20% <Down>)` row launching `MortgageModal`; Actions Hub (`internal/sim/queries_actions.go:1477-1517`) exposes that same single price and `[M]` configurator.
     - `RenderMortgageModal` (`internal/tui/mortgage_modal.go:101-288`, `handleMortgageModalKey` at `:53-98`) supports only down-payment cursor (`20%`/`30%`/`50%`) and `[T]` `Primary`/`Rental` toggle; `TakeMortgagePayload` / `takeMortgageHandler.Plan` (`commands_modern.go:3241-3246,3346`) carries no `PropertyTier` or `PropertyClass` and rejects `100%` cash purchases (`DownPayment >= PurchasePrice`); `PropertyComponent` (`internal/domain/modern/components.go:763-773`) lacks `PropertyTier` and `LoanEntityID`; no `CmdSellProperty` exists for trade-ups; and `business.System` (`internal/systems/business/system.go:440`) leaves `PropertyIndex -> CurrentValue` valuation sync unimplemented.
     - **`v0.15.0` spec coverage vs gap (`docs/design/HOUSING_CREDIT_MACRO_SPEC.md`, `docs/architecture/ROADMAP.md`):**
       - `HOUSING_CREDIT_MACRO_SPEC.md:39-118,161-190,210-212,540-560` defines decoupled `HousingMode` (`parents` / `roommates` / `rent` / `owned_primary`) and residential `PropertyTier` (`studio`, `apartment_1br`, `family_home`, `luxury_penthouse`) plus Commercial RE classes (`commercial_retail`, `commercial_office`, `commercial_warehouse` in `small`/`mid`/`prime` grades, scheduled for `v0.15.0` per `ROADMAP.md:43,116`), tier pricing $\text{MarketPrice}(\text{city}, \text{tier})$ (`HOUSING_CREDIT_MACRO_SPEC.md:163`), and backend commands (`change_housing`, `buy_property`, `sell_property`, `refinance_loan`, `prepay_loan`, `set_property_rent`, `renovate_property`, `assign_business_premises` at `:544-551`).
       - However, `HOUSING_CREDIT_MACRO_SPEC.md` specifies the data model, underwriting formulas, and command table without specifying the TUI property/tier picker UX inside `MortgageModal` / `[5] Items` (selecting `Studio` / `1BR` / `Family 2–3BR` / `Penthouse` or Commercial RE class/grade, comparing floor area, household crowding capacity, and monthly mortgage-vs-rent trade-offs before purchase).
  2. **(b) Consumer store catalog composition, dead item hooks, & missing `ROADMAP.md` follow-up (`packs/modern-2026/items.yaml:7-298,720-733`, `internal/domain/modern/pricing.go`, `docs/architecture/ROADMAP.md:28,43,116,151,192`):**
     - `packs/modern-2026/items.yaml` defines 14 `surface: "store"` items across 4 aisles:
       - `tech_office` (`:7-114`): `used_laptop` (`$380`), `home_pc` (`$950`), `workstation_pro` (`$2,600`), `ergonomic_desk` (`$480`), `smartphone_mid` (`$600`) — all 3 computers share `slot: "computer"`, starting at a used laptop and jumping straight to desktops while lacking a modern ultrabook/laptop tier, flagship phone tier, or studio/audio peripherals.
       - `mobility` (`:116-200`): `city_bicycle` (`$350`), `used_economy_car` (`$7,500`), `commuter_car` (`$17,500`), `ev_crossover` (`$34,000`) — all 4 share `slot: "transport"` (making bicycle and car ownership mutually exclusive), offering only 3 generic cars with no intermediate motorcycle/scooter or higher-tier family/premium vehicle progression.
       - `home_appliances` (`:202-257`): `kitchen_appliance_set` (`$650`, `slot: "appliance"`), `solar_backup` (`$1,800`, `slot: "utility"`, `"grid_resilient"`), `smart_hvac_kit` (`$2,200`, `slot: "climate"`, `"climate_controlled"`) — 2 of the only 3 Home items (`solar_backup` and `smart_hvac_kit`) target off-grid/extreme-climate edge cases rather than standard household furnishings, and have no housing-mode gating (`parents`/`roommates` vs owned home).
       - `personal_luxury` (`:259-298`): `tailored_wardrobe` (`$1,100`, `slot: "wardrobe"`) and `luxury_watch` (`$11,500`, `slot: "luxury_watch"`) — only 2 items represent the entire aisle.
     - **Verified dead store hooks & stale feature gate (`Shop Catalog & Housing Tiers Researcher` findings):**
       - `HobbySpeedBonus` / `HobbyDomains`: `AggregateActorItemEffects` (`internal/domain/modern/pricing.go:411`) sums `HobbySpeedBonus` (`ItemAggregateEffects` at `:19` omits `HobbyDomains`), and `internal/systems/hobbies/system.go:95-145` (`:118-122`) never reads `ItemAggregateEffects`, leaving `hobby_speed_bonus` / `hobby_domains` on `used_laptop`, `home_pc`, and `workstation_pro` inert.
       - Hardcoded laptop check: `startHobbyHandler.Plan` (`internal/sim/commands_hobbies.go:134-140`) checks only `"used_laptop"` and `"workstation_pro"`, blocking `"home_pc"` owners from adult coding.
       - Unwired store tags & side-hustle mismatch: out of 12 store tags in `knownNonJurisdictionItemTags` (`internal/domain/modern/pricing.go:519-531`), `9/12` (`pro_gear`, `active_commute`, `ergonomic_setup`, `connected_mobile`, `ev_drivetrain`, `home_cooking`, `grid_resilient`, `climate_controlled`, `status`) have zero production readers (only `remote_ready`, `vehicle`, and `executive_polish` are checked in `pricing.go:67,419,456,459` and `career_experience.go:112`). `toggleSideHustleHandler.Plan` (`internal/sim/commands_career_v08.go:1377-1410`) ignores `HasRemoteReady`/`HasVehicle`, while `career.System.processSideHustle` (`internal/systems/career/system.go:784-785`) applies `FreelanceYieldBonus` to all `AdultTaxed` hustles including `gig_delivery`.
       - Stale feature gate: `renter_home_insurance` (`packs/modern-2026/items.yaml:720-733`) still uses `feature_gate: "v0.15.1"`, which was collapsed into `v0.15.0` per `Triage A2` (`docs/architecture/ROADMAP.md:43,116`).
     - `docs/architecture/ROADMAP.md:28,192` marks `v0.10.5` as `Done (Branch)` (even though `ROADMAP.md:192` explicitly named `used_laptop`, `workstation`, and `solar_backup` among items targeted for audit/rework/removal, and all three remain live in `items.yaml`). Meanwhile `ROADMAP.md:43,116,151` (`Triage A2`) cuts `BNPL micro-installments`, `clone gadgets`, and `Youth Shop` from `v0.15.0`, leaving **zero** post-`v0.10.5` consumer store catalog revision anywhere on the roadmap.
- **Proposed Fix Scope & Roadmap Split (`Shop Catalog & Housing Tiers Researcher` alignment — pending user approval before editing `ROADMAP.md`):**
  - **`v0.15.0` (Housing Purchase UX & Core RE Completion):** Add explicit `5`-tier Residential Picker (`studio`, `apartment_1br`, `family_home`, `suburban_house`, `luxury_penthouse`) + Commercial RE picker inside `MortgageModal` (`internal/tui/mortgage_modal.go`) / `[5] Items`, allow `100%` cash purchases alongside mortgages in `takeMortgageHandler`, implement `CmdSellProperty` plus `PropertyTier` / `LoanEntityID` on `PropertyComponent`, wire `PropertyIndex -> CurrentValue` sync in `business/system.go:440` (or `housing.System`), and ungate `renter_home_insurance`.
  - **New `v0.15.1` (`S`, Store Catalog Overhaul & Desire Storylets):** Expand/rebalance to `20` store items across `5` aisles (adding `hobby_fitness` aisle, `flagship_phone`, `luxury_suv`, `collector_art_piece`, plus Surface 3 `transit_pass` subscription and `regional_indexed` / `asset_tier` pricing), separate bicycle/micro-mobility from car slots, wire all dead store/hobby/hustle/dating hooks (`HobbySpeedBonus`, `home_pc`, `9/12` store tags, hustle prerequisites/yields), and deliver the `8`-beat `PT-007` `one_shot: true` Wave Storyteller Desire & Discovery storylet deck.


---

### PT-009 [Fixed in v0.14.4] — Child origin & co-parent provenance missing, plus Host Law chip (`"Совместное усыновление"`) misfiring on children in `[3] People` / Drawer
- **Category:** UI / Social (`queries_identity_v131`, `identity_family_law`, `queries`, `views_v01b`, `drawer`, `reproduction_v132`)
- **Reported:** Inspecting children in `[3] People` shows the country legal-environment chip (`"Закон: Совместное усыновление"` / `"Host Law: Joint Adoption"`), rather than whether the child was born naturally, via IVF, via surrogacy, or adopted, or who the other biological/legal parent is.
- **Verified Code References:**
  1. **Host Law chip misfire on non-romantic same-sex relatives (`internal/sim/queries_identity_v131.go:293-299`, `internal/domain/modern/identity_family_law.go:406-413`, `internal/sim/queries.go:1247,1321`):**
     - `partnerHostLawChip` (`queries_identity_v131.go:293-299`) calls `modern.IsSameSexCouple(actorPC, otherPC)` (`identity_family_law.go:406-413`) without checking `rel.Kind` (`RelPartner`, `RelSpouse`, `RelCivilPartner`) or excluding blood relatives (`IsBloodRelativeKind`).
     - Because `IsSameSexCouple` only compares `NormalizedGender(a) == NormalizedGender(b)` (or `GenderNonBinary`), any same-sex `RelChild` (father-son, mother-daughter), `RelParent`, or `RelSibling` receives `lawDTO.SummaryChip` on `SocialContactRow.HostLawChip`, which `[3] People` (`internal/tui/views_v01b.go:981-989`) and Inspect Drawer (`internal/tui/drawer.go:378-380`) render as `"Host Law: ..."` / `"Закон: ..."`.
  2. **Child origin is transient and discarded at birth/adoption (`internal/domain/modern/components.go:631`, `internal/systems/social/expanded_v122.go:554`, `internal/systems/social/reproduction_v132.go:177,385-422`, `internal/sim/commands_reproduction_v132.go:914-956`):**
     - `PersonComponent.PregnancyOrigin` (`components.go:631`; values `natural`, `casual`, `ivf` in `internal/domain/modern/reproduction_v132.go:16-18`) is cleared on delivery (`expanded_v122.go:554`) and never saved onto the child's `PersonComponent` or `RelChild`/`RelParent` edges in `spawnDeliveredChildren` (`reproduction_v132.go:385-422`; only `"custody:joint"` is written to edge `Tags` at `:411-413`).
     - Gestational surrogacy (`reproduction_v132.go:177`) calls `spawnDeliveredChildren` identically without tagging surrogacy origin, and adoption (`welcome_child_home`, `commands_reproduction_v132.go:914-956`) adds untagged `RelChild`/`RelParent` edges (`:949-955`).
  3. **`SocialContactRow` & UI omit child origin and co-parent provenance (`internal/sim/queries.go:1080-1322`, `internal/tui/views_v01b.go:923-989`, `internal/tui/drawer.go:345-452`):**
     - `SocialContactRow.Origin` / `OriginText` (`queries.go:1170-1174`) reads only romantic-meeting `origin:*` edge tags, rendered as `"Via: "` / `"Знакомство: "` (`views_v01b.go:950-952`, `drawer.go:365-367`).
     - For `RelChild` contacts, `SocialContactRow` has no child birth/adoption origin field and does not look up the child's other `RelParent` edge(s) (`child.ID -> RelParent`, present whenever `otherDisplayID != 0` at `reproduction_v132.go:416-421` or `ad.PartnerID != 0` at `commands_reproduction_v132.go:951-956`) to surface the co-parent's name.
- **Fix Scope:**
  - Guard `partnerHostLawChip` (`queries_identity_v131.go:293-299`) so it returns `""` unless `rel.Kind` is `RelSpouse`, `RelCivilPartner`, or romantic `RelPartner` (never `RelChild`/`RelParent`/`RelSibling`).
  - Persist immutable child origin provenance (`birth:natural`, `birth:casual`, `birth:ivf` [plus donor flag], `birth:surrogacy`, `birth:adopted`) on the child entity or `RelChild`/`RelParent` tags at creation time (`expanded_v122.go`, `reproduction_v132.go`, `commands_reproduction_v132.go`).
  - Populate localized child origin and co-parent name(s) (from `child -> RelParent` excluding `actor.ID`) on `SocialContactRow` (`queries.go`) and render them in `[3] People` (`views_v01b.go:943-989`) and Inspect Drawer (`drawer.go:358-385`).


---

### PT-010 [Fixed in v0.14.4] — Protagonist sex/gender/orientation hidden from `[1] Life` & `[i]` Drawer, plus `[i]` key hint missing from footer
- **Category:** UI / Discoverability (`desk`, `drawer`, `queries`, `core/locale`, `views_v01b`)
- **Reported:** Protagonist biological sex, gender identity, and romantic orientation are not visible in `[1] Life` or the `[i]` Inspect Drawer, and `[i]` is omitted from the bottom footer bar.
- **Verified Code References:**
  1. **Data already queried, omitted in primary protagonist views (`internal/sim/queries.go:3268-3272`, `internal/sim/queries_identity_v131.go:265-270`):**
     - `QueryCharacter` (`queries.go:3268-3272`) calls `QueryIdentityOverview` and populates `v.BioSexLabel`, `v.GenderLabel`, and `v.OrientationLabel` (`queries_identity_v131.go:265-270`: `ui.bio_sex.*`, `ui.gender.*`, `ui.orient.*`).
     - `[1] Life` -> `About You` (`internal/tui/desk.go:151-180`) renders `FullName`, `Nationality`/`City`, `HeritageInline` (`:156-158`), `BeliefSummary` (`:159-161`), `BackgroundText`/`BirthCityName`, `Occupation`, and `Education`, but **never renders `BioSexLabel`, `GenderLabel`, or `OrientationLabel`**.
     - `[i]` Inspect Drawer (`internal/tui/drawer.go:345-630`): `InspectPerson` (`:368-370`) renders `Gender` / `Пол` (`p.GenderText`) only when inspecting **contacts** (while omitting `OrientationText` there too), whereas `renderStatProvenanceLines` (`:530-630`, the default `InspectStats` drawer opened from `[1] Life`) renders modifiers, study, health, care, family plan, wills, pets, and habits with **zero** sex, gender, or orientation lines.
     - Currently players can inspect or edit these fields only via `/` Actions Hub -> `life:identity_beliefs` (`internal/tui/identity_modal.go`).
  2. **Footer & `[i]` discoverability (`packs/core/locale/{en,ru}.yaml:170-175`, `internal/tui/help.go:26,42`, `internal/tui/keymap.go:12,15`):**
     - `ui.footer.hints` (`en.yaml:170-171`, `ru.yaml:172-173`) and `ui.footer.hints_compact` (`en.yaml:172-173`, `ru.yaml:174-175`) list `[Space]`, `[+/-]`, `[.]`, `[J]`, `[/]`, `[F2]`, `[?]`, omitting `[i]` completely.
     - `[i]` (`'ш'` / `'Ш'` on Russian QWERTY via `keymap.go:12,15`, handled in `model.go:1285,1330`) is currently documented only inside the `[?]` Help overlay (`internal/tui/help.go:26,42`), while `[3] People` (`views_v01b.go`) offers an inline detail pane toggle without surfacing `[i]` in the global footer.
- **Fix Scope:**
  - Render localized Sex / Gender Identity and Orientation concisely inside `[1] Life` (`desk.go:154-165`) and inside `renderStatProvenanceLines` (`drawer.go:530-551`, `InspectStats`), plus `OrientationText` inside `InspectPerson` (`drawer.go:368-370`).
  - Add `[i] Details` / `[i/Ш] Детали` to `ui.footer.hints` (`packs/core/locale/{en,ru}.yaml:170-175`, fitting within standard width thresholds tested by `layout_test.go`).


---

### PT-011 [Fixed in v0.14.4] — Technical/robotic copy & P0 broken/colliding locale keys across interactive Events (`storylets`) and Life Story (`chronicle`)
- **Category:** Narrative / Localization (`storylets.yaml`, `modern/locale/{en,ru}.yaml`, `commands_*`, `RU_GRAMMAR_AND_CHRONICLE_SPEC.md`, `ROADMAP.md`)
- **Reported:** Interactive Event popups (`storylets`) and Life Story (`chronicle`) entries read like dry technical telemetry logs rather than natural human storytelling and need a literary/narrative writing pass.
- **Verified Code & Spec References:**
  1. **Current copy footprint (`packs/modern-2026/locale/{en,ru}.yaml`, `packs/modern-2026/storylets.yaml:1-2446`):**
     - `packs/modern-2026/locale/{en,ru}.yaml` contains `749` `modern.chron.*` entries plus all `modern.story.*` titles, bodies, and choice labels.
     - Sample telemetry-style `modern.chron.*` entries:
       - `modern.chron.stress_break` (`en.yaml:2164-2165`: `"Sustained overload triggered a Tier-{{.Tier}} stress break."`)
       - `modern.chron.autopilot_decision` (`en.yaml:2178-2179`: `"Autopilot chose {{.Action}} — driven by {{.Driver1}} and {{.Driver2}}."`)
       - `modern.chron.ivf_started` / `ivf_success` (`en.yaml:3969-3972`: `"Started a {{.Months}}-month IVF/ART cycle."` / `"expecting {{.Count}} child(ren)."`)
       - `modern.chron.adoption_started` / `adoption_completed` (`ru.yaml:3985-3992`: `"Подана заявка на усыновление ({{.Bracket}})..."` / `"принят(а) {{.Child}} ({{.Age}} л.)."`)
       - `modern.chron.child_born_v122` (`ru.yaml:3427-3428`) plus pervasive uninflected nominative/parenthetical workarounds (`в городе {{.City}}`, `({{.Country}})`, masculine-only past verbs and `принят(а)` slashes cataloged in `docs/design/RU_GRAMMAR_AND_CHRONICLE_SPEC.md:38-95`).
     - Sample diagnostic/robotic `modern.story.*` prompts:
       - `modern.story.burnout.body` (`en.yaml:108-109`: `"Sustained overload pushed stress into the danger zone. Switch Focus to Rest & Balance..."`)
       - `modern.story.health_scare.body` (`en.yaml:118-119`: `"Health fell into the danger zone and requires attention."`)
       - `modern.story.stress_break_1.body` (`en.yaml:2050-2051`: `"Prolonged pressure has reached an unsustainable strain level. Choose how to cope."`)
       - `modern.story.adoption_match.body` (`en.yaml:3947-3948`: `"Your completed home study produced a verified child placement match ready to finalize."`)
  2. **P0 Broken/Missing Locale Keys, UI Leaks & Parameter Collisions (`Narrative & Life Story Researcher` + `Localization & Untranslated Leak Auditor` `db8403f6`, verified):**
     - *Status check:* `"already_pregnant"` is now matched in `internal/sim/error_l10n.go:625-626`; all remaining items below are open in `.worktrees/feat-v0144-playtest-hotfixes-i18n-narrative`.
     - **Literal `{{.Target}}` unreplaced in live storylet:** `internal/sim/commands_social.go:569-571` (`StoryletRomanceInterfaithMarriage`) creates `modern.story.interfaith_marriage.body` with `nil` params while `locale/{en,ru}.yaml:3857-3860` expects `{{.Target}}`.
     - **`7` undefined `modern.chron.*` keys + `graduated` / `property.primary` (emit raw dotted keys):**
       - `internal/sim/commands_networking_v130.go:180` uses `modern.chron.circle_priority_set` instead of `modern.chron.social_circles_updated` (`locale/en.yaml:3617`, `ru.yaml:3619`).
       - `commands_networking_v130.go:294` uses `modern.chron.vip_pin_updated` instead of `modern.chron.contact_pinned` (`locale/en.yaml:3619`, `ru.yaml:3621`).
       - `commands_networking_v130.go:810` uses `modern.chron.intro_declined` instead of `modern.chron.warm_intro_declined` (`locale/en.yaml:3629`, `ru.yaml:3631`).
       - `commands_networking_v130.go:861` uses `modern.chron.intro_completed` instead of `modern.chron.warm_intro_success` (`locale/en.yaml:3627`, `ru.yaml:3629`).
       - `commands_networking_v130.go:1164-1165` uses `modern.chron.apprenticeship_enrolled` with `"Trade"` param instead of `modern.chron.apprenticeship_started` (`locale/en.yaml:3635`, `ru.yaml:3637`) which expects `"Spec"`.
       - `commands_networking_v130.go:1282` uses `modern.chron.rival_reconciled` instead of `modern.chron.rival_resolved` (`locale/en.yaml:3639`, `ru.yaml:3641`).
       - `internal/sim/commands_romance.go:1090` emits `modern.chron.spouse_reconcile_declined`, which is undefined in both `en.yaml` and `ru.yaml`.
       - `internal/domain/modern/stress_relief.go:342` emits `modern.chron.graduated` (undefined; only `modern.chron.graduated_secondary` exists at `packs/modern-2026/locale/{en,ru}.yaml:936`).
       - `internal/sim/bootstrap.go:1334` sets `NameRef` to undefined `modern.property.primary`.
     - **Undefined `modern.delta.*` / `core.delta.*` keys:**
       - `internal/sim/commands_reproduction_v132.go:298,328,390,427,468` emit undefined `"core.delta.cash"` with `nil` params instead of `"modern.delta.cash"` with `"Currency"` (`packs/modern-2026/locale/{en,ru}.yaml:250`).
       - `internal/sim/commands_politics.go:138` (`modern.delta.reputation`), `internal/systems/household/wealth_family.go:129` (`modern.delta.income`), `internal/sim/lifereview.go:64` (`modern.delta.bandwidth`), and `internal/sim/commands_career_v08.go:1449` (`modern.delta.bandwidth`).
     - **`nil` params passed to parameterized locale templates (leaks raw `{{.*}}`):**
       - `internal/domain/modern/stress_relief.go:266,282,295,311,323,358,370,386,410`: 9 `Source` `TextRef`s across 8 `ReliefShock*` constructors pass `nil` params to parameterized `modern.chron.{married,child_born,hired,promoted,debt_paid_off,biz_profit_milestone,business_exit,trust_unlocked}` (`packs/modern-2026/locale/en.yaml:198,226,324,346,350,2148,2160,2162`), leaking literal `{{.*}}` into `[i]` Drawer provenance.
       - `internal/sim/bootstrap.go:1269` passes `nil` params to `modern.chron.trust_revealed` (expects `{{.Amount}}` and `{{.Age}}` at `locale/en.yaml:2146`, `ru.yaml:2148`).
       - `internal/sim/commands_expanded_v122.go:220,314,706` pass `nil` params to `modern.delta.cash` (expects `{{.Currency}}` at `locale/{en,ru}.yaml:250`).
     - **UI-to-chronicle leaks, hardcoded `"en"` & parameter collisions:**
       - `internal/sim/commands_reproduction_v132.go:1017-1019` records UI pill key `ui.family_plan.queue_adoption` (`"Adoption ({{.Months}}m left)"` / `"Очередь усыновления ({{.Months}}м ост.)"`, `locale/{en,ru}.yaml:4057-4060`) directly into the Life Chronicle on `"request_prep_time"`.
       - `internal/sim/commands_social.go:1225-1227` and `commands_reproduction_v132.go:517-523` pass `ui.family_plan.ttc_active` / `ttc_inactive` into `modern.chron.contraception_set` (`"Updated contraception stance to Trying to Conceive"` / `"Обновлён метод контрацепции: Активное планирование зачатия"`).
       - `internal/sim/commands_conscription_v143.go:128-131` passes `Months: 0` into `modern.chron.conscription_buyout_completed` (`locale/en.yaml:4564`, `ru.yaml:4566`), rendering `"(0m short term)"` / `"(сокращённый срок 0 мес.)"`.
       - `internal/sim/commands_education.go:1362,1369` formats `Duration` via `FormatHumanDuration(p.DurationMo, "en")`, hardcoding English `"3 years"` inside Russian university enrollment chronicles; `commands_education.go:1855-1861` passes raw English `"Job Hunt"` / `"Venture Pitch"` into `modern.chron.campaign_launched`.
       - `internal/sim/engine.go:219,229` -> `internal/tui/model.go:2974-2975`: `AutopilotPausedNote` is rendered with hardcoded `"en"` (`e.RenderTextRef("en", ...)`) and displayed directly in TUI `StatusMsg`.
       - `internal/sim/commands_modern.go:1656-1658`: `cancelSubscriptionHandler.Plan` puts `targetEnt.NameRef` into `AfterRef` alongside `After: "Canceled"`, overwriting `"Canceled"` with the subscription name at render time.
     - **TUI reversals, mistranslations & P2 RU locale untranslated strings:**
       - `internal/tui/global_search.go:189`: reversed `pickLang(m.Lang == "ru", " · [Ctrl+V] Visas", " · [Ctrl+V] Визы")` outputs English in Russian UI and Russian in English UI.
       - `internal/tui/contraception_modal.go:240,242,244`: `"бесплатно при ВМФ"` (erroneous Navy acronym `ВМФ` translating IUD/UTF instead of `"ВМС"`, plus untranslated `"по шкале ACOG"`).
       - `packs/core/locale/ru.yaml:632-633` (`ui.hobbies.bw_unit: "BW"`); `packs/modern-2026/locale/ru.yaml:1151-1152` (`modern.natdeg.usa.vocational.short: "Associate"`), `:1183-1188` (`deu.{bachelors,masters}.short: "Bachelor"` / `"Master"`), `:1295-1296` (`tur.masters.short: "Yüksek Lisans"`), `:1343-1344` (`bologna_eu.vocational.short: "VET"`), `:4417-4418` (`ui.preview.family_stay_home: "[F] Семья: Оставить дома (LDR)"`).
  3. **Overlap and gap relative to planned `v0.18.0` and `v0.18.1` (`docs/design/RU_GRAMMAR_AND_CHRONICLE_SPEC.md:1-95,580-783`, `docs/architecture/ROADMAP.md:50-51`):**
     - `v0.18.0` (`rumorph`, `ROADMAP.md:50`, `RU_GRAMMAR_AND_CHRONICLE_SPEC.md:782`) adds 6-case Russian morphology (`nom`/`gen`/`dat`/`acc`/`ins`/`pre`), gender verb/adjective agreement (`поступил`/`поступила`, `Умер`/`Умерла`), and refactors `ru.yaml` templates to replace parenthetical workarounds with inflected prose.
     - `v0.18.1` (`Book-Style Chaptered Literary Life Chronicle & Memoir Export`, `ROADMAP.md:51`, `RU_GRAMMAR_AND_CHRONICLE_SPEC.md:580-783`) adds a 4-stage synthesizer (`internal/chronicle`, `chronicle_{en,ru}.yaml`) that filters `Tier 0` operational noise and stitches `Tier 2`–`3` beats into chaptered book prose (`[Log | Book · B]`) + Markdown memoir export.
     - **Unaddressed gap:** `v0.18.1` focuses on post-hoc **Book / Memoir Chronicle synthesis**, leaving P0 broken keys, interactive **Event (`storylets`) popups** (`modern.story.*`), and live **`modern.chron.*` feed entries** in English and Russian untouched without an explicit pre-`v0.18` copy pass.
- **Coordinated 3-Stage Fix Scope (`Narrative & Life Story Researcher` alignment):**
  1. **Early post-playtest pass (pre-`v0.15`):** Fix all P0 missing/colliding locale keys (`interfaith_marriage`, 7 `modern.chron.*` keys, 2 `modern.delta.*` keys, UI leaks/EN-in-RU duration strings, `Months == 0` buyout phrasing), add a `packcheck` Go-callsite `NewTextRef` key+param scanner, stop duplicating RPG stat deltas inside storylet text (since `FormatInterruptChoiceEffects` renders numbers) and redundant `core.chron.event_resolved` boilerplate, populate omitted `TextRef` params (`Relation`, `Target`, `Child`, `Employer`, `Role`, `City`, `Country`, `Fee`, `Kind`, `Severity`), fix `Count` CLDR plurals, and rewrite dry EN & nominative-safe RU storylets/chronicles (`80x24` `1–2` sentences, eliminating `(а)`/`(ась)` slash-hacks).
  2. **Retain in `v0.18.0` (`rumorph`):** 6-case Russian declension (`{{.Target:ins}}`, `в Берлине` vs `во Франкфурте`), past-verb gender agreement, and `{{pl:Age:...}}`.
  3. **Retain in `v0.18.1`:** Chaptered literary memoir prose synthesizer (`internal/chronicle`) + TUI `[Log | Book · B]` reader and Markdown export.


---

### PT-012 [Fixed in v0.14.4 — CRITICAL] — Rapid mouse-wheel scrolling in Actions Hub (`/`) stalls and breaks the UI
- **Category:** UI / Performance / Input Handling (`mouse`, `actions_hub`, sibling modals)
- **Severity:** CRITICAL
- **Reported:** Opening Actions Hub (`/`) and scrolling rapidly with the mouse wheel repeatedly breaks/corrupts the UI.
- **Verified Code References:**
  1. **Missing `registerPaneRect` forces full `RenderFrame()` (`QueryActionsHub` x3) on every wheel tick (`internal/tui/mouse.go:56-60`, `internal/tui/actions_hub.go:473-765`):**
     - `RenderActionsHubModal` (`actions_hub.go:473-765`) resets `m.paneRects = m.paneRects[:0]` via `m.clearHits()` (`:474`) and **never calls `m.registerPaneRect(...)`**.
     - Consequently `len(m.paneRects) == 0` is always true while Actions Hub is open. On **every** wheel tick with `mouseX > 0 || mouseY > 0`, `handleWheel` (`mouse.go:58-60`) executes `_ = m.RenderFrame()`, which invokes `RenderActionsHubModal` -> `currentHubActions()` -> `m.Engine.QueryActionsHub(...)`.
     - Immediately afterward, `mouse.go:87` calls `m.FilterHubActions(m.HubQuery)` (which calls `m.Engine.QueryActionsHub(...)` a second time), and Bubble Tea's `View()` calls `RenderFrame()` -> `QueryActionsHub(...)` a **third** time per single wheel event — running ~180+ `Engine.Preview()` evaluations per scroll notch on Bubble Tea's main `Update` goroutine.
  2. **Wrong action slice in `handleWheel` (`internal/tui/mouse.go:86-90` vs `internal/tui/actions_hub.go:141-193`):**
     - `mouse.go:86-90` calls `m.FilterHubActions(m.HubQuery)` instead of `_, rows := m.currentHubActions()`.
     - When `m.HubQuery == ""` (no search active), `FilterHubActions("")` (`actions_hub.go:152-158`) returns **all** ~60+ actions across all 8 categories, whereas `RenderActionsHubModal` (`:477`) via `currentHubActions()` (`:183-193`) displays only `hub.Categories[m.HubCategoryIdx].Actions` (`~5–15` rows).
     - Scrolling down in `handleWheel` drives `m.HubActionCursor` far past the active category's `len(rows)-1`, only to be snapped back to `len(rows)-1` during `RenderActionsHubModal` (`:479`). Moreover, `mouse.go:59`'s premature `RenderFrame()` renders with the *old* cursor before `:88` mutates it.
  3. **Scroll burst latency & split SGR mouse escape corruption into `HubQuery` (`internal/tui/model.go:943-945`, `internal/tui/actions_hub.go:314-348`):**
     - When synchronous `3x QueryActionsHub` work per wheel event stalls the event loop under rapid trackpad/wheel bursts, any fragmented or misparsed terminal SGR mouse sequence runes (e.g., `<65;45;12M`) dispatched as `tea.KeyMsg{Type: tea.KeyRunes}` hit `handleActionsHubKey` (`actions_hub.go:314-348`), which appends all printable runes directly into `m.HubQuery` and sets `m.HubSearchMode = true`, flipping the view to an empty `Search Results` state with garbage query text and thrashing `m.HubScroll`.
- **Sibling / Blast Radius (Audit of ALL modals handled in `internal/tui/mouse.go:82-214`):**
  - **Missing `registerPaneRect` siblings (each triggers full `RenderFrame()` on every wheel event at `mouse.go:58-60`):**
    1. `ShowActionsHub` (`mouse.go:86-90`, `actions_hub.go:473-765`) — **Critical** (`3x QueryActionsHub` + `FilterHubActions("")` list mismatch).
    2. `ShowMortgageModal` (`mouse.go:91-94`, `mortgage_modal.go:101-288`) — re-runs `RenderFrame()` (`EstimateCityHomeQuote` + `QueryItems`) on every wheel tick.
    3. `ShowJobSearchModal` (`mouse.go:95-99`, `modals.go` only registers `"preview_body"` at `:723`) — re-runs `RenderFrame()` + `QueryCharacter` twice per wheel tick.
    4. `ShowSettings` (`mouse.go:82-84`, `settings_modal.go` has no `registerPaneRect`).
    5. `ShowGlobalSearch` (`mouse.go:195-199`, global search modal has no `registerPaneRect`).
    6. `ShowLaunchFork` (`mouse.go:205-213`, `modals.go:32-260` has no `registerPaneRect`).
  - **Healthy siblings (already call `registerPaneRect`):** `ActivePreview` (`modals.go:723`), `CredentialsModal` (`:373`), `PlansModal` (`:405`), `DatingModal` (`:509`), `FinanceModal` (`:480`), `DisputeModal` (`:350`), `ContraceptionModal` (`:324`), `SocialCirclesModal` (`:360`), `IdentityModal` (`:355`), `FamilyPlanModal` (`:411`), `EstateModal` (`:581`), `MobilityModal` (`:563`), `EducationModal` (`:881`), `ShowLifeReview` (`diff.go:546`), `ShowJournalGraph` (`journal_graph.go:235`), `ShowEndScreen` (`endscreen.go:384,389`).
- **Fix Scope:**
  - Fix `mouse.go:86-90` to use `_, rows := m.currentHubActions()` (or cache the hub view per frame/tick instead of calling `QueryActionsHub` on every wheel tick) and register the Actions Hub list pane via `m.registerPaneRect(...)` in `RenderActionsHubModal` (`actions_hub.go:473-765`) — as well as in the 5 sibling modals (`MortgageModal`, `JobSearchModal`, `SettingsModal`, `GlobalSearchModal`, `LaunchFork`).
  - Guard `mouse.go:58` so missing-`paneRects` headless bootstrap does not force full `RenderFrame()` when a modal is active and does not use `paneRects`, and sanitize/ignore stray mouse-fragment `KeyRunes` (or `actions_hub.go:314-348` bursts) while `ShowActionsHub` is open.
  - Add a rapid mouse-wheel regression test in `internal/tui/` verifying 50+ rapid wheel ticks in `ShowActionsHub` keep `HubQuery == ""`, bound `HubActionCursor` inside `len(currentHubActions())`, and do not repeatedly invoke full frame rendering.


---

### PT-013 [Fixed in v0.14.4] — Gender identity cannot be changed in `Identity & Beliefs`, and is unsearchable via `"gender"`/`"гендер"`/`"пол"`
- **Category:** UI / Social / Identity (`queries_actions`, `identity_modal`, `commands_identity_v131`, `modals`)
- **Reported:** Player could not find identity transition by searching `"gender"` / `"гендер"` / `"пол"` in Actions Hub, and running the transition control inside `Identity & Beliefs` succeeded without changing gender.
- **Run-Log Corroboration (`/home/dolf/.local/share/worldline/logs/latest.log`):** `type=transition_step status=ok` executed `3x` (ticks `722`, `736`, `763`) with omitted `TargetGender`.
- **Verified Code References:**
  1. **Unsearchable in Actions Hub (`internal/sim/queries_actions.go:1208-1217`):**
     - `life:identity_beliefs` is registered under `ActionCatPeople` (`Order: 36`), and its `Keywords` (`:1215`: `"identity heritage religion belief faith transition discreet civil union идентичность наследие религия убеждения закон"`) omit `"gender"`, `"sex"`, `"orientation"`, `"гендер"`, `"пол"`, and `"ориентация"`.
  2. **Missing target gender selector in UI (`internal/tui/identity_modal.go:33-39,73-76,192,212`):**
     - Line `:192` displays `ov.BioSexLabel · ov.GenderLabel · ov.OrientationLabel` in the header subtitle, and Row 5 (`:212`) cycles `identityTransitionCycle` (`"social"`, `"clinical_care"`, `"legal_marker"`).
     - `identityActionCommand` (`:73-76`) builds `sim.TransitionStepPayload{Step: identityTransitionCycle[idx].id}` with **omitted/empty `TargetGender` (`""`)**, and the modal has no row or `< Woman / Man / Non-Binary >` selector for picking a target gender identity.
  3. **Backend ignores empty `TargetGender` (`internal/sim/commands_identity_v131.go:440,537,570-573`):**
     - `transitionStepHandler.Plan` validates `p.TargetGender` only if non-empty (`:440`) and copies it into `transitionStepPlan.TargetGender` (`:537`); `Execute` (`:570-573`) sets `pc.GenderIdentity = p.TargetGender` **only when `p.TargetGender != ""`**.
     - Triggering `transition_step` from `IdentityModal` therefore succeeds (`pc.TransitionState` advances), matching the observed live log `tick=722 type=transition_step status=ok`, while leaving `pc.GenderIdentity` unchanged.
  4. **Launch Screen check (`internal/tui/modals.go:140-260`, `internal/tui/model.go:2035-2055`, `internal/sim/bootstrap.go:567-583`):**
     - While `Bootstrap` (`bootstrap.go:569-583`) supports `opts.BiologicalSex`, `opts.GenderIdentity`, and `opts.RomanticOrientation` overrides, `RenderLaunchFork` (`modals.go:140-260`) and `launchCharacterFromFork` (`model.go:2035-2055`) expose only `City` and `FamilyWealthClass` (`[Ctrl+B]`) on custom/sandbox launch, providing no UI selector for initial sex, gender identity, or orientation.
- **Fix Scope:**
  - Add `"gender sex orientation гендер пол ориентация"` keywords to `life:identity_beliefs` (`queries_actions.go:1215`).
  - Add an explicit Target Gender selector (`< Woman / Man / Non-Binary >` / `< Женщина / Мужчина / Небинарный >`, defaulting to a non-current target or preserving explicit selection) inside `IdentityModal` (`internal/tui/identity_modal.go:33-85,212`) and populate `TransitionStepPayload.TargetGender` cleanly (or provide a dedicated identity-expression row alongside `Step`).
  - Consider exposing optional `BiologicalSex` / `GenderIdentity` / `RomanticOrientation` toggles on the Sandbox Launch Screen (`modals.go:140-260`, `model.go:2035-2055`).


---

### PT-014 [Fixed in v0.14.4] — Habit cessation actions (`Quit Smoking/Alcohol/Substance`, `Rehab`) clutter Wellness Hub when inactive, with no voluntary habit initiation
- **Category:** UI / Health (`queries_actions`, `commands_habits`, `health/habits`)
- **Reported:** Wellness Actions Hub displays `"Отказ от веществ (мед. поддержка)"` / `"Quit Smoking/Alcohol/Substance"` even when the character has zero active habits and no voluntary way to initiate substance or tobacco/alcohol habits.
- **Verified Code References:**
  - `internal/sim/queries_actions.go:186-217,797-836`: `ActionCatWellness` unconditionally emits `wellness:quit_smoking` (`:797-805`), `wellness:quit_alcohol` (`:807-815`), `wellness:quit_substance` (`:817-825`), and `wellness:rehab_outpatient` (`:827-836`) for every actor (`MinAge: 0` on quit actions, `MinAge: 14` on rehab).
  - `QueryActionsHub` (`queries_actions.go:208-215`) includes every emitted spec regardless of `ActionStatusBlocked`; for any clean actor, `quitHabitHandler.Plan` (`internal/sim/commands_habits.go:99-102`) returns `[Need Active]` / `[Нет активной привычки]` (`"habit track is not currently active"`), cluttering Wellness with 4 permanently blocked rows.
  - `internal/systems/health/habits.go:49-106`: habit onset occurs strictly passively/probabilistically for actors `Age >= 16` under `stress >= 58 || pc.ChronicBurnout || hc.YouthConduct.BadCompanyLevel >= 1` (plus youth peer-pressure storylets); `internal/sim/commands_habits.go` defines only `CmdQuitHabit` and `CmdRehabProgram` with zero voluntary adult habit-use commands.
- **Fix Scope:**
  - Omit `wellness:quit_smoking`, `wellness:quit_alcohol`, `wellness:quit_substance`, and `wellness:rehab_outpatient` in `queries_actions.go:797-836` whenever the actor has no matching `HabitStageCasual` / `HabitStageDependent` (or `in_remission` craving/rehab eligibility) active on `HealthComponent.Habits`, matching how `wellness:sabbatical_end` or contextual actions should only surface when relevant.


---

### PT-015 [Fixed in v0.14.4] — Untranslated internal tokens (`legal_complete`, `clinical_care`, raw `PlanDelta` values) & missing commit-blocking i18n leak gate
- **Category:** Localization / CI Quality Gate (`commands_*`, `error_l10n`, `queries*`, `internal/tui`, `packs`)
- **Reported:** Transition menu/preview displays raw untranslated tokens `legal_complete`, `clinical_care` (repeated) in Russian locale; user requested a dedicated codebase-wide localization audit and a commit-blocking automated test gate (`go test` / CI) preventing any untranslated or raw internal key/token from shipping.
- **Verified Code References (`Localization & Untranslated Leak Auditor` `db8403f6`, verified):**
  1. **Raw `PlanDelta` literals, hardcoded `"en"` renders & missing `*Ref` fields (`12` command/sim files):**
     - `internal/sim/commands_identity_v131.go:349-360` (`toggleDiscreetModeHandler.Plan`: raw `"Discreet"`/`"Open"`), `:514-519` (`transitionStepHandler.Plan`: raw snake_case `curState`/`nextState`/`p.Step` such as `none`, `social`, `clinical_care`, `legal_marker`, `legal_complete`), `:828-832` (`changeBeliefHandler.Plan`: raw `string(curRel)+" / "+string(curObs)` and `p.Mode`).
     - `internal/sim/commands_reproduction_v132.go:197-201,239-243` (`"TTC"`, `"Paused"`, `"Pause TTC"`, `NormalizeContraceptionStance`, `"Trying to Conceive"`), `:291-295` (`curTier`/`targetTier`), `:327` (`"unpreserved"`/`"preserved"`/`"Cryopreserved"`), `:389` (`"idle"`/`"IVF (3m)"`/`"IVF Cycle"`), `:426` (`"Surrogacy (%dm)"`), `:467` (`"Adoption (%s · %dm)"`), `:667-671` (`"%dm left"`, `"Active Work"`, `"Return to Work"`).
     - `internal/sim/commands_expanded_v122.go:697-702` (`Before: NormalizeContraceptionStance`, `After: p.Stance`, `Delta: p.Stance`).
     - `internal/sim/commands_social.go:167` (`RenderTextRef("en", ...)` instead of `DeltaRef`), `:428-432` (`"Engaged"`, `"Married"`, `"+Spouse"`), `:813,821` (`"(%dm)"`, `"/mo"`), `:1184-1188` (`NormalizeContraceptionStance`, `"TTC"`, `"Trying to Conceive"`), `:1380-1389` (`RenderTextRef("en", ...)`, `"Switch perspective"`), `:1503-1515` (`RenderTextRef("en", ...)`, `estate tax`, `probate`, `(tax/debt exempt)`).
     - `internal/sim/commands_modern.go:1241-1253` (`"Passed licensing exam"`, `"Retake in 3 months"`, `"+6 Stress, +2 Education..."`), `:1274` (`"/mo"`), `:1516-1520` (`"Active"`, `"Canceled"`), `:2234-2241` (`RenderTextRef("en", ...)` for city names), `:2599` (`"Free"`), `:3407` (`"/month"`).
     - `internal/sim/commands_career_v08.go:1420-1447` (`afterText := "None"`, `"Stop"`/`"Start"`/`"Switch"`, missing `"None"` `AfterRef`, alongside `:1449` undefined `modern.delta.bandwidth`).
     - `internal/sim/commands_estate_v133.go:417-420` (`soc.TermLifeTier`, `"Off ($0 surrender)"`, `"$0 fee"`), `:459-462` (`"until 65"`, `"/mo"`).
     - `internal/sim/commands_networking_v130.go:151-153` (`"%d BW"`, `"%+d BW"`), `commands_politics.go:130-134` (`RenderTextRef("en", ...)` and `"Policy Shift"`), `lifereview.go:57-59` (`"Active"`, `"Retired"`, `"Life Review Unlocked"`), `simlod.go:1170-1179` (`"Active SFC"`/`"Already Active"` and `targetCity.NameEN`), `autopilot.go:97-100` (`After` embeds `fmt.Sprintf` with `RenderTextRef("en", ...)` while `AfterRef` covers only `&stateRef`; `Delta` holds raw `string(nextPreset)` alongside `DeltaRef: &presetRef`).
  2. **`ActionBlockedError.Detail` precedence override & unhandled English/token strings:**
     - `internal/sim/error_l10n.go:140-142`: when `b.Detail != ""`, `FormatCommandError` bypasses structured fields (`PrereqTextRU`/`PrereqTextEN`, `RequiredMinor`, `MinAge`) and falls into `FormatCommandErrorText(lang, b.Detail)`, emitting `"Действие сейчас недоступно: " + msg` at `:755-759` for unhandled codes.
     - Unhandled `CanWorkLocally` (`internal/domain/modern/mobility_v140.go:426,437,440,452,456` -> `commands_modern.go:1958`) and missing `whv_*` codes (`internal/domain/modern/mobility_v141.go:289,292,295`: `whv_same_country`, `whv_free_move_held`, `whv_age_under_18` absent from `error_l10n.go:699-708`).
     - Unhandled raw `Detail` strings across `commands_education.go:324,399,409,516,797,816,838,871` (incl. hardcoded EN `parentSupport.ReasonEN`), `commands_career_v08.go:1388,1397,1406`, `commands_identity_v131.go:70,105,344,433,490,748,791,797,806,816` (`"transition_lgr_requires_clinical"`, etc.), `commands_reproduction_v132.go:159,207,210`, `lifereview.go:50`, and `queries_actions.go:1497` (`"no residential market quote available"`).
  3. **Query DTO & TUI presentation leaks (`PT-001` / `PT-004` siblings):**
     - `internal/sim/queries.go:2085-2108` (`InspectActorStat` formats only 4 core stat IDs, leaking raw `string(m.Stat)` IDs on all others), `:3231` (raw `DebtRow.Kind`), `:3776` (raw `hobGateReason`), `:3884,3906` (raw `missingLicTag` and `workISO3`).
     - `internal/sim/queries_actions.go:1239,1504` (`"%dm · %d%%"`, `"%s · %s · %.1f%% APR"`); `internal/sim/queries_migration.go:367-378` (English `BlockReason`).
     - `internal/tui/views.go:533` (raw `ch.ActiveInterviewStage`); `internal/tui/drawer.go:271,293` (raw `Slot` strings); `internal/tui/family_plan_modal.go:309` (`"Крио=true"` via `%v` formatting `bool`); `internal/tui/mobility_modal.go:313,464` (`" (%dm)"` and `"FSI"`).
     - `internal/tui/modals.go:859-1039`: `humanCommandTitle` falls through `default: return cmdType` at `:1037-1038`, missing registered commands including `CmdTogglePropertyRental`, `CmdSetChildCare`, `CmdSetTaxRetainer`, `CmdToggleSideHustle`, `CmdPinOpportunity`, `CmdToggleAutopilot`.
     - `internal/tui/diff.go:162,164,374` (`"LCA: ..."` and unlocalized `"[" + view.Status + "]"`); `internal/tui/endscreen.go:66` (displays raw `err.Error()`); `internal/tui/help.go:49` (`"  Log: " + m.LogPath`).
- **Fix Scope (`Localization & Untranslated Leak Auditor` 3-Gate CI Blueprint):**
  1. Localize all player-facing `PlanDelta` values (prefer `BeforeRef`/`AfterRef`/`DeltaRef` + localized helpers), eliminate hardcoded `"en"` renders, fix `error_l10n.go:140-142` precedence so `PrereqTextRU`/`RequiredMinor` aren't masked by fallback `Detail` strings, cover all `Detail`/`CanWorkLocally`/`whv_*`/DTO/TUI strings in `en`/`ru`, and complete `humanCommandTitle` parity.
  2. **Commit-blocking CI regression suite (3 automated gates in `go test ./...` / `make check`):**
     - **Gate 1 (`packs/l10n_ast_test.go` + `packs/packcheck.go`):** AST-scan every `kernel.NewTextRef(...)` callsite in Go against `en`/`ru` locale keys and `{{.*}}` parameter names; enforce Russian untranslated ASCII token/ratio rules in `packs/packcheck.go` over `packs/*/locale/ru.yaml`.
     - **Gate 2 (`internal/sim/l10n_audit_test.go`):** Plan/preview every registered `Cmd*` via `Engine.Preview("en"/"ru", ...)`, inspect all `Query*` DTOs and `InspectActorStat`, asserting zero raw `snake_case` tokens, `[missing:`, unreplaced `{{.`, or English leaks in Russian outputs.
     - **Gate 3 (`internal/tui/l10n_audit_test.go`):** Render stripped ANSI frames across all TUI screens and modals in both `en` and `ru` checking for leaks, plus enforce `humanCommandTitle` parity over all registered commands (by exposing `Engine.RegisteredCommands()` over `Engine.handlers`).


---

### PT-016 [Fixed in v0.14.4 — CRITICAL] — ZLB deflation positive-feedback loop (`cpi=0.38 -> 0.05`) & shared-currency double FX update (`fx=0.99 -> 7.96`)
- **Category:** Macro Simulation / Economy (`macro`, `policy`, `simlod`, `fullearth`, `household`, `soak_test`)
- **Severity:** CRITICAL
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - `eur` FX appreciated/depreciated asymmetrically across long runs: `fx=0.99` in Klaipeda (`tick=12`) -> `fx=1.78, cpi=0.38` on relocation to Berlin (`tick=351`) -> `fx=5.13..5.21, cpi=0.11` (`ticks 719..731`) -> `fx=7.96` (`tick=909`) -> `fx=7.92, cpi=0.05, living=€55` (`tick=950`, collapsing real monthly living expenses to `€55`).
- **Verified Code References:**
  1. **ZLB deflation positive-feedback sign & Taylor-rule lag (`internal/systems/macro/system.go:75-105`, `internal/systems/policy/system.go:42-51`, `packs/modern-2026/geography.yaml:32-44`):**
     - `macro.System.Tick` computes `realRate := rate - cpi`, `realNeutral := cc.NeutralRate - cc.TargetInflation`, `nextGDP = gdp + 0.12*(PotentialGDP+cycle-gdp) - 0.18*(realRate-realNeutral) - sanctionDrag + gdpShock` (`:76-80`), and `nextCPI = cpi + 0.08*(TargetInflation-cpi) + 0.25*demandGap - 0.12*(realRate-realNeutral) + 0.35*sanctionDrag + zlbFloorPush + cpiShock` (`:90`).
     - When `policy.System` hits the Zero Lower Bound (`rate == 0.0`, `policy/system.go:45-47`), `realRate = -cpi`. In steady state, persistent output drag gives `demandGap = (-0.18 / 0.12) * (realRate - realNeutral) = -1.5 * (-cpi - realNeutral)`. Substituting into `nextCPI` yields net inflation feedback `(+0.375 + 0.12 - 0.08) * cpi = +0.415 * pi`, turning deflation self-reinforcing.
     - `policy.System` (`policy/system.go:43-44`) adjusts rates slowly (`0.85 * prevRate + 0.15 * target`), delaying `rate <= 0.005` (`DEU` starts at `potential_gdp: 0.014`, `target_inflation: 0.02`, `neutral_rate: 0.025`, `init_policy_rate: 0.030`, `geography.yaml:36-42`) so `zlbFloorPush = 0.0035` (`macro/system.go:86-89`, gated on `cpi < 0.005 && rate <= 0.005`) fails to engage while inflation slips negative; once pinned at the `cpi = -0.04` floor (`:91`), `+0.0035` cannot overcome the negative `demandGap` + `-0.12*(realRate-realNeutral)` drag.
     - Because `cc.CPIIndex *= (1.0 + nextCPI/12.0)` (`macro/system.go:101`) has no lower floor, compounding `-4%/yr` collapses Berlin's `CPIIndex` to `0.05`, and `household.EstimateMonthlyLivingCost` (`internal/systems/household/system.go:1076-1109`) scales `livingLocal` linearly by `CPIIndex / redenom` down to `50` cents (`€55/mo`).
  2. **Multi-country shared-currency FX double-update (`internal/systems/macro/system.go:50,115-140`, `internal/storage/fullearth.go:429-516`, `internal/sim/simlod.go:140-198,644-705`):**
     - `macro.System.Tick` executes `ws.Ledger.FXRates[cc.Currency] = nextFX` (`:140`) inside the `for _, cid := range countryIDs` loop (`:50`) with zero currency-level deduplication.
     - `packs/modern-2026/geography.yaml:35` (`DEU`) and `internal/storage/fullearth.go:429-516` share `"EUR"` across `24` Eurozone countries (including `LTU` at `:492`), promoted into `KindCountry` entities via `simlod.go:656-705` (`Promoted: entID != 0` at `:195`). Living in Klaipeda (`LTU`) and relocating to Berlin (`DEU`) leaves both `DEU` and `LTU` active, causing `FXRates["eur"]` to compound `2x` per tick (or `Nx` per tick as more Eurozone countries promote), amplified at ZLB by `uipCarry = -0.35*(0 - usRate)/12 > 0` (`macro/system.go:121`) and cross-FX equity outflows (`PT-018`).
  3. **Test blind spot (`internal/sim/soak_test.go:42-62`):**
     - `soak_test.go` checks only `cpi >= -0.041` and `fx <= RedenominationFXTrigger*1.5` across core countries, never asserting `CPIIndex` lower bounds or unique per-tick FX updates per shared currency.
- **Fix Scope:**
  - Fix ZLB deflation math in `internal/systems/macro/system.go:79-105` & `internal/systems/policy/system.go:42-51` (dampen real-rate feedback at ZLB / accelerate easing near `cpi < 0.005`, strengthen ZLB fiscal/QE anchor above negative demand-gap drag, and floor `CPIIndex` against runaway sub-1.0 collapse unless intentional).
  - Deduplicate `FXRates[cc.Currency]` updates to execute once per unique currency per tick (anchored on primary/GDP-weighted currency-bloc metrics rather than mutating `FXRates["eur"]` once per Eurozone `KindCountry` entity).
  - Add `soak_test.go` assertions for bounded `CPIIndex` stability and shared-currency (`DEU` + `LTU`) single-FX-update invariance.


---

### PT-017 [Fixed in v0.14.4] — Silent `resist_craving` relapse failure, back-to-back craving prompts (`ticks 887..888`) & Age-79 `substance_overdose` misattribution
- **Category:** Health / UX (`commands_habits`, `health/habits`, `domain/modern/habits`, `domain/modern/health`)
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - After `quit_habit` (`tick=632`), `habit_craving_substance` triggered `10x` across ticks `647..896`, including back-to-back on consecutive ticks `887` and `888` (`:1217-1221`). At `tick=896` (`:1232-1233`), `resist_craving` silently failed and relapsed into dependent wear (`-2.4/mo` HP down to `38`, `-2/mo` Rep from `100` to `9`), terminating at `[DEATH] tick=950 age=79 cause=substance_overdose detail="Acute substance toxicity"` (`:1303`) while `hp=38, intr=0`.
- **Verified Code References:**
  - `internal/sim/commands_habits.go:543-588` (`resolveHabitCraving`): when `resist_craving` fails `roll < resistRes.FinalOdds` (`:571`), line `:587` executes `revert(8.0)` (setting `HabitStageDependent`, resetting `MonthsSober = 0`, logging `modern.chron.habit_relapsed`), without displaying any failure modal, toast, or `StatusMsg` warning to alert the player that resistance failed.
  - `internal/systems/health/habits.go:153-190,245-257` & `internal/domain/modern/habits.go:44,243-272,301-311`:
    - `tickHabitsAndYouth` (`habits.go:245-256`) rolls `trigProb` (`clamp(rel.FinalOdds/0.55, 0.04, 0.95)`, `domain/modern/habits.go:245`) every tick in remission with **no craving cooldown** (`HabitTrackState` at `:44` only stores `LastRelapseTick`, not a last-craving tick), permitting consecutive-tick craving popups (`ticks 887`, `888`).
    - On relapse to `HabitStageDependent`, `HabitToleranceStressAndWear` (`domain/modern/habits.go:305-306`) subtracts `-2.40` HP/mo (down to `hpFloor = 38.0` at `habits.go:158`) and `-2.00` Rep/mo, alongside overdose hazard (`habits.go:175-190`).
  - `internal/domain/modern/health.go:332-366` (`PickDeathCauseKey`): checks `HasActiveHabitStage(hc, HabitSubstance, HabitStageDependent)` at `:352-354` **before** `float64(ageYears) >= effLifeExp-6.0` (`DeathCauseOldAge` at `:362-364`). Consequently, a natural age-79 Gompertz death (`health/system.go:560-564`) with `hp=38` and no acute overdose event is attributed to `substance_overdose` (`"Acute substance toxicity"`).
- **Fix Scope:**
  - Persist a craving cooldown tick (e.g., `6–12m` minimum gap) in `HabitTrackState` / `tickHabitsAndYouth` (`habits.go:245-256`) to stop consecutive-tick craving spam.
  - Surface an explicit `StatusMsg` / notification on `resist_craving` relapse in `commands_habits.go:587`.
  - Gate `DeathCauseSubstanceOverdose` in `PickDeathCauseKey` (`domain/modern/health.go:352-364`) behind actual acute overdose mortality (`diedByOverdose` / crisis failure) rather than overriding late-life Gompertz aging (`DeathCauseOldAge`).


---

### PT-018 [Fixed in v0.14.4] — `AutoInvestMode` (`buy_asset`) spams every tick (`489/836` cmds), ignores `"15%"` sizing (`Qty: 1`), uses unscaled `300_000` floor & cross-FX leaks
- **Category:** UI / Markets (`model`, `items_view`, `commands_modern`)
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - `489` out of `836` logged `[CMD]` entries (`58.5%`) were `type=buy_asset status=ok`, firing continuously every tick with cash above reserve (e.g., consecutive ticks `898..949`).
- **Verified Code References:**
  - `internal/tui/model.go:2934-2936` (`advanceTicks`): executes `m.runMonthlyAutoInvest()` on every tick batch when `len(ws.PendingInterrupts) == 0`.
  - `internal/tui/items_view.go:789-800` (`autoInvestLabel`): labels modes `1`, `2`, `3` as `"Safe Bonds (15%)"`, `"Index Fund (15%)"`, and `"Tech Growth (15%)"`.
  - `internal/tui/items_view.go:802-840,850-871` (`easyInvestCommand`, `runMonthlyAutoInvest`):
    - **Ignores `"15%"` sizing:** mode `0` (`Safe Bonds`) hardcodes `Principal: 100_000` (`:808,813`), and modes `1` (`Index Fund`) and `2` (`Tech Growth`) hardcode `Qty: 1` (`:819,824,830,835` — buying 1 whole unit share regardless of share price or `15%` cash/surplus).
    - **Unscaled local minor reserve floor:** `runMonthlyAutoInvest` (`:859-862`) enforces `if reserve < 300_000 { reserve = 300_000 }` and `hud.CashLocal <= reserve+100_000` without currency/FX/CPI scaling, making thresholds arbitrary across non-USD currencies.
    - **Unintended cross-FX outflows:** mode `2` (`Tech Growth`) selects `eq.SectorID == "tech"` (`:828-832`, and fallback `:823,834`) without checking `eq.Currency == hud.CashCurrency`; `buyAssetHandler` (`internal/sim/commands_modern.go:701,751`) executes `PayWithAutoFX` (`ResCcy: cc.Currency -> Currency: mc.Currency`) on every tick, burning spread/slippage and emitting cross-currency `FXFlows` outflows.
- **Fix Scope:**
  - Compute `AutoInvestMode` order sizes via `15%` of monthly surplus or excess cash (`Millis` fractional shares / currency-scaled bond principal) against a currency-scaled emergency reserve.
  - Prefer currency-matched instruments or expose explicit FX notice on cross-currency auto-investing, and optionally execute at a clean cadence / batch without flooding the command log.


---

### PT-019 [Fixed in v0.14.4] — `hp=0` zombie survival across `15` logged ticks (`ticks 605..647`)
- **Category:** Health / Simulation Order (`bootstrap`, `household/system`, `health/system`, `runlog`)
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - Actor survived at `hp=0` across `15` logged ticks from `tick=605` to `tick=647` (`ticks 605, 607, 608, 612, 613, 617, 619, 622, 623, 624, 625, 627, 629, 633, 647`, fluctuating alongside `hp=1` at `tick=635` before recovering to `hp=9` at `tick=662`).
- **Verified Code References:**
  - `internal/sim/bootstrap.go:434-435`: registers `householdSys` (`:434`) before `healthSys` (`:435`).
  - `internal/systems/household/system.go:215-220`: adds `+agg.HealthRegenMonthly` (e.g. `+0.10`..`+0.45` from owned items/health plan) to `ent.BaseStats[statHealth]` prior to `health.System.Tick`.
  - `internal/systems/health/system.go:195,228,250,544-566`: `stepMorbidityAndMortality` (`:561`) only enforces fatal zero-HP death on exact `hp <= 0.0`, while `householdSys` item regen (`0.0 -> 0.10..0.45`), `tickHabitsAndYouth` (`:195`), `tickActiveConditions` (`:228`), and interrupt choices (`public_rehab`, `adaptive`) leave HP in fractional `0.0 < hp < 0.5` or transiently at `0` between regen and mortality checks.
  - `internal/sim/runlog.go:186`: logs `hp=%.0f`, formatting any `0.0 < hp < 0.5` as `hp=0`.
- **Fix Scope:**
  - Apply item `HealthRegenMonthly` inside `health.System` (after acute/habit/wear adjustments or alongside mortality checks) or enforce fatality consistently when `hp < 0.5` / post-damage `hp <= 0` so near-zero actors either die reliably or show exact stabilizing HP (`hp=%.1f` in `runlog.go`).


---

### PT-020 [Fixed in v0.14.4] — `DecisionQueue` vs organic interview race (`tick=351` `apply_job` error) & `JobSearchModal` filter churn (`21x` `toggle_job_search`)
- **Category:** UI / Career (`job_search_modal`, `model`, `commands`, `commands_modern`)
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - At `tick=350` (`lines 245-265`), `type=toggle_job_search status=ok` logged `21` consecutive commands while adjusting job filters; on `tick=351` (`lines 266-269`), an organic `job_interview_screen` interrupt fired and resolved (`:268`), immediately followed by `type=apply_job status=err err="sim: invalid command payload: interview already in progress"` (`:269`).
- **Verified Code References:**
  - `internal/tui/job_search_modal.go:71-155` & `internal/tui/model.go:2240-2253`: pressing `[H]`, `[T]`, or `[K]` in `JobSearchModal` executes `m.Engine.Apply(CmdToggleJobSearch)` immediately (`job_search_modal.go:92,127,149`) on every filter keypress.
  - `internal/sim/commands.go:99` & `internal/tui/job_search_modal.go:156-172` / `internal/tui/model.go:2222-2223`: `CmdApplyJob` uses `default: base = 1` (`1`-month `DecisionQueue` execution delay via `queuePreview`).
  - `internal/tui/model.go:2865-2884,2912-2933` (`advanceTicks`, `flushReadyDecision`): when `Engine.Advance` pauses on an organic `job_interview_screen` interrupt (`:2913-2925`), `flushReadyDecision` is blocked until `len(ws.PendingInterrupts) == 0` (`:2867`). As soon as the user resolves `job_interview_screen` (`resolve_interrupt`), the next `Step`/`Advance` flushes the stale queued `CmdApplyJob` into `applyJobHandler.Plan` (`internal/sim/commands_modern.go:1848-1850`), failing because `pc.ActiveInterview != nil` (`"interview already in progress"`).
- **Fix Scope:**
  - Stage `JobSearchModal` `[H]`/`[T]`/`[K]` filter toggles in modal state (applying `CmdToggleJobSearch` once on submit/close rather than on every keypress).
  - Detect or discard queued `CmdApplyJob` in `DecisionQueue` gracefully when an organic `ActiveInterview` begins during the queue window (or surface an informative `"Organic interview already active"` cancellation instead of an unhandled `"invalid command payload"` error).


---

### PT-021 [Fixed in v0.14.4] — `windfall_consulting` fires unemployed through age `78` (`sal=€0`) & `CmdRetire` forces End Screen
- **Category:** Narrative / UI / Economy (`storylets.yaml`, `events`, `queries`, `model`, `lifereview`)
- **Reported / Run-Log Observation (`/home/dolf/.local/share/worldline/logs/latest.log`):**
  - `windfall_consulting` fired `16x` across the run, including `10x` while `sal=€0` from age `55` up to age `78` (`ticks 666, 695, 719, 772, 810, 851, 871, 897, 925, 943`), because owning an active business satisfied `require_employed` (`sal=€0` in HUD) while the actor remained unretired to avoid triggering End Screen.
- **Verified Code References:**
  - `packs/modern-2026/storylets.yaml:326-341` (`windfall_consulting`): declares `require_employed: true` (`:340`) with `max_age: 0` (`:333`, unbounded).
  - `internal/systems/events/system.go:286,434-445,496-498`: `isActorEmployedOrBusinessOwner` (`:434-445`) merges `hasCareer || isBizOwner` into `evalCtx.isEmployed` (`:286`), allowing non-retired business owners with no job/wage to trigger career consulting windfalls indefinitely into their late 70s.
  - `internal/sim/queries.go:1769-1771` (`QueryHUD`): populates `v.MonthlyIncomeLocal` **only** when `car.EmployerID != 0`, omitting business dividends, property rent inflows, and investment distributions (`sal=€0` in HUD and `runlog.go:190` whenever income is non-wage).
  - `internal/sim/lifereview.go:99-115` (`retireHandler.Execute`) & `internal/tui/model.go:1779-1784`: executing `CmdRetire` (`Age >= 55`) clears `CareerComponent` and sets `pc.Retired = true`, after which `model.go:1779-1784` immediately sets `m.ShowEndScreen = true`, jumping straight to the End-of-Life/Heir screen instead of letting the player continue playing during retirement.
- **Fix Scope:**
  - Distinguish career employment (`hasCareer`) from business ownership (`isBizOwner`) in `matchesStorylet` (`events/system.go`) and add an upper career age bound (`max_age` or retired/active-work gate) on `windfall_consulting`.
  - Include business dividends / net rental income (or separate passive income line) in `QueryHUD` (`queries.go:1769-1771`) so HUD reflects real monthly income.
  - Decouple `CmdRetire` (`model.go:1779-1784`) from auto-opening `ShowEndScreen` so retiring transitions cleanly into playable retirement years with manual on-demand Life Review export (`[E]` / Actions Hub).
