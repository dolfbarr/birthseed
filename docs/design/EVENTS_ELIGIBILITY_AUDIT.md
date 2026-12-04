# Worldline Event & Opportunity Context-Eligibility Audit (`v0.10.1`)

- **Scope:** Full audit of all pack storylets (`packs/modern-2026/storylets.yaml`), locale projections (`packs/modern-2026/locale/{en,ru}.yaml`), hardcoded system events (`internal/systems/{events,opportunities,household,career,social,business,legal,politics,macro,policy,agents,techwaves,accounting}/system.go`), command execution/projections (`internal/sim/{commands,commands_modern,commands_education,commands_legal,queries,bootstrap}.go`, `internal/tui/modals.go`), and static pack validation (`packs/packcheck.go`, `internal/domain/modern/defs.go`, `internal/kernel/state.go`).
- **Target Artifacts:** `docs/design/EVENTS_ELIGIBILITY_AUDIT.md` (standalone audit & schema spec) and section-wise merge into `docs/design/EVENTS_CATALOG.md` (superseding the `v0.6.0` baseline).
- **Totals Audited:** `18` pack storylets, `39` hardcoded system event/interrupt emitters, and `13` opportunity kinds (`+2` campaign spawners).

---

## Executive Summary

| Pool | Total Items | `OK` | `CONTEXT BUG` | `MISSING 3-WAY TRADEOFF` | `REPEAT SPAM` |
| :--- | :---: | :---: | :---: | :---: | :---: |
| Pack Storylets (`storylets.yaml`) | 18 | 0 | 17 | 18 | 11 |
| Hardcoded System Events & Interrupts | 39 | 25 | 13 | 1 *(interactive)* | 1 |
| Opportunity Kinds (`opportunities` + `run_campaign`) | 13 | 0 | 13 | 13 | 13 |
| **Total** | **70** | **25** | **43** | **32** *(of 32 interactive)* | **25** |

Key structural root causes:
1. **`StoryletDef` (`internal/domain/modern/defs.go:61-76`) has only 6 predicates** (`MinAge`, `MaxAge`, `MinStress`, `MaxHealth`, `MinNetWorthUSD`, `RequireBankrupt`). It cannot express school enrollment, degree enrollment, employment/unemployment, career rung, business ownership, marital status, incarceration, retirement, reputation, residency tenure, or one-shot semantics.
2. **`opportunities.System` (`internal/systems/opportunities/system.go:185-276`) samples all 4 adult categories uniformly for every character aged `18+`**, with zero checks for student status, career rung, retirement, incarceration, existing degrees, or bankruptcy.
3. **Zero affordability enforcement on paid storylet choices** (`internal/sim/commands.go:255-299`, `internal/sim/commands_modern.go:98-100`, `internal/tui/modals.go:403-429`) allows `$0`-cash characters to claim paid clinic/counsel outcomes for free.
4. **Infinite stress-wipe and infinite cash exploit** via zero-cooldown `run_campaign` (`internal/sim/commands_education.go:470-691`) combined with `pass` (`-3 Stress`, `internal/sim/commands_modern.go:1477-1483`) and deterministic `130%` instant return on `franchise_buyout.light` (`internal/sim/commands_modern.go:1641-1645`).
5. **World-scoped cooldown map** (`WorldState.StoryletCooldowns`, `internal/kernel/state.go:115`) cannot safely represent per-character `OneShot` milestones across `PassToHeir` / `SwitchActor`.

---

## 1. Complete Inventory & Layer Matrix

### Canonical 11 Life Layers

| Code | Life Layer | Primary Scope |
| :--- | :--- | :--- |
| `L01` | `Childhood 0-5` | Pre-school ages `0–5`, early curiosity, latent trait reveals |
| `L02` | `School 6-17` | Primary/secondary schooling, exams, clubs, teen milestones |
| `L03` | `University/Student` | Higher-ed enrollment, scholarships, lab exchanges, annual uni exams, graduation |
| `L04` | `Employment/Career` | Active formal jobs, promotions, stretch projects, headhunters, expat postings, layoffs |
| `L05` | `Job-Search/Unemployed` | Active job offers, unemployment transition, catch-up training |
| `L06` | `Entrepreneur/Business` | Ventures, co-founder pitches, franchises, rival reactions |
| `L07` | `Family/Relationships` | Courtship/spark, peer reunions, children's schooling, community ties |
| `L08` | `Finance/Markets` | Tax audits, compliance hearings, bankruptcy, property deals, contract defaults |
| `L09` | `Health/Stress` | Insomnia, burnout, overwork, health scares, autopilot guardrails |
| `L10` | `Macro/World` | Elections, capital controls, policy rates, redenominations, tech waves, macro hits |
| `L11` | `Elder/Legacy` | Retirement/senior reflections, memoirs, late-life mortality |

> **Global Eligibility Invariant (implied for all non-prison/non-terminal personal events unless overridden):** `RequireNotIncarcerated: true` (i.e. `AllowIncarcerated: false`). Biotech longevity therapy (`commands_techwaves.go:20`) extends lifespan up to `105 + 20 = 125`; adult upper bounds for unbounded/elder events must use `MaxAge: 0` (unconstrained) rather than `98`/`100`/`105`.

### 1.1 Pack Storylets (`packs/modern-2026/storylets.yaml` — 18 Items)

