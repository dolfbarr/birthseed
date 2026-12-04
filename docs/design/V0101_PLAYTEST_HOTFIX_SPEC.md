# `v0.10.1` Playtest Hotfix Specification: RunLogger, Currency & Severance Parity, Job Search Filtering & University Teaching Roles

- **Status:** Signed Off — queued immediately after `v0.10.1` Part 1 merges, before `v0.10.2` Balance Pass #1
- **Execution Branch:** `fix/v0101-playtest-severance-runlog-jobsearch` (isolated worktree launched on `main` right after `feat/v0101-events-childhood-statuses-license` merges, avoiding conflicts on overlapping files `queries.go`, `desk.go`, `commands_modern.go`, `careers.yaml`, and `locale/*.yaml`)
- **Baseline:** `v0.10.0` / `v0.10.1` Part 1
- **Source Audits:** `40eccf28` (Severance, Pay & RunLog Auditor), `f15bb631` (Job Search & Teaching License Auditor)

---

## 1. Purpose & Versioning Placement

Live `v0.10.0` playtesting uncovered systemic defects across four areas:
1. Interactive `latest.log` disk logging is silently disabled in default launches and lost on seed reroll (`[R]`).
2. `display_currency` conversion and 186-country currency symbols are bypassed in layoff/promotion/interview storylets, chronicle money params, launch sandbox city wages, and cross-currency `[1] Life` budget calculations, while bankruptcy severance percentages (`35%` / `45%` / `60%`) and lump-sum tax withholding create misleading payouts.
3. `[T]` (`TargetTrack`) job-search filtering silently falls back across all 12 tracks or freezes on `!Active`, while Actions Hub `[H]` wipes target filters.
4. Obtaining `teaching_license` does not refresh `JobBoardDefIDs`, R4–R5 education leadership/academic roles (`school_principal`, `university_dean`) are hard-locked by `EffectiveMaxRungForRole`, and the `education` career track lacks university lecturer and professor rungs between R3 `senior_educator` and R5 `university_dean`.

Because `v0.10.2` in [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) is already allocated to `Balance Pass #1` (Stressors/Relief, Birth Family Wealth, Free/Tiered Universities, etc.), shipping this batch as the **`v0.10.1` Playtest Hotfix Companion** delivers all playtest fixes immediately after `v0.10.1` Part 1 merges without renumbering `v0.10.2–v0.10.5` across downstream specifications.

---

## 2. Technical Fix Pillars

### Pillar A — RunLogger Activation, Reroll Preservation & Telemetry (`P0` / `P2`)

| Priority | Target (`file:line`) | Root Cause | Required Change |
| :--- | :--- | :--- | :--- |
| **P0** | `cmd/worldline/main.go:147-153,265` | `main()` passes non-nil `runBubbleTea` to `run()`, causing `if launcher == nil { targetPath = sim.DefaultRunLogPath() }` (`L149`) to skip opening `~/.local/share/worldline/logs/latest.log` when `log_file_mode: default`. | Pass `nil` from `main()` (`os.Exit(run(os.Args[1:], os.Stdout, nil))`) so line `149` resolves `sim.DefaultRunLogPath()` on real TUI runs while line `188` (`if launcher == nil { launcher = runBubbleTea }`) still starts Bubble Tea and unit tests passing stub launchers do not touch `$HOME`. Add test coverage exercising `DefaultRunLogPath()` creation with `t.Setenv("XDG_DATA_HOME", t.TempDir())`. |
| **P0** | `internal/tui/model.go:1380-1387` | `rerollLaunchSeed()` creates a fresh `Engine` via `NewModernEngine` and copies `DisplayCurrency` / `MeasurementUnits`, but drops `m.RunLog` (detaching loggers whenever `[R]` is pressed on the Launch Screen). | Re-attach `m.RunLog` inside `rerollLaunchSeed()` (`if m.RunLog != nil { nextEng.SetRunLogger(m.RunLog); m.RunLog.Logf("REROLL", "new_seed=%d", m.Seed) }`). |
| **P2** | `internal/sim/runlog.go:104-170`<br>`internal/sim/commands.go:175-207` | `LogTickSnapshot` logs only `intr=%d` without pending `StoryletID`s or active layoff/severance state; `LogCommand` logs only `type=resolve_interrupt status=ok` without `StoryletID`, `ChoiceID`, or payout amounts. | Append pending `StoryletID` list and active layoff/severance summary (`layoff=...` / `sev=...`) to `LogTickSnapshot`, and emit structured `[INTR]` resolution log lines recording `StoryletID`, `ChoiceID`, and severance/lump-sum payout + currency. |

