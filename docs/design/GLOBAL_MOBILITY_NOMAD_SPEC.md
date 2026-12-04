# Worldline Global Mobility, Study Abroad, Multinational Corporations, Work & Travel & Digital Nomad Specification (`v0.14.0` – `v0.14.2`)

- **Target Document Path:** `docs/design/GLOBAL_MOBILITY_NOMAD_SPEC.md`
- **Target Releases:**
  - **`v0.14.0`:** Reason-Gated Visas (Work Sponsorship, Investor/Golden Visa, Permanent Residency, Citizenship / Second Passport, Asylum), Visual Upfront Relocation & Visa Cost + COL Display in `[3] People & World -> World & Cities`, and Languages & Multilingual Fluency
  - **`v0.14.1`:** Study Abroad (foreign university admissions, Student Visas, international tuition/scholarships, term-time work caps, Post-Study Work bridge), Work & Travel / Cultural Exchange (wiring existing `cultural_exchange` opportunity to actual abroad stay), and International Marriage / Spousal Visas (with accompanying family vs leave-home LDR choice)
  - **`v0.14.2`:** Multinational Corporations (`30–40` satirical trademark-safe fictionalized global corporate analogues in `packs/modern-2026/mncs.yaml`, `L-1`/`ICT` transfers, wiring existing `expat_posting` opportunity to actual relocation, player-founded subsidiaries) & Digital Nomad Visas (`DNV`) / Cross-Border Tax (`PresenceWindow`, OECD Art. 4(2), special expat/territorial + full real US Citizenship-Based Taxation `FTC` + `FEIE`) + **Balance Checkpoint #3**
  - **`v0.19.1`:** Final Empirical Calibration & Balance Lock (`ComputeLogOdds`, `AnnualToTickHazard`, `N = 10,000` empirical calibration CI gate per `docs/engineering/PROBABILITY_CALIBRATION.md`)
- **Status:** Signed Off — All 5 User Decisions Locked (`G1`–`G5`, Section 8)
- **Integration Baseline:** `v0.8.1` / `v0.8.2` engine (`internal/sim`, `internal/domain/modern`, `internal/systems/{career,household,social,agents,legal,opportunities}`, `internal/storage/fullearth.go`, `internal/tui/{views,views_v01b,global_search}.go`)
- **Upstream / Downstream Hooks:**
  - `v0.8.0` / `v0.8.2`: National degree tiers, academic majors, IC/Management dual tracks, active job search & interview loop, Career History / Resume Experience (`TrackMonths`, `PeakRungByTrack`)
  - `v0.8.1`: 186-country / 1,116-city SimLOD (`SimLODComponent`, `worlddata.sqlite`, `PromoteCountryToActive`)
  - `v0.9.0`: 18 ISCED-F faculties, 54 specializations, safety-critical licensing exams & cross-border reciprocity
  - `v0.10.0` / `v0.10.1`: Categorized Actions Hub (`[/]`), persistent `config.yaml` with Display Currency conversion, context-locked opportunity eligibility predicates (`EVENTS_ELIGIBILITY_AUDIT.md`)
  - `v0.12.0` – `v0.13.3`: Categorized contacts, courtship lifecycle, relationship `Strain`, marriage finances/divorce, Priority Social Circles, biological fertility/9m pregnancy, custody & wills
  - `v0.14.3`: Compulsory military service / conscription & deferments (consumes abroad student/residency hooks & draft-evader return risk)
  - `v0.15.0` – `v0.17.1`: Housing tiers/leases (`v0.15.0`), macro/geopolitical shocks (`v0.16.0`), Criminal Record visa inadmissibility (`v0.17.0`), city-level natural disasters & humanitarian asylum (`v0.17.1`)
  - `v0.19.0` – `v0.19.2`: `worlddata.sqlite` Schema v3 ETL (`v0.19.0`), `ComputeLogOdds` / `AnnualToTickHazard` / `N = 10,000` empirical calibration CI gate (`v0.19.1`), and full 186-country internationalization final pass (`v0.19.2`, `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`, `GLOBAL_186_TAX_PENSION_SPEC.md`)
- **Architectural Constraints:** Zero kernel rewrites; 100% bit-exact determinism (`SplitRNG` / zero RNG in `Plan()`); strict Stock-Flow Consistent (SFC) ledger conservation (`Ledger.VerifyConservation()`); full bilingual `en`/`ru` `packcheck` parity.

---

## 1. Baseline Gaps, Release Phasing & Unified System Architecture

### 1.1 Codebase Defects & Exploits Addressed by This Spec

Audit of the live codebase identified seven structural gaps that this design closes:

1. **Unconditional Border Crossing (`internal/sim/commands_modern.go:1306-1472`):** `relocateHandler` allows 100% deterministic international relocation to any active city for `0.50 * TargetCity.MedianFormalWage`, with zero visa, work-authorization, or citizenship checks, and silently strands `RelSpouse` and minor `RelChild` in the prior city.
2. **SimLOD Preview/Execution Divergence (`internal/sim/simlod.go:981-1099`):** `promoteAndRelocateHandler.Plan` quotes `city.MedianFormalWage` and omits exit tax and visa odds, then delegates to `relocateHandler` in `Execute()`.
3. **Unchecked `RemoteRegional` Timezone Drift on Relocation (`commands_modern.go:1454-1465`):** `relocateHandler.Execute` severs `RemoteOnsite` and `RemoteDomestic` jobs on relocation, but permits a `RemoteRegional` employee to move across `> 6h` timezone gaps without penalty or severance.
4. **Split-Stay 183-Day Tax Loophole (`internal/systems/career/system.go:184-192`):** `pc.ResidencyMonths` resets to `0` on every border crossing (`commands_modern.go:1447`). A player can alternate 5 months in `DEU` and 1 month in `TUR` indefinitely, spending 10 of 12 months in `DEU` without triggering tax residency.
5. **Naive Exit Tax Trigger (`commands_modern.go:1352-1375`):** Exit tax (`15%` above `ExitTaxThreshold`) fires on every cross-border move, including temporary stays where tax residency is never severed.
6. **Opaque Relocation & Visa Costs in World UI (`internal/tui/views.go:634-665`, `internal/tui/global_search.go:131-158`):** `[3] People & World -> World & Cities` displays only median wage and a qualitative cost word (`Low`/`Med`/`High`), hiding upfront moving cost, visa requirement, visa fees, estimated exit tax, and exact COL multiplier until after pressing `[R]` or `[G]`.
7. **Abstract Non-Relocating International Opportunities (`internal/systems/opportunities/system.go:311-316`, `internal/sim/commands_modern.go:1836-1857`):** Existing `expat_posting` and `cultural_exchange` opportunities bind `TargetID` to the character's current home city and pay abstract stat/cash deltas without physically relocating the actor or granting visas.

### 1.1.1 Atomic Release Phasing (`v0.14.0` – `v0.14.2` + `v0.19.1`)

| Release | Scope | Primary Packages |
| :--- | :--- | :--- |
| **`v0.14.0`** | `internal/systems/migration`, reason-gated visas (Work, Investor/Golden, PR, Citizenship/Second Passport, Asylum), upfront relocation & visa cost + COL UI in `[3] People & World -> World & Cities` (`G5`), Languages & Multilingual Fluency (`G4`, `CmdTakeLanguageCourse`) | `internal/systems/migration`, `internal/domain/modern`, `internal/sim/{commands_migration,commands_modern,simlod,queries}.go`, `internal/tui/{views,views_v01b,global_search}.go` |
| **`v0.14.1`** | Study Abroad (Student Visa, international tuition, term-time work caps, Post-Study Work bridge), Work & Travel / WHV / J-1 SWT, wiring `cultural_exchange` to actual abroad stay (`G5`), International Marriage / Spousal Visas & Accompanying Family vs LDR toggle (`G3`) | `internal/systems/{migration,household,social,opportunities}`, `internal/sim/commands_{education,social,migration,modern}.go` |
| **`v0.14.2`** | Multinational Corporations (`30–40` satirical corporate analogues in `packs/modern-2026/mncs.yaml`, `G1`), `CmdRequestICT`, wiring `expat_posting` to actual relocation (`G5`), player-founded subsidiaries, Digital Nomad Visas (`DNV`), rolling 183-day + OECD Art. 4(2) + Beckham/IFICI/Territorial + US Citizenship-Based Taxation (`FTC` + `FEIE`, `G2`), **Balance Checkpoint #3** | `packs/modern-2026/mncs.yaml`, `internal/systems/{migration,career,agents,accounting,opportunities}`, `internal/sim/{bootstrap,simlod,commands_migration,commands_modern}.go` |
| **`v0.19.1`** | Final `ComputeLogOdds` / `AnnualToTickHazard` empirical calibration & `N = 10,000` Monte Carlo CI gate across all mobility pathways (`PROBABILITY_CALIBRATION.md`) | `internal/statsdb`, `internal/systems/migration`, `tools/balance` |

### 1.2 Domain Data Model Additions (`internal/domain/modern/`)

All new state lives in existing typed components (schema-versioned via `kernel.RegisterComponent`) to preserve snapshot compatibility:

