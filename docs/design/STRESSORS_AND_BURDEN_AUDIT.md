# Worldline Stressors, Concurrent Overload & Grief Model Specification

- **Audit Baseline:** `SimVersion = "0.8.1"` (`main`, `/home/dolf/Projects/dolfbarr/worldline`)
- **Roadmap Alignment:** `v0.8.2` – `v0.19.2` (`docs/architecture/ROADMAP.md`)
- **Balance Contract:** `docs/design/BALANCE_METHODOLOGY_RESEARCH.md` (Part 3 KPI Envelopes & Part 4 Locked Decisions #1–#6)
- **Architectural Constraints:** Zero `internal/kernel` rewrites, strict acyclic package DAG (`internal/systems/*` never import each other; cross-system propagation runs exclusively over `kernel.EventBus`), 100% bit-exact determinism (zero unsorted map iteration, zero global `math/rand`), exact 128-bit `kernel.Amount` SFC ledger conservation, and language-agnostic `kernel.TextRef` provenance.

---

## 1. Executive Summary & Live `v0.8.1` Codebase Audit

A line-by-line audit of `internal/systems/{household,business,career,social,legal,accounting,events,agents,markets}` and `internal/sim/commands_*.go` confirms why playtesters experience near-zero stress equilibrium while simultaneously holding full-time jobs, operating multiple profitable businesses, raising children, and surviving major financial or family shocks.

### 1.1 Root-Cause Inventory of Verified `v0.8.1` Defects

| # | Defect / Exploit | Exact Live Code Location | Observed Broken Behavior |
| ---: | :--- | :--- | :--- |
| 1 | **Zero Adult Work/Ownership Ambient Stress** | `internal/systems/household/system.go:418-429` | `ambientStress` is non-zero **only** for school-age youth (`8..18`) and enrolled degree students (`14.0`). Employed adults and business owners have `ambientStress == 0.0`, so under-cap stress decays continuously toward `0`. |
| 2 | **GM-Managed Businesses Consume `0 BW`, `0 Stress`, AND Inflate Revenue** | `internal/systems/household/system.go:369-372`, `internal/systems/business/system.go:217-236`, `internal/sim/commands_business.go:75-89` | `computeBandwidth` ignores businesses where `fc.HasGM == true` (`0 BW`, unlimited count). Worse, `business/system.go:218-236` adds `gmPay = 1.6 * scaledWage` **into `payroll` before computing `revenue = payroll * revMult`** (`revMult >= 1.15`, up to `3.20`). Hiring a GM simultaneously removes `22 BW` and **increases EBITDA** rather than acting as SG&A overhead. |
| 3 | **Self-Managed Cap Bypass & No Job+Business Conflict** | `internal/sim/commands_business.go:75-89, 272-337`, `internal/sim/commands_modern.go:1023-1284`, `internal/systems/career/system.go:215-362, 455-456` | Neither `start_business` nor `apply_job` checks dual commitments. `setBusinessLeversHandler.Plan` never enforces the `selfManaged <= 2` cap when flipping `HasGM: true -> false`. A full-time SWE (`46 BW`) + 1 self-managed business (`22 BW`) + Base (`15`) + Modest (`5`) + `FocusRecover` (`5`) totals **`93 BW <= 100 Cap`** (`0` overload, stress drains to `0`, and `FocusRecover` at `career/system.go:455-456` is a no-op with zero performance decay). Player firms never suffer owner-burnout drag, rival-reaction stress, or bankruptcy (`agents/system.go:189` excludes `fc.PlayerOwned`). |
| 4 | **Dependent Children Consume `0 BW`, `0 Stress`, and Act as Free Stress Relief** | `internal/sim/commands_social.go:406-410, 502-518`, `internal/systems/household/system.go:281-377`, `internal/systems/social/system.go:95-119` | `have_child` creates one static, non-CPI-indexed `0.18 * MedianWage` contract for 216 ticks regardless of age, inflation, relocation, or sibling count. `computeBandwidth` never queries `RelChild` (`0 BW`). Because children spawn with `Strength: 90 >= 60`, `social/system.go:112-118` grants `-0.15/mo` stress relief per child (capped at `-0.6/mo`), making 4 newborns a passive stress sink. |
| 5 | **Zero Bereavement Shock, Grief Decay, or Death Notification** | `internal/systems/household/system.go:926-945`, `internal/domain/modern/events.go:6-16`, `internal/systems/social/system.go:105-108` | When any non-active NPC (`RelChild`, `RelSpouse`, `RelParent`, `RelSibling`, `RelGrandparent`, `RelFriend`) reaches `Health <= 0` or `maxAgeYears`, `household/system.go:927` sets `ent.Alive = false` and emits **no** `EventBus` event, **no** Chronicle entry, and **`+0` Stress**. `social/system.go:106-108` silently skips dead contacts. |
| 6 | **Zero Stress on Foreclosure, Bankruptcy, Relocation, Audit Fee, or Market Crash** | `internal/systems/accounting/system.go:132-224`, `internal/systems/household/system.go:605-740`, `packs/modern-2026/storylets.yaml:214-236`, `internal/sim/commands_modern.go:1421-1472` | `accounting.handleDefault` (missed mortgage/foreclosure) never imports `statStress`. `checkBankruptcy` adds `+0` Stress, and `bankruptcy_restructure` **subtracts `-10` Stress** (`storylets.yaml:232`). Upkeep shortfall (`household/system.go:608`) adds `+1.2/mo` while keeping unpaid `Luxury` (`-0.35`) + passive (`-0.4`) + social (`-0.6`) = net `-0.15/mo`. Relocation (`commands_modern.go:1421`) and `checkCapitalVisibility` (`household/system.go:719`) add `+0` Stress. |
| 7 | **Incarceration `FocusRecover` Exploit** | `internal/systems/legal/system.go:51-76`, `internal/systems/household/system.go:441-443` | Prison strips employment (`legal/system.go:67`), dropping `BandwidthUsed` to `~25 <= 100`. Prison adds `+1.5/mo` Stress (`legal/system.go:69`), while `FocusRecover` subtracts `-(1.5 + 0.015*S)/mo` and social support subtracts `-0.6/mo`, allowing prisoners to relax to `0` Stress. |
| 8 | **Dead `ModifierStack` Entries on `core:stat:stress` & `core:stat:health`** | `packs/modern-2026/items.yaml:38, 50, 177`, `internal/sim/commands_techwaves.go:164-172`, `internal/sim/queries.go:777-778`, `internal/systems/household/system.go:381-382`, `internal/systems/events/system.go:58-59`, `internal/sim/engine.go:223-224` | `commuter_car` (`-4 Stress`), `solar_backup` (`-6 Stress`), `health_plan_plus` (`+8 Health`), and `biotech_therapy` write `ModifierStack` records that no simulation system or HUD query evaluates (all read raw `ent.BaseStats` directly). |

---

## 2. Empirical Foundations & Theoretical Model

Worldline models stress as a **2-channel transactional allostatic load system** grounded in four primary empirical frameworks:

1. **Transactional Stress & Allostatic Load** — [Lazarus & Folkman (1984)](https://link.springer.com/book/9780826141910) define psychological stress as environmental demand exceeding appraised coping capacity; [McEwen (1998, *NEJM*, DOI: `10.1056/NEJM199801153380307`)](https://doi.org/10.1056/NEJM199801153380307) formalizes chronic unmanaged load as physiological wear ("allostatic overload"). In Worldline, **Channel 1 (Chronic Load)** sets an explicit `AmbientStressTarget` plus non-linear monthly accumulation whenever `BandwidthUsed > BandwidthCap`.
2. **Occupational Long Hours & Burnout** — WHO ICD-11 code **QD85** ([WHO 2019](https://www.who.int/news/item/28-05-2019-burn-out-an-occupational-phenomenon-international-classification-of-diseases)) defines burnout as unmanaged chronic workplace stress causing exhaustion and reduced professional efficacy. The WHO/ILO global meta-analysis ([Pega et al. 2021, *Environment International*, DOI: `10.1016/j.envint.2021.106595`](https://doi.org/10.1016/j.envint.2021.106595)) establishes `>= 55 hours/week` as a steep cardiovascular inflection (`+35%` stroke risk, `+17%` ischemic heart disease mortality, `745,000` annual deaths globally), directly calibrating Worldline's `BandwidthCap = 100` (`~50–55 productive+admin hrs/wk`) convex overload curve and sustained-strain health wear.
3. **Acute Life-Event Scaling & Grief Decay** — The Social Readjustment Rating Scale ([Holmes & Rahe 1967, *J. Psychosom. Res.*, DOI: `10.1016/0022-3999(67)90010-4`](https://doi.org/10.1016/0022-3999(67)90010-4)) anchors relative event severity in Life Change Units (LCU: Death of spouse `100`, Divorce `73`, Marital separation `65`, Jail term `63`, Death of close family member `63`, Personal injury/illness `53`, Fired at work `47`, Business readjustment `39`, Gain of new family member `39`, Financial state change `38`, Death of close friend `37`, Foreclosure `30`, Trouble with boss `23`, Residence change `20`). Temporal grief trajectories follow the Yale Bereavement Study ([Maciejewski et al. 2007, *JAMA*, DOI: `10.1001/jama.297.7.716`](https://doi.org/10.1001/jama.297.7.716); peaking months `1–6`, subsiding over `6–24` months) and prospective resilience/chronic-grief curves ([Bonanno et al. 2002, *JPSP*, DOI: `10.1037/0022-3514.83.5.1150`](https://doi.org/10.1037/0022-3514.83.5.1150)).
4. **Parental Time, Sleep & Economic Burden** — Longitudinal German SOEP data ([Richter et al. 2019, *Sleep*, DOI: `10.1093/sleep/zsz015`](https://doi.org/10.1093/sleep/zsz015)) prove parental sleep loss peaks sharply in months `0–3` (`-62 min/night` mothers, `-13 min` fathers) and does not recover to baseline for up to `6 years`. Cross-cultural parental burnout follows the Balance of Risks and Resources model ([Roskam et al. 2021, *Affective Science*, DOI: `10.1007/s42761-020-00028-4`](https://doi.org/10.1007/s42761-020-00028-4)) and U.S. Surgeon General / APA benchmarks ([HHS 2024](https://www.hhs.gov/surgeongeneral/priorities/parents/index.html): `33%` of parents report high stress vs `20%` of other adults; `48%` report completely overwhelming daily stress vs `26%`). Child budgets follow USDA age bands and household economies of scale ([Lino et al. 2017](https://www.fns.usda.gov/cnpp/expenditures-children-families); [Brookings 2022](https://www.brookings.edu/articles/its-getting-more-expensive-to-raise-children-and-government-isnt-doing-much-to-help/)) adjusted by OECD Net Childcare Cost regimes ([OECD Family Database](https://www.oecd.org/en/data/datasets/oecd-family-database.html)).

---

## 3. Concurrent Commitments: Employment, Business Ownership & Side Hustles

### 3.1 Mandatory Economic Bug Fixes Before Stress Scaling (`v0.10.2`)

Before stress and bandwidth rules can bite fairly, three structural exploits in `business` and `sim` must close in `v0.10.2`:

1. **Decouple GM Salary from Revenue Base (`internal/systems/business/system.go:217-236`):**
   - **Current bug:** `payroll` includes `gmPay = 1.6 * scaledWage` before `revenue = payroll * revMult`.
   - **Fix:** Compute `operatingPayroll = unitWage * Headcount`; derive `revenue` solely from `operatingPayroll`; charge `gmPay` as fixed management SG&A (`totalPayroll = operatingPayroll + gmPay`; `ebitda = revenue - totalPayroll - mktCost - lobbyFee`).
2. **Enforce `selfManaged <= 2` in `setBusinessLeversHandler.Plan` (`internal/sim/commands_business.go:272-316`):**
   - Reject toggling `fc.HasGM == true -> p.HasGM == false` if the actor already owns `>= 2` other alive self-managed businesses.
3. **Player Business Insolvency & Burnout Drag (`internal/systems/business/system.go:224-306`):**
   - Apply owner `statEfficiency` (burnout `-0.25`) to `revMult` for self-managed firms (`!fc.HasGM`).
   - Liquidate player firms when `fc.DistressStreak >= 4` AND `ws.Ledger.Balance(bid, fc.Currency) < operatingPayroll/2`, sweeping remaining cash to `CapitalMarketsPoolID` and triggering the Business Insolvency shock (Section 5.3).

### 3.2 Bandwidth (`BW`) & Ambient Stress Rules for Concurrent Work

Every adult's monthly energy budget uses `BandwidthCap = modern.PersonalBandwidthCap(innate, congenital)` (`80..115`, centered at `100` for `WIL=10`, `internal/domain/modern/aptitude.go:194-207`).

#### A. Individual Commitment Costs

| Commitment | Condition | Bandwidth (`BW`) | Ambient Stress Target (`+ΔA`) | Secondary Operational Effect |
| :--- | :--- | :--- | :--- | :--- |
| **Base Life Admin** | `Age >= 18` | `15` | `12.0` (adult baseline) | — |
| **Full-Time Job** | `Career.EmployerID != 0` | `Career.BandwidthCost` (`40–58`, default `45`) | `R1–2: +14`, `R3: +18`, `R4: +22`, `R5: +26`, `R6–7: +30`; `+3.0` if `Branch == "management"` | — |
| **Self-Managed Business `k`** *(sorted ascending by `EntityID`, 1-indexed `k = 1, 2`)* | `PlayerOwned && !HasGM` | `round((32 + min(Headcount, 100)/10) * (1 + 0.35*(k-1)))` (`k=1: 32–42`; `k=2: 43–57`) | `16.0 * (1 + 0.50*(k-1))` (`k=1: +16`; `k=2: +24`) + `+4.0` if `DistressStreak > 0` + `+5.0` if `RivalReaction != ""` | Owner `statEfficiency` scales `revMult` |
| **GM-Managed Business `j`** *(sorted ascending by `EntityID`, 1-indexed `j = 1..N`)* | `PlayerOwned && HasGM` | `8 + 2*(j-1)` (`j=1: 8`, `j=2: 10`, `j=3: 12`, `j=4: 14`, `j=5: 16`) | `5.0 + 1.5*min(j-1, 6)` + `+3.0` if `DistressStreak > 0` + `+3.0` if `RivalReaction != ""` + `+3.0` if `DebtPrincipal > 0` | Fiduciary, audit & quarterly board oversight (Stephan 2018) |
| **Side Hustle / Freelance Gig (`v0.10.2`)** | `ActiveSideHustle != ""` | `14` | `+7.0` | Taxed income; `-1.0/mo` job performance if `BWUsed > BWCap` |
| **Secondary Part-Time Job** *(if active alongside primary)* | `SecondaryEmployerID != 0` | `24` | `+12.0` | Stacks with primary job |
| **Enrolled Degree** | `EnrolledDegree != ""` | `14–22` (`DegreeSpec.BandwidthCost`) + `4` if Minor | `+12.0` (`+2.0` if Minor) | Annual exam spike `+12` |
| **Active Job Search** | `JobSearchActive` | `+12` if employed / `+8` if unemployed | `+6.0` employed / `+4.0` unemployed | Existing `v0.8.0` toggle (`household/system.go:316-322`) |
| **Owned Rental Property** | `!IsPrimary` | `10` self-managed / `2` agency-managed | `+3.0` self (`+2.0` if vacant) / `+1.0` agency | Closes `0 BW` agency-portfolio infinity |
| **Lifestyle Tier** | `Frugal / Modest / Comfortable / Luxury` | `8 / 5 / 6 / 12` | `Frugal +3.0` / `Modest 0` / `Comfortable -2.0` / `Luxury -3.5` | Only applies if upkeep paid in full |
| **Focus Mode** | `Grind / Upskill / Network / Scout / Recover` | `25 / 20 / 18 / 22 / 5` | `+10 / +6 / +4 / +6 / *0.55x*` (see Section 3.4) | `FocusRecover` carries career/biz cost |

#### B. Super-Linear Concurrent Context-Switching Penalties (Hybrid Entrepreneurship & Multi-Commitment Friction)

Empirical evidence on hybrid entrepreneurship ([Folta, Delmar & Wennberg 2010, *Management Science*, DOI: `10.1287/mnsc.1090.1094`](https://doi.org/10.1287/mnsc.1090.1094)) and BLS multiple-jobholder hours shows that splitting attention across incompatible roles creates coordination overhead, degraded job output, and slower venture growth:

1. **Full-Time Job + `>= 1` Self-Managed Business (`Employed && selfBizCount >= 1`):**
   - **Context-Switch Bandwidth:** `+10 BW` flat overlap penalty (`+16 BW` if `selfBizCount >= 2`).
   - **Dual-Role Ambient Stress:** `+8.0` ambient stress.
   - **Employer Performance Drag (`career/system.go`):** `career.Performance -= 2.5 / month` unless `Focus == FocusGrindCareer` (where `BW` reaches `133+` and rapidly triggers burnout). If `career.Performance < 50` or `business.SectorID == career.SectorID`, roll monthly `AnnualToTickHazard(0.28)` for a **`moonlighting_conflict` warning** (choose: resign job, hire GM/divest, or risk termination for cause with `0` severance).
   - **Part-Time Founder Drag (`business/system.go`):** Every self-managed firm owned by a full-time employee incurs `hybridRevMult = 0.82` (`-18%` revenue efficiency) and `0.50x` reinvestment productivity gain until the founder resigns (`CmdResignJob`, `v0.8.2`) or hires a GM.
2. **Full-Time Job + `>= 1` GM-Managed Business (`Employed && selfBizCount == 0 && gmBizCount >= 1`):**
   - **Context-Switch Bandwidth:** `+4 BW` (`+6 BW` if `gmBizCount >= 3`).
   - **Dual-Role Ambient Stress:** `+4.0`.
   - **Scaling Limit:** 1 GM firm + Mid Job (`96 BW`) is viable with healthy tension (`Stress ~40–48`). 3 GM firms + Mid Job reaches `118 BW` (`+18` overload), naturally pushing portfolio owners to leave salaried work (`79 BW` as full-time portfolio owner).
3. **Full-Time Job + Side Hustle (`Employed && ActiveSideHustle != ""`):**
   - **Context-Switch Bandwidth:** `+4 BW` (total incremental `+18 BW` with the `14 BW` gig).
4. **Full-Time Job + Degree Enrollment (`Employed && EnrolledDegree != ""`):**
   - **Context-Switch Bandwidth:** `+6 BW` evening/weekend study friction (Mid Job `46` + Bachelor's `18` + Overlap `6` + Base `15` + Modest `5` + `FocusUpskill 20` = `110 BW`, forcing disciplined pacing or part-time/recovery focus).

### 3.3 Convex Bandwidth Overload Curve (`BWUsed > BWCap`)

Replace the linear `household/system.go:388-393` overload formula with a WHO/ILO-calibrated convex curve (`excess = min(BWUsed - BWCap, 75)`):

$$\Delta S_{\text{overload}} = \min\Big(14.5,\;\; (1.4 + 0.11 \cdot e + 0.0018 \cdot e^2) \cdot \text{StressGainMult}\Big) \cdot (1 - 0.50 \cdot \text{CrisisAdaptation})$$

| Excess `BW` (`BWUsed - BWCap`) | Equivalent Weekly Hours | Base Monthly Stress Gain (`WIL=10`, no adaptation) | Time from `Stress 35` to Tier 2 (`78`) |
| :---: | :---: | :---: | :---: |
| `+5` | `~55 h/wk` | `+2.00 / mo` | `~21 months` (manageable short sprint) |
| `+15` | `~62 h/wk` | `+3.46 / mo` | `~12 months` |
| `+30` | `~72 h/wk` | `+6.32 / mo` | `~7 months` |
| `+50` | `~85 h/wk` | `+11.40 / mo` | `~4 months` |
| `>= +75` (cap) | `95+ h/wk` | `+14.50 / mo` (capped) | `~3 months` |

Additionally, once `pc.StrainLevel >= 3` (`>= 3` consecutive months with `BWUsed >= BWCap + 20`), apply **`-0.35 * HealthWearMult` monthly cardiovascular allostatic wear** ([Pega et al. 2021](https://doi.org/10.1016/j.envint.2021.106595)), independent of whether `Stress` has crossed `70`.

### 3.4 `FocusRecover` Opportunity Cost & Recovery Homeostasis (`v0.10.2`)

Per Locked Decision #1 (`docs/design/BALANCE_METHODOLOGY_RESEARCH.md:94`), `FocusRecover` must remain a genuine recovery tool without functioning as a zero-cost exploit:

- **Stress Convergence (`BWUsed <= BWCap`):**
  - Compute `WorkAndLifeAmbient` (job, businesses, children, lifestyle, focus, debt/unemployment) and `TraumaFloor` (active grief/trauma + prison/homelessness non-suppressible floors).
  - Under **non-Recover Focus**: `Target = clamp(WorkAndLifeAmbient + EffectiveTraumaLoad + SocialBuffer + ItemStressMod, 0, 92)`. Stress moves toward `Target` at `-(0.55 + 0.025*(S - Target)) * StressRecoverMult` when `S > Target`, and `+(0.75 + 0.02*(Target - S)) * StressGainMult` when `S < Target`.
  - Under **`FocusRecover`**: `RecoverTarget = clamp(WorkAndLifeAmbient*0.55 + EffectiveTraumaLoad + PrisonOrHomelessFloor + SocialBuffer + ItemStressMod, 0, 85)`. Stress drops at `-(1.8 + 0.025*(S - RecoverTarget)) * StressRecoverMult` (never dropping below `TraumaFloor` or `PrisonOrHomelessFloor`), and Health gains `+0.6/mo` (down from `+0.8`, only when `Stress < 75` and not homeless/incarcerated).
- **Career & Business Opportunity Cost on `FocusRecover` (`career/system.go:455-457`, `business/system.go`):**
  - While `ws.Focus == kernel.FocusRecover` and employed: `career.Performance = max(35.0, career.Performance - 1.5)` per month (prevents qualifying for `>= 70` annual merit raises or `>= 72` promotions; if `Performance` stays `< 45` for `>= 6m` under firm distress, layoff hazard increases `+0.02/mo`).
  - While `ws.Focus == kernel.FocusRecover` and owning self-managed businesses (`!HasGM`): `fc.Productivity = max(0.70, fc.Productivity - 0.01)` per month.

---

## 4. Dependent Children Burden: Financial, Bandwidth & Stress Model

### 4.1 Dynamic CPI-Indexed, Age-Banded Child Upkeep

Replace the static birth-locked `childcare` contract (`internal/sim/commands_social.go:406-410, 505-518`) with dynamic monthly calculation inside `household.System.payMonthlyUpkeep` (`household/system.go:594-624`), preserving exact SFC transfers (`ActorID -> HouseholdPoolID`, reason `"household:child_upkeep"`).

1. **Age-Banded Base Cost Fraction of City `ScaledMedianWage`** (anchored to USDA [Lino et al. 2017](https://www.fns.usda.gov/cnpp/expenditures-children-families) and [Brookings 2022](https://www.brookings.edu/articles/its-getting-more-expensive-to-raise-children-and-government-isnt-doing-much-to-help/)):
   - **Ages `0–2` (Infant/Toddler):** `0.22 * ScaledMedianWage`
   - **Ages `3–5` (Preschool):** `0.19 * ScaledMedianWage`
   - **Ages `6–12` (Primary/Middle):** `0.15 * ScaledMedianWage`
   - **Ages `13–17` (Teen):** `0.21 * ScaledMedianWage` *(USDA peak band: food, transport, activities, clothing)*
2. **Country Public Childcare Subsidy Multiplier (Ages `0–5` only — [OECD Family Database](https://www.oecd.org/en/data/datasets/oecd-family-database.html)):**
   - High-subsidy regimes (`DEU`, `FRA`, `SWE`, `NOR`, `DNK`, `FIN`, `AUT`, `BEL`, `ISL`, `LUX`, `EST`, `SVN`): `0.65x`
   - High out-of-pocket OECD (`USA`, `GBR`, `CHE`, `AUS`, `NZL`, `CAN`, `SGP`, `JPN`, `KOR`, `IRL`): `1.00x`
   - Developing / informal kinship regimes (all other countries, e.g., `NGA`, `TUR`, `IND`, `BRA`, `MEX`): `0.75x`
3. **USDA Multi-Child Economies of Scale on Goods ([Lino et al. 2017](https://www.fns.usda.gov/cnpp/expenditures-children-families)):**
   Sort living minor children (`AgeYears < 18`) oldest-to-youngest (`rank = 1, 2, 3, ...`) and multiply child `rank`'s monthly financial cost by:
   - `rank == 1`: `1.00x`
   - `rank == 2`: `0.78x` *(shared housing/hand-me-downs)*
   - `rank == 3`: `0.68x`
   - `rank >= 4`: `0.62x`
   *(Example in NYC `ScaledMedianWage = $6,800`: 1 infant = `$1,496/mo`; 2 children aged 4 and 1 = `$1,292 + $1,167 = $2,459/mo`; in Berlin `€4,100` with `0.65x` subsidy: 1 infant = `€586/mo`.)*

### 4.2 Age-Banded Parenting Bandwidth, Sleep Deprivation & Exhaustion Stacking

| Child Age Band | Acute Event Shock | Base BW / Child *(Dual-Parent)* | Base Ambient Stress / Child *(Dual-Parent)* | Empirical Basis |
| :--- | :---: | :---: | :---: | :--- |
| **Newborn (`0–3 months`)** | `+10` at birth (`L_0=+6, H=2m, D=4m`) | `18 BW` | `+11.0` | Peak postpartum sleep deficit (`-62 min/night`, [Richter et al. 2019](https://doi.org/10.1093/sleep/zsz015)) + SRRS LCU `39` |
| **Infant / Toddler (`4–35 months`, Ages `0–2`)** | — | `14 BW` | `+8.0` | Sustained sleep fragmentation & constant supervision |
| **Preschool (`3–5 years`)** | — | `10 BW` | `+5.5` | Persistent sleep deficit through Age 6, daycare illness disruptions |
| **Primary (`6–12 years`)** | — | `7 BW` | `+3.5` | School logistics, homework, extracurriculars |
| **Teen (`13–17 years`)** | — | `5 BW` | `+4.5` | Lower physical supervision, elevated academic/autonomy friction |

#### Stacking, Single-Parent & Support-Mitigation Formulas

Let living minor children (`AgeYears < 18`) residing in the actor's custody/household be sorted youngest-to-oldest (highest-demand child first) as $i = 1 \dots M$:

1. **Bandwidth Stacking (Partial Routine Overlap):**
   $$\text{BW}_{\text{children,base}} = \sum_{i=1}^{M} \text{bw}_i \cdot w_{\text{bw}}(i), \qquad w_{\text{bw}} = [1.00,\; 0.75,\; 0.65,\; 0.55\text{ for } i \ge 4]$$
2. **Stress Stacking (Super-Linear Exhaustion — [Roskam et al. 2021](https://doi.org/10.1007/s42761-020-00028-4)):**
   $$A_{\text{children,base}} = \min\left(36.0,\;\; \left(\sum_{i=1}^{M} s_i\right) \cdot \big(1.0 + 0.12 \cdot (M - 1)\big)\right)$$
3. **Household Structure & Mitigation Multipliers:**
   - **Single Parent (`!hasLivingSpouseInSameCity`):** `BW *= 1.45`, `Stress *= 1.40` ([HHS 2024](https://www.hhs.gov/surgeongeneral/priorities/parents/index.html); sole night-care, sick-day, and income burden).
   - **Grandparent Kinship Support:** If `>= 1` living `RelParent` of the actor resides in `ResidenceCityID` with `Strength >= 65` and `AgeYears < 78`, apply `0.85x` to both child `BW` and child `Stress`.
   - **Paid Childcare Services (optional household setting `ChildCareTier` for `Age 0–5` children):**
     - `"family"` (default): `$0` extra, `1.00x` BW / `1.00x` Stress.
     - `"daycare"`: `+0.14 * ScaledMedianWage * subsidyMult` per `0–5` child -> `0.60x` BW and `0.75x` Stress on `0–5` children.
     - `"nanny"`: `+0.35 * ScaledMedianWage` flat household fee (up to 3 minor children) -> `0.35x` BW and `0.60x` Stress on all minor children.
   - **Spouse Support Fix (`internal/systems/social/system.go:100-119`):** Exclude minor `RelChild` (`AgeYears < 18`) from the passive `-0.15/mo` emotional-support buffer; retain `-0.15/mo` for adult children (`AgeYears >= 18`), spouses, parents, siblings, and close friends (cap `-0.6/mo` or `-3.0` on `AmbientStressTarget`).

---

## 5. Complete Life-Event Stressor & Grief Catalog (`v0.8.2` – `v0.19.2`)

Every major stressor emits **both** an immediate acute shock ($\Delta S_0$) and, where clinically warranted, a decaying `StressTrauma` entry (`InitialLoad` $L_0$, half-life $H_{1/2}$ in months, max duration $D_{\max}$, optional `BWPenalty` during the initial `BWMonths`).

### 5.1 Bereavement & Grief (Relatives, Friends & Pets)

**Architecture Fix (`v0.10.2`):** When `household/system.go:927` marks any `KindPerson` `ent.Alive = false`, emit `modern.EventPersonDied{PersonID, AgeYears, CauseKey}` on `kernel.EventBus`. A subscribed handler in `household.System` (or `social.System`) checks every edge between `ActiveActorID` and `PersonID`, logs a localized Chronicle bereavement notice (`modern.chron.relative_died`), applies $\Delta S_0$, inserts a decaying `StressTrauma`, and for primary kin (`RelChild`, `RelSpouse`, `RelParent`, `RelSibling`) enqueues a brief non-punitive mourning beat (`bereavement_mourning`) offering *Take Bereavement Leave* (`-6` acute stress, `Focus = Recover`), *Lean on Family* (`-4` stress, `+6` family strength), or *Bury Grief in Work* (`+4` stress, `+5` Performance).

**Relationship Bond Scaling:** Multiply $\Delta S_0$ and $L_0$ by `bondFactor = clamp(0.45 + 0.55*(rel.Strength/100.0), 0.45, 1.00)` (for `RelChild` and `RelSpouse`, floor `bondFactor` at `0.70`).

| Relationship / Event | SRRS LCU / Empirical Benchmark | Acute Shock $\Delta S_0$ | Peak Load $L_0$ | Half-Life $H_{1/2}$ | Max Duration $D_{\max}$ | Acute `BW` Penalty | Target Release |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **Death of Minor Child (`RelChild`, `<18`)** | Exceeds LCU `100` ([Maciejewski 2007](https://doi.org/10.1001/jama.297.7.716)) | `+38` | `+26.0` | `9m` | `24m` | `+10 BW` (`3m`) | `v0.10.2` |
| **Death of Adult Child (`RelChild`, `>=18`)** | Exceeds LCU `100` | `+34` | `+23.0` | `8m` | `24m` | `+8 BW` (`3m`) | `v0.10.2` |
| **Death of Spouse (`RelSpouse`)** | LCU `100` ([Holmes & Rahe 1967](https://doi.org/10.1016/0022-3999(67)90010-4); [Bonanno 2002](https://doi.org/10.1037/0022-3514.83.5.1150)) | `+32` | `+22.0` | `6m` | `18m` | `+8 BW` (`3m`) | `v0.10.2` |
| **Death of Parent (`RelParent`, actor `<18`)** | LCU `63` + orphan vulnerability | `+28` | `+18.0` | `6m` | `18m` | `+6 BW` (`3m`) | `v0.10.2` |
| **Death of Parent (`RelParent`, actor `>=18`)** | LCU `63` | `+22` | `+14.0` | `4m` | `12m` | `+6 BW` (`2m`) | `v0.10.2` |
| **Death of Sibling (`RelSibling`)** | LCU `63` | `+18` | `+12.0` | `4m` | `12m` | `+4 BW` (`2m`) | `v0.10.2` |
| **Death of Grandparent (`RelGrandparent`)** | Close extended kin | `+12` | `+7.0` | `3m` | `8m` | `+2 BW` (`1m`) | `v0.10.2` |
| **Death of Close Friend / Mentor (`Strength >= 50`)** | LCU `37` | `+12` | `+7.0` | `3m` | `6m` | `+2 BW` (`1m`) | `v0.10.2` |
| **Death of Aunt / Uncle (`RelAuntUncle`)** | Extended kin | `+8` | `+4.0` | `2m` | `5m` | `0` | `v0.10.2` |
| **Death of Companion Pet (`v0.11.0`)** | ~7.5% PGD parity (bond-scaled `0.6..1.2x`) | `+10` | `+6.0` | `2m` | `4m` | `0` | `v0.11.0` |

### 5.2 Career & Employment Shocks

| Stressor | Live `v0.8.1` Behavior | Empirical Anchor | Acute $\Delta S_0$ | Ongoing / Decaying Load | Special Rules & Counterplay | Target Release |
| :--- | :--- | :--- | :---: | :--- | :--- | :---: |
| **Involuntary Layoff (Restructuring)** | `+3..+12` one-shot (`commands_career_v08.go:669-727`) | LCU `47` ([Holmes & Rahe 1967](https://doi.org/10.1016/0022-3999(67)90010-4)) | `+14` (`0.70x` if `SeveranceMonths >= 4`) | `L_0=+10`, `H=3m`, `D=9m` | Trauma clears immediately upon re-hire (`hireActorIntoCareer`) | `v0.10.2` |
| **Employer Firm Bankruptcy** | Same as restructuring (`career/system.go:86`) | LCU `47` + abrupt shock | `+18` | `L_0=+12`, `H=3m`, `D=9m` | Zero internal transfer option; clears on re-hire | `v0.10.2` |
| **Demotion / Involuntary Pay Cut (`-10%`)** | `+6` one-shot (`commands_career_v08.go:689`) | LCU `29`–`38` | `+10` | `L_0=+6`, `H=3m`, `D=6m` | Also applies on demotion storylets | `v0.10.2` |
| **Long-Term Unemployment Stigma** | `0` unless `JobSearchActive` (`+0.8/mo`) | [Paul & Moser 2009](https://doi.org/10.1016/j.jvb.2009.01.001) (`d=0.51`, `34%` vs `16%` distress) | `0` | `1–2m: +3`, `3–5m: +7`, `6–11m: +12`, `12m+: +16` ambient | Applies only when `Age>=18`, `!Retired`, `!EnrolledDegree`, `EmployerID==0`, `OwnedBiz==0`; `0.50x` if `LiquidRunway >= 12m` | `v0.10.2` |
| **Failed Licensing Exam** | `+6` one-shot (`commands_modern.go:774`) | LCU `26` | `+6` | `L_0=+3`, `H=1m`, `D=2m` | Preserves `3m` retake cooldown & `+2 Edu` | `v0.10.2` |
| **Toxic Boss / Workplace Conflict** | Absent | LCU `23` | `+8` | `+6.0` ambient while boss `Strength < 25` | Resolved via internal transfer, resignation (`v0.8.2`), or mediation | `v0.10.1` / `v0.12.0` |

### 5.3 Financial, Business & Housing Shocks

| Stressor | Live `v0.8.1` Behavior | Empirical Anchor | Acute $\Delta S_0$ | Ongoing / Decaying Load | Special Rules & Counterplay | Target Release |
| :--- | :--- | :--- | :---: | :--- | :--- | :---: |
| **Upkeep Shortfall / Auto-Downgrade** | `+1.2/mo`, keeps unpaid Luxury (`household/system.go:608`) | APA Money Stress top chronic driver | `+5` | `+8.0` ambient while in shortfall/arrears | Auto-downgrades `LifestyleTier` one step (`Luxury -> Comfortable -> Modest -> Frugal`); arrears contract accrues at `Frugal` | `v0.10.2` |
| **Mortgage / Loan Arrears (`MissedStreak 1–2`)** | `+0` (`accounting/system.go:132`) | [Burgard et al. 2012](https://doi.org/10.1016/j.socscimed.2012.08.020) | `M1: +8`, `M2: +12` | `+10.0` ambient while `ArrearsAmount > 0` | Clears immediately when arrears settled | `v0.10.2` |
| **Foreclosure / Eviction (`MissedStreak >= 3`)** | `+0` (`accounting/system.go:149`) | LCU `30` + [Burgard et al. 2012](https://doi.org/10.1016/j.socscimed.2012.08.020) | `+24` | `L_0=+16`, `H=4m`, `D=12m`, `+8 BW` (`2m`) | Feeds `v0.15.0`/`v0.16.1` housing cascade | `v0.10.2` / `v0.15.0` |
| **Playable Homelessness (3 Tiers)** | Absent | Acute housing precarity | `+20` on entry | Street `+22` (`+14 BW`), Shelter `+15` (`+10 BW`), Couch `+9` (`+6 BW`) | Non-suppressible floor under `FocusRecover`; `-1.2 Health/mo` on street | `v0.16.1` |
| **Personal Bankruptcy Filing** | `+0` filing, `-10` storylet (`household/system.go:650`, `storylets.yaml:232`) | LCU `38` | `+20` | `L_0=+12`, `H=6m`, `D=18m` | `bankruptcy_restructure` adjusts to `-6` relief (net `+14` shock, no longer stress-negative) | `v0.10.2` / `v0.16.1` |
| **Tax Audit (`under_audit` / Visibility Fee)** | `+0` on fee (`household/system.go:719`) | Financial/legal uncertainty | `+8` on trigger | `+4.0` ambient while `LegalStatus == under_audit` | `self_file` keeps `+14` (`+6 BW` `2m`); `hire_tax_counsel` keeps `+2` | `v0.10.2` / `v0.16.1` |
| **Failed Startup Launch** | `+3` attempt only (`commands_business.go:206-222`) | [Stephan 2018](https://doi.org/10.5465/amp.2017.0001) | `+10` on fail | `L_0=+5`, `H=2m`, `D=4m` | Added on top of `+3` launch effort | `v0.10.2` |
| **Business Rival Reaction (`price_war` etc.)** | `+0` (`business/system.go:180-204`) | LCU `39` business readjustment | `+6` (`!HasGM`) / `+3` (`HasGM`) | `+5.0` (`!HasGM`) / `+3.0` (`HasGM`) while active | Lasts `6m` per reaction window | `v0.10.2` |
| **Player Business Insolvency / Liquidation** | Impossible (`agents/system.go:189`) | LCU `39` + capital loss | `+22` (`!HasGM`) / `+14` (`HasGM`) | `L_0=+14`, `H=5m`, `D=12m`, `+6 BW` (`2m`) | Fires when `DistressStreak >= 4` & cash depleted (`-8 Rep`) | `v0.10.2` |
| **Major Market Crash Loss (`>=30%` NW Drawdown)** | `+0` (`markets/system.go:88`) | LCU `38` financial state shock | `30–49%: +14`; `>=50%: +22` | `L_0=+8..+13`, `H=3..4m`, `D=6..12m` | Gated on `PeakNetWorth6m >= 12 * ScaledMedianWage`; `24m` cooldown | `v0.16.0` |

### 5.4 Health, Legal, Mobility, Social & Hazard Shocks

| Stressor | Live `v0.8.1` Behavior | Empirical Anchor | Acute $\Delta S_0$ | Ongoing / Decaying Load | Special Rules & Counterplay | Target Release |
| :--- | :--- | :--- | :---: | :--- | :--- | :---: |
| **Chronic Illness Diagnosis** | Absent | LCU `53` | `+18` | `L_0=+10` (`H=6m, D=12m`) + persistent `+4..+8` ambient & `+4..+8 BW` | `health_plan_plus` / universal healthcare cuts persistent load `-40%` | `v0.11.0` |
| **Acute Illness / Injury / Hospitalization** | `health_scare` `-8/-12/+4` | LCU `53` | Mild `+6`, Injury `+12`, Hospital `+20` | Hospital: `L_0=+10, H=2m, D=6m`; `BW +4..+12` (`1–2m`) | Paid sick leave / sabbatical (`v0.11.0`) offsets work BW | `v0.11.0` |
| **Addiction Withdrawal / Relapse** | Absent | LCU `24` (WHO AUD/tobacco `75–80%` M1 relapse) | Quit `+6`; Relapse `+8` | Withdrawal `L_0=+14`, `H=1.5m`, `D=4m` | Peak M1 withdrawal drives `Craving Temptation` roll; rehab cuts `L_0` by `50%` | `v0.11.1` |
| **Divorce (Amicable vs Contested)** | `+18` one-shot (`commands_social.go:375`) | LCU `73` ([Holmes & Rahe 1967](https://doi.org/10.1016/0022-3999(67)90010-4)) | Amicable `+18`; Contested `+28` | Amicable `L_0=+12, H=4m, D=12m` (`+4 BW 2m`); Contested `L_0=+18, H=6m, D=18m` (`+10 BW 4m`) | Couples counseling reduces `Strain` before breakup | `v0.10.2` / `v0.12.1` |
| **Serious Breakup / Infidelity / LDR** | Absent | LCU `65` (marital separation) | Breakup `+12..+18`; Infidelity `+24` | Breakup/Infidelity `L_0=+8..+14, H=3..4m, D=6..12m`; LDR `+5.0` ambient (`+4 BW`) | LDR clears upon cohabitation / spousal visa | `v0.12.1` / `v0.14.1` |
| **Relocation (Domestic vs International)** | `+0` (`commands_modern.go:1421`) | LCU `20` residence + acculturative stress | Domestic `+6`; International `+12` | Dom `L_0=+4, H=1.5m, D=3m` (`+6 BW 1m`); Intl `L_0=+8, H=3m, D=9m` (`+8 BW 2m`) | Host-language fluency (`v0.14.0`) halves international culture-shock `L_0` | `v0.10.2` / `v0.14.0` |
| **Visa Denial / Deportation** | Absent | Legal/mobility displacement | Denial `+10`; Deportation `+26` | Denial `L_0=+5, H=2m, D=4m`; Deportation `L_0=+16, H=5m, D=15m` (`+10 BW 2m`) | — | `v0.14.0` |
| **Compulsory Military Service (Conscription)** | Absent | Forced service disruption | Call-up `+16` (`+8` civilian alt) | Active duty: `58 BW` + `+14.0` ambient; Draft evasion warrant `+10.0` ambient | University deferment / buyout (`bedelli`) avoids shock | `v0.14.3` |
| **Arrest / Criminal Indictment** | `+0` (`legal/system.go:131`) | Pre-trial uncertainty | `+18` | `+12.0` ambient + `+8 BW` while `LegalStatus == indicted` | Elite defense counsel (`Tier 2`) reduces pretrial ambient `-30%` | `v0.10.2` / `v0.17.0` |
| **Incarceration & Post-Release Reentry** | `+15` + `+1.5/mo` (`commands_legal.go:381`, `legal/system.go:69`) | LCU `63` ([Massoglia & Pridemore 2015](https://doi.org/10.1146/annurev-soc-073014-112326)) | `+24` on conviction | Non-suppressible **`AmbientFloor = 62.0`** during prison (`-0.6 Health/mo`); Reentry `L_0=+10, H=4m, D=12m` | Closes `FocusRecover`-in-prison exploit | `v0.10.2` / `v0.17.0` |
| **Natural Disaster Displacement** | Absent | USGS/NOAA/EM-DAT shock | Insured `+14`; Uninsured `+28` | Insured `L_0=+7, H=2m, D=6m`; Uninsured `L_0=+18, H=5m, D=15m` (`+10 BW 3m`) | Catastrophe insurance cuts acute & trauma load `-50%` | `v0.17.1` |

---

## 6. Anti-Death-Spiral Architecture & 3-Tier Stress Breaks (`v0.10.2`)

To guarantee realistic tension (`Stress ~35–60` for balanced working adults) without cascading unfair collapses (Locked Decisions #1 & #4 in `docs/design/BALANCE_METHODOLOGY_RESEARCH.md:94-97`), five safeguards govern all stressor pathways:

### 6.1 3-Tier Escalating Stress Breaks (`55 / 78 / 95`)

| Tier | Trigger Threshold | Cooldown | Relief & Coping Outcomes |
| :---: | :---: | :---: | :--- |
| **Tier 1: Strain Break** | `EffectiveStress >= 55` | `12m` | 1. **Adaptive Coping** *(cash or time cost, e.g., therapy/sport/journal)*: Stress `-14`, grants adaptive coping trait (`runner`, `confidant`, `journaler`).<br>2. **Maladaptive Outlet** *(free)*: Stress `-16`, grants coping trait (`stress_eater`, `insomniac`, `compulsive_spender`, `cynic`) with bounded upkeep/health/rep trade-off.<br>3. **Stoic Push-Through**: Stress `+4`, Health `-2`; `15%` (`+1%` per `WIL > 10`) rare **Resilient Breakthrough** (`-18` Stress, `+4` Rep, temporary `12m` `StressGainMult * 0.85`). |
| **Tier 2: Acute Exhaustion Break** | `EffectiveStress >= 78` | `15m` | 1. **Unpaid Medical Leave**: Stress `-22`, Rep `-3`, auto-sets `Focus = FocusRecover`.<br>2. **Private Clinic Retreat** *(paid, gated)*: Stress `-28`, Health `+6`.<br>3. **Destructive Coping / Push On**: Stress `-10` (vent) or `+6` (push), Health `-4`, unlocks severe coping trait (`short_tempered`, `reclusive_withdrawal`, or `v0.11.1` substance habit risk). |
| **Tier 3: Crisis Collapse** | `EffectiveStress >= 95` | `18m` | **Mandatory Stabilization Guardrail:** Emergency clinic/hospitalization + forced 2-month medical pause -> Stress `-30` (drops character from `95+` down to `~65`), Health `-8`, Rep `-6`, sets `Focus = FocusRecover`, `JobSearchActive = false`, and grants `CrisisAdaptation += 0.35`. Prevents silent 3-tick health death while remaining costly. |

### 6.2 Post-Crisis `CrisisAdaptation` Damper

- Field on `PersonComponent`: `CrisisAdaptation float64` (`[0.0, 0.60]`).
- Incremented upon Stress Breaks (Tier 1 `+0.15`, Tier 2 `+0.25`, Tier 3 `+0.35`) and catastrophic shocks (`LCU >= 60`: Bereavement of primary kin, Foreclosure, Bankruptcy, Conviction -> `+0.25`).
- Dampening effect:
  - Every new acute shock `ApplyStressShock`: `effectiveShock = rawShock * (1.0 - pc.CrisisAdaptation)`.
  - Monthly overload stress gain: `overloadGain *= (1.0 - 0.50 * pc.CrisisAdaptation)`.
- Monthly decay: `pc.CrisisAdaptation = max(0.0, pc.CrisisAdaptation - 0.035)` (~10-month recovery cushion after Tier 3).

### 6.3 Sub-Linear Trauma Saturation Cap

Stacking simultaneous `ActiveTraumas` (e.g., elderly parent deaths plus recession layoff) saturates smoothly rather than summing linearly to `100`:

$$\text{EffectiveTraumaLoad} = 42.0 \cdot \left(1.0 - e^{-\text{rawSum} / 42.0}\right), \qquad \text{rawSum} = \sum_{k} L_k(t)$$

| Raw Sum of Active Traumas | Saturated `EffectiveTraumaLoad` | Behavior |
| :---: | :---: | :--- |
| `10.0` (1 layoff or parent mourning M4) | `8.9` | Nearly linear for single shock |
| `22.0` (Spouse bereavement M1) | `17.1` | Heavy, unmistakable mourning weight |
| `44.0` (Spouse death + Foreclosure) | `27.3` | Severe crisis, still survivable with `FocusRecover` |
| `80.0` (4 simultaneous catastrophes) | `35.7` | Hard-bounded below `42.0`, zero instant death spiral |

### 6.4 Effective Stat `ModifierStack` Wiring

Resolve Balance Exploit #2 (`docs/design/BALANCE_METHODOLOGY_RESEARCH.md:25`) uniformly across `household.System`, `events.System`, `sim/queries.go:777-778`, and `sim/engine.go:223-224`:
- Evaluate `EffectiveHealth = ws.Modifiers.EvalValue([]kernel.EntityID{actor.ID}, statHealth, actor.BaseStats[statHealth], 0, 100, true)`.
- Evaluate `EffectiveStress`: route item stress reductions (`commuter_car: -4`, `solar_backup: -6`, hard-capped at `-12.0` total item offset) into `AmbientStressTarget` AND mirror active `StressTrauma` sum into a synced `kernel.Modifier` (`ID: "trauma_load:<pid>"`, `Stat: "modern:stat:ambient_stress"`) so `[i]` Inspect Drawer displays full localized provenance without double-counting against `BaseStats[statStress]`.

### 6.5 KPI Envelope Compatibility Verification (`WIL=10`, `Modest` Lifestyle)

| Archetype / Scenario | `BWUsed / Cap` | `AmbientTarget` | Equilibrium `Stress` | Target KPI (`BALANCE_METHODOLOGY_RESEARCH.md`) |
| :--- | :---: | :---: | :---: | :--- |
| Balanced Mid-Career SWE (`R3`, `Upskill`) | `86 / 100` | `33` | `35–42` | Age 30 `p50 = 40` (`22 / 40 / 62`) |
| Senior Manager (`R5`, `Grind`, 1 Primary Child) | `107 / 100` | `51.5` | `48–62` | Age 45 `p50 = 48` (`28 / 48 / 72`) |
| SWE + 1 Self-Managed Biz (`!HasGM`, `Recover`) | `113 / 100` | `51` | Escalates to `78+` in ~11m | Closes live playtest bug; forces GM or resign |
| SWE + 1 GM-Managed Biz (`HasGM`, `Network`) | `96 / 100` | `40` | `40–48` | Viable with genuine oversight tension |
| SWE + 3 GM-Managed Biz (`HasGM`, `Network`) | `118 / 100` | `54.5` | Escalates to `60–80+` | Requires resigning day job for portfolio play |
| Full-Time Portfolio Owner (3 GM Biz, `Scout`) | `79 / 100` | `34.5` | `35–48` | Balanced founder/investor loop |
| Single Parent + 1 Newborn + Entry Job (`Recover`) | `93 / 100` | `38.4` | `42–58` | Authentic squeeze; daycare/kinship alleviates |
| Dual Parent + 2 Kids (`1y`, `4y`) + Mid Job (`Network`) | `105.5 / 100` | `46.1` | `46–60` | Mirrors [HHS 2024](https://www.hhs.gov/surgeongeneral/priorities/parents/index.html) parental pressure |
| Retired Senior (`Age 68`, `Recover`) | `26 / 100` | `~10–25` | `18–34` | Age 65 `p50 = 34` (`18 / 34 / 56`) |

---

## 7. Concrete Go Domain Types & Pure Calculation Contracts

All structs and pure deterministic math functions reside in `internal/domain/modern/stress.go` (importing ONLY `internal/kernel`), preserving the strict acyclic DAG (`internal/systems/*` consume `modern`, never each other).

```go
package modern

import (
	"math"

	"worldline/internal/kernel"
)

// EventPersonDied is emitted by household.System whenever any KindPerson entity transitions Alive: true -> false.
const EventPersonDied = "modern:person_died"

type PersonDiedPayload struct {
	PersonID      kernel.EntityID `json:"person_id"`
	AgeYears      int             `json:"age_years"`
	DeathCauseKey string          `json:"death_cause_key"`
}

// StressTrauma stores one active decaying psychological/grief load entry on PersonComponent.
// Entries are kept sorted by ID for bit-exact JSON serialization and deterministic tick iteration.
type StressTrauma struct {
	ID            string          `json:"id"`                       // e.g. "grief:spouse:42", "layoff:120"
	Kind          string          `json:"kind"`                     // "bereavement", "layoff", "foreclosure", "bankruptcy", "divorce", "relocation", "incarceration", "illness", "withdrawal", "disaster"
	SourceKey     string          `json:"source_key"`               // i18n key for [i] Inspect Drawer provenance
	TargetID      kernel.EntityID `json:"target_id,omitempty"`      // optional related entity (e.g. deceased relative)
	InitialLoad   float64         `json:"initial_load"`             // L_0 added to ambient target at StartTick
	HalfLifeMo    float64         `json:"half_life_mo"`             // exponential half-life in ticks (months)
	StartTick     kernel.Tick     `json:"start_tick"`
	ExpiresTick   kernel.Tick     `json:"expires_tick"`             // hard expiry (StartTick + D_max)
	BWPenalty     int             `json:"bw_penalty,omitempty"`     // temporary acute BW drain (e.g. funeral/moving/trial)
	BWExpiresTick kernel.Tick     `json:"bw_expires_tick,omitempty"`
}

// CurrentLoad returns the decayed ambient stress contribution at tick (0 if expired).
func (t StressTrauma) CurrentLoad(tick kernel.Tick) float64 {
	if tick >= t.ExpiresTick || t.InitialLoad <= 0 {
		return 0
	}
	dt := float64(tick - t.StartTick)
	if dt < 0 {
		dt = 0
	}
	hl := t.HalfLifeMo
	if hl <= 0 {
		hl = 3.0
	}
	v := t.InitialLoad * math.Exp(-math.Ln2*dt/hl)
	if v < 0.5 {
		return 0
	}
	return v
}

// EffectiveTraumaLoad applies sub-linear saturation (asymptote 42.0) across all active traumas.
func EffectiveTraumaLoad(traumas []StressTrauma, tick kernel.Tick) (ambient float64, bwPenalty int) {
	raw := 0.0
	for _, tr := range traumas {
		raw += tr.CurrentLoad(tick)
		if tr.BWPenalty > 0 && tick < tr.BWExpiresTick {
			bwPenalty += tr.BWPenalty
		}
	}
	if raw > 0 {
		ambient = 42.0 * (1.0 - math.Exp(-raw/42.0))
	}
	if bwPenalty > 20 {
		bwPenalty = 20 // cap simultaneous acute trauma BW drain
	}
	return ambient, bwPenalty
}

// StressEventShock computes the final immediate stress jump after innate Willpower/trait scaling
// and post-crisis CrisisAdaptation dampening.
func StressEventShock(baseShock float64, inn InnateAttributes, cong []string, crisisAdaptation float64) float64 {
	if baseShock <= 0 {
		return baseShock
	}
	damp := 1.0 - clampApt(crisisAdaptation, 0.0, 0.60)
	return baseShock * StressGainMult(inn, cong) * damp
}

// BandwidthOverloadStress returns the monthly stress addition when BWUsed > BWCap (0 otherwise).
func BandwidthOverloadStress(bwUsed, bwCap int, inn InnateAttributes, cong []string, crisisAdaptation float64) float64 {
	if bwUsed <= bwCap {
		return 0
	}
	e := math.Min(float64(bwUsed-bwCap), 75.0)
	raw := (1.4 + 0.11*e + 0.0018*e*e) * StressGainMult(inn, cong)
	if raw > 14.5 {
		raw = 14.5
	}
	damp := 1.0 - 0.50*clampApt(crisisAdaptation, 0.0, 0.60)
	return raw * damp
}

// OngoingStressInput captures all deterministic monthly stressors for OngoingStressLoad.
type OngoingStressInput struct {
	AgeYears               int
	Retired                bool
	SchoolStatus           string
	EnrolledDegree         string
	HasMinor               bool
	Employed               bool
	CareerRung             int
	CareerBranch           string
	JobSearchActive        bool
	UnemployedMonths       int
	LiquidRunwayMonths     float64
	SelfManagedBizCount    int
	GMManagedBizCount      int
	BizDistressCount       int
	BizRivalReactionCount  int
	BizDebtCount           int
	ActiveSideHustle       bool
	SelfRentalCount        int
	VacantRentalCount      int
	AgencyRentalCount      int
	MinorChildAgesMonths   []int // sorted youngest-to-oldest
	SingleParent           bool
	GrandparentSupport     bool
	ChildCareTier          string // "family", "daycare", "nanny"
	LifestyleTier          string
	UpkeepShortfall        bool
	HasArrears             bool
	LegalStatus            string
	HomelessTier           int // 0=housed, 1=couch, 2=shelter, 3=street
	Conscripted            bool
	LDRActive              bool
	SocialSupportContacts  int // living adult contacts with Strength >= 60
	ItemStressOffset       float64 // negative from items, clamped [-12, 0]
	ActiveTraumas          []StressTrauma
	Focus                  kernel.FocusMode
	Tick                   kernel.Tick
}

// OngoingStressOutput separates suppressible work/life load from non-suppressible trauma/crisis floors.
type OngoingStressOutput struct {
	WorkLifeAmbient       float64
	NonSuppressibleFloor  float64
	TraumaBWPenalty       int
	ChildBW               int
	BusinessBW            int
	ConcurrentSwitchBW    int
	EffectiveTarget       float64
}

// OngoingStressLoad computes exact monthly ambient stress target and auxiliary BW loads.
// Implemented as a pure function in internal/domain/modern/stress.go and invoked by household.System.
```

### Required `PersonComponent` Field Additions (`internal/domain/modern/components.go`)

```go
// Additions to PersonComponent (all omitempty for backward-compatible snapshot decoding):
ActiveTraumas       []StressTrauma `json:"active_traumas,omitempty"`
CrisisAdaptation    float64        `json:"crisis_adaptation,omitempty"`     // 0.0..0.60 post-crisis shock damper
LastStressBreakTick kernel.Tick    `json:"last_stress_break_tick,omitempty"`
CopingTraits        []string       `json:"coping_traits,omitempty"`         // lasting Tier 1/2 stress-break habits
UnemployedMonths    int            `json:"unemployed_months,omitempty"`     // Paul & Moser duration tracker
ChildCareTier       string         `json:"child_care_tier,omitempty"`       // "family", "daycare", "nanny"
ActiveSideHustle    string         `json:"active_side_hustle,omitempty"`    // v0.10.2 gig/freelance key
PeakNetWorth6mUSD   kernel.Amount  `json:"peak_net_worth_6m_usd,omitempty"` // v0.16.0 >30% crash detector
```

---

## 8. Release Slot Mapping (`v0.10.2` – `v0.17.1`)

| Release | Scope Delivered from This Spec | Primary Files Touched |
| :---: | :--- | :--- |
| **`v0.10.2`** *(Balance Pass #1 — Core Foundation)* | 1. `internal/domain/modern/stress.go` (`StressTrauma`, `StressEventShock`, `BandwidthOverloadStress`, `OngoingStressLoad`).<br>2. Fix `business/system.go` GM-payroll-in-revenue bug, `setBusinessLeversHandler` `selfManaged <= 2` check, player firm insolvency, burnout drag & hybrid job+business penalties (`BW` + `0.82x` revenue + `-2.5/mo` job perf).<br>3. Multi-business `BW` & ambient stress scaling (`!HasGM` and `HasGM`).<br>4. Dynamic age-banded child upkeep (`0–2`, `3–5`, `6–12`, `13–17`), USDA sibling economies of scale, parenting `BW`/stress, single-parent multiplier, grandparent mitigation, and removal of minor-child spa-retreat bug in `social/system.go`.<br>5. `EventPersonDied` + full kin/friend bereavement shocks & decaying grief (`RelChild` through `RelAuntUncle`/`RelFriend`).<br>6. 3-tier Stress Breaks (`55 / 78 / 95`), `CrisisAdaptation` damper, `FocusRecover` career/business opportunity cost, `ModifierStack` Health/Stress wiring, `UnemployedMonths` stigma, foreclosure/bankruptcy/relocation/indictment/prison floor stress fixes, and Side Hustle (`+14 BW` + `+4` switch) integration.<br>7. `tools/balance -mc -seeds 200 -strict` 7-archetype KPI verification. | `internal/domain/modern/{components,events,stress}.go`, `internal/systems/{household,business,career,social,accounting,legal,events}/system.go`, `internal/sim/{commands_business,commands_social,commands_career_v08,commands_modern,commands_legal,queries,engine}.go`, `packs/modern-2026/{storylets,locale/*}.yaml`, `tools/balance/main.go` |
| **`v0.11.0`** *(Health, Wellness & Pets)* | Chronic illness diagnosis & persistent managed-illness ambient/BW load (`health_plan_plus` `-40%` mitigation); acute illness/injury/hospitalization shocks; Pet death bereavement (`+10`, `L_0=+6, H=2m, D=4m`); unpaid burnout sabbatical (`6–12m`) preserving rung/tenure without `UnemployedMonths` stigma. | `internal/systems/{health,household}`, `internal/sim/commands_health.go` |
| **`v0.11.1`** *(Habits & Addictions)* | Addiction quit withdrawal trauma (`L_0=+14, H=1.5m, D=4m`) driving Month-1 relapse odds; relapse guilt shock (`+8`); Tier 2 stress-break habit hooks. | `internal/systems/{health,events}`, `packs/modern-2026/storylets.yaml` |
| **`v0.12.1`** *(Relationship Strain & Divorce)* | Contested divorce escalation (`+28`, `L_0=+18, H=6m, D=18m, +10 BW 4m`); serious breakup & infidelity trauma (`+24`); workplace toxic-boss relation ambient stress (`Strength < 25`). | `internal/systems/{social,events}`, `internal/sim/commands_social.go` |
| **`v0.14.0`–`v0.14.2`** *(Migration & Mobility)* | International relocation culture-shock language mitigation (`0.5x` if fluent); visa denial (`+10`) & deportation (`+26`, `L_0=+16`) traumas; international LDR (`+5.0` ambient, `+4 BW`). | `internal/systems/{migration,social,household}` |
| **`v0.14.3`** *(Conscription)* | Compulsory military service call-up shock (`+16` / `+8` civilian), `58 BW` + `+14.0` active-duty load, and draft-evasion warrant stress (`+10.0`). | `internal/systems/{household,legal,migration}` |
| **`v0.15.0`** *(Housing Deepening)* | Paid childcare tier (`daycare`/`nanny`) UI in Monthly Cashflow Panel; formal landlord eviction trauma wired to `internal/systems/housing`. | `internal/systems/{housing,household}`, `internal/tui` |
| **`v0.16.0`–`v0.16.1`** *(Macro Crashes & Homelessness)* | `PeakNetWorth6mUSD` `>=30%` / `>=50%` portfolio-crash shocks; 3-tier playable Homelessness non-suppressible ambient floors (`+9/+15/+22`) and survival BW (`+6/+10/+14`). | `internal/systems/{markets,household,housing}` |
| **`v0.17.0`–`v0.17.1`** *(Crime & Natural Disasters)* | Street/organized/white-collar arrest & trial indictment trauma, criminal-record reentry trauma (`L_0=+10, D=12m`), and insured vs uninsured natural-disaster displacement traumas (`+14` / `+28`). | `internal/systems/{crime,legal,hazards}` |

---

## 9. Verification & Regression Test Contract

Every implementation release must ship failing-first tests covering both mechanical invariants and long-horizon Monte Carlo envelopes:

1. **Unit Tests (`internal/domain/modern/stress_test.go`):**
   - `TestHybridJobAndSelfBusinessOverloadsEvenOnRecover`: Verify Mid SWE (`46 BW`) + 1 self-managed firm (`32 BW`) + Base (`15`) + Modest (`5`) + Switch (`10`) + `FocusRecover` (`5`) = `113 BW > 100 Cap`, producing positive monthly stress accumulation (`+3.1/mo`) and `-2.5/mo` job performance decay.
   - `TestGMBusinessesScaleBandwidthAndDoNotInflateRevenue`: Verify `gmPay` reduces EBITDA instead of multiplying revenue, 1 GM firm = `8 BW` + `+5.0` ambient, and 5 GM firms = `60 BW` cumulative.
   - `TestSetBusinessLeversEnforcesSelfManagedCap`: Verify flipping `HasGM: true -> false` fails in `Plan()` when actor already owns 2 self-managed businesses.
   - `TestChildBurdenAgeBandsEconomiesOfScaleAndSingleParent`: Verify USDA sibling cost discounts (`1.00 / 0.78 / 0.68 / 0.62`), newborn `0–3m` sleep peak (`18 BW`, `+11.0` stress), super-linear multi-child stress, single-parent `1.45x/1.40x` multiplier, grandparent `0.85x` mitigation, and zero minor-child passive stress relief in `social.System`.
   - `TestTraumaExponentialDecayAndSaturationCap`: Verify `CurrentLoad` halves at `StartTick + HalfLifeMo`, expires cleanly at `ExpiresTick`, and 4 simultaneous catastrophes saturate strictly `< 42.0`.
   - `TestCrisisAdaptationDampensBackToBackShocks`: Verify `CrisisAdaptation = 0.35` cuts a subsequent `+32` shock by `35%` and decays cleanly to `0` over `10` ticks.
2. **Integration & Determinism Tests (`internal/sim/`):**
   - `TestBereavementEmitsEventLogsChronicleAndAppliesTieredGrief`: Kill `RelSpouse`, `RelParent`, and `RelFriend` via aging/health in `household.System`; assert `EventPersonDied`, localized EN/RU Chronicle entries, exact `Stress` shock, and `ActiveTraumas` decay over 18 ticks.
   - `TestIncarcerationFloorBlocksFocusRecoverExploit`: Place actor in prison on `FocusRecover` for 12 ticks; assert `Stress >= 62.0` throughout custody and reentry trauma fires on release.
   - `TestForeclosureAndBankruptcyIncreaseStress`: Trigger 3 missed mortgage payments -> assert foreclosure `+24` shock and `ActiveTraumas` entry; trigger bankruptcy -> assert net positive stress (`+20` filing, `-6` court plan).
   - `TestDeterminismAndLedgerConservation`: Run `TestDeterminism -count=5` and 100-year active-bot soak verifying zero drift, zero unresolved `en`/`ru` `TextRefs`, and exact `Ledger.VerifyConservation()`.
3. **Monte Carlo Balance Gate (`tools/balance -mc -seeds 200 -strict` in `v0.10.2`):**
   - Assert Balanced archetype `p10/p50/p90` Stress falls inside `Age 30: [18..28 / 35..46 / 54..68]`, `Age 45: [22..34 / 42..55 / 62..78]`, `Age 65: [12..24 / 26..40 / 46..62]`, Grinder burnout rate `55–75%`, and Exploit Bot (Job + 10 GM businesses + 6 children) cannot maintain `Stress < 40` or exceed net-worth sanity ceiling (`< $150M p90`).

---

## Sources

- American Psychological Association (APA). *Stress in America* Annual Survey Reports: https://www.apa.org/topics/stress
- Bonanno, G. A., Wortman, C. B., Lehman, D. R., Tweed, R. G., Haring, M., Sonnega, J., Carr, D., & Nesse, R. M. (2002). *"Resilience to loss and chronic grief: A prospective study from preloss to 18-months postloss."* *Journal of Personality and Social Psychology*, 83(5), 1150–1164. https://doi.org/10.1037/0022-3514.83.5.1150
- Burgard, S. A., Seefeldt, K. S., & Zelner, S. (2012). *"Housing instability and health: Findings from the Michigan Recession and Recovery Study."* *Social Science & Medicine*, 75(12), 2215–2224. https://doi.org/10.1016/j.socscimed.2012.08.020
- Folta, T. B., Delmar, F., & Wennberg, K. (2010). *"Hybrid Entrepreneurship."* *Management Science*, 56(2), 253–269. https://doi.org/10.1287/mnsc.1090.1094
- Holmes, T. H., & Rahe, R. H. (1967). *"The Social Readjustment Rating Scale."* *Journal of Psychosomatic Research*, 11(2), 213–218. https://doi.org/10.1016/0022-3999(67)90010-4
- Lazarus, R. S., & Folkman, S. (1984). *Stress, Appraisal, and Coping*. New York: Springer Publishing Company. ISBN 978-0-8261-4191-0.
- Lino, M., Kuczynski, K., Rodriguez, N., & Schap, T. (2017). *Expenditures on Children by Families, 2015*. U.S. Department of Agriculture, Center for Nutrition Policy and Promotion (Miscellaneous Publication No. 1528-2015): https://www.fns.usda.gov/cnpp/expenditures-children-families
- Maciejewski, P. K., Zhang, B., Block, S. D., & Prigerson, H. G. (2007). *"An Empirical Examination of the Stage Theory of Grief."* *JAMA*, 297(7), 716–723. https://doi.org/10.1001/jama.297.7.716
- Mason, M., Sawhill, I., & Welker, S. (2022). *"It's getting more expensive to raise children. And government isn't doing much to help."* Brookings Institution: https://www.brookings.edu/articles/its-getting-more-expensive-to-raise-children-and-government-isnt-doing-much-to-help/
- Massoglia, M., & Pridemore, W. A. (2015). *"Incarceration and Health."* *Annual Review of Sociology*, 41, 291–310. https://doi.org/10.1146/annurev-soc-073014-112326
- McEwen, B. S. (1998). *"Protective and damaging effects of stress mediators."* *New England Journal of Medicine*, 338(3), 171–179. https://doi.org/10.1056/NEJM199801153380307
- OECD Family Database — Net Childcare Costs & Equivalence Scales: https://www.oecd.org/en/data/datasets/oecd-family-database.html
- Paul, K. I., & Moser, K. (2009). *"Unemployment impairs mental health: Meta-analyses."* *Journal of Vocational Behavior*, 74(3), 264–282. https://doi.org/10.1016/j.jvb.2009.01.001
- Pega, F., Náfrádi, B., Momen, N. C., Ujita, Y., Streicher, K. N., Prüss-Üstün, A. M., Descatha, A., Driscoll, T., Fischer, F. M., Godderis, L., Kiiver, H. M., Li, J., Magnusson Hanson, L. L., Rugulies, R., Sørensen, K., & Woodruff, T. J. (2021). *"Global, regional, and national burdens of ischemic heart disease and stroke attributable to exposure to long working hours for 194 countries, 2000–2016: A systematic analysis from the WHO/ILO Joint Estimates."* *Environment International*, 154, 106595. https://doi.org/10.1016/j.envint.2021.106595
- Richter, D., Krämer, M. D., Tang, N. K. Y., Montgomery-Downs, H. E., & Lemola, S. (2019). *"Long-term effects of pregnancy and childbirth on sleep satisfaction and duration of first-time and experienced mothers and fathers."* *Sleep*, 42(4), zsz015. https://doi.org/10.1093/sleep/zsz015
- Roskam, I., Aguiar, J., Akgun, E., Arikan, G., Artavia, M., Avalosse, H., ... & Mikolajczak, M. (2021). *"Parental Burnout Around the Globe: A 42-Country Study."* *Affective Science*, 2(1), 58–79. https://doi.org/10.1007/s42761-020-00028-4
- Stephan, U. (2018). *"Entrepreneurs' Mental Health and Well-Being: A Review and Research Agenda."* *Academy of Management Perspectives*, 32(3), 290–322. https://doi.org/10.5465/amp.2017.0001
- U.S. Department of Health and Human Services / Office of the Surgeon General (2024). *Parents Under Pressure: The U.S. Surgeon General's Advisory on the Mental Health and Well-Being of Parents*: https://www.hhs.gov/surgeongeneral/priorities/parents/index.html
- World Health Organization (2019). *"Burn-out an 'occupational phenomenon': International Classification of Diseases (ICD-11 QD85)"*: https://www.who.int/news/item/28-05-2019-burn-out-an-occupational-phenomenon-international-classification-of-diseases
