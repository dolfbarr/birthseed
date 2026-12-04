# `v0.10.2` Engineering Implementation Blueprint

- **Status:** Ready for Implementation (Synthesized from Signed-Off Specs against `SimVersion = "0.10.1"`)
- **Primary Roadmap Items:** `#25`, `#48`, `#49`, `#50`, `#51`, `#55`, `#60` (`STRESSORS_AND_BURDEN_AUDIT.md`, `STRESS_RELIEF_AND_JOY_SPEC.md`, `FAMILY_WEALTH_AND_SUPPORT_SPEC.md`, `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`, `BALANCE_METHODOLOGY_RESEARCH.md`)
- **Verified Already Present on `main` (`v0.10.1`):** `CampaignCooldownUntil` (`6m`), `startBusinessHandler` `selfManaged >= 2` guard, `accept_opportunity` `"pass"` = `0` stress, `OneShot` tracking, `ComingOfAgeGiftPaid`, and `ws.StoryletCooldowns["tax_audit_notice"]`.

---

## 1. `.golangci.yml` `depguard` & Package Boundary Constraints
- `internal/domain/modern/**` (`domain_modern_isolation`): imports `internal/kernel` + stdlib ONLY.
- `internal/statsdb/**` (`statsdb_isolation`): imports `internal/kernel` + stdlib ONLY (zero `systems`, `sim`, `storage`, `packs`, `yaml.v3`).
- `internal/systems/**` (`systems_isolation`): imports `internal/kernel` + `internal/domain/modern` ONLY (cross-system communication strictly via `kernel.EventBus`, `WorldState`, `ComponentRegistry`, `ContractStore`, `EntityGraph`).
- `internal/sim/wire/**` (`wire_isolation`): imports `internal/kernel` + stdlib ONLY.
- `internal/storage/**` (`storage_isolation`): denies `sim`, `systems`, `tui`.
- Zero `math/rand` (`ws.RNG` / `kernel.SplitRNG` only); every enum switch exhaustive or has explicit `default:`.

---

## 2. File Ownership Map & 4-Wave Parallel Sharding Plan

### Wave 0 — Sequential Schema Foundation (Merge First)
- **Owns:** `internal/domain/modern/{components,events}.go`, `packs/modern-2026/{items,storylets,locale/en,locale/ru}.yaml`
- **Component Additions (all `,omitempty` for backward-compatible snapshot decode):**
  - `CountryComponent`: `GDPPerCapitaUSD float64`, `WealthParetoAlpha float64`
  - `FirmComponent`: `ProfitMilestoneAwarded bool`
  - `EarnedDegree`: `InstitutionTier`, `InstitutionQuality int`, `SeatTrack`, `StudyAbroad bool`
  - `DeferredStudentLoan`: `IncomeContingent bool`, `RepaymentThresholdLocal kernel.Amount`, `RepaymentRate float64`, `WriteOffMonths int`
  - `PersonComponent`:
    - Stress/Relief: `ActiveTraumas []StressTrauma`, `CrisisAdaptation float64`, `LastStressBreakTick kernel.Tick`, `LastStressBreakTier int`, `CopingTraits []string`, `UnemployedMonths int`, `CommandCooldowns map[string]kernel.Tick`, `ActiveAfterglows []ActiveAfterglow`, `ReliefUsage []ReliefChannelUsage`, `MonthlyRepeatableReliefUsed float64`, `MonthlyTotalReliefUsed float64`, `TherapyBufferUntilTick kernel.Tick`
    - Side Hustles / Children / Legal: `ActiveSideHustle string`, `TeenWorkRemitShare float64`, `ChildCareTier string`, `TaxRetainerActive bool`
    - Family Wealth / Trusts / Uni Tiers: `FamilyWealthClass string`, `TrustFunds []TrustFundAccount`, `ComingOfAgeGiftReceived bool`, `ParentTuitionGrantsUsed int`, `StudentAllowancePaused bool`, `EnrolledUniTier InstitutionTier`, `EnrolledSeatTrack SeatTrack`, `EnrolledLanguageTrack string`, `EnrolledFellowshipID string`, `EnrolledStipendMonthly kernel.Amount`, `LifetimeStipendMonthsUsed int`
- **Events (`events.go`):** `EventPersonDied{PersonID, AgeYears, DeathCauseKey}`, `EventContractPaidOff{ContractID, Payer, Kind, Resource}`, `EventReliefShock{PersonID, Key, Tier}`.
- **Pack Additions:** `tax_legal_retainer` (`category: "legal"`, `cred_tags: ["retained_counsel"]`, `$2,500` setup = `250_000`, `$320/mo` = `32_000` PPP-scaled), `family_poverty_work_pressure` storylet, EN/RU locale keys.
- **Wave 0 Gate:** `go test ./packs/... ./internal/domain/... ./internal/kernel/...`

### Wave 1 — 5 Disjoint Parallel Worktrees (Zero Overlapping Files)