---

### Pillar B — Display Currency Parity, 186-Country SimLOD Currency Symbols & Post-Redenomination Interrupts (`P1`)

| Priority | Target (`file:line`) | Root Cause | Required Change |
| :--- | :--- | :--- | :--- |
| **P1** | `internal/sim/render.go:47-54` | `renderTextRefDepth` handles `case kernel.ParamMoney:` via `e.Bundle.ResourceDef` + `kernel.FormatMoney`, bypassing `DisplayCurrency` conversion and falling back to `"$"` for SimLOD currencies outside the 6 core YAML resources. | Render `case kernel.ParamMoney:` with `e.FormatDisplayMoney(pv.Money.Amount, pv.Money.Resource)` so interrupts and Chronicles respect active/switched `display_currency` and 186-country symbols. |
| **P1** | `internal/sim/queries.go:2437-2447` | `e.currencySymbol(r)` checks only `Bundle.ResourceDef` (6 YAML currencies) and promoted `Ledger.Defs`, returning `"$"` for ~180 unpromoted SimLOD currencies in `ConvertForDisplay(..., "local")` (hitting the Launch Sandbox city picker at `internal/tui/modals.go:191`). | Extend `e.currencySymbol(r)` to check `Bundle.ResourceDef`, `Ledger.Defs`, `displayCurrencyMeta`, and live `SimLODComponent.Countries` (`c.CurrencySymbol` matching `strings.EqualFold(c.CurrencyCode, string(r))`). |
| **P1** | `internal/systems/career/job_search.go:56,156,163,597,631,732-747` | `formatMinorAmount` bypasses `display_currency`, bakes raw strings into `PendingInterrupt` params (`layoff_notice`, `promo_fork`, `interview_screen`, `interview_panel`), and defaults all non-core SimLOD currencies to `"$"`. | Replace all 5 `StrParam(formatMinorAmount(...))` sites (`L56, 156, 163, 597, 631`) with `kernel.MoneyValParam(amt, ccy)` and remove `formatMinorAmount`. |
| **P1** | `internal/systems/household/system.go:238`<br>`internal/sim/commands_modern.go:1733`<br>`internal/sim/commands_research.go:586`<br>`internal/sim/commands_career_v08.go:495,501` | `student_loan_started` drops currency symbol and minor precision (`fmt.Sprintf("%d", monthlyPmt/100)`); `scholarship_stipend`, `patent_granted`, and `interview_offer` freeze initial formatted strings via `StrParam`. | Switch all four Chronicle/Interrupt money parameters to `kernel.MoneyValParam(amount, currency)`. |
| **P1** | `internal/sim/simlod.go:1036,1048` | `promoteAndRelocateHandler.Plan` previews move cost using `currencySymbol` + `FormatCompactMoney` in residence currency while `Execute` (`L1112-1117`) relocates using `tCC.Currency`. | Align `promoteAndRelocateHandler.Plan` with target city `FormatDisplayMoney` matching `relocateHandler.Plan`. |
| **P1** | `internal/sim/queries_education.go:242,247`<br>`internal/sim/commands_education.go:389`<br>`internal/tui/education_modal.go:402` | Hardcoded `"($0)"` literals ignore `DisplayCurrency` and native currency symbol. | Replace hardcoded `"($0)"` labels with `FormatDisplayMoney(0, ccy)`. |
| **P1** | `internal/sim/commands.go:158-171` | `extractPreviewCostText` recognizes only `"$€£₽¥"`, `"CHF "`, `"CN¥"`, `"S$"`, `"₺"`, `"₦"`, returning empty `CostText` (`""`) in `"local"` mode for `R$`, `₹`, `₩`, `zł`, `฿`, and other SimLOD currencies. | Broaden `extractPreviewCostText` (or propagate structured cost metadata on `ActionPlan`) to handle all global SimLOD currency symbols. |
| **P1** | `internal/systems/career/system.go:145-175` | `onRedenominate` rescales `pc.ActiveInterview.EstSalary`, `pc.PendingLayoff.{SeveranceMonthly,MonthlySalary}`, and `pc.PendingPromotionFork.{ICSalary,MgmtSalary}` by `p.Factor`, leaving queued `ws.PendingInterrupts` unscaled. | Iterate `ws.PendingInterrupts` in `onRedenominate` for career storylets where `intr.Resource == p.Currency`, dividing `intr.Amount` and any `ParamMoney` params (`Title`, `Body`, `Choices[j].Label`) by `p.Factor` (`>= 1`). |

