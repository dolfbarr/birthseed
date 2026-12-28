# ADR-0008: Six-Axis Structural Discrimination Physics, Calibration Invariance & Legal Recourse

- **Status:** Accepted
- **Date:** 2026-12-28
- **Target Release:** `v5.0.0` (with 3-generation cultural assimilation hooks consumed in `v5.2.1`)
- **Deciders:** Pairing Agent, User
- **Related Docs:** [`ROADMAP.md`](ROADMAP.md), [`03_country_gender_186_matrix.md`](../research/global_life_simulation/03_country_gender_186_matrix.md), [`10_missing_mechanics_implementation_blueprint.md`](../research/global_life_simulation/10_missing_mechanics_implementation_blueprint.md), [`19_age_ratings_platform_compliance_and_sensitive_themes.md`](../research/global_life_simulation/19_age_ratings_platform_compliance_and_sensitive_themes.md), [`21_uncovered_micro_and_21st_century_everyday_life_research.md`](../research/global_life_simulation/21_uncovered_micro_and_21st_century_everyday_life_research.md)

---

## 1. Context & Problem Statement

The `v5.0.0` roadmap commits Birthseed to simulating real-world institutional and social discrimination across six axes (**sexism, ageism, racism/caste/foreigner bias, classism, ableism, and religious bias**) across 186 countries and multiple historical eras (`1960`–`2026`). Prior to `v5.0.0`, discrimination physics are fragmented or unwired across the codebase:

- Ageism exists only as a 5-line hiring callback spline for `Age >= 50` (`internal/domain/modern/career_experience.go:842-846`), with zero layoff, promotion, credit/mortgage, or medical-rationing effects.
- Caste/stratum modifiers exist as an unwired helper (`AffirmativeActionQuotaLogBonus` in `internal/domain/modern/subnational_v2150.go:242`, zero non-test callers) and a string-key mismatch (`SeedInitialBankingTier` in `internal/domain/modern/inclusion_v2180.go:171-180` switches on `"elite"`/`"poor"`/`"scheduled_marginalized"` instead of `"sc"`/`"st"`/`"dalit"`/`"preta"`/`"indigena"`/`"quilombola"`/`"black_african"`).
- Gender institutions (`WB WBL`, `OECD SIGI`, `UNDP HDR/GII`, `ILOSTAT EAR_*`) are not yet modeled in runtime physics; `HeirshipIslamicFaraid` (`estate_v133.go:463-475`) still splits unisex, and schooling enrollment (`education.go:228-249`) is unisex with hard `0.25`/`0.15` floors.
- Migrant resume-name and accent callback bias (Doc `21`, scheduled in `v5.2.1`) overlaps directly with racism/foreigner hiring bias in `v5.0.0`.
- Non-criminal civil recourse (`internal/domain/modern/civil_lawsuits_v0213.go:25-30`) has 5 categories (`wrongful_termination`, `medical_malpractice`, `landlord_tenant_breach`, `ip_patent_infringement`, `defamation_nda`) and lacks a discrimination/equality-tribunal cause of action.

Without a unified mathematical and compliance contract prior to implementation, adding six bias layers risks (1) violating PEGI/Steam/classroom content-safety red lines, (2) breaking `make calibrate-ci` empirical moments (`#3` layoff incidence, `#4` OECD EPL ordering, `#7` monotonic rung promotion decay), and (3) duplicating bias logic between `v5.0.0` and `v5.2.1`.

---

## 2. Decision Drivers

- **Epistemic & Ethical Rigor:** Zero innate biological/demographic stat penalties; 100% of friction must model external institutional, legal, and sociological barriers grounded in open empirical data (`WB WBL`, `OECD SIGI`, `UNDP HDR/GII`, `ILOSTAT`).
- **Calibration Stability:** Preserve `N = 10,000` empirical CI moments (`tools/balance/empirical_ci.go`) and existing read-only unit tests (`.agents/rules/testing-integrity.md`).
- **Causal Transparency:** Every bias modifier that affects a player roll must surface transparently in `OddsBreakdownDTO` / Vital Causality panels with plain sociological labels (never opaque hidden penalties).
- **Platform & Classroom Compliance:** Maintain Doc `19` non-hate-speech posture (no slurs, no innate stereotypes, `LeaveOutFrightening` and `classroom` safety).
- **DAG Isolation:** Pure math stays in `internal/domain/modern` (Layer 3, importing only `internal/kernel` + stdlib).

---

## 3. Considered Options