1. **Shard 1 (`wt/v0102-stress-biz`):** `domain/modern/{stress,stress_relief}.go` + tests, `systems/household/stress_strain.go`, `systems/{business,accounting,social}/system.go`, `sim/commands_business.go`.
   - **GM Payroll & Insolvency (`business/system.go:185-204`, `commands_business.go`):** compute `revPayroll` from worker headcount before adding `gmPay` (`1.6x`), compute `revenue = revPayroll * revMult` (scaled by owner `efficiencyFactor = clamp(0.65 + eff/200, 0.65, 1.00)` when `!HasGM`), then compute `totalPayroll = revPayroll + gmPay`; add `selfManaged >= 2` guard on `setBusinessLeversHandler.Plan`; bankrupt player firm on `DistressStreak >= 4`.
   - **Dynamic BW & Convex Overload:** base BW (`40` Employed / `45` Mgmt, `28` FT / `16` PT degree, `32` self-managed / `10` GM firm, `+14` side hustle, `+4` rental) + context-switch surcharges (`Job+SelfMgmt +10`, `Job+GM +4`, `Job+Deg +8`, `Job+Hustle +4`, `2nd SelfMgmt +8`) + `TraumaBWPenalty` (`<= +20`). `BandwidthOverloadStress` = `min(14.5, (1.4 + 0.11*e + 0.0018*e*e) * StressGainMult) * (1 - 0.50*clamp(CrisisAdaptation, 0, 0.60))` (`e = min(bwUsed-bwCap, 75)`).
   - **3-Tier Stress Breaks (`55/78/95`):** Tier 1 (`>=55` for `3` ticks, `12m` cd: `-10` Efficiency `4m`, `-2.5/mo` Perf); Tier 2 (`>=78` for `2` ticks, `15m` cd: `-18` Efficiency `6m`, `-12` HP / `1.5x` bill, `+6` relief, `+0.04` `CrisisAdaptation`); Tier 3 (`>=95`, `18m` cd: `-30` Efficiency `4m`, `-18` HP, hospital fee, `+15` trauma `12m`, `+0.06` `CrisisAdaptation` cap `0.60`, `-18` reset).
   - **FocusRecover & Relief Caps:** `-4.5/mo` max relief, ambient floor `max(ambient*0.60, 4.0)` capped `<= 28.0`, heal `+0.5/mo` iff `Stress < 70`; `MaxMonthlyRepeatableRelief = 10.0`, `MaxMonthlyTotalRelief = 22.0`, `MaxStackedAfterglow = -16.0`, `MaxItemStressModifier = -5.0`, `MaxMonthlyPassiveMainEffect = 1.00`, `MinStressorBufferMult = 0.65`. Emit `EventContractPaidOff` in `accounting`; wire `EventPersonDied` bereavement in `social` & `isFamilyOfActive` (`RelParent`); add mortgage/foreclosure stress; auto-downgrade lifestyle tiers on cash shortfall.

2. **Shard 2 (`wt/v0102-career-rsu`):** `domain/modern/career_experience.go`, `systems/career/system.go`, `systems/career/career_v0102_test.go`, `sim/commands_career_v08.go`.
   - **`CmdToggleSideHustle`:** `teen_part_time` (`12..17`, `0.18x` wage, `-35%` school edu rate, `0.50` remit when poor, Age-18 auto-clear), `gig_delivery` (`0.32x`), `freelance_consulting` (`0.50x` + Edu bonus), `digital_microshop` (`0.45x`); `+14 BW` (`+4 BW` if employed), adult tax withholding, `-1.0/mo` perf when `bwUsed > bwCap`.
   - **`FocusRecover` Career Penalty (`career/system.go:469-471`):** `-1.5/mo` `career.Performance` (floor `35`; `+0.02/mo` layoff risk if `< 45` for `>= 6m` in distressed firm).
   - **RSU `VestingSchedule` (`kernel.VestingSchedule`):** grant on `Rung >= 3` equity-eligible roles (`qty_millis`, `12m` cliff `25%`, `48m` linear `100%`), forfeit unvested on job loss/employer mismatch, SFC net-share tax withholding to `cc.TreasuryID`, `EventReliefShock` on large cliff. Close `buy_item` duplicate bypass on non-credential items and require `TenureMonths >= 6 && Stress >= 40` for `resign_job` relief.

3. **Shard 3 (`wt/v0102-tax-retainer`):** `systems/legal/system.go`, `systems/legal/retainer_test.go`, `systems/household/tax_visibility.go`, `sim/commands_legal.go`.
   - IRS TY2021 tiered audit hazard (`AnnualToTickHazard`: `0.9%/yr` `$1M–$5M`, `3.9%/yr` `$5M–$10M`, `6.6%/yr` `$10M+`), active-actor-only guard (`ent.ID != ws.ActiveActorID`).
   - `CmdSetTaxRetainer`: manages `Kind: "tax_retainer"` outflow contract & `TaxRetainerActive`; background auto-resolution skips modal (`PendingInterrupts`), pays `-35%` fee (`$3,250`), `-10` `ComplianceRisk`, `+1.0` stress, `24m` cooldown, Chronicle log; `+0.10` trial acquittal bonus in `legal`.