---

### Pillar C — Cross-Currency Budget, Severance Tax Parity & Bankruptcy Clarity (`P0` / `P1` / `P2` / `P3`)

| Priority | Target (`file:line`) | Root Cause | Required Change |
| :--- | :--- | :--- | :--- |
| **P0** *(In `v0.10.1` Part 1)* | `internal/sim/commands_modern.go:1634,1639-1651,1725-1734,1755-1759,1791-1792,1861-1877,1914-1919,1947-1948` | `acceptOpportunityHandler.Plan` captures residence `(city, cc)` `MedianWage` and `HHPoolID` rather than `opp.TargetID`, corrupting foreign `expat_posting` and post-relocation pinned offers. | **Dispatched to `v0.10.1 Release Engineer` (`9a3601ff`)**: resolve `(tCity, tCC)` from `opp.TargetID` (residence fallback only if `0`), pass target `CountryID` into `hireActorIntoCareer`, and set `expat_posting` `opp.Resource = tCC.Currency`. Verify present after `v0.10.1` Part 1 merges. |
| **P0** | `internal/sim/queries.go:906-910,2038-2042`<br>`internal/tui/desk.go:168-189,570-574` | `QueryHUD` and `QueryCharacter` copy raw `car.MonthlySalary` (`car.Currency`) into `MonthlyIncomeLocal` / `MonthlyTaxLocal` without FX conversion into residence `curCC.Currency`, and `QueryHUD` applies `cc.IncomeTaxRate` instead of `pc.TaxResidencyCountryID`. `desk.go` then subtracts `MonthlyRentLocal + MonthlyLivingLocal` (`hud.CashCurrency`). | FX-convert `car.MonthlySalary` from `car.Currency` into residence `curCC.Currency` via `ws.Ledger.FXRates` in `QueryHUD` and `QueryCharacter`, and compute `MonthlyTaxLocal` using `pc.TaxResidencyCountryID`'s `IncomeTaxRate` on the converted local salary. |
| **P1** | `internal/sim/commands_career_v08.go:705-722`<br>`internal/systems/career/system.go:379-395,415-417` | `paySeveranceInstallment` withholds income tax via `withholdIncomeTax`, whereas `take_lump_sum` pays `85%` gross tax-free — yielding higher after-tax cash than `100%` installments in any country with tax rate `> 15%`. | Withhold `TaxResidencyCountryID` -> `taxCC.TreasuryID` personal income tax on `total` in `resolveCareerLayoffNotice` `case "take_lump_sum":` using the same tax calculation as `withholdIncomeTax`, preserving full SFC ledger conservation. |
| **P2** | `internal/systems/career/system.go:402-408`<br>`internal/sim/commands_career_v08.go:711-718` | When illiquid/bankrupt firm lacks cash, severance fallback skips the employer country's `HouseholdPoolID` and debits `pc.ResidenceCountryID`'s pool directly. | Mirror salary transfer (`career/system.go:246-251`) by falling back to employer country's `HouseholdPoolID` before `pc.ResidenceCountryID`. |
| **P2** | `internal/domain/modern/education_v08.go:494-532`<br>`internal/systems/career/job_search.go:49-57`<br>`packs/modern-2026/locale/{en,ru}.yaml:1502-1503` | `ComputeLayoffPackage` caps bankruptcy relief to 3 months at `35%` (`ProtectionAtWill`), `45%` (`ProtectionModerate`), or `60%` (`ProtectionHigh`) of salary, but `layoff_notice.body_bankrupt` omits the percentage and prior salary. | Compute statutory bankruptcy `%` (`35` / `45` / `60`) from `CountryProtectionTier(iso3)`, pass `"Pct": kernel.IntParam(pct)` and `"Salary": kernel.MoneyValParam(career.MonthlySalary, career.Currency)` from `enqueueLayoffNotice`, and update EN/RU `layoff_notice.body_bankrupt` templates to display `({{.Pct}}% of {{.Salary}}/mo)`. |
| **P3** | `internal/sim/commands_modern.go:2182-2187`<br>`internal/sim/engine.go:238` | `takeMortgageHandler.Plan` filters `existingDebtLocal` on `c.Resource == cc.Currency`, omitting foreign debt from 45% DTI underwriting; `AdvanceTurn` sets `TickDeltaDTO.NetWorthUSD` from reserve cash only. | FX-convert non-`cc.Currency` debt outflows in `takeMortgageHandler.Plan`; compute `TickDeltaDTO.NetWorthUSD` via `e.NetWorthUSD(e.State.ActiveActorID)` + `e.currencySymbol(ReserveCurrency)`. |