1. **Option A (Chosen): Unified Pure Domain Engine (`discrimination_v500.go` + `gender_institutions_v500.go`) with Zero-Centered Log-Odds, Context Overloads & `CivilKindDiscrimination`.** Centralize all 6 bias axes and empirical WBL/SIGI/ILOSTAT country-era-city modifiers in Layer 3 pure functions, zero-centered around country population means, exposed via additive `*WithBias` overloads and full `OddsFactor` provenance.
2. **Option B: Per-System Ad-Hoc Multipliers.** Embed separate sexism/ageism/racism multipliers directly inside `career`, `housing`, `health`, `crime`, and `social`. Rejected: duplicates WBL/SIGI/cosmopolitanism lookup logic, breaks `systems_no_cross_import` consistency, and makes calibration/provenance auditing brittle.
3. **Option C: Raw Uncentered Additive Penalties.** Subtract raw penalties from protected groups directly on top of existing baseline probabilities. Rejected: shifts aggregate country hiring/layoff/promotion means downward and breaks `make calibrate-ci` Moments `#3`, `#4`, and `#7`.

---

## 4. Decision Outcome

**Chosen Option: Option A.**

### 4.1 Pure Domain Architecture (Layer 3 — `internal/domain/modern`)
- **`internal/domain/modern/gender_institutions_v500.go`:** Pure evaluation of Schema v4 Table `#4` (`country_gender_law_norms`: `WB WBL` 8-indicator sub-scores, `OECD SIGI`, `UNDP GII`, `FemaleEduBanLevel`, `MaleGuardianshipRequired`, `PublicDressLaw`, `FaraidActive`, `ILOSTAT` gender wage gap).
- **`internal/domain/modern/discrimination_v500.go`:** Pure evaluation of all 6 structural axes via:
  - `BiasContextInput`: `ISO3`, `CityCosmopolitanism` (`[0.0, 1.0]`), `EraYear` (`1960`–`2026+`), `SectorID`, `CareerRung`, `FirmIsMNC`, `AgeYears`, `BiologicalSex`, `GenderIdentity`, `RomanticOrientation`, `IsEthnicMajority`, `SocialStratum`, `IsForeignCitizen`, `LanguageFluencyCEFR`, `ReligionMatchesMajority`, `ParentWealthTier`, `DisabilitySeverity`, `HasAccommodation`, `InUnion`, `HasChildUnder6`.
  - `BiasFrictionOutput`: bounded log-odds deltas (`HiringLogOdds`, `PromotionLogOdds`, `LayoffLogOdds`, `HousingCreditLogOdds`), multiplicative wage/policing scalars (`WageMult`, `PolicingStopMult`), `MedicalRationingLogOdds`, `EndogamyLogOdds`, `BlockedReasonCode` (for statutory bans like `AFG` female secondary/work bans), and structured `Factors []OddsFactor` (`key`, `delta`, `axis`) for direct `OddsBreakdownDTO` transparency.

### 4.2 Mathematical & Calibration Invariants
1. **Zero Innate Stat Bias:** None of the 6 axes may ever alter `INT`, `PHY`, `CHA`, `WIL`, `LCK`, congenital gifts, or skill learning ceilings.
2. **Zero-Centered Population Calibration:** For continuous probabilistic friction (hiring, promotion, layoff, credit, wage dispersion), each axis $a$ computes a zero-centered contrast $\Delta_a = \beta_a(\text{ISO3}, \text{City}, \text{Era}, \text{Sector}) \cdot (I_{\text{group}} - \bar{p}_{\text{group}}(\text{ISO3}))$, clipped to empirically bounded envelopes:
   - Gender wage gap anchored directly to `ILOSTAT EAR_*` country tables (`KOR ~28%`, `JPN ~22%`, `USA ~16%`, `NOR ~6%`) + motherhood FTE/under-6 penalty (`OECD Family DB`).
   - Ageism extending `career_experience.go:842-846` across hiring (`45+`), layoff vulnerability (`50+`), promotion ceiling (`55+`), mortgage term cap (`60+`), and medical-rationing log-odds (`70+`, Doc `17`).
   - Racism / Caste / Foreigner / Religious bias scaled inversely by `CityCosmopolitanism`, `FirmIsMNC`, `RuleOfLaw`, and `EraYear`, unifying Doc `21` resume-name/accent bias (`LanguageFluencyCEFR < C1`) inside the same function while leaving 3-generation cultural/language assimilation progression to `v5.2.1`.
   - Classism scaled by `IncomeGini` and `ParentWealthTier` specifically for elite `Rung >= 3` / `Tier 1` hiring and private-banking credit spreads.
   - Ableism gated by `DisabilitySeverity` and mitigated (`70–90%` reduction) when `HasAccommodation == true` under ADA / Equality Act-tier `RuleOfLaw`.