4. **Shard 4 (`wt/v0102-family-wealth`):** `statsdb/samplers.go` + tests, `storage/worlddata.go`, `sim/bootstrap.go`, `systems/household/wealth_family.go`, `sim/commands_social.go`.
   - `statsdb.SampleFamilyWealth` 5-tier sampler (`extreme_poverty`, `working_class`, `middle_class`, `affluent`, `ultra_wealthy`); spawn living working parents, inter-parent `RelSpouse`, assets, and `TrustFundAccount`s (yield + Age-30 failsafe release).
   - Dynamic age-banded child BW (`14/10/7/0`, `9` Daycare / `6` Nanny, `0.75x` sibling, `0.50x` co-parent split, cap `40 BW`) + `CmdSetChildCare`; youth/student allowances, Age-65 parent retirement, `family_poverty_work_pressure`, solvent coming-of-age gift replacing unconditional `2x` wage gift.

5. **Shard 5 (`wt/v0102-uni-tiers`):** `domain/modern/tuition_tiers.go` + tests, `domain/modern/education_v08.go`, `sim/{commands,queries}_education.go`, `tui/{education_modal,model}.go`.
   - `InstitutionTier` (`tier_1_global_elite` .. `tier_4_open_underresourced`), exact `186`-country `MaxUniTier` partition (`16 + 56 + 71 + 43 = 186`), 6 `SeatTrack`s, 7 `TuitionRegime` schedules (`35` flagship + `151` regional rules), `$0`/admin-fee/income-waiver/budget-vs-contract quotes, stipends, `0.94x..1.12x` early-career salary mult decaying linearly to `1.00x` at `TrackMonths >= 60`.
   - `"parents"` funding (`ParentTuitionGrantsUsed < 2`, solvent parent transfer) and 4-step `[U]` Education Modal (`Degree -> Faculty -> Institution/Seat -> Specialization/Funding`) fitting `80x24`.

### Wave 2 — Sequential Integration & Shared Wiring
- **Owns:** `systems/household/system.go`, `systems/events/system.go`, `sim/{engine,commands_modern,queries,queries_actions}.go`, `tui/{actions_hub,views}.go`, `domain/modern/world_helpers.go` (exclude unvested `TrustFunds` where `UnlockAge > age` from `EstimateNetWorthUSD` and audit visibility).
- **Spec §7 Defaults (`FAMILY_WEALTH_AND_SUPPORT_SPEC.md`):** explicit Sandbox Family Background selector, `Pay via Parents` as non-repayable gift, and `TrustFundAccount` reveal at Age 16.

### Wave 3 — Monte Carlo Calibration & CI Gate
- **Owns:** `tools/balance/{main,mc_runner,mc_archetypes,main_test}.go`, `docs/design/BALANCE_CURVES_AND_CEILINGS.md`.
- Add `-mc`, `-seeds 200`, `-workers 8`, `-strict` flags; fix `evalBusinessMonthly` GM-payroll subtraction order; verify 7 archetype & life-stage `p10/p50/p90` KPI envelopes:
  - Life stages (`p10/p50/p90`): Age 18 Stress `15/28/48` NW `$500/$6K/$25K`; Age 30 Stress `22/40/62` NW `$2K/$45K/$220K`; Age 45 Stress `28/48/72` NW `$18K/$240K/$1.8M`; Age 65 Stress `18/34/56` NW `$40K/$650K/$4.5M`; Death NW `$25K/$550K/$5.0M`.
  - Archetypes (`Lifespan | Peak NW | Burnout% | Bankruptcy% | Max Rung`): Grinder (`58/69/79 | $180K/$1.4M/$6.5M | 55-75% | 2-6% | L4-L5`), Balanced (`72/80/88 | $80K/$650K/$3.2M | 12-25% | 1-4% | L3-L4`), Hedonist (`66/75/84 | $0/$18K/$95K | <5% | 25-45% | L1-L2`), Risk Founder (`62/74/85 | $5K/$2.8M/$45M | 40-60% | 20-38% | Founder/L3`), Frugal Investor (`74/82/90 | $220K/$1.9M/$9.5M | 5-15% | <2% | L3`), Disadvantaged Birth (`54/66/77 | $4K/$42K/$380K | 25-40% | 10-22% | L2-L3`), Adversarial Exploit Bot (`<=98 p90 | <$150M p90 | >20% | Stress >= 40`).

---

## 3. Required Verification Suite
- Unit/domain tests: `stress_test.go`, `stress_relief_test.go`, `career_v0102_test.go`, `retainer_test.go`, `wealth_family_test.go`, `tuition_tiers_test.go`, 4-step `[U]` `layout_test.go` (`80x24` & `120x36`).
- Full gates: `make lint` (`fmt-check` + `go vet` + `golangci-lint` `0 issues.`), `make determinism` (`-count=5`), `make test` (`-race`), `make cover`, `make playthrough` (`6/6`), `make shots`, and `go run ./tools/balance -mc -seeds 200 -workers 8 -strict`.