---

### Pillar D — Strict `[T]` Job Search Filtering & Immediate Board Refresh (`P0` / `P1`)

| Priority | Target (`file:line`) | Root Cause | Required Change |
| :--- | :--- | :--- | :--- |
| **P0** | `internal/domain/modern/education.go:704-741` | `BuildJobSearchBoardCatalog` returns `matching` only if `len(matching) > 0`, otherwise silently falling back at `L738-741` (`if len(pool) == 0 { pool = fallback }`) to all 12 tracks. | When `in.TargetTrack != ""`, return `matching` directly even when `len(matching) == 0` (`[]string{}`), reserving `fallback` strictly for `in.TargetTrack == ""` (`Auto`). |
| **P0** | `internal/systems/career/job_search.go:405,424-436` | `pickInterviewCandidate` falls back at `L433-436` (`if len(pool) == 0 { pool = broad }`) when `len(strict) == 0` (always triggered when an employed actor's only unlocked track role is their current role at `L405`), causing off-track recruiter invites. | When `pc.JobSearchTargetTrack != ""`, return `(modern.CareerDef{}, false)` if `len(strict) == 0` rather than falling back to `broad`. Only relax `TargetBranch` within `broad` when `pc.JobSearchTargetTrack == ""`. |
| **P0** | `internal/sim/commands_education.go:1075-1089`<br>`internal/tui/job_search_modal.go:119-125,312-333` | `toggleJobSearchHandler.Execute` skips `refreshJobBoard` whenever `!p.Active` (leaving `pc.JobBoardDefIDs` frozen after hire, during `NotSeekingJob`, on cycling `[T]` back to `Auto`, or on cycling `[K]` while paused). Additionally, `handleJobSearchModalKey("t")` clears `NotSeekingJob` inconsistently when `!Active`, and empty strict-filtered boards show a misleading "not searching" prompt. | 1. Call `h.eng.refreshJobBoard(...)` whenever `p.Active || len(pc.JobBoardDefIDs) > 0 || p.TargetTrack != "" || p.TargetBranch != ""` (keeping `JobSearchMonthsActive = 0` and chronicle semantics unchanged when `!p.Active`).<br>2. Keep `notSeek := ch.NotSeekingJob && !nextActive` consistent on `[T]`.<br>3. In `RenderJobSearchModal` (`L312-333`), when `len(ch.Careers) == 0 && ch.JobSearchTargetTrack != ""`, render `ch.JobSearchFilterHint` and unlock guidance instead of the generic inactive message. |
| **P1** | `internal/sim/commands_modern.go:820-882` | Passing or recertifying `teaching_license` (or any credential `KindItem`) in `buyItemHandler.Execute` never calls `refreshJobBoard`, keeping pre-license `pc.JobBoardDefIDs` stale. | Whenever `p.NeedsRecert || p.ItemDef.Category == "credential" || len(p.ItemDef.GrantedTags) > 0` and `(pc.JobSearchActive || len(pc.JobBoardDefIDs) > 0)`, call `h.eng.refreshJobBoard(...)` upon exam pass/recertification. |
| **P1** | `internal/sim/queries_actions.go:395-404`<br>`internal/tui/job_search_modal.go:123` | Actions Hub `[H]` passes empty `TargetTrack`/`TargetBranch`, wiping filters on toggle (`commands_education.go:1072-1073`). | Preserve `TargetTrack: ch.JobSearchTargetTrack` and `TargetBranch: ch.JobSearchTargetBranch` in `provideCareerActions` and align toggle state with `job_search_modal.go:73-91`. |
| **P1** | `internal/systems/opportunities/system.go:271-277`<br>`internal/domain/modern/career_experience.go:844-930` | `PickCareerForOpportunity` takes no `TargetTrack` / `TargetBranch` parameters and spawns unsolicited `job_offer` / `headhunter_pitch` roles across unrelated tracks. | Pass `pc.JobSearchTargetTrack` and `pc.JobSearchTargetBranch` into `PickCareerForOpportunity` and filter/prioritize matching roles when set. |

---

### Pillar E — R4–R5 Academic/Licensed Unlock, Recertification Hint & Two University Teaching Roles (`80 -> 82` Pack Roles)

1. **Rung 4–5 PhD & Licensed Direct Entry (`internal/domain/modern/career_experience.go:349-412`):**
   - Update `EffectiveMaxRungForRole` / `isLicensedOrPhDRung3Entry`:
     - Allow PhD-gated academic/research leadership roles up to **Rung 5** (`university_professor` R4, `university_dean` R5, etc.) when the actor holds a PhD satisfying `RequiredMajors` (`!mm.HardBlocked`) and has `PeakRung >= 1` in same/adjacent track or `Edu >= c.MinEducation`.
     - Allow licensed **Rung 4** roles (`school_principal`) when the actor holds the required degree + non-hard-blocked major + active `RequiredCredTag` + `>= 24` months same-track experience (or `PeakRung >= 1` + Master's + license), leaving seniority differentiation to `EvaluateCareerExperienceMatch` (`L491`) instead of hiding R4–R5 from the Job Board.
2. **Accurate Jurisdiction Recertification Hint (`internal/sim/queries.go:2298-2323`):**
   - Update `buildJobSearchFilterHint` to inspect owned foreign-jurisdiction credential `KindItem`s (`ic.DefID` matching `c.RequiredCredTag` with `ic.JurisdictionISO3 != workISO3`) and surface a localized recertification prompt rather than instructing the player to buy a brand-new credential in the Shop.
3. **New University Teaching Roles in `packs/modern-2026/careers.yaml` (`L1093-1176`) & `packs/modern-2026/locale/{en,ru}.yaml` (`80 -> 82` Roles):**
   - Update `senior_educator.next_ic_career_id` from `"university_dean"` to `"university_professor"` (`packs/modern-2026/careers.yaml:1133`) so the IC academic ladder progresses continuously (`R3 -> R4 -> R5`).
   - Add two university teaching roles in `sector_id: "consumer"`, `track_id: "education"`:

| Field | `university_lecturer` | `university_professor` |
| :--- | :--- | :--- |
| `id` | `"university_lecturer"` | `"university_professor"` |
| `sector_id` / `track_id` | `"consumer"` / `"education"` | `"consumer"` / `"education"` |
| `branch` / `grade_key` / `rung` | `"ic"` / `"senior"` / `3` | `"ic"` / `"principal"` / `4` |
| `next_career_id` | `"university_professor"` | `"university_dean"` |
| `required_degree` | `"masters"` | `"phd"` |
| `required_majors` | `["education_pedagogy", "humanities_languages", "natural_sciences"]` | `["education_pedagogy", "natural_sciences", "humanities_languages"]` |
| `major_gate_mode` | `"soft"` | `"soft"` |
| `required_cred_tag` | *(none — university teaching tracks are degree-gated, not K-12 licensed)* | *(none)* |
| `name_key` | `"modern.career.university_lecturer"` | `"modern.career.university_professor"` |
| `EN` / `RU` Display Name | `"University Lecturer"` / `"Преподаватель вуза"` | `"University Professor"` / `"Профессор университета"` |
| `min_education` | `60` | `72` |
| `wage_mult` | `1.56` | `2.02` |
| `bandwidth_cost` | `46` | `48` |
| `remote_tier` / `layoff_risk` | `"domestic"` / `0.01` | `"domestic"` / `0.01` |

*(Resulting `education` track = `7` roles: R1 `junior_educator` -> R2 `school_teacher` -> R3 `senior_educator` & R3 `university_lecturer` -> R4 `school_principal` & R4 `university_professor` -> R5 `university_dean`; total pack careers = `82`.)*

---

## 3. Verification & Regression Test Matrix

All existing quality gates plus targeted regression suites must pass before merging:

1. **RunLogger Tests (`cmd/worldline/main_test.go`, `internal/tui/`, `internal/sim/runlog_test.go`):**
   - `run()` with default `"default"` `LogFileMode` and temp `XDG_DATA_HOME` creates `worldline/logs/latest.log` with `[START]` and non-nil `RunLog`.
   - `rerollLaunchSeed()` retains `m.RunLog`, logs `[REROLL]`, and continues recording `[CMD]`/`[TICK]` lines.
   - Extend `TestRunLoggerRecordsCommandsRedenomAndDeath` to trigger `career_layoff_notice`, log `[TICK]` with `StoryletID` + severance fields, resolve `take_lump_sum`, and verify `[INTR]` outcome line.
2. **186-Country Currency Symbols, `ParamMoney` & Redenomination Tests (`internal/sim/`, `internal/systems/career/`):**
   - `RenderTextRef` on `kernel.MoneyValParam` for `brl`, `inr`, `eur`, `try` under `display_currency` = `"local"`, `"usd"`, `"eur"` (including dynamic post-emission switch).
   - `QueryLaunchSandboxCities` & `Preview(CmdBuyItem)` in `"local"` mode for `BRA` (`R$`), `IND` (`₹`), `KOR` (`₩`) assert native symbols and non-empty `CostText`.
   - `student_loan_started`, `scholarship_stipend`, `patent_granted`, and `interview_offer` retroactively convert on `SetDisplayCurrency`, and `promote_and_relocate` Plan matches Execute debit.
   - `EventCurrencyRedenominated{Factor: 1000}` divides queued `career_layoff_notice`, `career_promo_fork`, `job_interview_screen`, `job_interview_panel` amounts and rendered body/choice text cleanly.
3. **Cross-Currency Budget & Severance Parity Tests (`internal/sim/`, `internal/systems/career/`, `internal/tui/`):**
   - Cross-border `remote_global` `usd` salary while residing in `JPN` (`jpy`) and post-relocation `USA -> JPN` converts `MonthlyIncomeLocal`, `MonthlyTaxLocal`, and `desk.go` `Monthly Net` into `jpy` and tracks tax-residency transition at month 6.
   - `take_lump_sum` vs `Months` ticks of `accept_severance_hunt` in a `30%` tax country yields `~85%` cumulative net payout with `VerifyConservation()`.
   - Illiquid employer severance fallback debits employer country's `HouseholdPoolID` before residence pool.
   - Bankruptcy layoff across `USA` (`35%`), `SGP` (`45%`), and `DEU` (`60%`) renders exact percentage and base salary in EN & RU.
   - Mortgage DTI underwriting includes FX-converted foreign debts; `AdvanceTurn` `NetWorthUSD` matches `Engine.NetWorthUSD`.
4. **Job Search `[T]`, Credential Refresh & Education Career Ladder Tests (`internal/tui/layout_test.go`, `internal/sim/`, `internal/systems/career/`, `internal/domain/modern/`, `packs/`):**
   - Pressing `'t'` / Cyrillic `'е'` updates `pc.JobBoardDefIDs` immediately when `Active == false`, when `NotSeekingJob == true`, and when cycling back to `Auto`.
   - Actions Hub `[H]` preserves `JobSearchTargetTrack` and `JobSearchTargetBranch`.
   - Setting `JobSearchTargetTrack` to an empty/locked track returns `Careers: []` with `JobSearchFilterHint` and **zero** off-track recruiter invites or unsolicited `opportunities` leaks.
   - Full playtest reproduction (`Age >= 18`, `Edu: 100`, `education_pedagogy` bachelor's/master's/PhD, R1 `junior_educator` experience, initial pre-license `JobBoardDefIDs`): pass `CmdBuyItem{ItemDefID: "teaching_license"}` -> assert `pc.JobBoardDefIDs` refreshes immediately and includes `school_teacher` (R2), `senior_educator` (R3), `school_principal` (R4), `university_lecturer` (R3), `university_professor` (R4), and `university_dean` (R5). Verify foreign relocation prompts recertification and refreshes on retake.
   - Run `go test ./packs/...` (`packcheck` validating all `82` roles, next-rung links, majors, and EN/RU locale parity), `make check`, and rebuild `bin/worldline`.