```go
// Visa / immigration authorization categories.
const (
    VisaCitizen          = "citizen"
    VisaFreeMovement     = "free_movement"     // EU/EEA/EFTA, Trans-Tasman, Mercosur, EAEU, GCC, ECOWAS, CTA
    VisaPermanentRes     = "permanent_res"     // PR / Green Card / Settlement
    VisaSkilledWork      = "skilled_work"      // H-1B, EU Blue Card, UK Skilled Worker, SGP EP
    VisaICT              = "ict"               // US L-1A/L-1B, EU ICT Directive 2014/66/EU
    VisaStudent          = "student"           // US F-1, UK Student, DEU §16b, CAN Study Permit, AUS 500
    VisaPostStudyWork    = "post_study_work"   // US OPT/STEM OPT, UK Graduate, DEU 18m Job-Seeker, CAN PGWP, AUS 485
    VisaSpouseFamily     = "spouse_family"     // Marriage / Family Reunification
    VisaInvestor         = "investor"          // Golden Visa / Capital Residency
    VisaAsylum           = "asylum"            // Refugee / Subsidiary Protection
    VisaWorkingHoliday   = "working_holiday"   // WHV / Youth Mobility / US J-1 SWT
    VisaDigitalNomad     = "digital_nomad"     // Remote Worker / DNV (ESP, PRT D8, EST, HRV, THA DTV, etc.)
    VisaShortStay        = "short_stay"        // Tourist / Schengen C / <6m nomad hop (no local employment)
)

// Tax regime classes on CountryComponent / SimLODCountry.
const (
    TaxRegimeWorldwide       = "worldwide_standard" // Standard 183-day worldwide taxation
    TaxRegimeSpecialExpat    = "special_expat_flat" // e.g., ESP Beckham Law (24%), PRT IFICI (20%)
    TaxRegimeTerritorial     = "territorial"        // e.g., THA/MYS/PAN/GEO/SGP foreign-source relief; ARE 0%
    TaxRegimeCitizenship     = "citizenship_based"  // USA worldwide filing with FEIE + Foreign Tax Credit (FTC) (Locked G2)
)

type VisaRecord struct {
    CountryISO3         string            `json:"country_iso3"`
    CountryID           kernel.EntityID   `json:"country_id,omitempty"`
    Kind                string            `json:"kind"`
    SponsorFirmID       kernel.EntityID   `json:"sponsor_firm_id,omitempty"`   // skilled_work, ict
    SponsorSpouseID     kernel.EntityID   `json:"sponsor_spouse_id,omitempty"` // spouse_family
    DependentIDs        []kernel.EntityID `json:"dependent_ids,omitempty"`     // accompanying RelSpouse / minor RelChild (G3)
    LockedAssetID       kernel.EntityID   `json:"locked_asset_id,omitempty"`   // investor
    GrantedAtTick       kernel.Tick       `json:"granted_at_tick"`
    ExpiresAtTick       kernel.Tick       `json:"expires_at_tick"`             // 0 = indefinite (citizen/PR/free_movement)
    GraceUntilTick      kernel.Tick       `json:"grace_until_tick,omitempty"`  // 2-3 ticks post-layoff / divorce review
    RenewableLeft       int               `json:"renewable_left,omitempty"`
    WorkRight           string            `json:"work_right"`                  // "full", "employer_bound", "part_time", "seasonal", "remote_only", "none"
    ExpatTaxActiveUntil kernel.Tick       `json:"expat_tax_until,omitempty"`   // e.g., Beckham Law 72m / IFICI 120m
    ExpatFlatTaxRate    float64           `json:"expat_flat_tax_rate,omitempty"`
}
```

#### Component Field Extensions
- **`PersonComponent`:**
  - `CitizenshipISO3s []string` (supports dual/multiple citizenship; index 0 mirrors `CitizenshipCountryID`)
  - `ActiveVisas []VisaRecord` (permits held across active & SimLOD countries)
  - `UsedWorkingHolidays []string` (ISO3 list enforcing once-per-country lifetime WHV cap)
  - `PresenceWindow []string` (rolling 12-tick ring buffer of `ResidenceCountryISO3` for exact trailing-12m 183-day presence counts)
  - `CountryStayMonths map[string]int` (cumulative legal residency months toward PR & naturalization per ISO3)
  - `NomadMode bool` (toggled when living abroad under `VisaDigitalNomad` or `VisaShortStay` with remote income)
  - `RecentMoveTicks []kernel.Tick` (rolling 24-tick move log driving nomad-churn stress & admin bandwidth)
  - `LanguageFluencies map[string]float64` (`0.0..100.0` CEFR scale across the 22 macro-languages in `GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`: native birth language seeded at `100.0`, grown via `CmdTakeLanguageCourse` and in-country immersion, Locked G4)
  - `ActiveLanguageCourse string` (optional macro-language ID currently studied via monthly course; `6 BW`, `0.08x` city median wage tuition)
  - `SpouseJobSearchMonths int` (tracks host-country job search ticks for an accompanying spouse on a dependent visa, Locked G3)
- **`CountryComponent` & `SimLODCountry` (`worlddata.sqlite` v3 + `geography.yaml`):**
  - `PrimaryLangs []string` (birth/official macro-language IDs from the 22-language set)
  - `EnglishProficiencyTier string` (`"high"`, `"moderate"`, `"low"` per EF EPI; sets age-18 baseline English fluency & MNC English-hub waiver)
  - `MobilityBlocs []string` (e.g., `eu_eea`, `trans_tasman`, `cta_uk_ie`, `mercosur`, `eaeu`, `gcc`, `ecowas`)
  - `PassportTier int` (`1..4`, derived from Visa-Free Access index; drives consular base approval odds)
  - `TaxRegime string` (`worldwide_standard`, `special_expat_flat`, `territorial`, `citizenship_based`)
  - `ExpatFlatTaxRate float64`, `ExpatTaxMonths int` (e.g., `ESP`: `0.24` / `72m`; `PRT`: `0.20` / `120m`)
  - `DNVEnabled bool`, `DNVIncomeMult float64` (`2.0..4.0` local median/min wage), `DNVSavingsUSD kernel.Amount`, `DNVDurationMonths int`
  - `GoldenVisaMinUSD kernel.Amount`, `GoldenVisaAllowRealEstate bool` (`0` = closed, e.g., `ESP` abolished April 2025)
  - `NaturalizationYears int` (`3..10`), `DualCitizenshipAllowed bool`
  - `IntlTuitionMult float64` (`1.0` for `DEU`/`AUT`/`ARG` public hubs, `2.0..3.5` for `USA`/`GBR`/`AUS`/`CAN`; note `NOR` introduced non-EEA international tuition in 2023 per `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`)
  - `PostStudyWorkMonths int`, `PostStudySTEMBonusMonths int`
  - `WHVPartnerGroup string` (bilateral youth mobility treaty cluster)
- **`FirmComponent`:**
  - `MNCGroupID string` (empty for domestic firms; shared canonical ID from `packs/modern-2026/mncs.yaml` across sister entities in multiple cities/countries)
  - `HQCountryISO3 string`
  - `IsSubsidiary bool`
  - `VisaSponsorshipTier int` (`0` = domestic only, `1` = skilled sponsorship eligible, `2` = MNC global blanket L-1/ICT)
- **`CareerComponent`:**
  - `PartTimeFraction float64` (`1.0` full-time; `0.5` for student-visa term-time cap `20–24h/wk`)
  - `ExpatStipendMonthly kernel.Amount` (paid during active `VisaICT` assignments)
  - `CumulativeMNCMonths int` (preserved across internal ICT transfers so promotion/seniority is not wiped)

### 1.3 System Lifecycle & Command Surface

A new stateless `internal/systems/migration` system executes in `kernel.PhasePlayer` (strictly before `career.System` and `household.System`) to:
1. Advance `PresenceWindow` and recompute tax residency using the upgraded 3-rule + OECD Art. 4(2) + US `FTC`/`FEIE` engine.
2. Decrement visa expirations, adjudicate pending Asylum/Visa extensions, enforce `2–3` tick grace periods after layoff/divorce, and trigger forced repatriation interrupt (`immigration_status_expiry`) if unresolved.
3. Accrue `CountryStayMonths` for PR (`36m–60m`) and Citizenship naturalization eligibility (`36m–120m`).
4. Enforce Student Visa term-time work-hour caps and auto-convert graduating foreign students onto `VisaPostStudyWork`.
5. Advance `ActiveLanguageCourse` progress and in-country immersion fluency gains, resolve accompanying-spouse local job search rolls (`G3`), and apply Nomad timezone desync stress and Long-Distance Relationship (`LDR`) decay modifiers.

#### Two-Phase Commands (`Plan` pure / `Execute` mutating + Decision Queue)

| Command | Release | Duration | Risk Model | Primary Effect |
| :--- | :---: | :---: | :--- | :--- |
| `apply_visa` | `v0.14.0`–`v0.14.2` | `1m–2m` | Stochastic (`ComputeLogOdds`) | Applies for `skilled_work`, `student`, `spouse_family`, `investor`, `asylum`, `working_holiday`, or `digital_nomad` visa for any of 186 countries (auto-promotes SimLOD country in `Execute` on approval; includes `AccompanyFamily` toggle raising thresholds `+35%` when bringing family) |
| `relocate` / `promote_and_relocate` | `v0.14.0` | `2m` | Deterministic (gated) | Moves character (and accompanying `RelSpouse`/minor `RelChild` if `AccompanyFamily: true`) to target city **only if** domestic, free-movement bloc, citizen/PR, valid `ActiveVisa`, or eligible `VisaShortStay` (`< 6m` nomad hop); triggers Exit Tax **only** on permanent tax-residency departure |
| `take_language_course` | `v0.14.0` | `1m` (toggle) | Deterministic | Starts/stops a monthly course in any of the 22 macro-languages (`6 BW`, `0.08x` local median wage tuition, capped at `85 / C1` without real immersion) |
| `apply_naturalization` | `v0.14.0` | `2m` | Stochastic (high) | Converts eligible long-term resident (`CountryStayMonths >= NaturalizationYears*12` or accelerated spouse track + host language `>= 50 B1`) to Citizen; prompts renunciation if destination disallows dual citizenship |
| `enroll_education` (extended) | `v0.14.1` | `1m–2m` | Stochastic | Adds optional `TargetCountryISO3` / `TargetCityID` and `AccompanyFamily` for Study Abroad; bundles university admission + language gate + `VisaStudent` underwriting |
| `request_ict` | `v0.14.2` | `2m` | Stochastic (`ComputeLogOdds`) | Requests Intra-Company Transfer (`VisaICT`) to a sister MNC hub city; preserves tenure credit, grants expat stipend, honors `AccompanyFamily`, promotes target SimLOD country if needed |
| `toggle_nomad_mode` | `v0.14.2` | `1m` | Deterministic | Enables/disables Digital Nomad lifestyle optimizations (short-term furnished housing, presence tracker HUD, remote tax-treaty mode) |
| `open_foreign_subsidiary` | `v0.14.2` | `2m` | Stochastic | Allows scaled `PlayerOwned` firm (`Headcount >= 50`, `12m` positive EBITDA) to establish a sister entity in a foreign city, converting the firm into a player-founded MNC |

---

## 2. Six Global Relocation & Visa Pathways

All stochastic visa decisions use `statsdb.ComputeLogOdds` (`p = clamp(sigmoid(logit(p0) + sum(beta_i * x_i)), p_min, p_max)`) per `PROBABILITY_CALIBRATION.md` Section 4, exposing marginal factor breakdowns identically in `Preview()` and `Execute()`.