3. **Read-Only Signature Preservation:** Existing functions (`ComputeJobOfferChance`, `PrimaryEnrollChance`, `SecondaryEnrollChance`, etc.) retain exact signatures and baseline behavior so all read-only tests remain untouched; callers in `internal/systems/*` invoke additive `*WithContext` / `*WithBias` entrypoints.
4. **Statutory Hard Gates Separated from Continuous Friction:** Hard legal prohibitions (`AFG` `FemaleEduBanLevel == "secondary_plus"`, guardianship travel/work locks, `HeirshipIslamicFaraid` 2:1 male:female 2/3-pool allocation) return explicit typed `ActionBlockedError` codes (`modern.err.female_edu_banned`, `modern.err.guardianship_required`) and unlock domain counter-actions (`CmdUndergroundStudy`, relocation/asylum).

### 4.3 Legal, Union & Relocation Counter-Levers
- Extend `internal/domain/modern/civil_lawsuits_v0213.go` with **`CivilKindDiscrimination = "discrimination_claim"`** (6th non-criminal civil suit kind) covering employment, housing, and credit discrimination.
- Add **`CmdFileDiscriminationClaim`** (EEOC / national equality tribunal / civil court): win probability and damages scale with `RuleOfLaw`, `WBL` workplace/pay score, documented evidence streak, and `InUnion` legal representation; models realistic retaliation risk vs pretrial settlement vs injunctive reinstatement.
- Wire **`AffirmativeActionQuotaLogBonus`** (`subnational_v2150.go:242`) into university admissions and public-sector hiring for eligible strata (`IND` SC/ST/OBC, `BRA` quotas, `ZAF` B-BBEE) and fix `SeedInitialBankingTier` (`inclusion_v2180.go:171-180`) to match canonical stratum constants.
- Trade union membership (`in_union`) dampens arbitrary layoff/wage-gap friction by `30–45%`; relocating to higher-`WBL` or higher-cosmopolitanism hubs directly reduces external friction in the player's `OddsBreakdownDTO`.

### 4.4 Content-Safety, PEGI & `classroom` Invariants
- Zero slurs, epithets, or hateful stereotypes in any EN/RU locale string or chronicle template.
- Under `LeaveOutFrightening == true`, suppress traumatic harassment and hostile-policing narrative interrupts while keeping transparent statistical factors intact.
- Under `ContentFilter == "classroom"`, retain factual non-graphic documentary statistics (WBL/SIGI/ILOSTAT institutional indicators) with an educational framing note and zero graphic discrimination scenes.

---

## 5. Consequences & Trade-Offs

- **Positive:** Single auditable source of truth for all 6 axes; zero duplicate bias code between `v5.0.0` and `v5.2.1`; full causal transparency in UI; zero breakage to existing calibration moments and read-only tests.
- **Trade-Off / Mitigation:** Zero-centering prevents aggregate calibration drift but can subtly advantage majority/dominant-group actors by `+(1 - p) * beta` in stratified cohorts; cap positive majority offset at `+0.15` log-odds (`~+3.7pp` max) and verify across all 7 regional MC strata (`make calibrate-ci`).

---

## 6. Implementation Checklist & Test Contract (`v5.0.0`)

- [ ] Fix `SeedInitialBankingTier` stratum keys (`inclusion_v2180.go:171-180`) and wire `AffirmativeActionQuotaLogBonus` (`subnational_v2150.go:242`).
- [ ] Implement `internal/domain/modern/gender_institutions_v500.go` and `internal/domain/modern/discrimination_v500.go` (`>= 95%` coverage, `0` surviving diff mutants).
- [ ] Add `CivilKindDiscrimination` to `civil_lawsuits_v0213.go` + `CmdFileDiscriminationClaim` (`wiregen` schema + EN/RU `modern.err.*` + Electron exhaustive error catalog).
- [ ] Wire `BiasFrictionOutput` into `career`, `housing`, `health`, `crime`, and `OddsBreakdownDTO` provenance.
- [ ] Add `rapid` property tests asserting: (a) zero innate stat mutation across all 6 axes, (b) bounded log-odds/wage envelopes, (c) `classroom` / `LeaveOutFrightening` suppression, and (d) `make calibrate-ci` (`N=10,000`) Moments `#3`, `#4`, `#7` pass without loosening thresholds.