| ID | Source (`file:line`) | Assigned Life Layer | Current Trigger Predicates | Required Strict Eligibility Predicates | Current Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `stress_insomnia` | `packs/modern-2026/storylets.yaml:2-37` | `Health/Stress` | `MinAge:18, MaxAge:100, MinStress:65, Cooldown:18, W:0.70, Critical:true` | `MinAge:18, MaxAge:0, MinStress:65, Cooldown:24` *(neutralize "long workdays" copy or gate on `RequireEmployed \|\| RequireEnrolledDegree \|\| RequireBusinessOwner`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `stress_overwork_crisis` | `packs/modern-2026/storylets.yaml:38-82` | `Health/Stress` *(paired `Employment/Career` / `Entrepreneur/Business`)* | `MinAge:18, MaxAge:100, MinStress:88, Cooldown:24, W:0.85, Critical:true` | `MinAge:24, MaxAge:0, MinStress:88, (RequireEmployed && MinCareerRung:3) \|\| RequireBusinessOwner, AllowRetired:false, Cooldown:30` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `burnout_warning` | `packs/modern-2026/storylets.yaml:83-127` | `Health/Stress` | `MinAge:18, MaxAge:100, MinStress:82, Cooldown:18, W:1.00, Critical:true` | `MinAge:18, MaxAge:0, MinStress:82, Cooldown:24` *(must actually switch Focus on `rest_unpaid` & charge unpaid wage fraction, or gate paid `clinic_retreat`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `health_scare` | `packs/modern-2026/storylets.yaml:128-159` | `Health/Stress` | `MinAge:20, MaxAge:105, MaxHealth:38, Cooldown:18, W:1.00, Critical:true` | `MinAge:18, MaxAge:0, MaxHealth:38, Cooldown:24` *(allow in prison only with prison-infirmary variant; gate `private_specialist` on cash + `!incarcerated`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` |
| `tax_audit_notice` | `packs/modern-2026/storylets.yaml:160-191` | `Finance/Markets` | `MinAge:22, MaxAge:105, MinNetWorthUSD:$2M (liquid only), Cooldown:24, W:0.60, Critical:true` | `MinAge:18, MaxAge:0, MinNetWorthUSD:$2M (true NetWorthUSD incl. equities/bonds/RE/biz), AllowIncarcerated:false, Cooldown:36` *(deduplicate vs `household.checkCapitalVisibility`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` |
| `bankruptcy_restructure` | `packs/modern-2026/storylets.yaml:192-214` | `Finance/Markets` | `MinAge:18, MaxAge:105, RequireBankrupt:true, Cooldown:36, W:1.00, Critical:true` | `MinAge:18, MaxAge:0, RequireBankrupt:true, Cooldown:36` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` |
| `mentor_referral` | `packs/modern-2026/storylets.yaml:215-237` | `Employment/Career` | `MinAge:18, MaxAge:65, Cooldown:24, W:0.40, Critical:false` | `MinAge:18, MaxAge:55, RequireEmployed:true, MaxCareerRung:3, RequireNotStudent:false, AllowRetired:false, AllowIncarcerated:false, Cooldown:36` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `windfall_consulting` | `packs/modern-2026/storylets.yaml:238-260` | `Employment/Career` | `MinAge:20, MaxAge:70, Cooldown:18, W:0.35, Critical:false` | `MinAge:22, MaxAge:70, MinEducation:45, (RequireEmployed && MinCareerRung:2) \|\| RequireBusinessOwner, AllowIncarcerated:false, RequireNotBankrupt:true, Cooldown:30` *(convert to interactive 3-way or CPI-scale payout)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `child_curiosity` | `packs/modern-2026/storylets.yaml:261-296` | `Childhood 0-5` | `MinAge:2, MaxAge:6, Cooldown:48, W:0.45, Critical:true` | `MinAge:2, MaxAge:5, OneShot:true` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `child_talent` | `packs/modern-2026/storylets.yaml:297-332` | `School 6-17` | `MinAge:6, MaxAge:11, Cooldown:48, W:0.40, Critical:true` | `MinAge:6, MaxAge:11, RequireEnrolledSchool:true, OneShot:true` *(adapt/disable `sports_team` for `CongLame`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `school_friendship` | `packs/modern-2026/storylets.yaml:333-370` | `School 6-17` | `MinAge:8, MaxAge:14, Cooldown:48, W:0.35, Critical:true` | `MinAge:8, MaxAge:14, RequireEnrolledSchool:true, OneShot:true` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `teen_project` | `packs/modern-2026/storylets.yaml:371-408` | `School 6-17` | `MinAge:13, MaxAge:17, Cooldown:42, W:0.45, Critical:true` | `MinAge:13, MaxAge:17, OneShot:true` *(fix `household/system.go:807` coming-of-age gift bug so teen earnings do not forfeit gift)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `teen_exam_prep` | `packs/modern-2026/storylets.yaml:409-445` | `School 6-17` | `MinAge:15, MaxAge:17, Cooldown:36, W:0.50, Critical:true` | `MinAge:16, MaxAge:17, RequireEnrolledSchool:true, OneShot:true` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `young_adult_crossroads` | `packs/modern-2026/storylets.yaml:446-481` | `Employment/Career` | `MinAge:19, MaxAge:29, Cooldown:48, W:0.25, Critical:true` | `MinAge:19, MaxAge:28, RequireEmployed:true, MaxCareerRung:2, RequireNotStudent:true, AllowIncarcerated:false, AllowRetired:false, OneShot:true` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `personal_relationship_spark` | `packs/modern-2026/storylets.yaml:482-517` | `Family/Relationships` | `MinAge:20, MaxAge:45, Cooldown:60, W:0.20, Critical:true` | `MinAge:19, MaxAge:45, RequireMaritalStatus:"single", AllowIncarcerated:false, Cooldown:72` *(or `OneShot:true`; spawn/boost actual `RelFriend` edge)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `midlife_reflection` | `packs/modern-2026/storylets.yaml:518-553` | `Employment/Career` *(mid-career life pivot)* | `MinAge:36, MaxAge:56, Cooldown:72, W:0.22, Critical:true` | `MinAge:40, MaxAge:55, AllowIncarcerated:false, AllowRetired:false, OneShot:true` *(gate `mentor_others` on `MinCareerRung:2 \|\| RequireBusinessOwner \|\| MinReputation:15`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `community_recognition` | `packs/modern-2026/storylets.yaml:554-576` | `Family/Relationships` | `MinAge:26, MaxAge:80, Cooldown:48, W:0.35, Critical:false` | `MinAge:26, MaxAge:0, MinReputation:20, MinResidencyMonths:24, AllowIncarcerated:false, RequireNotBankrupt:true, Cooldown:60` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` |
| `elder_legacy` | `packs/modern-2026/storylets.yaml:577-610` | `Elder/Legacy` | `MinAge:62, MaxAge:98, Cooldown:60, W:0.28, Critical:true` | `MinAge:65, MaxAge:0, AllowIncarcerated:false, OneShot:true` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |

---

### 1.2 Hardcoded System Events & Interrupts (39 Items Across 13 Systems)

| ID / Chronicle Key | Source (`file:line`) | Kind | Assigned Life Layer | Current Trigger Predicates | Required Strict Eligibility Predicates | Current Status |
| :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `autopilot_guardrail` | `internal/systems/events/system.go:60-87` | Interrupt | `Health/Stress` | `CadenceYearly && AutoPilotGuardrails && (stress>=85 \|\| health<=30 \|\| (Bal(USD)==0 && hasArrears))`, `Cooldown:6` | Replace `Bal(USD)==0` with total liquid cash across all currencies (`estimateLiquidUSD == 0 && hasArrears`) | `CONTEXT BUG` |
| `world_inflation_hit` | `internal/systems/events/system.go:168-177` | Chronicle + Stat | `Macro/World` | `Tick>0 && Tick%3==0 && Age>=14 && cpi>=0.075`, `Cooldown:18` | `MinAge:18, AllowIncarcerated:false, cpi>=0.075, Cooldown:18` *(minors pay `$0` living cost per `household/system.go:456`)* | `CONTEXT BUG` |
| `world_boom_hit` | `internal/systems/events/system.go:180-188` | Chronicle + Stat | `Macro/World` | `Tick>0 && Tick%3==0 && Age>=14 && gdp>=0.038`, `Cooldown:24` | `MinAge:18, (RequireEmployed \|\| RequireBusinessOwner), AllowIncarcerated:false, AllowRetired:false, gdp>=0.038, Cooldown:24` | `CONTEXT BUG` |
| `world_recession_hit` | `internal/systems/events/system.go:189-197` | Chronicle + Stat | `Macro/World` | `Tick>0 && Tick%3==0 && Age>=14 && gdp<=-0.005`, `Cooldown:24` | `MinAge:18, AllowIncarcerated:false, gdp<=-0.005, Cooldown:24` | `CONTEXT BUG` |
| `world_tech_tailwind` | `internal/systems/events/system.go:200-242` | Chronicle + Stat | `Employment/Career` / `Entrepreneur/Business` | `Tick%3==0 && Age>=14 && (employed \|\| owns business in BoostSector) && WavePhaseBoom`, `Cooldown:24` | `MinAge:18, (RequireEmployed \|\| RequireBusinessOwner), AllowIncarcerated:false, Cooldown:24` | `OK` |
| `world_tech_disrupt` | `internal/systems/events/system.go:200-255` | Chronicle + Stat | `Employment/Career` / `Entrepreneur/Business` | `Tick%3==0 && Age>=14 && (employed \|\| owns business in DisruptSector) && WavePhaseBoom`, `Cooldown:24` | Same + route `+2.0 Edu` through `modern.ApplySoftCapGain` | `OK` *(minor soft-cap bypass)* |
| `tax_enforcement_hearing` | `internal/systems/legal/system.go:129-148`; `internal/sim/commands_legal.go:320-396` | Interrupt | `Finance/Markets` | `ActiveActor && LegalStatus in {clean,under_audit} && ComplianceRisk>=65 && !pending`, `Cooldown:24` | Add `MinAge:18`; fix UI formula text (`queries.go:1348-1350`); add 3rd choice (e.g., deferred compliance settlement / flee asset freeze); sort FX map iteration (`L181`) | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` |
| `released_prison` | `internal/systems/legal/system.go:51-60` | Chronicle | `Finance/Markets` | `LegalStatus==incarcerated && Tick>=IncarceratedUntilTick` | Existing predicate sufficient (`OneShot` per sentence) | `OK` |
| `uni_exam_passed` | `internal/systems/household/system.go:156-164` | Chronicle + Stress | `University/Student` | `EnrolledDegree!="" && DegreeMonthsLeft>0 && DegreeMonthsLeft%12==0` | Add `AllowIncarcerated:false` (pause degree progress during custody); implement documented weighted pass/fail + `Edu` roll or fix `EVENTS_CATALOG.md:65` | `CONTEXT BUG` |
| `degree_graduated` | `internal/systems/household/system.go:165-180` | Chronicle + Milestone | `University/Student` | `EnrolledDegree!="" && DegreeMonthsLeft<=0` | Add `AllowIncarcerated:false` (pause degree progress while incarcerated) | `CONTEXT BUG` |
| `burnout` | `internal/systems/household/system.go:321-338` | Chronicle + Debuff | `Health/Stress` | `BandwidthUsed>BandwidthCap` for 3 consecutive ticks (`StrainLevel>=3 && !ChronicBurnout`) | Existing predicate sufficient (add recovery chronicle when cleared at `L397`) | `OK` |
| `bankruptcy` | `internal/systems/household/system.go:529-578` | Chronicle + Event | `Finance/Markets` | `Age>=18 && Tick>=BankruptUntilTick && Bal(local)<=0 && Bal(USD)<=0 && arrearsCount>=2 && totalArrears>3*wage` | Replace `Bal(local)<=0 && Bal(USD)<=0` with `estimateLiquidUSD(ws, pid) <= 0` so multi-currency holders cannot trigger false bankruptcy | `CONTEXT BUG` |
| `tax_audit` *(capital visibility)* | `internal/systems/household/system.go:580-643` | Chronicle + Fee | `Finance/Markets` | `Age>=18 && Tick%12==6 && liquidUSD>=$2M && RNG<0.30` | Use true `NetWorthUSD`, `AllowIncarcerated:false`, and unify cooldown/trigger with `tax_audit_notice` storylet to eliminate duplicate `$2M` audits | `CONTEXT BUG` |
| `talent_discovered` | `internal/systems/household/system.go:659-684` | Chronicle | `Childhood 0-5` / `School 6-17` | Unrevealed congenital trait at age crossing `5`, `9`, `>=14` | Existing predicate sufficient (`OneShot` per trait) | `OK` |
| `started_school` | `internal/systems/household/system.go:688-701` | Chronicle | `School 6-17` | `prevAge<6 && age>=6 && enrollRoll` (ActiveActor) | Existing predicate sufficient (`OneShot`) | `OK` |
| `school_missed_primary` | `internal/systems/household/system.go:708-714` | Chronicle | `School 6-17` | `prevAge<6 && age>=6 && !enrollRoll` (ActiveActor) | Existing predicate sufficient (`OneShot`) | `OK` |
| `child_school_enrolled` | `internal/systems/household/system.go:702-707` | Chronicle | `Family/Relationships` | `isActiveChild && prevAge<6 && age>=6 && enrollRoll` | Existing predicate sufficient (`OneShot` per child) | `OK` |
| `child_school_missed` | `internal/systems/household/system.go:715-720` | Chronicle | `Family/Relationships` | `isActiveChild && prevAge<6 && age>=6 && !enrollRoll` | Existing predicate sufficient (`OneShot` per child) | `OK` |
| `exam_primary` (`honors`/`passed`/`struggled`) | `internal/systems/household/system.go:723-731, 849-870` | Chronicle + Stats | `School 6-17` | `prevAge<12 && age>=12 && PrimaryEnrolled` (ActiveActor) | Existing predicate sufficient (`OneShot`); sync `EVENTS_CATALOG.md:62` deltas (`+3 Edu` / `+4 Stress`) | `OK` |
| `started_secondary` | `internal/systems/household/system.go:732-748` | Chronicle | `School 6-17` | `prevAge<12 && age>=12 && secEnrollRoll` (ActiveActor) | Existing predicate sufficient (`OneShot`) | `OK` |
| `school_missed_secondary` | `internal/systems/household/system.go:749-758` | Chronicle | `School 6-17` | `prevAge<12 && age>=12 && !secEnrollRoll` (ActiveActor) | Existing predicate sufficient (`OneShot`) | `OK` |
| `exam_mid_school` (`honors`/`passed`/`struggled`) | `internal/systems/household/system.go:761-767` | Chronicle + Stats | `School 6-17` | `prevAge<15 && age>=15 && (SecondaryEnrolled \|\| NightSchool)` | Existing predicate sufficient (`OneShot`) | `OK` |
| `graduated_secondary` + `exam_graduation` | `internal/systems/household/system.go:768-782` | Chronicle + Stats | `School 6-17` | `prevAge<18 && age>=18 && (SecondaryEnrolled \|\| NightSchool)` | Existing predicate sufficient (`OneShot`) | `OK` |
| `child_uni_admitted` | `internal/systems/household/system.go:787-805` | Chronicle | `Family/Relationships` | `isActiveChild && prevAge<18 && age>=18 && SecondaryCompleted && admitRoll` | Existing predicate sufficient (`OneShot` per child) | `OK` |
| `came_of_age` | `internal/systems/household/system.go:807-816` | Chronicle + Gift | `School 6-17` | `prevAge<18 && age>=18`; gift gated on `Bal(local)==0` | Remove `Bal(local)==0` check (use explicit `ComingOfAgeGiftPaid` or unconditional Age-18 transfer) so `teen_project` income does not void gift | `CONTEXT BUG` |
| `death` | `internal/systems/household/system.go:827-846` | Chronicle + Terminal | `Elder/Legacy` / `Health/Stress` | `Health<=0 \|\| age >= 105 + BioAgeOffsetYears` | Existing predicate sufficient (`OneShot`) | `OK` |
| `born` | `internal/sim/bootstrap.go:550-560` | Chronicle | `Childhood 0-5` | `SpawnCharacter` with `startAge==0` | Existing predicate sufficient (`OneShot`) | `OK` |
| `job_lost` | `internal/systems/career/system.go:34-69` | Chronicle + Event | `Employment/Career` -> `Job-Search/Unemployed` | `EventFirmBankrupt && cc.EmployerID==p.FirmID` | Also clear `Rung`, `BaseMonthlySalary`, `CareerDefID`, `SectorID`, `TrackID` (`L49-52`) so `MaxCareerRung` / unemployed predicates stay accurate | `CONTEXT BUG` |
| `laid_off` | `internal/systems/career/system.go:220-254` | Chronicle + Event | `Employment/Career` -> `Job-Search/Unemployed` | Employed, `(firmDistress>=2 \|\| empUnemp>=0.10) && RNG<LayoffHazard` | Also clear `CareerDefID`, `SectorID`, `TrackID` (`L227-232`) | `OK` *(minor stale fields)* |
| `rung_promoted` | `internal/systems/career/system.go:258-298` | Chronicle | `Employment/Career` | Employed, `TenureMonths%12==0 && TenureMonths>=24 && Perf>=72 && NextCareerRung && edu>=MinEdu-8 && RNG<prob` | Existing predicate sufficient | `OK` |
| `promoted` *(merit raise)* | `internal/systems/career/system.go:300-328` | Chronicle | `Employment/Career` | Employed, `!promotedRung && TenureMonths%12==0 && Perf>=70 && salary<1.65*base` | Existing predicate sufficient | `OK` |
| `milestone_peers` | `internal/systems/social/system.go:16, 105-134` | Chronicle | `Family/Relationships` / `Elder/Legacy` | `LastMilestoneAge < target && Age >= target` for `{25,40,60,75}` | Add `alivePeers > 0 && AllowIncarcerated:false` (or alternate solitary/prison copy) | `CONTEXT BUG` |
| `rival_reaction` (`price_war`/`talent_poach`/`lobby_regulation`) | `internal/systems/business/system.go:177-204` | Chronicle + Debuff | `Entrepreneur/Business` | `PlayerOwned && MarketShare>0.20 && RivalReaction==""` (6-tick duration, expires & re-triggers same tick `T+6`) | Add explicit `RivalReactionCooldownUntil` (`>= 12` ticks after expiry) & check owner == `ActiveActorID` before logging personal chronicle | `CONTEXT BUG` · `REPEAT SPAM` |
| `capital_controls` | `internal/systems/politics/system.go:64-71` | Chronicle (World) | `Macro/World` | Any promoted country, `inflation>0.18 && CapitalControlRate<0.10 && Tick%6==0` | Existing predicate sufficient | `OK` |
| `election` | `internal/systems/politics/system.go:74-85` | Chronicle (World) | `Macro/World` | Any promoted country, `Tick>=NextElectionTick` (48m cadence) | Existing predicate sufficient | `OK` |
| `redenom` | `internal/systems/macro/system.go:141-160` | Chronicle + Event | `Macro/World` | Any non-USD country, `nextFX > 10_000` | Existing predicate sufficient | `OK` |
| `policy_rate` | `internal/systems/policy/system.go:53-72` | Chronicle + Event | `Macro/World` | Any promoted country, `abs(nextRate-prevRate) >= 0.005` | Existing predicate sufficient | `OK` |
| `firm_bankrupt` | `internal/systems/agents/system.go:189-215` | Chronicle + Event | `Macro/World` | Non-player AI firm, `DistressStreak>=4` | Existing predicate sufficient | `OK` |
| `tech_wave_phase` | `internal/systems/techwaves/system.go:100-105` | Chronicle (World) | `Macro/World` | Global wave maturity crosses `0.30` / `0.80` | Existing predicate sufficient | `OK` |
| `contract_default` | `internal/systems/accounting/system.go:132-223` | Chronicle + Event | `Finance/Markets` | Any entity fails outflow contract settlement | Log under `"finance"` for `c.Payer == ActiveActorID` (not `"macro"`, which `queries.go:1328` misroutes into World News) and skip non-active AI defaults from player feed | `CONTEXT BUG` |

---

### 1.3 Opportunity Kinds (`internal/systems/opportunities/system.go`, `internal/sim/commands_education.go`, `internal/sim/commands_modern.go` — 13 Kinds + 2 Campaign Spawners)

| Opportunity Kind | Source (`file:line`) | Pool / Tier | Assigned Life Layer | Current Trigger Predicates | Required Strict Eligibility Predicates | Current Status |
| :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `job_offer` | `opportunities/system.go:210-218`; `commands_education.go:590-603`; `commands_modern.go:1701-1760` | `career` / `likely` | `Job-Search/Unemployed` *(or Rung 1–2 lateral)* | Any adult `Age>=18` when `OppCatCareer` rolled (`roll<0.45`) OR `job_hunt` campaign | `MinAge:18, MaxAge:64, AllowRetired:false, AllowIncarcerated:false, RequireNotStudent:true, (RequireUnemployed \|\| MaxCareerRung:2), PickRoleWithRung >= currentRung, Cooldown:9` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `headhunter_pitch` | `opportunities/system.go:219-227`; `commands_education.go:604-617`; `commands_modern.go:1550-1610` | `career` / `stretch` | `Employment/Career` | Any adult `Age>=18` (`0.45<=roll<0.80 \|\| edu<54`) OR `job_hunt` | `MinAge:22, MaxAge:64, RequireEmployed:true, MinCareerRung:1, MaxCareerRung:4, MinReputation:10, AllowRetired:false, AllowIncarcerated:false, PickRoleWithRung > currentRung, Cooldown:12` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `research_fellowship` | `opportunities/system.go:228-230`; `commands_education.go:583-588, 619-630`; `commands_modern.go:1611-1623` | `career` / `dream` | `University/Student` *(or Science Career)* | Adult `Age>=18, roll>=0.80, edu>=54` OR `job_hunt` (even with `edu==10`, no degree!) | `MinAge:21, MaxAge:65, MinEducation:54, (RequireEnrolledDegree \|\| HasDegree(bachelors\|phd) \|\| CareerTrack=="science"), AllowRetired:false, AllowIncarcerated:false, Cooldown:18` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `skill_grant` *(youth & adult)* | `opportunities/system.go:82-104, 234-236`; `commands_modern.go:1508-1520` | `university` / `likely` | `School 6-17` *(youth)* / `Job-Search/Unemployed` *(adult)* | Youth: `Age 10-17` (guaranteed if `NotEnrolled`). Adult: `Age>=18, roll<0.45` | Youth: `MinAge:10, MaxAge:17, Cooldown:9`. Adult: `MinAge:18, MaxAge:58, MaxEducation:75, AllowRetired:false, AllowIncarcerated:false, Cooldown:12` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `uni_scholarship` *(youth & adult)* | `opportunities/system.go:86-89, 237-239`; `commands_modern.go:1521-1540` | `university` / `stretch` | `University/Student` | Youth: `Age 15-17, !NotEnrolled, roll<0.45`. Adult: `Age>=18, (roll<0.80 \|\| edu<52)` — **ZERO student/employment/degree check!** | Youth: `MinAge:17, MaxAge:17, RequireEnrolledSchool:true, OneShot:true`. Adult: `MinAge:18, MaxAge:35, RequireNotStudent:true, RequireSecondaryCompleted:true, MissingDegree(bachelors \|\| phd), (RequireUnemployed \|\| MaxCareerRung:1), AllowRetired:false, AllowIncarcerated:false, Cooldown:24` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `lab_exchange` | `opportunities/system.go:240-243`; `commands_modern.go:1541-1549` | `university` / `dream` | `University/Student` | Adult `Age>=18, roll>=0.80, edu>=52` | `MinAge:19, MaxAge:55, MinEducation:52, (RequireEnrolledDegree \|\| CareerTrack=="science" \|\| HasDegree(phd)), AllowRetired:false, AllowIncarcerated:false, Cooldown:18` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `micro_venture` | `opportunities/system.go:162-183, 246-254`; `commands_education.go:637-649`; `commands_modern.go:1492-1507` | `business` / `likely` | `Job-Search/Unemployed` / `Entrepreneur/Business` | Tick 0 bootstrap (`!hasCareer` dead check at `L133`!) OR any adult `Age>=18` (`roll<microProb`) OR `venture_pitch` | `MinAge:18, MaxAge:65, MaxNetWorthUSD:$250K, MaxCareerRung:2, AllowRetired:false, AllowIncarcerated:false, Cooldown:12` *(fix `L133` to check `car.EmployerID != 0`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `cofounder_pitch` | `opportunities/system.go:255-257`; `commands_education.go:650-662`; `commands_modern.go:1624-1639` | `business` / `stretch` | `Entrepreneur/Business` | Any adult `Age>=18` OR `venture_pitch` | `MinAge:21, MaxAge:62, MinEducation:40, MinReputation:5, RequireNotBankrupt:true, AllowRetired:false, AllowIncarcerated:false, MinLiquidCashWageMult:0.80, Cooldown:15` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `franchise_buyout` | `opportunities/system.go:258-260`; `commands_education.go:663-675`; `commands_modern.go:1640-1669` | `business` / `dream` | `Entrepreneur/Business` | Adult `Age>=18, cash>=5*wage` (organic) OR any adult (`venture_pitch`) | `MinAge:24, MaxAge:68, RequireNotBankrupt:true, AllowIncarcerated:false, MinLiquidCashWageMult:4.0, Cooldown:24` *(remove instant 130% arbitrage on `light`)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `discount_property` | `opportunities/system.go:261-264`; `commands_modern.go:1761-1805` | `business` / `stretch` | `Finance/Markets` | Adult `Age>=18` (`default` fallback when `franchise_buyout` cash gate fails!) | `MinAge:21, MaxAge:85, RequireNotBankrupt:true, AllowIncarcerated:false, MinLiquidCashWageMult:6.0, Cooldown:24` *(do not set `IsPrimary:true` if actor already owns a primary home)* | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `community_project` | `opportunities/system.go:268-269`; `commands_modern.go:1692-1700` | `life` / `likely` | `Family/Relationships` | Any adult `Age>=18` | `MinAge:18, MaxAge:85, MinResidencyMonths:6, AllowIncarcerated:false, Cooldown:15` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `cultural_exchange` | `opportunities/system.go:270-272`; `commands_modern.go:1683-1691` | `life` / `stretch` | `Family/Relationships` / `University/Student` | Any adult `Age>=18` (`roll<0.78 \|\| (edu<48 && rep<25)`) | `MinAge:18, MaxAge:65, AllowIncarcerated:false, MinLiquidCashWageMult:0.25, Cooldown:18` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `expat_posting` | `opportunities/system.go:273-275`; `commands_education.go:585-588, 619-630`; `commands_modern.go:1670-1682` | `life` / `dream` | `Employment/Career` | Adult `Age>=18, (edu>=48 \|\| rep>=25)` OR `job_hunt` if `gregarious`/`charming` (even unemployed!) | `MinAge:23, MaxAge:60, RequireEmployed:true, MinCareerRung:2, RequireNotStudent:true, AllowRetired:false, AllowIncarcerated:false, Cooldown:24` | `CONTEXT BUG` · `MISSING 3-WAY TRADEOFF` · `REPEAT SPAM` |
| `run_campaign` (`job_hunt` / `venture_pitch`) | `internal/sim/commands_education.go:451-691` | Command Spawner | `Job-Search/Unemployed` / `Entrepreneur/Business` | `Age>=18, !Incarcerated`, **NO cooldown**, **NO `Retired` check**, bypasses opportunity eligibility gates | Add `CampaignCooldownTicks = 6`, `AllowRetired:false`, enforce opportunity eligibility filters inside campaign generator | `CONTEXT BUG` · `REPEAT SPAM` |

---

## 2. All Confirmed Context-Mismatch Bugs (Exact File:Line Citations)

### P0 — Active Mechanical Exploits & Broken Economy Invariants

1. **Unpaid Paid-Storylet Choices (Free Clinic / Specialist / Tax Counsel Exploit)**
   - **Citations:** `internal/sim/commands.go:255-299` (`resolveInterruptHandler.Plan`), `internal/sim/commands_modern.go:88-103` (`applyStoryletChoice`), `internal/tui/modals.go:380-446` (`RenderInterruptModal`).
   - **Defect:** `resolveInterruptHandler.Plan` never validates `CostUSD` affordability against the actor's ledger, `RenderInterruptModal` renders paid choices as fully selectable with no `[Need cash]` lock, and `applyStoryletChoice` (`commands_modern.go:99`) discards the error returned by `ws.Ledger.PayWithAutoFX(...)`. A character with `$0` can select `medical_retreat` (`$1,200`), `clinic_retreat` (`$1,500`), `private_specialist` (`$2,200`), or `hire_tax_counsel` (`$5,000`) and receive `-24 Stress` / `+25 Health` / `+5 Credit` for free.

2. **Infinite Stress-Wipe & Infinite Money/Reputation Printer via `run_campaign` + `pass` / `franchise_buyout.light`**
   - **Citations:** `internal/sim/commands_education.go:470-691` (`runCampaignHandler`), `internal/sim/commands_modern.go:1477-1483` (`pass`), `internal/sim/commands_modern.go:1640-1646` (`franchise_buyout.light`).
   - **Defect A (Free Stress Reset):** `run_campaign` (`job_hunt`) costs `$0`, has zero cooldown, adds `+5 Stress` (`commands_education.go:549`), and spawns 3 opportunities. Calling `accept_opportunity` with `choice_id: "pass"` on all 3 reduces stress by `3 * -3 = -9` (`commands_modern.go:1478`), yielding net **`-4 Stress` per cycle on the same tick** indefinitely.
   - **Defect B (Infinite Cash + Rep + Stress Relief):** `run_campaign` (`venture_pitch`) costs `0.10 * scaledWage` (`commands_education.go:491`) and spawns `franchise_buyout` (`Price = 3.5 * scaledWage`, `L635`). Choosing `light` pays `1.75 * scaledWage` (`L1375`, `L1486`) and deterministically transfers `130% = 2.275 * scaledWage` back on the same tick (`L1643-1644`) with `0` stress and `+4 Rep` — net **`+0.425 * scaledWage` profit, `+4 Rep`, and `-1 Stress`** (after passing the other 2 leads) per click with zero cooldown.

3. **`teen_project.build_project` Voids the Age-18 Coming-of-Age Cash Gift**
   - **Citations:** `packs/modern-2026/storylets.yaml:385-396` (`cash_delta_usd: 15000`), `internal/sim/commands_modern.go:96-97`, `internal/systems/household/system.go:807-810`.
   - **Defect:** At Age 18, `household.System` awards `2 * MedianFormalWage` (e.g., `$10,000+` in NYC) **only if `ws.Ledger.Balance(ent.ID, cc.Currency) == 0`** (`household/system.go:807`). Selecting `build_project` at Age 13–17 deposits `$150` into the character's local account, making `Balance > 0` and permanently disqualifying them from the `$10,000` coming-of-age gift.

### P1 — High-Severity Narrative & Context-Eligibility Mismatches

4. **`uni_scholarship` Firing for Working Non-Students, Enrolled Students, PhD Holders, Dropouts & Retirees (Plus Age 15–16 Silent No-Op)**
   - **Citations:** `internal/systems/opportunities/system.go:86-89, 194-205, 232-243`; `internal/sim/commands_modern.go:1521-1540`; `internal/sim/queries.go:2057-2062`.
   - **Defect:**
     - `OppCatUniversity` is sampled uniformly (`1/4` base share) for every adult aged `18–105` regardless of employment (`CareerComponent.EmployerID != 0`), active enrollment (`EnrolledDegree != ""`), held degrees (`Degrees`), retirement (`Retired`), secondary completion (`SecondaryCompleted`), or incarceration (`LegalStatus`).
     - Line `237` (`case roll < 0.80 || edu < 52:`) makes `uni_scholarship` fire **more** often for low-education working adults (`55%` of all `OppCatUniversity` draws when `edu < 52`).
     - On `full` acceptance (`commands_modern.go:1527-1539`), a full-time employee (`45–56` BW) gets auto-enrolled in a `36m`/`48m` degree (`+18–20` BW), triggering instant bandwidth overload and chronic burnout; meanwhile an already-enrolled student or `bachelors`+`phd` holder silently receives no enrollment despite paying `0.20 * wage` (`opportunities/system.go:238`) for a UI card promising *"tuition-free degree enrollment"* (`queries.go:2059`).
     - Youth ages `15–16` can spawn `uni_scholarship` (`opportunities/system.go:86`), yet `commands_modern.go:1527` checks `pc.AgeYears >= 17`, silently dropping the degree enrollment.

5. **`young_adult_crossroads` Firing for Unemployed, Students, Founders, Inmates & Senior Rung 4–5 Executives**
   - **Citations:** `packs/modern-2026/storylets.yaml:446-481`; `packs/modern-2026/locale/en.yaml:492-499`; `internal/systems/events/system.go:258-278`.
   - **Defect:** Title *"Early Career Crossroads"* / body *"A high-visibility stretch project opened up, demanding extra hours for faster growth"* checks only `min_age: 19, max_age: 29`. Fires for unemployed actors (`EmployerID == 0`), full-time students (`EnrolledDegree != ""`), business owners, inmates, and already-promoted Rung 4–5 executives (`staff_engineer`, `principal_architect`, `vp_finance`). With `cooldown_ticks: 48` over 132 ticks, it also repeats up to 3 times.

6. **`personal_relationship_spark` Firing for Married Characters & Incarcerated Inmates**
   - **Citations:** `packs/modern-2026/storylets.yaml:482-517`; `packs/modern-2026/locale/en.yaml:500-507`; `internal/systems/events/system.go:258-278`.
   - **Defect:** Body *"At a local gathering you meet someone who genuinely shares your outlook on life"* and choice `stay_independent` check only `min_age: 20, max_age: 45`. Never inspects `ws.Graph.Outgoing(actor.ID, kernel.RelSpouse)` (fires for married actors with children) or `pc.LegalStatus` (fires in prison), repeats up to 5 times (`cooldown_ticks: 60` over 312 ticks), and creates no actual `RelFriend` edge in `ws.Graph`.

7. **Adult Free Negative-Stress Bugs (`mentor_others`, `elder_legacy`, `community_project`, `lab_exchange`, `cultural_exchange`, `job_offer.light`, `health_scare.public_care`, `bankruptcy_restructure`)**
   - **Citations:**
     - `midlife_reflection.mentor_others`: `packs/modern-2026/storylets.yaml:532-542` (`stress_delta: -4`, up to `-12` w/ traits, `+2 Health, +1 Edu, +8 Rep`, `$0` cost).
     - `elder_legacy`: `packs/modern-2026/storylets.yaml:591-610` (`quiet_retreat` `-8`, `write_memoirs` `-4` + `+2 Health, +3 Edu, +9 Rep`, repeats 7x).
     - `community_project`: `internal/sim/commands_modern.go:1692-1700` (`full` `-2 Stress`, `light` `-4 Stress`, `pass` `-3 Stress` — all 3 choices relieve stress for `$0` cost while granting `+8 Rep, +2 Edu`).
     - `lab_exchange`: `internal/sim/commands_modern.go:1541-1549` (`full` `-2 Stress`, `+10 Edu, +8 Rep`, fires for non-academics).
     - `cultural_exchange`: `internal/sim/commands_modern.go:1683-1691` (`full` `-6`, `light` `-3`, `pass` `-3`).
     - `job_offer.light`: `internal/sim/commands_modern.go:1702-1710` (`Stress -1`, `+4 Rep`, `+MedianWage/3` cash for taking part-time advisory work).
     - `health_scare.public_care`: `packs/modern-2026/storylets.yaml:142-150` (`$0` cost, `-8 Stress, +12 Health`, zero downside).
     - `bankruptcy_restructure.court_plan`: `packs/modern-2026/storylets.yaml:206-214` (`-10 Stress, +2 Health, +2 Edu, +15 Credit`).

8. **School Storylets Firing for Out-of-School Children (`SchoolStatusNotEnrolled`)**
   - **Citations:** `packs/modern-2026/storylets.yaml:297-332` (`child_talent`), `333-370` (`school_friendship`), `409-445` (`teen_exam_prep`); `internal/systems/household/system.go:708-714, 749-758`.
   - **Defect:** None check `pc.SchoolStatus`. In countries with lower enrollment (e.g., Nigeria ~65–72%), children who rolled `SchoolStatusNotEnrolled` still receive *"Your school invites students to join an after-school club"*, *"A classmate is falling behind before final exams"*, and *"Graduation Exams"*. Additionally, `child_curiosity` (`max_age: 6`, `L268`) overlaps into `School 6-17`, and `child_talent.sports_team` ignores `CongLame`.

9. **Global Blindness to `Incarcerated` and `Retired` States Across Events, Opportunities, Legal & Education**
   - **Citations:** `internal/systems/events/system.go:41-153`; `internal/systems/opportunities/system.go:29-142`; `internal/systems/household/system.go:144-182`; `internal/systems/legal/system.go:79-148`; `internal/systems/social/system.go:105-134`.
   - **Defect:**
     - Incarcerated actors (`LegalStatus == LegalStatusIncarcerated`) still receive `windfall_consulting`, `personal_relationship_spark`, `community_recognition`, `stress_overwork_crisis`, `job_offer`, `headhunter_pitch`, `expat_posting`, `cultural_exchange`, `milestone_peers`, and continue ticking university degrees + passing annual final exams (`household/system.go:144-182`).
     - Retired actors (`pc.Retired == true`) still receive `job_offer`, `headhunter_pitch`, `expat_posting`, `uni_scholarship`, `lab_exchange`, `micro_venture`, `cofounder_pitch`, `mentor_referral`, `windfall_consulting`, and `stress_overwork_crisis`.
     - `legal.System` (`legal/system.go:79-148`) lacks `pc.AgeYears >= 18` guard; a wealthy minor (`liquidUSD >= $2M`) accrues compliance risk and faces criminal indictment/custody.

10. **Role-Specific Events & Opportunities Firing for Wrong Career / Life Status**
    - **Citations:** `packs/modern-2026/storylets.yaml:38-82` (`stress_overwork_crisis`), `215-237` (`mentor_referral`), `238-260` (`windfall_consulting`), `554-576` (`community_recognition`); `internal/systems/opportunities/system.go:208-275`; `internal/sim/commands_education.go:583-588`; `internal/domain/modern/education.go:395-434`.
    - **Defect:**
      - `stress_overwork_crisis` (*"Executive Exhaustion"* / *"delegate duties"*) fires for unemployed, entry-level retail clerks, and students.
      - `windfall_consulting` (*"regional client offered a quick advisory mandate"*) fires for actors with `Education == 0` and no job.
      - `community_recognition` fires for actors with `Reputation < 0`, active bankruptcy, or `ResidencyMonths < 12`.
      - `expat_posting` fires for unemployed actors, students, and retirees (and in `job_hunt` campaign for any `gregarious`/`charming` character regardless of job/education).
      - `research_fellowship` and `lab_exchange` fire for non-academics/non-students; in `job_hunt` campaign, `research_fellowship` spawns even with `Education == 10` and no degrees (`commands_education.go:583`).
      - `PickOpportunityRole` (`education.go:395-434`) ignores current `career.Rung` and `MonthlySalary`, pitching Rung 3 roles to Rung 5 executives.
      - `discount_property` (`12 * scaledWage`) is the `default:` fallback in `OppCatBusiness` (`opportunities/system.go:261-264`), so broke actors failing `cash >= 5*scaledWage` (`L258`) get spammed with unaffordable real estate deals.

### P2 — System Logic, Scaling & Projection Discrepancies

11. **Dead `!hasCareer` Check on Tick-0 Bootstrap & Stale Career Fields on Job Loss**
    - **Citations:** `internal/sim/bootstrap.go:543`; `internal/systems/opportunities/system.go:133, 162`; `internal/systems/career/system.go:49-52, 227-232`.
    - **Defect:** `SpawnCharacter` attaches an empty `CareerComponent{}` (`EmployerID == 0`), so `_, hasCareer, _` at `opportunities/system.go:133` is always `true`, making `!hasCareer` at `L162` dead code. On `EventFirmBankrupt`, `career/system.go:49-52` clears `EmployerID` but leaves `Rung`, `BaseMonthlySalary`, `CareerDefID`, `SectorID`, `TrackID` populated; `laid_off` (`L227-232`) leaves `CareerDefID`/`SectorID`/`TrackID` populated.

12. **Liquid-Cash-Only Net-Worth Checks & Reserve-Currency-Only Guardrail / Bankruptcy Checks**
    - **Citations:** `internal/systems/events/system.go:62, 304-322`; `internal/systems/household/system.go:534, 586-602`; `internal/systems/legal/system.go:179-190`; vs `internal/sim/bootstrap.go:795-883`.
    - **Defect:**
      - `autopilot_guardrail` (`events/system.go:62`) checks `ws.Ledger.Balance(actor.ID, kernel.ReserveCurrency) == 0`, triggering falsely on any arrears for non-USD residents holding abundant local currency (`EUR`/`JPY`/`SGD`/`TRY`/`NGN`).
      - `household.checkBankruptcy` (`household/system.go:534`) checks only residence currency + `USD`, ignoring other currency holdings.
      - `events.estimateNetWorthUSD` (`events/system.go:304-322`) and `household.checkCapitalVisibility` (`household/system.go:586-602`) count liquid cash only (ignoring stocks, bonds, properties, businesses), AND duplicate `$2M` tax-audit triggers on the same actor.

13. **Soft-Cap Bypass, Non-CPI-Scaled Storylet Cash, `max_age` Biotech Truncation & `applyAmbientChoice` Trait-Stress Omission**
    - **Citations:** `internal/sim/commands_modern.go:79-80, 95, 1495-1764`; `internal/systems/events/system.go:245, 280-302`; `internal/sim/commands_techwaves.go:20`; `packs/modern-2026/storylets.yaml:9, 45, 90, 135, 167, 199, 561, 584`.
    - **Defect:**
      - Storylets and opportunities write raw `+Education`/`+Reputation` directly to `BaseStats`, completely bypassing `modern.ApplySoftCapGain` (`aptitude.go:82-87`).
      - `CashDeltaUSD` on storylets multiplies only by `FXRates` (missing `CPIIndex / RedenomFactor`), making `$1,800` consulting an 11-month windfall in Lagos and pennies after 40 years of inflation.
      - `applyAmbientChoice` (`events/system.go:280-302`) never calls `EffectiveChoiceStressDelta`.
      - Hardcoded `max_age: 80/98/100/105` silently disables adult/elder/health storylets for biotech-extended characters (up to Age `125`).
      - `world_inflation_hit`/`world_boom_hit`/`world_recession_hit` (`events/system.go:157`) fire for ages `14–17` who have `$0` living costs and no job.

14. **UI/Catalog Lies, Misrouted Chronicle Category & Zero-Cooldown Rival Spam**
    - **Citations:**
      - `internal/sim/queries.go:2041-2042` vs `internal/sim/commands_modern.go:1510-1520`: `skill_grant` UI promises `+8`/`+4` Edu vs actual `+5`/`+2.5` (adult) and `+3`/`+1.5` (youth).
      - `internal/sim/queries.go:1348-1350` & `docs/design/EVENTS_CATALOG.md:28` vs `internal/systems/legal/system.go:24, 165-177`: `tax_enforcement_hearing` UI/doc claims `25% offshore / min $25,000` vs actual `12% offshore + 1.5% liquid / min $15,000` (cap `35%`).
      - `internal/sim/queries.go:2071` vs `internal/sim/commands_modern.go:1584`: `headhunter_pitch` UI hardcodes `"1.35x median salary"` vs actual `max(cdef.WageMult, 1.25)`.
      - `packs/modern-2026/locale/en.yaml:109` vs `internal/sim/commands_modern.go:48-104`: `burnout_warning.rest_unpaid` promises Focus switch and unpaid rest, yet mutates neither `ws.Focus` nor cash.
      - `docs/design/EVENTS_CATALOG.md:40, 62-65` vs `storylets.yaml:409-414` & `household/system.go:156-164, 859-868`: Catalog lists wrong ID/cooldown (`teen_exams`/`48m` vs `teen_exam_prep`/`36m`), wrong school exam deltas (`+2`/`+3` vs `+3`/`+4`), and nonexistent weighted uni exam `+2 Edu`.
      - `internal/systems/accounting/system.go:205` & `internal/sim/queries.go:1328`: `contract_default` logs under `"macro"` and is routed to World News even for the player's own mortgage/childcare default.
      - `internal/systems/business/system.go:177-186`: `rival_reaction` expires at `T+6` and immediately re-triggers on the same tick `T+6` with zero cooldown.
      - `internal/sim/commands_modern.go:1647-1667`: `franchise_buyout.full` creates a `KindBusiness` without `RelLocatedIn` edge and deposits payment to `HHPoolID` rather than business seed capital.

---

## 3. 3-Way Choice & Stress-Rebalance Audit

### Design Contract (`v0.10.1` Standard)
Every interactive storylet and opportunity must implement 3 distinct archetypes:
1. **Constructive (`constructive`)**: Meaningful stabilization or durable progression paired with a **real cost** (cash, stress, health/stamina, reputation, or bandwidth). Productive/ambitious/mentoring/civic leadership work **increases Stress (`> 0`)**; only explicit rest/recovery/treatment choices may apply negative stress, and only by paying cash, reputation, or time/career friction.
2. **Neutral / Drift (`neutral`)**: Unconditional `$0` safe option (prevents soft-locks); minimal immediate shift with mild opportunity cost or drift (`Stress 0` or `+1..+2`; **never** free negative stress on opportunities).
3. **Reckless (`reckless`)**: Short-term cash, reputation, inertia, or stress suppression traded against steep Health/Stress wear, Burnout escalation, ComplianceRisk, Credit damage, or negative-event hazard.

### 3.1 Pack Storylets & Interactive System Interrupts (19 Items)

| Event ID | Current Choices & Violations | Proposed Rebalanced 3-Way Choice Spec (Constructive / Neutral / Reckless) |
| :--- | :--- | :--- |
| `stress_insomnia` | 2 choices (`scale_back`: `-12 Str, +3 HP, -1 Rep`; `push_through`: `+6 Str, -2 HP, +2 Rep`). Missing Neutral; trivial cost on `-12 Str` (up to `-20` w/ traits). | 1. **`scale_back`** *(constructive)*: `Str -8, HP +3, Rep -3` (Aff: `cautious,content`; Conf: `ambitious`)<br>2. **`sleep_aids_routine`** *(neutral)*: `Cost $150` or free light drift `Str +1, HP -1` *(keep free `$0` neutral: `Str +1, HP -1`)*<br>3. **`push_through`** *(reckless)*: `Str +8, HP -4, Rep +3` + burnout hazard flag (Aff: `ambitious,diligent`; Conf: `relaxed,content`) |
| `burnout_warning` | 3 choices, but 2 recovery + 1 reckless; no neutral; `rest_unpaid` costs `$0` & doesn't switch Focus; `clinic_retreat` ($1,500) ungated. | 1. **`clinic_retreat`** *(constructive, gated on cash)*: `Cost $1,500, Str -22, HP +8` (sets Focus -> `recover`)<br>2. **`rest_unpaid`** *(neutral/safe `$0`)*: `Str -10, HP +3, Rep -4` + sets `ws.Focus = FocusRecover`<br>3. **`ignore_push_on`** *(reckless)*: `Str +8, HP -5, Rep +2` + adds `+2` `StrainLevel` (escalates Chronic Burnout) |
| `stress_overwork_crisis` | 3 choices, 2 recovery + 1 reckless; `$1,200` retreat is cheaper than `burnout_warning`'s `$1,500`; fires for non-executives; ungated paid option. | 1. **`medical_retreat`** *(constructive, gated)*: `Cost $2,500, Str -24, HP +10, Rep -1`<br>2. **`delegate_sabbatical`** *(neutral/safe `$0`)*: `Str -12, HP +3, Rep -5` + sets `ws.Focus = FocusRecover`<br>3. **`push_through_crisis`** *(reckless)*: `Str +10, HP -7, Rep +4` + forces `ChronicBurnout = true` |
| `health_scare` | 2 choices; `public_care` gives free `-8 Str, +12 HP` with zero downside; missing reckless; `private_specialist` ungated. | 1. **`private_specialist`** *(constructive, gated)*: `Cost $2,200, Str -6, HP +24`<br>2. **`public_care`** *(neutral/safe `$0`)*: `Str +2, HP +10, Rep -1` *(wait-time stress & modest recovery)*<br>3. **`ignore_symptoms`** *(reckless, `$0`)*: `Str -2, HP -10` + sets `health_neglect` debuff (`+50%` health wear for `12m`) |
| `tax_audit_notice` | 2 choices (`self_file`, `hire_tax_counsel`); missing reckless; paid choice ungated; `$2M` liquid-only trigger. | 1. **`hire_tax_counsel`** *(constructive, gated)*: `Cost $5,000, Str +2, Rep +2, Credit +5`<br>2. **`self_file`** *(neutral/safe `$0`)*: `Str +12, HP -2, Edu +1, Rep -3, Credit -10`<br>3. **`stonewall_delay`** *(reckless, `$0`)*: `Str +4, Rep -5, Credit -15` + `ComplianceRisk +20` |
| `bankruptcy_restructure` | 1 choice (`court_plan`: `-10 Str, +2 HP, +2 Edu, -2 Rep, +15 Credit`). Single-choice modal; free stress wipe! | 1. **`court_plan`** *(constructive, `$0`)*: `Str +4, Edu +2, Rep -5, Credit +10` *(disciplined budget)*<br>2. **`minimal_compliance`** *(neutral, `$0`)*: `Str +2, Rep -3, Credit +0`<br>3. **`hide_assets_gamble`** *(reckless, `$0`)*: `Cash +$1,000 (CPI-scaled), Str +6, Rep -10, Credit -25, ComplianceRisk +25` |

---

## 4. Locked `v0.10.1` Requirements: Trait Privacy, Probabilistic Acquisition & 3-Way Parity

Matches [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) (`v0.10.1` milestone). All code paths below preserve deterministic `ws.RNG` execution, bilingual `en`/`ru` `packcheck` parity, and zero third-party terminology.

### 4.1 Hide Granted Trait Spoilers (`FormatInterruptChoiceEffects`)
- **Current Defect:** `Engine.FormatInterruptChoiceEffects` (`internal/sim/queries.go:1558-1565`, rendered by `internal/tui/modals.go:573`) appends `"Trait: <name>"` / `"Черта: <name>"` whenever `ch.GrantTrait != ""`, turning narrative choices into deterministic trait-selection menus.
- **Required Change:**
  1. Remove the `if ch.GrantTrait != ""` formatting block from `FormatInterruptChoiceEffects` (`internal/sim/queries.go:1558-1565`). Choice previews display only immediate observable deltas (`Cost`/`Cash`, `Health`, trait-adjusted `Stress`, `Education`, `Reputation`, `Credit`) and never reveal candidate trait grants or roll probabilities.
  2. Retain `modern.EffectiveChoiceStressDelta` (`queries.go:1550`) for traits the actor **already owns** so existing personality friction remains transparent.
  3. Surface newly acquired traits **post-resolution only** via a bilingual Chronicle entry (`ctx.RecordChronicle` using a `TextRef` key, e.g., `modern.chron.trait_gained`) and the `[i]` Character Dossier once a grant succeeds.
  4. Update `internal/sim/queries_test.go` and `internal/sim/aptitude_integration_test.go` to assert that `FormatInterruptChoiceEffects` omits `"Trait:"` / `"Черта:"` and trait labels for both `en` and `ru`.

### 4.2 Probabilistic Trait Acquisition (`TraitGrantChance`)
- **Schema Extension (`internal/domain/modern/defs.go:87-100`):** Add `TraitGrantChance float64` (`yaml:"trait_grant_chance,omitempty" json:"trait_grant_chance,omitempty"`) to `StoryletChoiceDef`.
- **Execution Semantics (`internal/sim/commands_modern.go:99-102`):**
  - When `hasPC && chosen.GrantTrait != ""` and `!modern.HasTrait(pc.Traits, chosen.GrantTrait)`:
    - Resolve `chance := chosen.TraitGrantChance`; if `chance <= 0`, fall back to a non-deterministic default (`0.40`).
    - Draw strictly from the simulation PRNG (`ws.RNG.Float64() < chance`; never `math/rand` global state) so runs remain 100% bit-exact under fixed seeds.
    - On success, apply `modern.AddPersonalityTrait(pc.Traits, chosen.GrantTrait, 4)` and emit the post-resolution Chronicle notification only if `pc.Traits` actually changed (respecting opposing-axis replacement and the 4-trait cap).
  - Recommended pack calibration in `packs/modern-2026/storylets.yaml`: `trait_grant_chance: 0.35`–`0.50` on formative childhood/youth beats and `0.25`–`0.35` on adult inflection choices (never `1.0` on repeatable events).
- **Static Validation (`packs/packcheck.go`, `checkCareersAndStorylets`):**
  - Reject `TraitGrantChance < 0` or `TraitGrantChance > 1.0`.
  - Reject `TraitGrantChance > 0` when `GrantTrait == ""`.
  - Verify every non-empty `GrantTrait` resolves to valid `en` and `ru` keys under `modern.trait.<id>`.

### 4.3 Reckless & Negative Childhood Outcomes (`Ages 2–17`)
Aligned with the locked Fast-Paced Formative Montage (`0–5` in 1–2 beats; `6–17` in non-repeating 3-way dilemmas), every youth storylet (`OneShot: true`) must include a genuine reckless/negative outcome with durable academic, health, or social downsides (feeding into `EvaluateEarnedTraits` negative axes `uneducated`, `unhealthy`, `reclusive`, `lazy`, `anxious` and university admissions) instead of positive-sum or free-stress-relief slacking options:

| Storylet ID (`storylets.yaml`) | Current Childhood Gap | Locked `v0.10.1` 3-Way Spec (`Constructive` / `Neutral` / `Reckless-Negative`) |
| :--- | :--- | :--- |
| `child_curiosity` (`2–5`) | 3 choices, all mild/positive; `daydream` gives free `Str -3` + `content`. | 1. `explore_books` *(constructive)*: `Str +2, HP -1, Edu +3, Rep +1` (`curious`, `0.45`)<br>2. `daydream` *(neutral `$0`)*: `Str 0, Edu -1` (`content`, `0.35`)<br>3. `reckless_stunt` / reworked `outdoor_play` *(reckless)*: `Str +2, HP -5, Edu -2, Rep -2` (`risk_taker`, `0.45`) *(or physical scrape/reprimand cost)* |
| `child_talent` (`6–11`) | 3 choices, but `skip_clubs` rewards slacking with `Str -4, HP +1`; `sports_team` ignores `CongLame`. | 1. `science_club` *(constructive)*: `Str +4, HP -1, Edu +3, Rep +2` (`diligent`, `0.45`)<br>2. `sports_team` *(neutral/athletic, guarded for `CongLame`)*: `Str +2, HP +4, Edu -1, Rep +2` (`gregarious`, `0.40`)<br>3. `skip_clubs` *(reckless-negative)*: `Str +1, HP -1, Edu -3, Rep -3` (`relaxed`, `0.40`) |
| `school_friendship` (`8–14`) | Only 2 choices (`help_classmate` has free `Str 0`); missing reckless/negative 3rd option. | 1. `help_classmate` *(constructive)*: `Str +2, Edu +2, Rep +5` (`empathetic`, `0.45`)<br>2. `solo_study` *(neutral)*: `Str +3, Edu +3, Rep -1` (`calculating`, `0.35`)<br>3. `bully_or_ditch` *(reckless-negative)*: `Str +2, Edu -2, Rep -6` (`risk_taker`, `0.40`) |
| `teen_project` (`13–17`) | Only 2 choices; `hang_out` is free positive-sum (`Str -5, HP +4, Edu +1, Rep +4`); `build_project` voids Age-18 gift (`household/system.go:807`). | 1. `build_project` *(constructive)*: `Cash +$150` *(without voiding Age-18 gift)*, `Str +6, Edu +3, Rep +4` (`ambitious`, `0.45`)<br>2. `hang_out` *(neutral)*: `Str -1, HP +1, Edu -1, Rep +1` (`relaxed`, `0.35`)<br>3. `cut_corners_hustle` *(reckless-negative)*: `Cash +$250, Str +5, HP -3, Edu -3, Rep -5` (`risk_taker`, `0.45`) |
| `teen_exam_prep` (`16–17`) | 3 choices, but `wing_it` grants free `Str -4, HP +2` for blowing off graduation exams. | 1. `intensive_prep` *(constructive-hard)*: `Str +14, HP -3, Edu +5, Rep +3` (`diligent`, `0.45`)<br>2. `balanced_prep` *(neutral-steady)*: `Str +5, HP -1, Edu +2, Rep +1` (`cautious`, `0.40`)<br>3. `wing_it` *(reckless-negative)*: `Str +2, HP -1, Edu -4, Rep -4` (`relaxed`, `0.45`) |

### 4.4 3-Way Storylet Parity Across Remaining 1–2 Choice Storylets
As of `v0.8.1`, `7` of `18` pack storylets have 3 choices (`stress_overwork_crisis`, `burnout_warning`, `health_scare`, `tax_audit_notice`, `child_curiosity`, `child_talent`, `teen_exam_prep`). The remaining **11 pack storylets (4 single-choice, 7 two-choice)** plus the **`tax_enforcement_hearing` system interrupt** must reach full 3-way (`Constructive / Neutral / Reckless`) parity in `v0.10.1`:

| Event ID | Current Choice Count | Locked `v0.10.1` 3-Way Parity Requirement |
| :--- | :---: | :--- |
| `bankruptcy_restructure` | `1` | Expand per Table 3.1: `court_plan` *(constructive)* / `minimal_compliance` *(neutral `$0`)* / `hide_assets_gamble` *(reckless)*. |
| `mentor_referral` | `1` *(ambient)* | Promote to interactive 3-way (`RequireEmployed && MaxCareerRung:3`): `commit_mentorship` *(constructive: `Str +3, Edu +3, Rep +4`)* / `polite_thanks` *(neutral `$0`: `Str 0, Rep +1`)* / `dismiss_advice` *(reckless `$0`: `Str -1, Rep -4`)*. |
| `windfall_consulting` | `1` *(ambient)* | Promote to interactive 3-way (`(RequireEmployed && MinCareerRung:2) \|\| RequireBusinessOwner`): `deliver_thoroughly` *(constructive: CPI-scaled cash, `Str +6, Edu +1, Rep +3`)* / `decline_mandate` *(neutral `$0`: `Str 0`)* / `overpromise_rush` *(reckless: `1.4x` CPI-scaled cash, `Str +8, HP -3, Rep -5`)*. |
| `community_recognition` | `1` *(ambient)* | Promote to interactive 3-way (`MinReputation:20, MinResidencyMonths:24`): `host_civic_talk` *(constructive: `Str +4, Rep +6`)* / `accept_modestly` *(neutral `$0`: `Str +1, Rep +2`)* / `self_promote_cashin` *(reckless: minor CPI-scaled cash, `Str +2, Rep -5`)*. |
| `stress_insomnia` | `2` | Expand per Table 3.1: `scale_back` *(constructive)* / `light_routine` *(neutral `$0`)* / `push_through` *(reckless)*. |
| `school_friendship` | `2` | Add 3rd reckless-negative childhood choice (`bully_or_ditch`) per Section 4.3. |
| `teen_project` | `2` | Add 3rd reckless-negative teen choice (`cut_corners_hustle`) & remove positive-sum `hang_out` per Section 4.3. |
| `young_adult_crossroads` | `2` | Gate `OneShot:true, RequireEmployed:true, MaxCareerRung:2, RequireNotStudent:true`; rebalance `protect_balance` to neutral `$0` (`Str 0, HP +1`), keep `stretch_role` constructive (`Str +6, Edu +3, Rep +5`, CPI-scaled bonus), add `overcommit_shortcuts` *(reckless: higher cash, `Str +10, HP -4, Rep -3`)*. |
| `personal_relationship_spark` | `2` | Gate `RequireMaritalStatus:"single"`; make `invest_time` constructive (`Str +2, Rep +5` + `RelFriend` edge), `stay_independent` neutral (`Str 0, Edu +2`), add `burn_bridge_fling` *(reckless: `Str -1, Rep -4`, probabilistic `calculating`/`introverted`)*. |
| `midlife_reflection` | `2` | Gate `OneShot:true, AllowRetired:false`; remove free `-4 Str` on `mentor_others` (constructive `Str +3, Edu +1, Rep +6` or `reinvent_skills` `Str +5, Edu +6`), add `stay_the_course` *(neutral `$0`: `Str +1`)* and `impulsive_pivot` *(reckless: `Str +6, HP -3, Rep -6`, probabilistic `risk_taker`)*. |
| `elder_legacy` | `2` | Gate `OneShot:true, MinAge:65, MaxAge:0`; make `write_memoirs` constructive (`Str +3, Edu +2, Rep +7`), `quiet_retreat` neutral (`Str -4, HP +3, Rep -1` explicit rest trade-off), add `stubborn_overexertion` *(reckless: `Str +6, HP -5, Rep -4`)*. |
| `tax_enforcement_hearing` *(system)* | `2` | Add 3rd option (`deferred_installment_plan` neutral or `stall_asset_freeze` reckless) in `internal/systems/legal` + `internal/sim/commands_legal.go` and align UI fine formula (`queries.go:1486-1488`). |

### 4.5 Static & Runtime Verification Contract (`v0.10.1`)
- **`packs/packcheck.go`:** Enforce `len(st.Choices) == 3` on every critical/interactive pack storylet, `>= 1` unconditional `CostUSD == 0` choice, `TraitGrantChance in [0, 1]`, valid `modern.trait.<id>` locale keys, and `en`/`ru` parity across all new choice labels and post-resolution Chronicle keys.
- **Automated Tests (`make check`):**
  - `FormatInterruptChoiceEffects` unit tests assert zero `"Trait:"` / `"Черта:"` leakage on all trait-granting storylets (`en` and `ru`).
  - Deterministic seeded tests verify `TraitGrantChance` respects `ws.RNG`, never mutates traits when the roll misses, skips duplicate rolls when already owned, and produces empirical grant rates within tolerance of configured YAML probabilities.
  - Youth storylet tests verify reckless/negative choices apply negative `Edu`/`HP`/`Rep` deltas without free stress wipes and preserve `TestDeterminism -count=5` + `Ledger.VerifyConservation()`.

### 4.6 Additional Locked `v0.10.1` Deliverables
Matches [`docs/architecture/ROADMAP.md`](../architecture/ROADMAP.md) (`v0.10.1`, RTM #9, #33, #61):

1. **`expat_posting` Foreign-Country City Selection (`internal/systems/opportunities/system.go:372`, `internal/sim/commands_education.go:868`):**
   - Must select a deterministic promoted city (or deterministic fallback city when only one country is promoted) whose `CountryID != pc.ResidenceCountryID` (never `pc.ResidenceCityID` or another domestic city inside `pc.ResidenceCountryID`).
2. **State-Aware Non-Working Character Status in `[1] Life` (`internal/tui/desk.go:53-81`, `internal/sim/queries.go:278-360`):**
   - Replace the hardcoded `"Looking for work"` / `"В поиске работы"` fallback for adults (`Age >= 18`) when unemployed and not enrolled full-time with deterministic priority statuses:
     1. `Retired` (`pc.Retired == true`)
     2. `Incarcerated` (`pc.LegalStatus == LegalStatusIncarcerated`)
     3. `Business Owner` (`OwnedBusinessCount > 0`)
     4. `Actively Looking for Work` (`JobSearchActive == true`)
     5. `Financial Hardship / Struggling` (active bankruptcy `Tick < BankruptUntilTick` or acute cash/arrears distress: `CashLocal <= 0 && HasArrears`)
     6. `Financially Independent / Living on Savings` (high liquid/NW runway or passive income coverage while `!JobSearchActive`)
     7. `Between Jobs / Not Seeking Work` (all other non-working adults with `JobSearchActive == false`).
3. **Wave-Paced Storyteller Director (`Calm / Balanced Wave / Intense`):**
   - Wire `StorytellerPreset` (persisted in `internal/config/config.go:37` & `settings_modal.go`) into `LaunchOptions` and `WorldState.StorytellerPreset` (`omitempty`, default `"balanced"`).
   - Modulate global storylet cooldown gap & wave spawn intensity in `internal/systems/events` and `internal/systems/opportunities` (`calm`: slower/gentler waves; `balanced`: default wave cadence; `intense`: shorter cooldowns & higher wave cadence), strictly deterministic across headless/balance/replay runs.
4. **Driver's License Exam, Car Gate & Traffic Fines (`drivers_license`):**
   - Add `drivers_license` credential to `packs/modern-2026/items.yaml` (`category: "credential"`, `granted_tags: ["drivers_license"]`, `jurisdiction_scoped: true`, `base_price: 35000`, `exam_base_odds: 0.82`, age `18+`, no university degree required, EN/RU locale keys).
   - Gate `commuter_car` purchase on holding `drivers_license` (`required_cred_tags: ["drivers_license"]`; update `internal/sim/queries_test.go:248` and affected tests accordingly).
   - Add a 3-way `traffic_citation` storylet (`packs/modern-2026/storylets.yaml` + EN/RU locale keys) strictly gated on owning `commuter_car` or holding `drivers_license`.