```mermaid
flowchart TD
    Move["Intent: Move to Foreign Country (186 Countries)"] --> CheckBloc{"Citizen, PR, or Free-Movement Bloc?"}
    CheckBloc -- Yes --> Instant["Pathway 1: Instant Entry & Full Work Rights (100%)"]
    CheckBloc -- No --> ChoosePath{"Select Visa Pathway"}
    ChoosePath --> P2["Pathway 2: Skilled Work Sponsorship (Job Offer + Degree/Salary Floor)"]
    ChoosePath --> P3["Pathway 3: Study Abroad (Foreign Uni + Student Visa -> Post-Study Work)"]
    ChoosePath --> P4["Pathway 4: International Marriage / Family Reunification (Spouse Sponsor)"]
    ChoosePath --> P5["Pathway 5: Investor / Golden Visa (Capital / Property / Fund Lockup)"]
    ChoosePath --> P6["Pathway 6: Humanitarian / Asylum (Origin Crisis / Conflict Gate)"]
    ChoosePath --> P7["Youth Program: Work & Travel / WHV (Age 18-30/35 · 3m-12m)"]
    ChoosePath --> P8["MNC Fast-Track: Intra-Company Transfer (L-1 / EU ICT)"]
    ChoosePath --> P9["Remote Path: Digital Nomad Visa / Short-Stay Hop (<6m)"]
    P2 & P3 & P4 & P5 & P6 & P8 & P9 --> PR["Accrue Residency (3y-5y) -> Permanent Residency -> Naturalization"]
```

### 2.1 Pathway 1: Citizenship & Free-Movement Blocs
- **Real-World Blocs Modeled Across 186 Countries:**
  - `eu_eea`: 27 EU states + `NOR`, `ISL`, `LIE`, `CHE` (full residence, study, and labor mobility; Schengen borderless travel).
  - `cta_uk_ie`: `GBR` <-> `IRL` (Common Travel Area, full reciprocal work/residence).
  - `trans_tasman`: `AUS` <-> `NZL` (Special Category Visa).
  - `mercosur`: `ARG`, `BRA`, `PRY`, `URY`, `BOL` + associate residence accord (`CHL`, `COL`, `PER`, `ECU`).
  - `eaeu`: `RUS`, `KAZ`, `BLR`, `ARM`, `KGZ` (work-permit-exempt labor mobility).
  - `gcc`: `ARE`, `SAU`, `QAT`, `KWT`, `OMN`, `BHR`.
  - `ecowas`: `NGA`, `GHA`, `SEN`, `CIV`, etc.
- **Rules:** `100%` deterministic approval, `$0` visa fee, `WorkRight = "full"`, immediate access to local domestic/onsite job boards and public domestic tuition rates.
- **Naturalization & Dual Citizenship:**
  - Standard residency clock: `5y` (`DEU`, `FRA`, `GBR`, `PRT`, `USA` PR->Citizen, `CAN` `3y`, `AUS` `4y`, `ESP` `10y` or `2y` for Ibero-American citizens, `CHE` `10y`, `JPN` `5y`, `SGP` PR->Citizen selective).
  - Dual-citizenship restriction: `JPN`, `SGP`, `CHN`, `IND`, `AUT`, `NLD` (with spouse exception) require renouncing prior citizenship upon naturalization, firing an explicit confirmation delta and triggering origin `ExitTax` if `NetWorthUSD > ExitTaxThreshold`.

### 2.2 Pathway 2: Skilled Work Sponsorship
- **Integration with `applyJobHandler` & `v0.8.0` Careers:**
  - Players without local work rights can apply to foreign `onsite`/`domestic` roles at firms with `VisaSponsorshipTier >= 1` (all MNCs + mid/large firms in `tech`, `finance`, `science`, `energy`, `defense` excluding citizenship-restricted defense roles).
  - **Hard Gates:** `Rung >= 2` (or `v0.8.0` Bachelor's/Master's/PhD degree matching role major), salary offer meets destination statutory floor:
    - **EU Blue Card (Directive (EU) 2021/1883):** `>= 1.5x` national average gross wage (e.g., Germany `€50,700/yr`), reduced to `>= 1.2x` (`€45,934/yr` in Germany) for STEM/Health shortage roles or recent graduates.
    - **US H-1B / Cap-Subject Pool:** Bachelor's+ degree required; models annual quota lottery friction (`~25%–35%` selection odds for cap-subject private firms, bypassed for `science` cap-exempt research labs or `O-1` extraordinary ability when `Reputation >= 65` & `Rung >= 4`); post-selection petition approval `~94%–98%` (USCIS FY2024–2025).
    - **UK Skilled Worker / SGP Employment Pass:** Salary `>= 1.25x` local median wage + degree/points threshold.
- **Approval Model (`ComputeLogOdds`):**
  - Cold foreign job + visa combined flow splits cleanly into (a) Employer Offer (`apply_job` odds with `-0.18` sponsorship friction delta, reduced to `-0.05` if candidate holds local `VisaPostStudyWork` or domestic degree) and (b) Consular Visa Adjudication (`p0 = 0.85` calibrated to Schengen ~`85.4%` global approval and USCIS `>90%` approved petitions, shifted by `PassportTier`, `CriminalRecord`, `SanctionRisk`, and salary multiple above statutory floor; lottery factor applied separately for cap-subject destinations).
- **Employer Lock & Layoff Grace Period:**
  - `WorkRight = "employer_bound"`. Changing employers requires a sponsorship transfer (`1m`, `92%` approval).
  - On layoff (`career.EventJobLost`), `GraceUntilTick = Tick + 2` (USA 60-day rule) or `Tick + 3` (EU/UK 90-day rule). If unemployed when grace expires, an interrupt modal fires: accept emergency return relocation, convert to Student/Nomad/Spouse visa if eligible, or enter `irregular_overstay` (`+3.0/mo` `ComplianceRisk`, blocks legal jobs, risks deportation + `5y` re-entry ban).

### 2.3 Pathway 3: Study Abroad & Post-Study Work Permits
- **Applying to Foreign Universities (`CmdEnrollEducation` with `TargetCountryISO3`):**
  - Integrates directly with `v0.8.0` national degree tiers (`Bachelor`, `Master`, `Diplom`, `MD`, `JD`, `PhD`) and academic majors.
  - **Tuition & Financial Proof:**
    - `TuitionLocal = BaseTuition * IntlTuitionMult * (1 - ScholarshipDiscount)`. Public tuition-free hubs (`DEU`, `AUT`, `ARG`) keep `IntlTuitionMult = 1.0` (`~$500–$1,500/yr` admin fee; note `NOR` applies non-EEA tuition post-2023 per `GLOBAL_TUITION_AND_UNI_TIERS_SPEC.md`), whereas `USA`, `GBR`, `AUS`, `CAN` apply `2.2x–3.2x` international tuition premiums.
    - Proof of subsistence funds required in `Plan()` (blocked account / bank balance `>= 12m` frugal host living cost, e.g., Germany *Sperrkonto* `~€11,904/yr`, unless covered by `100%` merit scholarship or `PhD` stipend).
  - **Language Admission Gate (`G4`):** Foreign admissions require `>= 60 (B2)` fluency in a host primary language OR `>= 70 (B2+)` in `english` for English-taught programs (available in `high`/`moderate` `EnglishProficiencyTier` countries).
  - **Student Visa Odds:** Base `p0 = 0.72` (anchored to US F-1 `60%–70%` and UK/EU `80%–90%` approval ranges), shifted by `PassportTier`, financial coverage ratio (`+35%` proof-of-funds if `AccompanyFamily: true`), `Education` fit, and clean `LegalStatus` / `v0.17.0` Criminal Record.
- **Term-Time Work-Hour Restrictions (Real-World Calibrated):**
  - Active `VisaStudent` sets `WorkRight = "part_time"` (`PartTimeFraction = 0.50`, halving both `BandwidthCost` and `MonthlySalary` on eligible `Rung 1–2` or `research_assistant` jobs, and disallowing `start_business` self-employment where prohibited by law):

| Country | Real-World Student Work Cap | Worldline Simulation Mapping | Post-Study Work Permit |
| :--- | :--- | :--- | :--- |
| **USA (F-1)** | `20h/wk` term (on-campus only); `40h/wk` breaks; no unauthorized off-campus work | `PartTimeFraction = 0.50` restricted to `research_assistant` / campus roles; zero business launch | **OPT:** `12m` standard + `24m` STEM major extension (`36m` total) |
| **UK (Student)** | `20h/wk` degree-level (`10h/wk` sub-degree); full-time holidays; no self-employment | `PartTimeFraction = 0.50` (`0.25` vocational); `start_business` blocked | **Graduate Route:** `24m` (`18m` post-2027 rules); `36m` PhD |
| **Germany (§16b)** | `140` full days or `280` half days/year (`~20h/wk` avg); HiWi exempt | `PartTimeFraction = 0.55` across local `Rung 1–2` & lab roles | **Job-Seeker Permit:** `18m` unrestricted work rights |
| **Canada (Study)** | `24h/wk` off-campus during term; unlimited on-campus & scheduled breaks | `PartTimeFraction = 0.60` across local `Rung 1–2` roles | **PGWP:** matches program length up to `36m` (`2y+` / Master's) |
| **Australia (500)** | `48h/fortnight` term; unlimited breaks; **PhD/Research Master's unlimited** | `PartTimeFraction = 0.60` (`1.0` full-time if `PhD`) | **Subclass 485:** `24m` BS/MS, `36m` PhD, `18m` vocational |
| **Other 181 Countries** | Derived by GDP/Region tier (`15h–20h/wk` default) | `PartTimeFraction = 0.50` | `12m` (`18m` STEM/PhD) in OECD/high-income; `6m` developing |

- **Post-Study Work Conversion:** Upon graduating abroad (`household/system.go` degree completion), `VisaStudent` automatically transitions to `VisaPostStudyWork` (`WorkRight = "full"`, employer-unrestricted) for `PostStudyWorkMonths` (+ `PostStudySTEMBonusMonths` if `v0.8.0` major is Engineering/CS/Natural Sciences/Medicine). Obtaining a qualified job during this window converts to `VisaSkilledWork` with a `+0.25` log-odds sponsorship bonus (bypassing foreign recruitment friction).
- **Academic Prestige & Language:** Graduating from a top-GDP / high-`TertiaryEnrollRate` foreign country grants cumulative immersion fluency (plus `+10` completion bonus in host language on `0..100` scale), `+4` `Reputation`, and removes foreign-credential discount when applying in OECD markets.

### 2.4 Pathway 4: International Marriage, Family Reunification & Accompanying Family Choice (`v0.14.1`)
- **Integration with `v0.12.0`–`v0.13.0` Relationships & `commands_social.go`:**
  - **Hard Gates:** Active `kernel.RelSpouse` relation with an entity holding `VisaCitizen` or `VisaPermanentRes` in target country; `RelSpouse.Strength >= 65`; minimum `6` months relationship history (or cohabitation/child) to block instant marriage-fraud exploits.
  - **Sponsor Income Floor:** Combined household income or sponsor salary `>= 0.85x` destination median wage (or liquid savings `>= 24m` frugal living cost), modeling real thresholds (e.g., UK family visa minimum income, US I-864 poverty guideline).
  - **Approval Odds:** Base `p0 = 0.88`, penalized steeply (`-1.2` log-odds) if married `< 3m` before applying ("consular sham-marriage scrutiny" interrupt event with interview roll), criminal record (`v0.17.0`), or active sanctions.
  - **Rights & Fragility:** Grants `WorkRight = "full"` (unrestricted employment + business ownership) and cuts `NaturalizationYears` by `40%` (e.g., `5y -> 3y` in USA/DEU/PRT). If `CmdDivorce` executes before `24m` of married residency (`PR` conversion), visa enters a `3m` grace review (`GraceUntilTick`) requiring switch to Skilled Work/Nomad/Student or departure.
- **Accompanying Family vs. Leave-Home LDR Choice (Locked `G3`):**
  - On **any** cross-border Work, ICT, Student, Digital Nomad, or Investor relocation when the actor has a living `RelSpouse` or minor `RelChild` (`Age < 18`), the Action Preview requires choosing between:
    1. **Move Together (`AccompanyFamily: true`):** Raises visa income / proof-of-funds requirement by **`+35%`** (`1.35x` baseline threshold), moves `RelSpouse` and minor `RelChild` into the target city in `Execute()`, and issues dependent permits (`VisaRecord.DependentIDs`). An accompanying spouse severs prior origin `RemoteOnsite`/`RemoteDomestic` employment (retaining `RemoteGlobal` or in-range `RemoteRegional`) and runs a host-country **local job search** loop (`2m–6m` weighted by spouse education, host language fluency, and dependent work authorization; unrestricted on `VisaICT`/`VisaSkilledWork`/`VisaSpouseFamily`/`VisaFreeMovement`, remote-only on `VisaDigitalNomad`). Zero LDR penalty.
    2. **Leave Family at Home (`AccompanyFamily: false`):** Keeps single-applicant `1.0x` visa financial floor and preserves the spouse's home job and children's current schooling, but places the household in **Long-Distance Relationship (`LDR`)** mode (`-0.40/mo` spousal strength decay, `+1.2/mo` stress, and `+0.35/mo` `v0.12.1` `Strain`, offset only by paid periodic cross-border visit actions or later family reunification).

### 2.5 Pathway 5: Investor / Golden Visa
- **Real-World Calibrated Regimes (2025–2026 Rules):**

| Country | Status (2025–2026) | Minimum Capital Lock | Qualifying Asset Classes in Worldline | Stay Requirement |
| :--- | :---: | :--- | :--- | :--- |
| **Portugal (`PRT`)** | Active | `€500,000` (or `€250k` culture) | Equity/VC fund (`KindMarket`), R&D, or `KindBusiness` (`10` jobs); **real estate excluded** | `~7d/yr` (no tax residency trigger) |
| **Greece (`GRC`)** | Active | `€800,000` Athens/islands; `€400,000` other | Residential `KindProperty` (locked; no short-term flip) | `0d/yr` |
| **UAE (`ARE`)** | Active | `AED 2,000,000` (`~$545,000`) | `KindProperty` (`5y`) OR `KindBond`/fund/`KindBusiness` (`10y`) | `0d/yr` |
| **Malta (`MLT`)** | Active (MPRP) | `€375k` property + `€99k` fees + `€500k` assets | `KindProperty` + Treasury fee (non-refundable) -> instant PR | `0d/yr` |
| **Spain (`ESP`)** | **Closed** (Apr 2025) | N/A (`GoldenVisaMinUSD = 0`) | Abolished under Organic Law 1/2025; redirect players to DNV/Beckham | N/A |
| **USA (`USA` EB-5)** | Active | `$800,000` TEA / `$1,050,000` standard | `KindBusiness` or Capital Pool escrow (`10` jobs) -> PR | Standard PR stay |
| **Singapore (`SGP` GIP)** | Active | `S$10,000,000` (`~$7.5M`) | `KindBusiness` / approved fund -> PR | Renewal presence |

- **Mechanics:** Capital lock transfers via SFC (`actor -> TreasuryID` for fees; `KindProperty`/`KindBond`/`KindBusiness` tagged `LockedAssetID` on `VisaRecord`). Selling the locked asset before obtaining `VisaPermanentRes` immediately revokes the Golden Visa (`3m` grace).
- **Tax Residency Separation:** Because Golden Visas impose `0d–14d/yr` physical presence minimums, holding an Investor Visa does **not** force `TaxResidencyCountryID` to flip unless the actor physically resides `>= 6m` in trailing 12 months.

### 2.6 Pathway 6: Humanitarian / Asylum
- **Strict Eligibility Gate:** Unlocked **only** when the actor's `CitizenshipCountryID` or current `ResidenceCountryID` experiences severe crisis (`Stability < 35`, `SanctionRisk >= 0.70`, or active `v0.16.0` macro/geopolitical shock / `v0.17.1` conflict or catastrophe crisis flag). Unavailable for stable OECD citizens.
- **Mechanics & Calibration:**
  - Cost: Low travel cost (`0.15x` origin median wage, zero visa fee).
  - Adjudication Queue: `3m–6m` pending status (`WorkRight = "none"` during adjudication, modest `TreasuryID -> actor` asylum subsistence stipend equal to `0.60x` frugal living cost, `+1.5/mo` stress).
  - Recognition Odds (`ComputeLogOdds`): Grounded in EUAA / UNHCR first-instance recognition dispersion (`~3%` safe-origin baseline up to `~84%–87%` active conflict/collapsed stability `Stability < 20`), unaffected by wealth/education (distinct from economic visas).
  - Outcome: Approval grants `VisaAsylum` (`WorkRight = "full"`, `5y` path to PR, blocked from returning to origin country without forfeiting status). Rejection triggers an interrupt (`appeal` for `3m` at `20%` overturn odds vs `voluntary_return`).

### 2.7 Languages & Multilingual Fluency (`v0.14.0` / `v0.14.1` — Locked `G4`)

Consumes the compact 22 macro-language set and EF EPI proficiency tiers defined in [`docs/design/GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`](GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md) Section 3:

- **Fluency Scale (`0–100` -> CEFR):** `0–19` (`A1`), `20–39` (`A2`), `40–59` (`B1`), `60–79` (`B2`), `80–94` (`C1`), `95–100` (`C2 / Native`).
- **Acquisition & Decay Channels:**
  1. **Native Birth Language (`bootstrap.go`):** Every character starts at `100` (`C2 / Native`, zero decay) in their birth country's `PrimaryLangs`, plus an age-18 baseline in `english` derived from `EnglishProficiencyTier` (`high`: `100` native / `68` non-native; `moderate`: `45`; `low`: `20`, modulated by hidden `INT` and schooling tier).
  2. **Language Courses (`CmdTakeLanguageCourse`, `v0.14.0`):** Active monthly study toggle costing `6 BW` and `0.08x` local city median wage (`Actor -> HouseholdPoolID`). Gains `+5.5 / FSIDifficulty * (1 + (INT-10)*0.04) * familyBonus` per month (same language family reduces learn time by `35%`; classroom courses cap at `85 / C1` without real-world immersion).
  3. **In-Country Immersion (`migration.System`):** Automatic monthly gain while residing in a country speaking the language: `+2.5 / FSIDifficulty` per month general residence, boosted to `+4.0 / FSIDifficulty` per month when working onsite, studying abroad (`VisaStudent`), or participating in Work & Travel / Cultural Exchange (`VisaWorkingHoliday`). Reaches `95+` over `2–4y`.
  4. **Unused Decay:** Non-native languages (`< 95`) not used in residence, job, or active course decay by `-0.35/mo` when `< 85` (permanent floor at `35` once `B2 / 60` is achieved; native languages never decay).
- **Mechanical Impact Across Global Mobility (`ComputeLogOdds`):**
  - **Foreign Onsite Jobs (`apply_job`):** Host language `< 60 (B2)` applies `-0.95` log-odds (`-1.45` in `legal`/`healthcare`/`public_policy`), softened to `-0.25` in `tech`/`finance`/`science` MNC and English-working hubs (`EnglishProficiencyTier == "high"`) when actor has `english >= 75`.
  - **Study Abroad (`v0.14.1`):** Requires `>= 60 (B2)` in host primary language OR `>= 70 (B2+)` in `english` for English-taught programs.
  - **Social Integration Abroad:** Host language `< 40 (A2)` reduces organic host-country friendship formation speed by `-15%`.
  - **Citizenship Naturalization (`v0.14.0`):** Hard gate `>= 50 (B1)` in at least one host primary language.

---

## 3. Work & Travel / Working Holiday Programs (`Ages 18–30` / `18–35`)

Designed as an accessible early-adulthood global mobility arc that bridges Ages `18–30` (before high-rung sponsorship or large capital reserves are attainable).

### 3.1 Real-World Eligibility & Bilateral Matrix
- **Two Sub-Programs:**
  1. **Reciprocal Working Holiday / Youth Mobility (`VisaWorkingHoliday`, `12m`, optional `2nd` year in `AUS`/`CAN` if completing regional work):**
     - **Age Bracket:** `18–30` inclusive default (e.g., `JPN` MOFA WHP, `DEU`, `GBR` YMS standard, `AUS` Subclass 417/462 standard, `CAN` IEC standard); extended to **`18–35` inclusive** for bilateral partner clusters (`AUS`, `CAN`, `GBR`, `IRL`, `FRA`, `DEU`, `NZL`, `KOR`, `DNK`, `FIN`).
     - **Reciprocity:** Available between countries sharing a `WHVPartnerGroup` (high-income bilateral youth mobility treaty network: `~40` OECD/partner states). Citizens outside the bilateral WHV network cannot use WHV directly, but enrolled university students can access **Summer Work Travel**.
  2. **Seasonal Work & Travel (`USA` J-1 Summer Work Travel & European seasonal youth exchange, `3m–4m`):**
     - Available to **enrolled university students** (`pc.EnrolledDegree != ""`, Ages `18–29`) from `140+` non-sanctioned countries during summer term windows (ticks `5–8` of calendar year).
     - Does **not** pause or cancel home degree progress (`DegreeMonthsLeft` continues smoothly) and incurs zero exit tax.
- **Lifetime & Financial Constraints:**
  - Once per destination ISO3 (`UsedWorkingHolidays` guard).
  - Low entry barrier: Program + flight fee `= 0.25x` destination median wage + proof of modest return-ticket savings (`~1.5m` host frugal living cost, e.g., `~AUD 5,000` / `CAD 2,500` / `£2,530`).

### 3.2 Labor Scope & Gameplay Payoffs
- **Job Restrictions:** `WorkRight = "seasonal"` — permits `Rung 1–2` roles in `consumer`, `real_estate`, `tech` (entry IT/junior), and hospitality/seasonal work. Single-employer cap of `6m` in `AUS`/`DEU`-style regimes (prompts city/job hop midway through a 12m stint).
- **Character Growth & Emergent Loops:**
  - **Cultural & Language Growth:** Immersion gain of `+4.0 / FSIDifficulty` per month in host language (`+22` to `+48` points over 12m on the `0–100` CEFR scale), `+0.35/mo` `Education` (soft-cap scaled), `-1.2/mo` ambient stress (novelty/travel buffer for first 6 months).
  - **Trait Unlock (`EarnedTraits`):** Completing `>= 6m` abroad on WHV/W&T grants `earned:cosmopolitan` (`+5%` global interview/networking odds, `-20%` relocation culture-shock stress).
  - **International Relationships:** Multiplies organic `social.System` friend/partner spawn chance by `2.2x` with local host-country nationals (creating authentic romantic arcs that can later qualify for Pathway 4 Marriage Visa).
  - **Sponsorship Bridge:** At month `9–12` of a WHV, if `Performance >= 75` and degree/major prerequisites are met, an interactive storylet (`whv_sponsorship_offer`) offers a `10%–22%` chance (scaled by `INT`/`CHA`/`LCK` and local unemployment) for the employer to sponsor conversion directly into `VisaSkilledWork` without leaving the country.
  - **Opportunity Integration (`cultural_exchange`):** Wires directly into the existing `cultural_exchange` opportunity (`opportunities/system.go:313`, `commands_modern.go:1849-1857`) so accepting the full exchange executes an actual abroad stay on `VisaWorkingHoliday` (Section 6.2).

---

## 4. Multinational Corporations (MNCs) & Internal Cross-Border Transfers (`v0.14.2`)

### 4.1 Modeling MNCs Across Active & SimLOD Cities (Locked `G1`)
- **Deterministic Satirical Corporate Analogue Registry (`packs/modern-2026/mncs.yaml`):**
  - Defines **`30–40` satirical, trademark-safe fictionalized global corporate analogues** spanning core economic sectors (`tech`, `finance`, `energy`, `consumer`, `healthcare`, `legal`, `defense`/industrial), each with bilingual `en`/`ru` localization, a canonical `MNCGroupID`, `HQCountryISO3`, `SectorID`, `VisaSponsorshipTier = 2`, and a pack-defined hub footprint (`FootprintCities []string`, `4–8` cities per MNC spanning active core cities and Tier-1 SimLOD global hubs such as New York, San Francisco, Austin, London, Frankfurt, Berlin, Zurich, Dublin, Amsterdam, Paris, Singapore, Tokyo, Seoul, Hong Kong, Shanghai, Bangalore, Dubai, Toronto, Sydney, Sao Paulo, and Istanbul).
  - Instead of bloating entity counts with thousands of inactive foreign subsidiaries, MNC identity is stored as a lightweight shared `MNCGroupID` tag on `FirmComponent`, instantiating live sister entities on demand when a country is active or promoted via `PromoteCountryToActive`.
  - **Bootstrap & Promotion Seeding:** In `bootstrap.go` and `simlod.go:PromoteCountryToActive`, `~30%` of firms in eligible sectors within Tier-1 hub cities (`Population >= 1M` or capital) are deterministically linked to matching `mncs.yaml` entries (`MNCGroupID != ""`, `VisaSponsorshipTier = 2`), preserving exact `SplitRNG` reproducibility and strict `packcheck` validation.
  - **Representative Fictionalized Analogues (`packs/modern-2026/mncs.yaml`, `30–40` total entries):**
    - `mnc:stratos_cloudworks` (*Stratos Cloudworks* — `tech` cloud/AI): San Francisco, New York, Dublin, Berlin, Zurich, Singapore, Tokyo, Bangalore
    - `mnc:citrus_devices` (*Citrus Devices Corp.* — `tech` hardware/silicon): San Francisco, Austin, London, Munich/Berlin, Shanghai, Tokyo, Singapore
    - `mnc:monolith_bancorp` (*Monolith Global Bancorp* — `finance` banking): New York, London, Frankfurt, Zurich, Singapore, Tokyo, Hong Kong, Dubai
    - `mnc:boreal_petroleum` (*Boreal Energy & Grid* — `energy` major): Austin, London, Amsterdam, Singapore, Lagos, Dubai
    - `mnc:omnibox_retail` (*Omnibox Global Retail* — `consumer` logistics/retail): New York, London, Berlin, Paris, Tokyo, Istanbul, Sao Paulo, Shanghai
    - `mnc:helix_biopharma` (*Helix BioPharma AG* — `healthcare` pharma): Zurich, Boston/New York, London, Berlin, Tokyo, Singapore
    - `mnc:kurogane_motors` (*Kurogane Mobility Group* — `consumer`/industrial auto): Tokyo, Berlin, Austin, Shanghai, Sao Paulo, London
  - **Player-Founded MNCs (`CmdOpenForeignSubsidiary`):** Any `PlayerOwned` `KindBusiness` with `Headcount >= 50`, `Productivity >= 1.4`, and `12m` positive trailing EBITDA can pay `24m` target-city median wage to open a foreign subsidiary (auto-promoting target SimLOD country if needed), granting the founder/owner `MNCGroupID` status and `VisaICT` (L-1A executive) transfer eligibility into that market.

### 4.2 Intra-Company Transfer (`CmdRequestICT` — L-1 / EU ICT)
- **Eligibility Gates (`Plan()`):**
  - Currently employed at a firm with `fc.MNCGroupID != ""`.
  - `career.TenureMonths + career.CumulativeMNCMonths >= 18` (strictly exceeding statutory US L-1 12-month and EU ICT 3–12 month baselines to prevent trivial job-hop teleporting).
  - `career.Rung >= 2` (Specialists -> US L-1B / EU ICT Specialist; `Rung >= 4` or `v0.8.0` Management Track -> US L-1A / EU ICT Manager).
  - `career.Performance >= 68` and employer `fc.DistressStreak == 0`.
  - Target city is in the MNC's `FootprintCities` and is in a different country than `EmployerCountryID`.
- **Approval Odds (`ComputeLogOdds`):**
  - **No quota lottery** (matches real-world US L-1 and EU ICT Directive 2014/66/EU non-capped status).
  - Base internal HR + consular approval `p0 = 0.82` (compared to `0.35–0.55` cold foreign sponsorship), shifted by:
    - `Performance` above 68 (`+0.03` logit per point up to `+0.80`)
    - `Rung` (`+0.35` logit for L-1A Management/Rung 4+)
    - `Reputation` & `Charisma` (`+0.25` logit)
    - Destination `SanctionRisk` / bilateral tension (`-1.5` logit if sanctioned)
    - Employer `MNC` profitability (`+0.20` logit if positive EBITDA streak `>= 6m`)
- **Duration Caps, Cooling-Off & Residency Bridge:**
  - **USA (`L-1A` / `L-1B`):** `36m` initial, extendable to `84m` (`7y`, Manager/Rung 4+) or `60m` (`5y`, Specialist/Rung 2–3); `12m` physical absence cooling-off after cap unless converting to PR (L-1A qualifies for fast-track EB-1C PR conversion after `24m`).
  - **EU (`ICT Directive 2014/66/EU`):** `36m` max (`3y`); includes `90d/180d` short-term intra-EU mobility; holder may convert in-country to **EU Blue Card** (`VisaSkilledWork`) for permanent residency progression.
  - **Other Countries:** `36m` renewable once to `60m`.
- **Compensation & Career Acceleration:**
  - **Zero Moving Cost:** Employer firm pays `100%` of relocation cost (`FirmID -> TargetHHPool` in SFC ledger).
  - **Salary Re-Benchmarking + Expat Stipend:** Base salary adjusts to `max(TargetCityRoleSalary, 0.90 * OldSalaryFXConverted)` so transferring to a lower-COL emerging hub never cuts pay catastrophically; adds `ExpatStipendMonthly = 0.15 * TargetCity.MedianFormalWage` (housing/COLA allowance) for `24m`.
  - **Continuity & Expat Boost:** Preserves `CumulativeMNCMonths` (no promotion clock wipe), grants `+6` `Reputation`, unlocks `earned:global_operator` after `18m` abroad (`+0.08` promotion log-odds on Management Track / `v0.8.0` Director & VP ladders), honors the **G3 Accompanying Family vs. LDR toggle**, and wires directly into the existing `expat_posting` opportunity (`commands_modern.go:1836-1848`, detailed in Section 6.2) so MNC postings trigger real cross-border relocation rather than abstract cash payouts.

---

## 5. Digital Nomad Mode & Visas

### 5.1 Income & Eligibility Gates
A character qualifies for **Digital Nomad Mode** (`CmdApplyVisa{Kind: VisaDigitalNomad}` or `< 6m` `VisaShortStay` nomad hops) if they satisfy **one** of:
1. Employed in a `RemoteGlobal` role (any destination country) or `RemoteRegional` role (`|EmployerTZ - TargetTZ| <= 6h`, or `<= 8h` with async fatigue penalty).
2. Owns a `PlayerOwned` `KindBusiness` in `tech`/`finance` OR any sector with `HasGM == true` generating verified trailing 6-month dividends `>= Threshold`.
3. Passive/portfolio + freelance income meeting proof-of-savings variant (`Thailand DTV` / `Croatia` lump-sum).

### 5.2 Real-World Calibrated Digital Nomad Visa Matrix (2025–2026)

| Country | Real-World Program | Income / Savings Threshold | Duration & Renewal | Tax Regime Interaction |
| :--- | :--- | :--- | :--- | :--- |
| **Spain (`ESP`)** | International Teleworker Visa | `200% SMI ≈ €2,849/mo` (`~2.0x` local median floor); `+75%` first dependent | `12m` consulate / `36m` in-country (renewable to `5y` PR) | Eligible for **Beckham Law (Art. 93)**: `24%` flat tax up to `€600k/yr` for `6y` (`72m`), foreign passive shielded |
| **Portugal (`PRT`)** | D8 Digital Nomad Visa | `4x` min wage `≈ €3,680/mo` + `12m` min wage savings (`€11,040`) | `12m` temp OR `24m + 36m` residency (`5y` PR/citizenship path) | Standard progressive IRPF (`~28%–35%`) unless qualifying under **IFICI** (`20%` flat for `10y` in R&D/tech innovation roles; legacy NHR closed) |
| **Estonia (`EST`)** | Type D Digital Nomad Visa | `€4,500/mo` gross proven over prior `6m` | `12m` (non-renewable consecutively) | Worldwide tax (`22%`) if `>= 183d` stay |
| **Croatia (`HRV`)** | Temporary Stay for Digital Nomads | `2.5x` avg net wage `≈ €3,622.50/mo` (or `12m` lump sum `~€43,470`) | `18m` max (`6m` mandatory cooling-off outside `HRV`) | Foreign remote employment income **exempt** from Croatian income tax during DNV stay |
| **Thailand (`THA`)** | Destination Thailand Visa (DTV) | `500,000 THB` (`~$14,500`) liquid balance for `3m` + remote proof | `60m` (`5y`) multi-entry (`180d` + `180d` per stay) | Territorial remittance model: foreign income kept offshore or `< 180d` stay untaxed locally (`0%` host withholding) |
| **UAE (`ARE`)** | Virtual Working Programme | `$3,500/mo` (`Dubai`) | `12m` renewable | `0%` personal income & capital gains tax |
| **Other DNV Countries** (`GRC`, `ITA`, `MEX`, `COL`, `BRA`, `MYS`, `IDN`, `GEO`, `TUR`, `HUN`, `CZE`, `CYP`, `MLT`) | Regional DNV Archetypes | `2.0x–3.5x` local median wage (clamped `[$1,500, $4,500]/mo` in 2026 USD) | `12m–24m` | Driven by `CountryComponent.TaxRegime` |

- **Work Restriction:** `WorkRight = "remote_only"` — strictly prohibits taking local domestic/onsite jobs from host-country firms (prevents undercutting local labor market; enforces `applyJobHandler` check).

### 5.3 Tax Residency & Special Regimes Integration (`career/system.go`)

Upgrades the existing 3-rule international tax residency block (`internal/systems/career/system.go:184-192`) to eliminate the split-stay loophole and integrate OECD Article 4(2) principles:

1. **Rule 1 — Rolling 183-Day Presence (`PresenceWindow`):**
   - Each tick, append `pc.ResidenceCountryISO3` to `pc.PresenceWindow` (max length `12`).
   - If any country `C` appears `>= 6` times in the trailing `12` ticks (`>= 183` days), `C` establishes domestic tax residency (unless `C` grants a statutory DNV tax exemption like `HRV`, or `C` is a `VisaStudent` / `VisaWorkingHoliday` non-domicile carve-out where treaty rules retain home residency).
2. **Rule 2 — OECD Art. 4(2) Tie-Breaker (No "Tax-Nowhere" Exploit):**
   - If a Digital Nomad hops across `3+` countries staying `< 6` ticks in each (so no country hits `>= 6/12`), they do **not** become `0%` tax-free:
     1. **Permanent Home:** Country where actor owns an occupied `IsPrimary == true` `PropertyComponent`.
     2. **Centre of Vital Interests:** Country where actor's `RelSpouse` or minor `RelChild` resides.
     3. **Retained Prior Tax Residency / Habitual Abode:** Keep existing `pc.TaxResidencyCountryID` until a new country qualifies under Rule 1 or formal deregistration occurs.
     4. **Citizenship Fallback:** `pc.CitizenshipCountryID`.
3. **Rule 3 — Special Tax Regimes & Full Real US Citizenship-Based Taxation (Locked `G2`):**
   - **Special Impatriate Regimes (`TaxRegimeSpecialExpat`):** If `VisaRecord.ExpatTaxActiveUntil > ws.Clock.Tick` (e.g., `ESP` Beckham Law `24%` for `72m`, `PRT` IFICI `20%` for `120m` for `tech`/`science` roles with `Education >= 60`), `career.System` withholds `ExpatFlatTaxRate` instead of `taxCC.IncomeTaxRate`, and `sellAssetHandler` exempts foreign-country equity capital gains (`mc.CountryID != pc.TaxResidencyCountryID`).
   - **Territorial Regimes (`TaxRegimeTerritorial`):** Foreign-employer remote salaries and foreign equity gains are taxed at `0%` (or reduced remittance rate `0.05` if drawing local lifestyle funds), while domestic income is taxed normally.
   - **Full Real US Citizenship-Based Taxation (`TaxRegimeCitizenship` — Locked `G2`):** Actors with `"USA"` in `CitizenshipISO3s` remain subject to US worldwide income and capital-gains taxation regardless of `PresenceWindow` or foreign `TaxResidencyCountryID`:
     - **FEIE (Foreign Earned Income Exclusion):** Earned wage/salary income up to the CPI-indexed exclusion (`$130,000/yr` in 2026 USD) is excluded from US federal income tax when the actor meets foreign physical presence (`>= 11/12` ticks outside `USA`) or bona fide foreign tax residency.
     - **FTC (Foreign Tax Credit):** On earned income above `FEIE` and on all non-excluded passive/dividend/capital-gains income, the actor pays `max(HostTax, USTax)` via dollar-for-dollar Foreign Tax Credit: host `TreasuryID` receives `HostTax`, and US `TreasuryID` receives the positive residual `max(0, USTax - HostTax)` in strict SFC conservation (`VerifyConservation()`).
     - **Renunciation Gate:** Only formal US citizenship renunciation — requiring at least one other citizenship in `CitizenshipISO3s` plus assessing US `ExitTax` (`15%` above `$2,000,000` USD `NetWorthUSD`, covered-expatriate threshold) — extinguishes ongoing US residual tax liability.
   - **Permanent Establishment (PE) Compliance Risk (`legal.System`):** Running a foreign `PlayerOwned` `KindBusiness` **without** `HasGM == true` while spending `>= 6m` in a high-tax `worldwide_standard` country adds `+0.8/mo` `ComplianceRisk` (management-and-control PE trigger).
4. **Exit Tax Scope Fix (`relocateHandler`):**
   - `ExitTax` (`15%` above `ExitTaxThreshold`) triggers **only** when `TaxResidencyCountryID` actually transitions away from a country with `ExitTaxThreshold > 0` (permanent emigration or citizenship renunciation), **never** on temporary `< 6m` nomad hops, Work & Travel, or Study Abroad.

### 5.4 Geo-Arbitrage vs. Lifestyle, Timezone & Social-Root Trade-Offs

Geo-arbitrage (earning NYC/Zurich `RemoteGlobal` pay at `0.85x` COLA while living in Chiang Mai, Lisbon, Istanbul, or Medellin at `0.40x–0.70x` COL) must carry realistic systemic costs so Nomad Mode is a rich strategic playstyle rather than a degenerate money printer:

| Dimension | Upside (Geo-Arbitrage) | Systemic Counter-Weight (Friction) |
| :--- | :--- | :--- |
| **Living Cost & Housing** | `0.35x–0.75x` local `CostOfLivingMult` & `RentIndex` | Short-term stays (`< 12m` lease / `NomadMode`) incur a **`+18%` furnished short-stay rent premium**; local `CmdTakeMortgage` is **blocked** on `VisaDigitalNomad` and `VisaShortStay` |
| **Timezone Desync** | Access to Tier-1 `USD`/`EUR` remote payroll | `tzDiff = |EmployerTZ - ResidenceTZ|`: `<= 4h` = `0` penalty; `5h–6h` = `+1.0/mo` ambient stress, `-5%` annual promotion odds; `7h–9h` = `+2.2/mo` stress, `Performance` soft-capped at `75` (blocks senior promo); `> 9h` = `+3.5/mo` stress, `2.5%/mo` async burnout/layoff friction; `RemoteRegional` hard-severs if `tzDiff > 6h` |
| **Social Graph & Family Choice (`G3`)** | Organic international network (`+earned:cosmopolitan`), exposure to global opportunities | Non-accompanying `RelFriend`/`RelMentor` in other countries decay at **`2.0x` rate** (`-0.50/mo`). For `RelSpouse` & minor `RelChild`, player explicitly chooses **Accompany Family** (`+35%` visa income/proof-of-funds threshold; spouse severs domestic onsite job and runs a host local job search on dependent permit) **OR Leave Family at Home** (triggers **LDR** `-0.40/mo` spousal strength decay + `+1.2/mo` stress + `+0.35/mo` `v0.12.1` `Strain`, offset only by paid periodic visit actions) |
| **Mobility Churn** | Rapid lifestyle & tax exploration | Moving countries `>= 3` times within rolling `24` ticks triggers **Nomad Burnout** (`+6` admin `BandwidthUsed`, `+1.0/mo` ambient stress, `-30%` local friend formation rate) until settling `>= 6m` in one city |
| **Career Ceiling** | High savings rate in early/mid career (`Rung 2–3`) | `v0.8.0` Executive / Management Track (`Director`/`VP`) and `Principal` promotions apply a `-0.20` log-odds remote-visibility penalty unless relocating to an MNC hub via `CmdRequestICT` |

---

## 6. TUI Display & Existing Opportunity Relocation Wiring (`v0.14.0` – `v0.14.2`, Locked `G5`)

### 6.1 Visual Upfront Relocation & Visa Cost + COL Display in `[3] People & World -> World & Cities` (`v0.14.0`)

Replaces the current opaque city listing (`internal/tui/views.go:634-665`, `internal/tui/global_search.go:131-158`) with immediate, zero-click cost, COL, and visa visibility across both active cities and the 1,116-city global search modal:

- **Unified Pure Mobility Quote (`internal/sim/queries.go`):**
  - Introduce a deterministic, zero-RNG helper `EstimateCityMobilityQuote(state, actorID, targetCity)` consumed identically by `QueryWorld`, `SearchGlobalCities`, `relocateHandler.Plan`, and `promoteAndRelocateHandler.Plan`, permanently eliminating Preview/Execution divergence.
  - Extend `CityRow` (`queries.go:327-340`) and `GlobalCitySearchRow` with:
    - `COLMult float64`, `COLDeltaPct float64` (percentage delta vs. actor's current city), `RentIndex float64`
    - `MoveCostDisplay kernel.Amount`, `VisaFeeDisplay kernel.Amount`, `EstExitTaxDisplay kernel.Amount`, `TotalUpfrontDisplay kernel.Amount` (converted into the active Display Currency configured in `v0.10.0` `config.yaml`, defaulting to local/target currency)
    - `VisaStatus string` (`"home"`, `"domestic"`, `"free_move"`, `"active_visa"`, `"visa_required"`, `"sanctioned_blocked"`)
    - `BestVisaKind string` (e.g., `skilled_work`, `ict`, `digital_nomad`, `working_holiday`, `student`, `investor`, `spouse_family`)
    - `HostLangID string`, `HostLangFluency float64` (`0..100` CEFR badge)
    - `CanAffordUpfront bool`, `EligibleNow bool`
- **`[3] People & World -> World & Cities` Layout (`internal/tui/views_v01b.go:15-30`, `internal/tui/views.go:530-718`):**
  - **Top Action Bar:** Adds `[V: Apply Visa]` and context-gated `[T: MNC Transfer]` (enabled when employed at an MNC operating in the selected city) alongside `[G: Search 1,116 Cities]` and `[R: Move to Selected]`. Proactive dimmed styling (`m.Theme.Locked`) applies whenever `EligibleNow == false` or `CanAffordUpfront == false`.
  - **Inline Active City Rows (`buildCities`):** Each city row visibly presents upfront wage, numeric COL multiplier + tier, relocation cost, visa fee/pathway, and proactive readiness badge (gracefully compacting columns on narrow terminals):
    - Wide example (foreign visa required): `> Berlin (DEU) · Wage €4.2K/mo · COL 1.05x (Med) · Move €2.1K + Visa €75 [Blue Card] [Ready]`
    - Free-movement / domestic example: `  Munich (DEU) · Wage €4.6K/mo · COL 1.18x (High) · Move €2.3K [Free Move] [Ready]`
    - Unaffordable / gated example: `  Zurich (CHE) · Wage CHF 7.8K/mo · COL 1.65x (Very High) · Move CHF 3.9K + Visa CHF 120 [Need Cash]`
    - Current city: `  Warsaw (POL) · Wage 7.9K zł/mo · COL 0.78x (Low) [HOME]`
  - **Pinned 2-Line Selected-City Mobility Footer (`buildCities`):** Displayed directly below the selected city cursor (`world.Cities[m.CityCursor]`) above `World News`, summarizing:
    1. `Move: <MoveCost> · Visa: <VisaFee> (<BestVisaKind> / Free Move) · Est. Exit Tax: <ExitTax> · Total Upfront: <Total>`
    2. `COL vs Home: <+/-XX%> (<COLMult>x) · Language: <HostLang> <CEFR> (<Fluency>%) · Visa Access: <Status>`
- **Global 1,116-City Search Modal (`[G]`, `internal/tui/global_search.go:79-168`):**
  - Extends each result row in `RenderGlobalSearchModal` with upfront `COL <X.XX>x`, `Move+Visa <Amount>`, and status badge (`[Free Move]`, `[Visa]`, `[Active]`, `[World]`), so players evaluate relocation affordability and COL arbitrage across all 186 countries before selecting a destination.
- **Action Preview Family Toggle (`G3`):**
  - Whenever `CmdRelocate`, `CmdPromoteAndRelocate`, `CmdApplyVisa`, `CmdRequestICT`, or international `CmdEnrollEducation` is opened for a character with a `RelSpouse` or minor `RelChild`, the Action Preview modal exposes an inline `[F: Family: Move Together (+35% threshold) / Stay Home (LDR)]` toggle that dynamically recomputes required income/proof-of-funds and previews either spouse local job-search onboarding or monthly LDR decay/strain deltas.
- **Bilingual Parity:** All new UI columns, footer labels, visa tags, COL words, and gating badges ship with synchronized `en` and `ru` locale keys validated by `packcheck`.

### 6.2 Wiring Existing `cultural_exchange` (`v0.14.1`) & `expat_posting` (`v0.14.2`) Opportunities to Actual Relocation

Replaces the legacy non-relocating placeholders in `internal/systems/opportunities/system.go:311-316`, `internal/sim/commands_modern.go:1836-1857`, `internal/sim/commands_education.go:790`, and `internal/sim/queries.go:2286-2350`:

| Opportunity | Release | Eligibility & Target Selection (`opportunities/system.go`) | `full` Choice (Actual Relocation) | `light` Choice (Stay Home) | `pass` Choice |
| :--- | :---: | :--- | :--- | :--- | :--- |
| **`cultural_exchange`** | **`v0.14.1`** | `Age 18–30/35` (bilateral `WHVPartnerGroup` partner) OR enrolled student `Age 18–29` (J-1 SWT); not incarcerated, not retired (`EVENTS_ELIGIBILITY_AUDIT.md` predicates). Picks a **concrete foreign destination city** (`TargetCityID`, `TargetCountryISO3` stored in `Opp.Params`, rendered in title/detail). | Auto-promotes target SimLOD country if needed; grants `VisaWorkingHoliday` (`3m–4m` student SWT or `12m` WHV, marking `UsedWorkingHolidays`); charges `0.25x` program/travel fee; **executes actual relocation** (`ResidenceCityID`/`ResidenceCountryID` -> foreign city, zero Exit Tax, preserves home degree enrollment for students); activates `+4.0/FSIDifficulty`/mo immersion fluency, `2.2x` host social/romance spawn, and month `9–12` `whv_sponsorship_offer` bridge. | Hosts / joins local international exchange chapter without moving (`+3 Rep`, `+4` target language fluency, `0.05x` local fee, zero relocation). | Declines (`0` cost, `0` stress delta — eliminates free negative-stress bug). |
| **`expat_posting`** | **`v0.14.2`** | `Age 23–60`, `Employed`, `Rung >= 2`, not student, not retired, not incarcerated; spawned preferentially when employer has `fc.MNCGroupID != ""` (picking a foreign hub from `FootprintCities`) or `VisaSponsorshipTier >= 1` (`commands_education.go:790` `job_hunt` Dream pool respects identical guards). Stores **concrete foreign hub city** (`TargetCityID`, `TargetCountryISO3`, `TargetFirmID`) in `Opp.Params`. | Auto-promotes target SimLOD country if needed; grants employer-sponsored `VisaICT` (MNC) or `VisaSkilledWork` (Tier-1); employer pays `100%` relocation cost (`FirmID -> TargetHHPool` SFC transfer); **executes actual relocation** honoring the **G3 Family Toggle** (`AccompanyFamily` vs `LDR`); transfers `EmployerID`/`EmployerCityID`/`EmployerCountryID` to foreign sister entity; re-benchmarks pay to `max(TargetCityRoleSalary, 0.90 * OldSalaryFXConverted)`; activates `ExpatStipendMonthly` (`0.15x` target median wage for `24m`); preserves `CumulativeMNCMonths`; grants `+8 Rep` & `earned:global_operator` progress. | Accepts remote cross-border project lead role from home city (`+5 Rep`, `0.40x` project bonus, `+4 BW` for `6m`, no physical relocation or LDR). | Declines posting (`0` cost, `24m` cooldown before next expat offer). |

---

## 7. Empirical Calibration, Pre-Mortem & Verification Contract

### 7.1 Calibration Parameters (`v0.19.1` Alignment)

| Mechanic | Formula | Calibrated Range | Empirical Anchor |
| :--- | :--- | :---: | :--- |
| Skilled Work Consular Approval | `ComputeLogOdds(p0=0.85, factors)` | `55%–97%` | Schengen `~85.4%` avg; USCIS H-1B `94%–98%` post-lottery |
| US Cap-Subject Work Lottery | Separate pre-draw `p_lot` | `25%–35%` (`+10%` US MS/PhD) | USCIS H-1B electronic registration selection |
| Student Visa Approval | `ComputeLogOdds(p0=0.72, factors)` | `40%–94%` | US F-1 `60%–70%`; UK/EU `80%–90%` |
| Spouse / Family Visa | `ComputeLogOdds(p0=0.88, factors)` | `45%–96%` | OECD family reunification approval minus sham-marriage flag |
| MNC Intra-Company Transfer | `ComputeLogOdds(p0=0.82, factors)` | `65%–95%` | Non-quota US L-1 / EU ICT Directive |
| Asylum Recognition | `ComputeLogOdds(p0=f(OriginStability))` | `3%–87%` | EUAA / UNHCR first-instance (`~3%` safe -> `84%–87%` conflict) |
| WHV -> Skilled Conversion | Storylet roll at month `9–12` | `10%–22%` | Youth mobility transition to sponsored permits |

### 7.2 Failure-Mode Pre-Mortem & Exploit Guards

1. **Exploit: "Tax-Nowhere" Perpetual Hopping**
   - *Guard:* Rule 2 OECD Art. 4(2) tie-breaker + retained prior `TaxResidencyCountryID` guarantees every actor has a non-zero `TaxResidencyCountryID` on every tick; `0%` tax requires legally qualifying for a real `territorial`/`0%` regime (`ARE`, `SGP` cap gains, `HRV` DNV) with full relocation/income thresholds.
2. **Exploit: Instant Marriage-to-Citizenship Speedrun**
   - *Guard:* `RelSpouse.Strength >= 65` + `6m` relationship provenance + sponsor income threshold + `24m` conditional marriage period before PR conversion (`divorce` early triggers `3m` grace review).
3. **Exploit: MNC Day-1 Teleportation**
   - *Guard:* `Tenure >= 18m`, `Rung >= 2`, `Performance >= 68`, `DistressStreak == 0` strictly enforced inside `request_ict.Plan()`.
4. **Exploit: SimLOD Memory Bloat from Nomad Country-Hopping**
   - *Guard:* `VisaShortStay` (`< 6m` tourist/nomad hops) can optionally run in lightweight promoted mode, and `PromoteCountryToActive` already scales cleanly (`O(6)` cities + `6` markets + `6` firms per promoted country); cap active SFC countries in soak tests and verify `< 2ms/tick` budget with `15` promoted countries.
5. **Exploit: Exit Tax Dodging via Temporary Nomad Hop**
   - *Guard:* Exit tax evaluates at the exact tick `TaxResidencyCountryID` transitions away from a country (via Rule 1 `>= 6m` elsewhere or formal deregistration), not solely on the initial `relocate` command—so hopping out on a short-stay visa and staying abroad `>= 6m` still assesses the departing country's exit tax in `migration.System`.

### 7.3 Automated Verification Gates
- **Determinism:** `go test -count=5 ./internal/systems/migration/... ./internal/sim/...` bit-exact snapshot hash across all 6 visa pathways, WHV, MNC ICT, language courses/immersion, `expat_posting`/`cultural_exchange` relocations, and Digital Nomad tax switches.
- **SFC Conservation:** `VerifyConservation()` asserted after every `apply_visa`, `request_ict`, `enroll_education` abroad, `take_language_course`, investor capital lock/unlock, opportunity relocation (`expat_posting`/`cultural_exchange`), and multi-country tax withholding tick (including US `FEIE` + `FTC` residual split between host and US Treasuries).
- **Pack & UI Verification:** `packcheck` validates `packs/modern-2026/mncs.yaml` (`30–40` unique MNCs, valid city/sector refs, full `en`/`ru` parity); `internal/tui` `layout_test` + `tuishot` verify upfront Move/Visa/COL rendering in `[3] People & World -> World & Cities`, `[G]` Global Search, and the `G3` Family Preview toggle across standard & compact viewports.
- **Monte Carlo (`tools/balance -mc`, Balance Checkpoint #3 post-`v0.14.2` & `N = 10,000` CI gate in `v0.19.1`):** Verify that a `Digital Nomad` archetype achieves higher mid-career savings (`+15%–35%`) than a domestic peer **at the cost of** measurably lower social-support score (`-15%–25%`) and lower `Rung 4–5` executive promotion incidence (`-20%–35%`), preventing single-strategy dominance.

---

## 8. Locked User Design Decisions (`G1` – `G5`)

All five design boundaries for `v0.14.0` – `v0.14.2` are signed off and locked:

| ID | Boundary | Locked Decision | Target Release |
| :---: | :--- | :--- | :---: |
| **`G1`** | **MNC Entity Naming & Registry** | **Satirical, trademark-safe fictionalized global corporate analogues:** `30–40` named MNCs defined in `packs/modern-2026/mncs.yaml` across active and Tier-1 SimLOD hub cities (`4–8` hub cities each, bilingual `en`/`ru`, deterministic seeding with `VisaSponsorshipTier = 2`). | **`v0.14.2`** |
| **`G2`** | **US Citizenship-Based Taxation** | **Full real-world US `FTC` + `FEIE` model (`TaxRegimeCitizenship`):** US citizens abroad exclude earned income up to CPI-indexed `FEIE` (`$130,000/yr` in 2026 USD) under physical-presence/bona-fide rules and pay `max(HostTax, USTax)` above `FEIE` and on passive/capital-gains income via SFC-conserved Foreign Tax Credit residual to US `TreasuryID` until formal citizenship renunciation (+ `$2M` covered-expatriate `ExitTax`). | **`v0.14.2`** |
| **`G3`** | **Accompanying Family vs. Leave-Home LDR** | **Explicit player choice in relocation/visa preview:** Either **Move Together** (raises visa income/proof-of-funds threshold by **`+35%`**, moves `RelSpouse` & minor `RelChild`, spouse severs origin onsite/domestic job and enters host local job search on dependent permit) **OR Leave Family at Home** (`1.0x` threshold, preserves spouse's home job, triggers Long-Distance Relationship `-0.40/mo` strength decay + `+1.2/mo` stress + `+0.35/mo` `Strain` + paid visit upkeep). | **`v0.14.1`** / **`v0.14.2`** |
| **`G4`** | **Languages & Multilingual Fluency** | **Native birth language + courses & immersion (`0–100` CEFR across 22 macro-languages):** Birth country primary language(s) start at `100` (`C2`, zero decay) plus EF EPI age-18 English baseline; learn additional languages via monthly courses (`CmdTakeLanguageCourse`, `6 BW`, `0.08x` wage, capped at `85 / C1`) and in-country residency/work/study/WHV immersion (`+2.5` to `+4.0 / FSIDifficulty` per month); drives foreign job odds, Study Abroad gates, social speed, and `B1` naturalization. | **`v0.14.0`** / **`v0.14.1`** |
| **`G5`** | **World UI Cost Visibility & Opportunity Wiring** | **Visual upfront relocation/visa cost + COL display & real opportunity relocation:** Display Move Cost, Visa Fee/Pathway, numeric `COLMult` (+ delta vs home), and proactive `[Ready]`/`[Need Cash]`/`[Visa Req]` badges directly in `[3] People & World -> World & Cities` and `[G]` Global Search via a unified pure quote helper; wire existing `cultural_exchange` (`v0.14.1`) and `expat_posting` (`v0.14.2`) opportunities to concrete foreign destinations and actual relocation. | **`v0.14.0`** – **`v0.14.2`** |

---

## Sources

### Codebase References
- `/home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_modern.go` (`applyJobHandler`, `relocateHandler`, `acceptOpportunityHandler`)
- `/home/dolf/Projects/dolfbarr/worldline/internal/sim/commands_education.go` (`job_hunt` Dream opportunity generation)
- `/home/dolf/Projects/dolfbarr/worldline/internal/sim/simlod.go` (`PromoteCountryToActive`, `promoteAndRelocateHandler`)
- `/home/dolf/Projects/dolfbarr/worldline/internal/sim/queries.go` (`WorldView`, `CityRow`, `QueryWorld`, opportunity preview projections)
- `/home/dolf/Projects/dolfbarr/worldline/internal/tui/views_v01b.go` (`RenderPeopleWorldView`)
- `/home/dolf/Projects/dolfbarr/worldline/internal/tui/views.go` (`RenderWorldTab`)
- `/home/dolf/Projects/dolfbarr/worldline/internal/tui/global_search.go` (`RenderGlobalSearchModal`)
- `/home/dolf/Projects/dolfbarr/worldline/internal/systems/career/system.go` (3-rule tax residency, payroll, promotions, layoffs)
- `/home/dolf/Projects/dolfbarr/worldline/internal/systems/household/system.go` (degree progression, bandwidth/strain, living costs)
- `/home/dolf/Projects/dolfbarr/worldline/internal/systems/opportunities/system.go` (`cultural_exchange`, `expat_posting` generation)
- `/home/dolf/Projects/dolfbarr/worldline/internal/systems/social/system.go` (relationship decay, organic friends)
- `/home/dolf/Projects/dolfbarr/worldline/internal/systems/legal/system.go` (compliance risk & tax enforcement)
- `/home/dolf/Projects/dolfbarr/worldline/internal/domain/modern/components.go` & `education.go`
- `/home/dolf/Projects/dolfbarr/worldline/internal/storage/fullearth.go` & `worlddata.go`
- `/home/dolf/Projects/dolfbarr/worldline/docs/design/GLOBAL_186_LEGAL_CIVIC_LANG_SPEC.md`
- `/home/dolf/Projects/dolfbarr/worldline/docs/design/EVENTS_ELIGIBILITY_AUDIT.md`
- `/home/dolf/Projects/dolfbarr/worldline/docs/engineering/PROBABILITY_CALIBRATION.md`
- `/home/dolf/Projects/dolfbarr/worldline/docs/architecture/ROADMAP.md`

### Authoritative Real-World Immigration & Tax Sources
- European Commission — Directorate-General for Migration and Home Affairs (EU Blue Card Directive (EU) 2021/1883, ICT Directive 2014/66/EU, Schengen Short-Stay Visa Statistics): https://home-affairs.ec.europa.eu
- U.S. Citizenship and Immigration Services (USCIS) — Immigration and Citizenship Data & Reports (H-1B, L-1A/L-1B, F-1 OPT/STEM OPT): https://www.uscis.gov/tools/reports-studies/immigration-and-citizenship-data | https://www.uscis.gov/tools/reports-studies/reports-and-studies
- Internal Revenue Service (IRS) — Foreign Earned Income Exclusion (FEIE) & Foreign Tax Credit (FTC) (IRC §§911, 901, 877A): https://www.irs.gov/individuals/international-taxpayers/foreign-earned-income-exclusion
- UK Government (GOV.UK) — Youth Mobility Scheme, Student Visa Work Conditions, Graduate Visa: https://www.gov.uk
- Immigration, Refugees and Citizenship Canada (IRCC) — International Experience Canada (IEC), Study Permit Off-Campus Work, PGWP: https://www.canada.ca
- Australian Department of Home Affairs — Working Holiday (Subclass 417/462), Student Visa (Subclass 500), Temporary Graduate (Subclass 485): https://www.homeaffairs.gov.au
- German Federal Foreign Office & Make it in Germany — Student Residence Permit (§16b), 18-Month Job-Seeker Permit, Working Holiday, EU Blue Card: https://www.auswaertiges-amt.de | https://www.make-it-in-germany.com
- Ministry of Foreign Affairs of Japan (MOFA) — Working Holiday Programmes: https://www.mofa.go.jp
- Ministry of Foreign Affairs of Spain — Residence Authorization for International Teleworkers (Digital Nomad Visa): https://www.exteriores.gob.es
- Ministry of the Interior of Croatia — Temporary Stay for Digital Nomads: https://mup.gov.hr
- Official Portal of the UAE Government — Golden Visa Residency & Virtual Working Programme: https://u.ae
- OECD — Model Tax Convention on Income and on Capital (Article 4 Residency & Tie-Breaker Cascade): https://www.oecd.org
- UNHCR — Refugee Data Finder & European Union Agency for Asylum (EUAA) Asylum Reports: https://www.unhcr.org/refugee-statistics | https://euaa.europa.eu
