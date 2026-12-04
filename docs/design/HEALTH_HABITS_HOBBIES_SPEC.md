# Worldline Specification: WHO Health, Habits/Addictions & Hobbies-to-Pro Careers (`v0.11.0`–`v0.11.2`)

- **Target Document Path:** `docs/design/HEALTH_HABITS_HOBBIES_SPEC.md`
- **Target Releases:** `v0.11.0` – `v0.11.2` *(aligned to the 3 atomic SemVer releases in `docs/architecture/ROADMAP.md`: `v0.11.0` WHO Health, Raw Gompertz Mortality, Wellness, Sabbaticals & Pets; `v0.11.1` Habits, Addictions & Youth Truancy / Bad Company; `v0.11.2` Hobbies & Youth Teams to Pro Careers + Balance Checkpoint #2)*
- **Status:** Signed Off — Locked Decisions `H1–H4` + `v0.11.0` Pets Full Lifecycle & `6–12m` Unpaid Burnout Sabbatical
- **Codebase Baseline Audited:** `internal/systems/household/system.go`, `internal/domain/modern/{components,aptitude,education,events,defs}.go`, `internal/storage/{fullearth,worlddata}.go`, `internal/sim/{bootstrap,commands_techwaves,simlod}.go`, `packs/modern-2026/{careers,items,storylets}.yaml`, `docs/engineering/PROBABILITY_CALIBRATION.md`, `docs/design/BALANCE_METHODOLOGY_RESEARCH.md`, `docs/design/STRESS_RELIEF_AND_JOY_SPEC.md`, `docs/design/STRESSORS_AND_BURDEN_AUDIT.md`, `docs/design/V010_ACTIONS_HUB_CONFIG_SPEC.md`
- **Hard Architectural Invariants:** Zero kernel rewrites; 100% bit-exact determinism via `kernel.SplitRNG(ws.Seed, domain, entityID, tick)`; strict Stock-Flow Consistency (`VerifyConservation() == nil`); pre-calibrated `ComputeLogOdds` + `AnnualToTickHazard` (`PROBABILITY_CALIBRATION.md` Section 4); bilingual `en`/`ru` `packcheck` parity; backward-compatible JSON snapshot decoding.

---

## 1. Executive Architecture & System Boundaries

### 1.1 Current Gaps Resolved by `v0.11.0`–`v0.11.2`

| Existing Symbol / File | Current State | `v0.11.0`–`v0.11.2` Resolution |
| :--- | :--- | :--- |
| `household/system.go:833-861` | Deterministic post-`LE-15` linear health decay (`0.15 + 0.04*over`); `0%` stochastic mortality; Health caps at `100` from Age 6 to 60+. | Replaced in `v0.11.0` by raw WHO-calibrated **Gompertz-Makeham Mortality Engine** (Age 0+, protagonist & NPCs, `H1`) + **3-Channel Morbidity Engine** in `internal/systems/health`. |
| `storage/fullearth.go:366-400` (`IllnessRiskMult`) | Ingested in `worlddata.sqlite` v2 (`0.68x` JPN .. `1.85x` NGA, envelope `[0.65, 2.30]`), never copied to `SimLODCountry` or `CountryComponent`. | Propagated in `v0.11.0` through `SimLODCountry` -> `CountryComponent` alongside `Region`, `HealthcareRegime`, `TobaccoPrev`, and `AUDPrev`. |
| `packs/modern-2026/items.yaml` (`health_plan_plus`) | Grants `"insured"` tag and `+8 Health` `ModifierStack` entry; no system reads `"insured"` or evaluates health/stress modifiers. | Actively wired in `v0.11.0` into medical copays, rehab/therapy subsidies, sick-leave wage replacement, and recovery speed. |
| `modern/components.go` (`BioAgeOffsetYears`) | Biotech longevity only (`[0, +20]`, clamped in `commands_techwaves.go:157`, rendered `+%.0f` in `drawer.go:186`). | Preserved untouched for biotech; paired with `HealthComponent.HabitBioAgeYears` + `ChronicBioAgeYears` for net biological age. |
| Burnout recovery & household companionship | Only `FocusRecover` and storylet resets exist; no structured multi-month unpaid leave or pet lifecycle. | Adds `v0.11.0` **`6–12m` Unpaid Burnout Sabbatical** (preserving job rung/tenure) and **Pets Full Lifecycle** (adoption, upkeep, stress/health relief, vet bills, `10–16y` aging & mourning beat). |
| `modern/aptitude.go` (`CongLame`, `EvaluateEarnedTraits`) | `CongLame` is birth-only; negative earned traits lack youth truancy/addiction drivers; `TrackAthletics` has no career destination. | Adds non-hereditary `HealthComponent.AcquiredMobilityImpaired` (`v0.11.0`), wires truancy/addictions into `EarnedTraitInput` (`v0.11.1`), and connects `TrackAthletics` + hobbies into Pro Athlete/Coach/Creative/Tech pipelines (`v0.11.2`). |

### 1.2 ECS Package Boundaries & Phase Pipeline

Following Worldline's **Interface-Per-Boundary** architecture, `v0.11.0`–`v0.11.2` introduces two dedicated domain systems and two typed ECS components across three incremental releases without modifying `internal/kernel`:

```mermaid
flowchart LR
    P1["career.System (PhasePlayer)"] --> P2["business.System (PhasePlayer)"]
    P2 --> P3["social.System (PhasePlayer)"]
    P3 --> P4["hobbies.System (PhasePlayer — v0.11.2)"]
    P4 --> P5["household.System (PhasePlayer — BW, Strain, School, Upkeep)"]
    P5 --> P6["health.System (PhasePlayer — v0.11.0 Morbidity/Wellness/Pets/Mortality; v0.11.1 Habits)"]
    P6 --> P7["opportunities.System (PhasePlayer)"]
    P7 --> P8["events.System & legal.System (PhaseEvents)"]
```

- **`internal/systems/health` (`Name: "health"`, `Phase: kernel.PhasePlayer` — ships `v0.11.0`, extended in `v0.11.1`)**: Runs immediately after `household` with fresh `AgeYears`, `Stress`, `ChronicBurnout`, and `BandwidthUsed`. Owns the 3-Channel Morbidity Engine, Wellness/Medical Leave/Sabbatical recovery ticks, Pets lifecycle ticks, and raw WHO Gompertz-Makeham mortality (removing lines `833–861` from `household/system.go`); extended in `v0.11.1` with the Habits/Addictions & Hybrid Relapse state machine plus Youth Truancy/Bad Company drift.
- **`internal/systems/hobbies` (`Name: "hobbies"`, `Phase: kernel.PhasePlayer` — ships `v0.11.2`)**: Runs before `household` so active hobby `BandwidthCost` (`6–18`) feeds directly into `household.computeBandwidth`, hobby stress relief integrates cleanly with `StrainLevel` and the `v0.10.2` passive buffer cap, and youth team / competition hooks resolve before annual milestone checks.

### 1.3 New & Extended Data Models (`internal/domain/modern/components.go`)

```go
const (
	CompHealth  = "modern:health"
	CompHobbies = "modern:hobbies"
)

// Expanded canonical DeathCauseKey constants (rendered via modern.death_cause.<key>).
const (
	DeathCauseOldAge            = "old_age"
	DeathCauseChronicBurnout    = "chronic_burnout"
	DeathCauseHealthFailure     = "health_failure"
	DeathCauseCardiovascular    = "cardiovascular"
	DeathCauseInfectiousDisease = "infectious_disease"
	DeathCauseRespiratoryNCD    = "respiratory_ncd"
	DeathCauseInjuryTrauma      = "injury_trauma"
	DeathCauseSubstanceOverdose = "substance_overdose"
	DeathCauseLiverFailure      = "liver_failure"
)

// CountryComponent additions (zero-value safe for legacy snapshots):
//   Region           string  `json:"region,omitempty"`
//   IllnessRiskMult  float64 `json:"illness_risk_mult,omitempty"`  // default 1.0
//   HealthcareRegime string  `json:"healthcare_regime,omitempty"`  // "universal", "mixed_employer", "out_of_pocket"
//   TobaccoPrev      float64 `json:"tobacco_prev,omitempty"`       // WHO GHO adult prevalence 0.03..0.42
//   AUDPrev          float64 `json:"aud_prev,omitempty"`           // WHO GHO adult AUD prevalence 0.01..0.16

type AcuteEpisode struct {
	Kind           string      `json:"kind"`            // "viral_uri", "malaria_vector", "enteric_infection", "pneumonia", "burnout_cardiac_flare"
	Vector         string      `json:"vector"`          // "cmnn" or "ncd"
	Severity       string      `json:"severity"`        // "mild", "moderate", "severe"
	MonthsLeft     int         `json:"months_left"`
	TreatedTier    string      `json:"treated_tier"`    // "none", "public", "private"
	StartedAtTick  kernel.Tick `json:"started_at_tick"`
}

type InjuryCondition struct {
	Kind          string      `json:"kind"`           // "sprain_minor", "fracture_moderate", "severe_trauma"
	Severity      string      `json:"severity"`       // "minor", "moderate", "severe"
	MonthsLeft    int         `json:"months_left"`
	BandwidthPen  int         `json:"bandwidth_pen"`  // 0, 10, 20
	EfficiencyPen float64     `json:"efficiency_pen"` // -0.10, -0.20, -0.35
	PausesSports  bool        `json:"pauses_sports"`
	StartedAtTick kernel.Tick `json:"started_at_tick"`
}

type ChronicCondition struct {
	Kind            string      `json:"kind"`             // "hypertension", "cardiovascular", "copd", "diabetes_t2", "mental_health"
	Stage           string      `json:"stage"`            // "undiagnosed", "managed", "uncontrolled"
	Severity        float64     `json:"severity"`         // 0.0..1.0
	OnsetTick       kernel.Tick `json:"onset_tick"`
	DiagnosedAtTick kernel.Tick `json:"diagnosed_at_tick,omitempty"`
}

type HabitTrackState struct {
	Kind                string      `json:"kind"` // "smoking", "alcohol", "substance"
	Stage               string      `json:"stage"` // "none", "casual", "dependent", "in_remission"
	ExposureMonths      int         `json:"exposure_months"`
	MonthsSober         int         `json:"months_sober"`
	QuitAttempts        int         `json:"quit_attempts"`
	WithdrawalLeft      int         `json:"withdrawal_left"`
	RehabBoostUntilTick kernel.Tick `json:"rehab_boost_until_tick,omitempty"`
	LastRelapseTick     kernel.Tick `json:"last_relapse_tick,omitempty"`
}

type YouthConductState struct {
	TruancyScore       float64 `json:"truancy_score,omitempty"`        // 0..100
	BadCompanyLevel    int     `json:"bad_company_level,omitempty"`    // 0=none, 1=drifting, 2=entrenched
	DelinquencyCount   int     `json:"delinquency_count,omitempty"`    // feeds v0.17.0 Crime/Justice bridge
	DisciplinaryStrikes int    `json:"disciplinary_strikes,omitempty"`
}

type PetRecord struct {
	ID               string      `json:"id"`                           // deterministic "pet_<tick>_<seq>"
	Species          string      `json:"species"`                      // "dog" or "cat"
	Name             string      `json:"name"`                         // localized name from cultural pet pool
	AgeMonths        int         `json:"age_months"`                   // starts at 3..24m
	LifespanMonths   int         `json:"lifespan_months"`              // dog 120..168m (10-14y), cat 144..192m (12-16y)
	Health           float64     `json:"health"`                       // 0..100
	AdoptedAtTick    kernel.Tick `json:"adopted_at_tick"`
	LastVetEventTick kernel.Tick `json:"last_vet_event_tick,omitempty"`
}

type HealthComponent struct {
	Acute                    *AcuteEpisode          `json:"acute,omitempty"`
	Injury                   *InjuryCondition       `json:"injury,omitempty"`
	Chronics                 []ChronicCondition     `json:"chronics,omitempty"`
	Habits                   []HabitTrackState      `json:"habits,omitempty"` // canonical order: smoking, alcohol, substance (v0.11.1)
	YouthConduct             YouthConductState      `json:"youth_conduct,omitempty"` // v0.11.1
	Pets                     []PetRecord            `json:"pets,omitempty"`          // v0.11.0 max 2 active pets (non-stacking 1-pet stress buffer)
	AcquiredMobilityImpaired bool                   `json:"acquired_mobility_impaired,omitempty"` // non-hereditary acquired lame
	HabitBioAgeYears         float64                `json:"habit_bio_age_years,omitempty"`        // [0..16], partially reversible on cessation
	ChronicBioAgeYears       float64                `json:"chronic_bio_age_years,omitempty"`      // [0..14]
	TherapyActive            bool                   `json:"therapy_active,omitempty"`
	MedicalLeaveUntilTick    kernel.Tick            `json:"medical_leave_until_tick,omitempty"`
	MedicalLeavePayRatio     float64                `json:"medical_leave_pay_ratio,omitempty"`    // 0.0, 0.70, 1.00
	SabbaticalUntilTick      kernel.Tick            `json:"sabbatical_until_tick,omitempty"`      // v0.11.0 6-12m unpaid burnout sabbatical
	SabbaticalAbroad         bool                   `json:"sabbatical_abroad,omitempty"`          // optional abroad detachment tier
	LastSabbaticalEndTick    kernel.Tick            `json:"last_sabbatical_end_tick,omitempty"`
	LastScreeningTick        kernel.Tick            `json:"last_screening_tick,omitempty"`
	LastVacationTick         kernel.Tick            `json:"last_vacation_tick,omitempty"`
	AdaptationDamperUntil    kernel.Tick            `json:"adaptation_damper_until,omitempty"`    // 6m post-crisis CrisisAdaptation buffer (non-lethal morbidity only)
	CommandCooldowns         map[string]kernel.Tick `json:"command_cooldowns,omitempty"`
}

type HobbyRecord struct {
	ID              string      `json:"id"`               // "basketball", "football", "tennis", "swimming", "music", "writing", "design", "coding", "chess", "robotics"
	Domain          string      `json:"domain"`           // "sports", "arts", "tech"
	Tier            string      `json:"tier"`             // e.g. "casual_club", "youth_team", "national_youth_squad", "varsity", "amateur", "local_creator", "published_artist", "competitor", "national_medalist"
	Skill           float64     `json:"skill"`            // 0..100 (soft-capped by innate attributes)
	BandwidthCost   int         `json:"bandwidth_cost"`   // 6, 12, or 18
	Active          bool        `json:"active"`
	PracticeMonths  int         `json:"practice_months"`
	AwardsCount     int         `json:"awards_count,omitempty"`
	ScholarshipFrac float64     `json:"scholarship_frac,omitempty"` // 0.0, 0.50, 1.00
	StartedAtTick   kernel.Tick `json:"started_at_tick"`
}

type HobbiesComponent struct {
	Hobbies            []HobbyRecord `json:"hobbies,omitempty"` // max 2 active simultaneously
	PublishedWorks     int           `json:"published_works,omitempty"`
	CompetitionMedals  int           `json:"competition_medals,omitempty"`
	ProAthletePeakRung int           `json:"pro_athlete_peak_rung,omitempty"` // unlocks coaching track post-retirement/injury
	ProAthleteSportID  string        `json:"pro_athlete_sport_id,omitempty"`
	LastCompTick       kernel.Tick   `json:"last_comp_tick,omitempty"`
	LastPublishTick    kernel.Tick   `json:"last_publish_tick,omitempty"`
}
```

### 1.4 Shared Calibration Primitives (`internal/statsdb/`)

All stochastic transitions in `v0.11.0`–`v0.11.2` adopt the exact mathematical primitives specified in `docs/engineering/PROBABILITY_CALIBRATION.md` (Section 4) so no rework is needed during `v0.19.0`–`v0.19.1`:

1. **`AnnualToTickHazard(pAnnual float64, ticksPerYear int64) float64`**:
   $$p_{\text{tick}} = 1 - (1 - p_{\text{annual}})^{1 / T_{\text{yr}}}$$
2. **`ComputeLogOdds(baseRate float64, factors []LogOddsFactor, pMin, pMax float64) OddsResult`**:
   $$p = \text{clamp}\!\left(\sigma\!\left(\text{logit}(p_0) + \sum_i \beta_i x_i\right),\, p_{\min},\, p_{\max}\right)$$
   Produces marginal probability contributions (`Delta` per factor) for transparent `ActionPreviewDTO` breakdown without low-base-rate additive distortion.

---

## 2. Gompertz-Makeham Mortality, 3-Channel Morbidity, Wellness, Sabbaticals & Pets (`v0.11.0`)

### 2.1 Gompertz-Makeham Age-Specific Mortality Model

#### Continuous Force of Mortality & Monthly Conversion
For any person of chronological age $x = \text{AgeYears}$ in country $c$ with `LifeExpectancy` $e_0$ and `IllnessRiskMult` $r_c$:

1. **Effective Biological Age ($x_{\text{eff}}$)**:
   $$x_{\text{eff}} = \max\!\left(0,\; x - \text{pc.BioAgeOffsetYears} + \text{hc.HabitBioAgeYears} + \text{hc.ChronicBioAgeYears}\right)$$
   - Positive `pc.BioAgeOffsetYears` (`[0, +20]` from biotech longevity therapy) shifts the mortality curve younger.
   - Positive `HabitBioAgeYears` (`[0, +16]`) and `ChronicBioAgeYears` (`[0, +14]`) shift the curve older.
2. **Country Gompertz-Makeham Parameters $(\alpha_c, \beta, \lambda_c)$**:
   - Senescence slope fixed at empirical human center **$\beta = 0.090\text{ yr}^{-1}$** (mortality doubling time $T_d = \ln(2)/\beta = 7.70\text{ years}$, inside the empirical human `[0.085, 0.095]` corridor across WHO/HMD life tables).
   - Age-independent Makeham background mortality $\lambda_c$:
     $$\lambda_c = \text{clamp}\!\left(0.00038 \cdot r_c^{2.1},\; 0.00020,\; 0.00420\right)\;\text{yr}^{-1}$$
   - Country senescence scale $\alpha_c$ solved deterministically via 12-iteration bisection around the analytical Euler-Mascheroni seed $\alpha_0 = \beta e^{-\beta e_0 - \gamma}$ ($\gamma = 0.57721566$) so discrete cohort survival satisfies:
     $$\sum_{k=0}^{110} \prod_{j=0}^{k-1} \exp\!\left(-(\lambda_c + \alpha_c e^{\beta j})\right) = e_0 \pm 0.05\text{ yr}$$
     *(Deterministic O(1) pure-Go math computed once per country and cached on country load.)*
3. **Individual Physiological Hazard Modifiers**:
   $$\mu_{\text{ind}}(x_{\text{eff}}) = \lambda_c \cdot M_{\text{ext}} + \alpha_c \cdot e^{\beta \cdot x_{\text{eff}}} \cdot M_{\text{health}} \cdot M_{\text{chronic}} \cdot M_{\text{acute}}$$
   - **Health-Stock Coupling ($M_{\text{health}}$)**:
     - If $H \ge 80$: $M_{\text{health}} = 0.85$ (protective fitness cushion).
     - If $50 \le H < 80$: $M_{\text{health}} = 1.00$.
     - If $H < 50$: $M_{\text{health}} = 1.00 + 2.50 \cdot \left(\frac{50 - H}{50}\right)^2$ (scales smoothly up to `3.50x` near `H = 0`; `H <= 0` remains guaranteed fatal).
   - **Chronic Unmanaged Multiplier ($M_{\text{chronic}}$)**: `1.00` base, `+0.18` per managed major chronic (`cardiovascular`/`copd`/`diabetes_t2`), `+0.55` per `uncontrolled`/`undiagnosed` major chronic, capped at `2.60`.
   - **Acute / Crisis Multiplier ($M_{\text{acute}}$)**: `1.00` normal; `2.20` during untreated `severe` Acute Illness or `severe_trauma`.
   - **External Risk Multiplier ($M_{\text{ext}}$)**: `1.00` normal; `1.45` if `dependent_aud`; `2.20` if `dependent` illicit substance; `0.85` if `cautious`.
   - **Atomic Monthly Tick Probability**:
     $$q_{\text{tick}} = 1 - \exp\!\left(-\frac{\mu_{\text{ind}}(x_{\text{eff}})}{T_{\text{yr}}}\right)$$
   - **Gentle Physiological Aging Wear (Health Bar Legibility)**: Replaces the sharp cliff at `LE - 15` with smooth age-indexed wear starting at $x_{\text{eff}} \ge 45$:
     $$\Delta H_{\text{age/mo}} = -\left(0.04 + 0.012 \cdot \max(0, x_{\text{eff}} - 45) + 0.0005 \cdot \max(0, x_{\text{eff}} - 60)^2\right) \cdot \text{HealthWearMult}(\text{Innate}, \text{Cong})$$
     This ends the `Health = 100` plateau from Age 6–60+ (`BALANCE_METHODOLOGY_RESEARCH.md` Section 1.1) and steers Balanced characters through the exact target Health curve (`88` at 18 -> `82` at 30 -> `72` at 45 -> `55` at 65).

#### Calibrated Core-6 Country Mortality Table (Healthy Baseline, $H=75$, Non-Smoker)

| Country | `LifeExpectancy` ($e_0$) | `IllnessRiskMult` | $\lambda_c$ (`/yr`) | $\alpha_c$ (`/yr`) | $q_{25}$ (`/yr`) | $q_{50}$ (`/yr`) | $q_{70}$ (`/yr`) | $q_{85}$ (`/yr`) | Sim Median Lifespan (`N=10k`) |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **JPN** | `84.8` | `0.68` | `0.00020` | `2.38e-5` | `0.04%` | `0.23%` | `1.31%` | `4.88%` | `86.2 ± 1.0y` |
| **SGP** | `84.1` | `0.70` | `0.00020` | `2.54e-5` | `0.04%` | `0.25%` | `1.39%` | `5.18%` | `85.5 ± 1.0y` |
| **DEU** | `81.4` | `0.78` | `0.00023` | `3.26e-5` | `0.05%` | `0.32%` | `1.79%` | `6.60%` | `82.7 ± 1.1y` |
| **USA** | `79.1` | `0.92` | `0.00032` | `3.99e-5` | `0.07%` | `0.39%` | `2.18%` | `7.98%` | `80.2 ± 1.2y` |
| **TUR** | `78.2` | `0.98` | `0.00036` | `4.31e-5` | `0.08%` | `0.42%` | `2.36%` | `8.59%` | `79.3 ± 1.2y` |
| **NGA** | `55.4` | `1.85` | `0.00138` | `2.74e-4` | `0.40%` | `2.58%` | `13.9%` | `43.9%` | `56.1 ± 1.5y` |

*(Mean simulated lifespan converges within `±0.5y` of $e_0$, and median within `±1.5y`, satisfying the `PROBABILITY_CALIBRATION.md` Section 4 CI gate of `±2.0y`.)*

#### Unified Raw WHO Mortality (Locked Decision `H1`) & Cause-of-Death Attribution
- **Zero Artificial Protagonist Shield (Protagonist & NPC Parity — `H1`):**
  - **BOTH the Active Protagonist (`ent.ID == ws.ActiveActorID`) AND all NPCs (Parents, Siblings, Spouses, Children, Peers)** evaluate the **exact raw WHO Gompertz-Makeham monthly mortality probability $q_{\text{tick}}$ directly from Age `0` onward**.
  - There is **NO artificial `< 50` / `Health > 35` protagonist mortality shield** and zero silent conversion of lethal mortality rolls into free saves. Birth geography (`JPN` $q_{25}=0.04\%$/yr vs. `NGA` $q_{25}=0.40\%$/yr), health stock, unmanaged chronics, severe acute/trauma crises, and hazardous habits carry identical empirical lethality for player and world alike.
  - `Health <= 0` remains guaranteed fatal at any age.
- **Cause-of-Death Attribution (`DeathCauseKey`):**
  - Any triggered mortality roll (at any age `0..110+`) resolves directly and assigns the most clinically specific `DeathCauseKey`: active `severe` acute -> `infectious_disease`/`cardiovascular`; active `severe_trauma` -> `injury_trauma`; active overdose -> `substance_overdose`; active `cardiovascular` -> `cardiovascular`; active `copd` -> `respiratory_ncd`; `dependent_aud` + liver flare -> `liver_failure`; `ChronicBurnout` + `Stress >= 80` -> `chronic_burnout`; `x_eff >= e_0 - 6` -> `old_age`; fallback -> `health_failure`.
  - Premature protagonist deaths route cleanly into End Screen / Memorial and (from `v0.13.3`) Minor-Heir Guardianship Trust & Term Life Insurance (`< 65`) continuity.
- **Non-Lethal Post-Crisis Adaptation Damper (`CrisisAdaptation`):**
  - Surviving a non-fatal `severe` acute episode, `severe_trauma`, or cardiac scare grants `AdaptationDamperUntil = tick + 6` (`0.50x` incoming non-lethal acute morbidity & injury hazard for 6 months). This prevents cheap stacked back-to-back morbidity waves **without** altering or shielding the raw Gompertz-Makeham mortality roll.

---

### 2.2 Three-Channel Morbidity Engine (`internal/systems/health/system.go`)

```mermaid
flowchart TD
    Geo["Country: IllnessRiskMult + Region + HealthcareRegime"] --> ChA["Channel A: Acute Illness (CMNN vs NCD Vectors)"]
    Geo --> ChB["Channel B: Unintentional Injuries"]
    Geo --> ChC["Channel C: Chronic Conditions"]
    Habits["Habits & Burnout (Smoking, AUD, Drugs, Stress)"] --> ChA
    Habits --> ChB
    Habits --> ChC
    Hobbies["Active Hobbies / Job Hazard"] --> ChB
    Hobbies -- "Protective (-HTN / -T2D)" --> ChC
    ChA --> Mod["Health & Efficiency Penalties / Interrupts"]
    ChB --> TempDis["Temporary Disability (1-4m) / Acquired Lame Risk"]
    ChC --> BioAge["ChronicBioAgeYears + Burnout-Cardiac Link"]
    Wellness["Wellness Actions + Insurance"] -- "Mitigates Cost, Onset & Stage" --> Mod
    Wellness --> BioAge
    Mod --> Mort["Gompertz-Makeham Mortality"]
    BioAge --> Mort
```

#### Channel A: Acute Illness (Regional CMNN vs. NCD Vectors)
- **Empirical Anchors**: CDC seasonal influenza symptomatic incidence `~8.8%/yr`; WHO Global Health Estimates regional cause-group distribution (high-income OECD `~85–90%` NCD/seasonal viral vs. Sub-Saharan Africa `~55–65%` CMNN infectious/vector-borne).
- **Annualized Baseline Hazard**: $p_{\text{acute,yr}} = \text{clamp}(0.12 \cdot \text{IllnessRiskMult},\, 0.08,\, 0.30)$, converted via `AnnualToTickHazard` and adjusted via `ComputeLogOdds`:
  - Risk amplifiers: `Stress >= 70` (`+0.35`), `ChronicBurnout` (`+0.55`), `CongFrail` (`+0.40`), `LifestyleFrugal` (`+0.25`), `smoking` dependent (`+0.30`), `Health < 55` (`+0.45`), Age `< 6` or `>= 65` (`+0.35`).
  - Protective buffers: `CongRobust` (`-0.40`), `Health >= 85` (`-0.25`), `PreventiveScreening` within 12m (`-0.30`), `LifestyleComfortable/Luxury` (`-0.15 / -0.25`), `AdaptationDamperUntil > tick` (`-0.69` / `0.50x`).
- **Regional Vector Split (`CMNNShare`)**:
  - `sub_saharan_africa` or `LE < 65`: `62%` CMNN (`malaria_vector`, `enteric_infection`, `lower_resp_infection`), `38%` NCD/viral (`viral_uri`, `pneumonia`, `gastroenteritis`).
  - `south_southeast_asia` (low-GDP) / `mena` / `latin_america_oceania`: `32%` CMNN, `68%` NCD/viral.
  - `europe` / `north_america` / `east_asia` / `SGP`: `10%` CMNN, `90%` NCD/viral (`viral_uri`, `pneumonia`, `burnout_cardiac_flare` if `ChronicBurnout` or `hypertension`).
- **Severity Distribution & Gameplay Impact**:
  - **Mild (`65%`)**: Non-blocking Chronicle entry; `-4 Health`, `+2 Stress`, `1m` `-10%` efficiency (`ModifierStack`).
  - **Moderate (`27%`)**: Chronicle notice + unlocks `CmdMedicalLeave` / Clinic visit; `-10 Health`, `+5 Stress`, `2m` `-20%` efficiency.
  - **Severe / Hospitalization (`8%`, rises to `16%` if `Age >= 65` or `Health < 45` or unmanaged chronic)**: Blocking `PendingInterrupt` with 3 choices (always >= 2 free/safe fallbacks):
    1. `public_hospital` (low/zero cost by `HealthcareRegime`, recovers `+60%` acute damage, `2m` recovery).
    2. `private_specialist` (`cost = 1.6x` city median wage, reduced `70%–85%` if `"insured"` or `universal`; recovers `+95%` damage, `1m` recovery, clears complication risk).
    3. `tough_it_out` (`$0`, `-12` extra Health, `+8` Stress, `2.2x` mortality hazard while active, risk of chronic sequelae).

#### Channel B: Unintentional Injuries (Temporary Disability & Acquired `Lame` Risk)
- **Empirical Anchor**: CDC NHIS medically consulted injury rate `~12.5%/yr` (`120–130 / 1,000`).
- **Annualized Baseline Hazard**: $p_{\text{inj,yr}} = 0.115$ base, log-odds modified by:
  - Amplifiers: physical jobs (`field_technician`, `plant_engineer`: `+0.45`), active contact sports (`basketball`, `football`, `pro_athlete`: `+0.35` youth / `+0.65` pro), `risk_taker` (`+0.35`), `alcohol` dependent (`+0.70`), `substance` dependent (`+0.95`), low country infrastructure (`IllnessRiskMult > 1.2`: `+0.30`), elderly falls (`Age >= 70`: `+0.50`).
  - Mitigators: `cautious` (`-0.35`), high `Physique >= 14` (`-0.25`), `commuter_car` safety (`-0.15`), desk/remote work (`-0.20`).
- **Severity Split & Temporary Disability**:
  - **Minor (`74%`, `sprain_minor`)**: `-3 Health`, `1m` `-10%` efficiency, pauses competitive sports for `1m`; non-blocking Chronicle.
  - **Moderate (`21%`, `fracture_moderate`)**: `-9 Health`, `+6 Stress`, `2–3m` **Temporary Disability** (`-10 BandwidthCap`, `-20%` efficiency, pauses sports, unlocks `CmdMedicalLeave`).
  - **Severe Trauma (`5%`, `severe_trauma` — `~0.58%/yr` baseline)**: Blocking `PendingInterrupt` (Surgery & Rehab vs. Public Care vs. Neglect); `-18 Health`, `+12 Stress`, `3–4m` Temporary Disability (`-20 BandwidthCap`, `-35%` efficiency).
- **Acquired Mobility Impairment (`AcquiredMobilityImpaired` / Acquired `lame` Risk)**:
  - Triggered strictly on `severe_trauma` (`8%` base probability, **cut to `3%`** with Private Surgery/Rehab or `"insured"`, `5.5%` with Public Care, rises to `18%` if neglected) or neglected `fracture_moderate` (`4%`).
  - Mirrors `modern.CongLame` mechanical rules via shared helper `modern.HasMobilityLimitation(pc.CongenitalTraits, hc)`: `-5 BandwidthCap`, `-0.25` `PhysRateMult`, blocks `field_technician` and active `pro_athlete` play (automatically unlocking immediate pivot into the **`pro_coach` ladder** for former athletes!). Because it resides on `HealthComponent` rather than `CongenitalTraits`, it is **never** genetically inherited by offspring in `statsdb.InheritBirthAptitude`.

#### Channel C: Chronic Conditions & Burnout-Cardiovascular Link
- **Empirical Anchors**: ACC/AHA hypertension prevalence (`18–39: 22.4%`, `40–59: 54.5%`, `60+: 74.5%`); WHO NCD mortality shares (`~74%` of global deaths; cardiovascular `#1`).
- **Silent-Until-Screened Lifecycle**: Every chronic condition initializes at `Stage = "undiagnosed"` (unless onset occurs during a hospitalization scare), silently accumulating full `ChronicBioAgeYears` and acute complication odds until detected via `CmdPreventiveScreening` or an acute hospital visit. Moving to `Stage = "managed"` deducts CPI-scaled monthly medication upkeep (`0.03x–0.05x` median wage, cut `75%–90%` by `"insured"` or `universal`) and **cuts biological age wear and acute flare odds by `70%`**.

| Condition | Eligible Age | Annual Onset Base (`ComputeLogOdds`) | Primary Risk Amplifiers (Log-Odds) | Protective Mitigators | Unmanaged Penalty | Managed Penalty |
| :--- | :---: | :---: | :--- | :--- | :--- | :--- |
| **Hypertension (`hypertension`)** | `20+` | `0.8%` (20–39), `2.8%` (40–59), `4.2%` (60+) | `ChronicBurnout (+0.85)`, `Stress >= 70 (+0.55)`, `AUD (+0.65)`, `Smoking (+0.35)`, `EarnedUnhealthy (+0.45)` | Active Sports hobby (`-0.55`), `LifestyleComfortable+ (-0.20)` | `+2.0y` bio-age, `2.2x` CVD onset | `+0.5y` bio-age, `1.15x` CVD onset |
| **Cardiovascular (`cardiovascular`)** | `30+` | `0.2%` (30–44), `0.9%` (45–59), `2.4%` (60+) | **Unmanaged HTN (`+0.80`) + `ChronicBurnout` (`+0.75`)** *(Burnout-Cardiac Link)*, `Smoking (+0.75)`, `Diabetes (+0.65)` | Managed HTN, Active Sports (`-0.45`), `PreventiveScreening` | `+5.5y` bio-age, `-0.4 HP/mo`, cardiac interrupts | `+1.8y` bio-age, `-0.1 HP/mo` |
| **COPD / Respiratory (`copd`)** | `35+` | `0.15%` base | `PackYears >= 10 (+1.40)`, `PackYears >= 20 (+2.20)`, high `IllnessRiskMult (+0.40)` | Non-smoker / early cessation | `+4.0y` bio-age, `-8 BWCap`, `2.0x` pneumonia | `+1.5y` bio-age, `-3 BWCap` |
| **Type-2 Diabetes (`diabetes_t2`)** | `25+` | `0.3%` (25–44), `1.1%` (45–64), `1.6%` (65+) | Sedentary / zero physical hobbies (`+0.45`), `EarnedUnhealthy (+0.60)`, `Stress >= 70 (+0.35)` | Active Sports hobby (`-0.65`), `Robust (-0.35)` | `+3.5y` bio-age, `-0.3 HP/mo` | `+1.0y` bio-age, minimal wear |
| **Clinical Anxiety / Depression (`mental_health`)** | `15+` | `0.5%` base | 3-tier Stress Break (`+1.10`), `ChronicBurnout (+0.90)`, `EarnedReclusive (+0.65)`, `Substance/AUD (+0.85)` | `AttendTherapy` (`-1.20` + remission roll), strong family/friends (`-0.45`), Hobbies (`-0.35`) | `+2.5 Stress/mo` floor, `-12%` efficiency | `+0.5 Stress/mo`, `-3%` efficiency, curable after `12m` therapy |

---

### 2.3 Active Wellness, Medical Leave & Insurance Mitigation

All wellness actions follow Worldline's unified two-phase `Plan`/`Execute` contract (`internal/sim/commands_health.go`), enforce engine-level cooldowns (`hc.CommandCooldowns`), respect `v0.10.2` diminishing returns & monthly relief caps (`STRESS_RELIEF_AND_JOY_SPEC.md`), route all payments to `CountryComponent.HouseholdPoolID` via `PayWithAutoFX` (100% SFC), and register into the `v0.10.0` Categorized Actions Hub (`wellness` / `Wellness & Life` category).

#### Country Healthcare Regimes & `health_plan_plus` Wiring
- **`universal`** (`DEU`, `JPN`, `SGP`, most `europe`, `CAN`, `AUS`, `KOR`, `GBR`): Public medical care, screenings, and chronic meds carry **80%–90% subsidy** (`10%–20%` copay); statutory sick pay covers **100%** salary during `MedicalLeave`; `health_plan_plus` (`"insured"`) upgrades wait-free private access and cuts private retreat/therapy costs by `60%`.
- **`mixed_employer`** (`USA`, `TUR`, `BRA`, `MEX`, `CHL`, `ZAF`): Formal jobs at `Rung >= 2` or owned `health_plan_plus` grant `"insured"` status (**75% subsidy** on hospital/meds/therapy/rehab, **70%** paid `MedicalLeave`). Uninsured characters face full CPI-scaled out-of-pocket hospital bills (`1.6x–3.0x` median wage) and `0%` paid leave — making `health_plan_plus` a vital, non-dead financial decision!
- **`out_of_pocket`** (`NGA`, low-GDP developing cohorts): Public clinics cost `0.08x` wage with modest efficacy; private specialist care costs `1.2x–2.2x` wage; `health_plan_plus` cuts private care and rehab bills by `70%`.
- **Dead Modifier Fix**: `health.System` actively queries `ws.Modifiers.EvalValue(..., "core:stat:health", ...)` and `ws.Modifiers.EvalValue(..., "core:stat:stress", ...)`, translating `health_plan_plus` (`+8`), `commuter_car` (`-4`), `solar_backup` (`-6`), and `biotech_therapy` into effective health recovery cushions and stress ceiling reductions.

#### Wellness Commands Specification

| Command (`internal/sim/commands_health.go`) | Release | Age / Eligibility | Cooldown | Base Cost (Local Wage Mult, before Insurance) | Immediate & Ongoing Mechanical Effects |
| :--- | :---: | :--- | :---: | :--- | :--- |
| **`take_vacation`** (`staycation` / `regional` / `luxury`) | `v0.11.0` | `18+` (or family-funded `<18` via storylet) | `3m–6m` | `0.35x` / `0.90x` / `2.40x` median wage | `1m` duration: DR-scaled permanent stress relief (`-3 / -5`) + decaying hedonic afterglow (`-6` `2m` / `-10` `4m`), Health `+2 / +5 / +8`, resets `StrainLevel = 0`, boosts Spouse/Child/Friend bond `+6..+10` Strength, suspends ambient work stress for `1` tick. |
| **`attend_therapy`** (toggle ON/OFF / `3m` CBT-MBSR) | `v0.11.0` | `14+` | `3m` toggle / `6m` course | `0.18x–0.25x/mo` (`-65%` if insured/universal); `+4 BW` | Monthly SFC upkeep; Stress `-2.5/mo` perm + post-course `-10%` stressor buffer (`6m`), `-45%` addiction relapse hazard (`-0.60` log-odds), halves 3-tier stress-break severity, moves `mental_health` to `managed` and unlocks `12m` full remission roll (`35%/yr`) + maladaptive coping trait swap. |
| **`preventive_screening`** | `v0.11.0` | `18+` | `12m` | `0.10x` (`$0` if universal/insured) | Detects **all `undiagnosed`** chronic conditions immediately (transitions to `managed` with zero hospital crisis); `-25%` severe acute illness odds for `12m`; `+2 Health` and `-0.5y` `HabitBioAgeYears` if clean. |
| **`medical_leave`** (`1–3m`) | `v0.11.0` | Employed + (Moderate/Severe Acute, Injury, `ChronicBurnout`, or Inpatient Rehab) | `12m` | `$0` (salary paid at `100%` universal / `70%` insured / `0%` uninsured) | Sets job `BandwidthCost = 0` for `1–3m`; freezes job performance & protects against layoff; doubles Acute/Injury/Burnout recovery speed (`Health +2.5/mo`, `Stress -5.0/mo`). |
| **`start_sabbatical`** (`6m` / `9m` / `12m`; domestic or abroad) | `v0.11.0` | Employed + `TenureMonths >= 24` + (`Stress >= 55` OR `ChronicBurnout`) | `36m` | Unpaid (`$0` salary; optional `1.10x` abroad travel fee) | Preserves job rung, employer & resume tenure; sets job `BW = 0`, `S_amb -> 12`, `-2.8 Stress/mo` (`-3.4/mo` abroad), `+1.0 HP/mo`, clears `ChronicBurnout`, plus `-8.0` (`2.0m` half-life, `4m` max) post-return afterglow. |
| **`adopt_pet`** (`dog` / `cat`) | `v0.11.0` | `18+` (housed, `< 2` active pets; `< 18` via family storylet) | `12m` | `0.12x` rescue / `0.30x` breeder + `0.04x–0.07x/mo` upkeep; `+3 BW` | Full `10–16y` companion lifecycle: non-stacking `-0.20 Stress/mo` main effect + `-5%` stressor buffer (`+0.10 HP/mo` dog walking), counterbalanced by periodic vet bills & `+10` mourning beat at end of life. |
| **`rehab_program`** (`outpatient` 3m / `inpatient` 2m) | `v0.11.1` | Active `dependent` alcohol or substance track | `12m` | `0.60x` / `2.20x` (`-65%` if insured/universal) | Forces immediate transition to `in_remission`, cancels withdrawal stress penalty, sets `RehabBoostUntilTick = tick + 12` (**`-65%` relapse hazard / `-1.05` log-odds**). Inpatient requires `medical_leave` or unemployment (`40 BW`). |
| **`quit_habit`** (`cold_turkey` / `med_assisted`) | `v0.11.1` | Active `casual` or `dependent` habit | `3m` per habit | `$0` / `0.15x` (`-60%` insured) | Transitions habit to `in_remission` (`MonthsSober = 0`, `WithdrawalLeft = 2..3`); `med_assisted` halves withdrawal stress and applies `-0.55` log-odds relapse reduction for `3m`. |

### 2.4 Unpaid Burnout Sabbatical (`6–12m`) & Pets Full Lifecycle (`v0.11.0`)

#### A. `6–12m` Unpaid Burnout Sabbatical (`CmdStartSabbatical` / `CmdEndSabbaticalEarly`)
- **Empirical Anchor:** [Davidson et al. (2010)](https://doi.org/10.1037/a0020068) (`N=129` sabbatical vs. `129` matched controls) — prolonged occupational detachment measurably reverses burnout resource depletion, with stronger recovery when spent abroad and gradual Conservation of Resources (COR) fade-out after returning to work.
- **Eligibility & Employer Approval (`ComputeLogOdds`):**
  - Requires active formal employment (`CareerDefID != ""`), `TenureMonths >= 24`, and (`Stress >= 55` OR `ChronicBurnout == true`). Enforces a `36m` engine cooldown (`hc.CommandCooldowns["start_sabbatical"]`).
  - Employer approval base rate scales by `HealthcareRegime` / labor norms: **`75%`** in `universal` (EU/`DEU`/`SGP`/`JPN`), **`55%`** in `mixed_employer` (`USA`/`TUR`), **`45%`** in `out_of_pocket`; log-odds boosted by `Performance >= 70` (`+0.50`), `TenureMonths >= 48` (`+0.40`), `Reputation >= 50` (`+0.30`), and `Rung >= 3` (`+0.25`).
- **Mechanics & Career Continuity:**
  - Player selects **`6m`**, **`9m`**, or **`12m`** duration and Domestic (`$0` travel fee) vs. Abroad (`1.10x` local median wage upfront travel fee -> `HouseholdPoolID`).
  - **Unpaid (`$0` salary)** throughout leave (requiring real cash runway). `career.System` suspends job `BandwidthCost` (`40–58 -> 0`), freezes `Performance` (no `FocusRecover` drag), blocks routine layoff rolls, and preserves `EmployerID`, `CareerDefID`, `Rung`, and resume seniority (falls within the `<= 36m` zero-decay gap window in `V082`).
  - `household.System` lowers ambient stress floor to **`S_amb = 12.0`**, driving `-2.8 Stress/mo` (`-3.4/mo` if abroad) and `+1.0 Health/mo`, clearing `ChronicBurnout`.
  - Upon scheduled completion, applies a **`-8.0` Stress post-return afterglow** (`2.0m` half-life, `4m` max fade-out via `ws.Modifiers`). Player may invoke `CmdEndSabbaticalEarly` after `>= 3m` if liquidity tightens (receiving proportional afterglow).

#### B. Pets Full Lifecycle (`CmdAdoptPet` / `health.System` Pet Tick)
- **Empirical Anchors:** [Beetz et al. (2012)](https://doi.org/10.3389/fpsyg.2012.00234) (oxytocin & HPA cortisol buffering from human-animal interaction) and [Scoresby et al. (2021)](https://doi.org/10.3390/vetsci8120332) (real-world pet ownership balances companionship benefits against veterinary costs, care burden, and bereavement grief).
- **Adoption & Species Lifespans (`10–16y`):**
  - Available at `Age >= 18` via `[/]` Actions Hub (`wellness` category; also seeded optionally in childhood via family storylet). Hard cap of **`2` active pets** (`hc.Pets`); blocked if homeless (`v0.16.1` hook).
  - Species: **`dog`** (lifespan rolled deterministically at adoption via `SplitRNG`: **`120–168m` / `10–14y`**) and **`cat`** (**`144–192m` / `12–16y`**). Upfront adoption fee: `0.12x` local median wage (shelter rescue) or `0.30x` (breeder), 100% SFC -> `HouseholdPoolID`.
- **Upkeep, Bandwidth & Non-Stacking Relief:**
  - Monthly SFC upkeep -> `HouseholdPoolID`: **`0.04x`** local median wage/mo (`cat`) or **`0.07x`** (`dog`). Each active pet adds **`+3 BW`** to `household.computeBandwidth`.
  - Passive relief (strictly **non-stacking — capped at `1` pet buffer** regardless of owning 2 pets, and bounded by `v0.10.2` `MaxMonthlyPassiveMainEffect = 1.00/mo` & `BufferMult >= 0.65`):
    - **`-0.20 Stress/mo`** passive main-effect drain + **`-5%` incoming stressor attenuation** (`BufferMult`).
    - **`dog` walking bonus:** **`+0.10 Health/mo`** (when actor is not `AcquiredMobilityImpaired` / hospitalized) and `-0.10` log-odds on `hypertension`/`diabetes_t2` onset.
  - Upkeep shortfall for `2` consecutive months suspends stress relief and triggers a forced rehoming / care-neglect warning (`PendingInterrupt`).
- **Periodic Vet Bills & Senior Care:**
  - Annualized veterinary hazard (`AnnualToTickHazard`): **`10%/yr`** during adult life (`< 7y`), rising to **`28%/yr`** during senior phase (final `24m` / age `>= 8y` dog or `>= 10y` cat):
    - **Routine / Minor Vet Visit (`70%`):** Non-blocking Chronicle entry + `0.15x` local median wage SFC vet bill.
    - **Major Vet Illness / Surgery (`30%`, weighted higher in senior years):** Blocking `PendingInterrupt` (`pet_vet_emergency`):
      1. `full_vet_surgery` (`0.55x–0.90x` local median wage): restores pet `Health -> 85`, preserves lifespan, `-2 Stress`.
      2. `palliative_care` (`0.12x` wage): stabilizes comfort (`Health = 45`), trims `12–18m` off remaining lifespan.
      3. `humane_euthanasia` (`0.08x` wage, available if senior or `Health < 35`): compassionate farewell, triggers the mourning beat immediately without prolonged suffering.
- **Aging & Mourning Beat (`10–16y`):**
  - Each tick advances `AgeMonths++` and applies gentle senior wear during the last `18m` of `LifespanMonths`.
  - When `AgeMonths >= LifespanMonths` (or `Pet.Health <= 0`), the pet passes away: removed from `hc.Pets`, logged in Chronicle (`modern.chronicle.pet_passed`), and triggers a concise **Mourning Beat** (`pet_mourning_beat` storylet/interrupt) inflicting a **`+10 Stress` mourning shock** (routed into `v0.10.2` `StressTrauma` decay; halved if `TherapyActive` or supportive partner is active).

---

## 3. Habits, Addictions & Youth Behavioral Arcs (`v0.11.1`)

### 3.1 Three Substance/Habit Tracks (WHO-Calibrated)

| Track | WHO Prevalence Anchor | Initiation Vectors | Monthly Cash Cost (SFC) | Short-Term Stress Relief *(Tolerance-Capped)* | Monthly Health & Bio-Age Wear | Career / Morbidity / Legal Side Effects |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **`smoking`** | Global `~19.5%` (USA `16%`, DEU `22%`, JPN `19%`, SGP `12%`, TUR `30%`, NGA `4%`) | Youth peer pressure (`Age 14–19`, `BadCompany`), Stress `>= 55` coping, Stress Break L1 | Casual: `0.025x` wage<br>Dependent: `0.055x` wage | Casual: `-2.0/mo`<br>Dependent: `-3.5/mo` *(decays to `-0.8` net after 24m tolerance)* | Casual: `-0.35 HP/mo`, `+0.10y/yr`<br>Dependent: `-0.75 HP/mo`, `+0.28y/yr` (cap `+10.0y`, WHO `~10y` YLL) | `2.2x` COPD, `1.6x` CVD, `1.3x` respiratory acute; `-3%` job efficiency (dependent). Quitting by Age `30/40/50` recovers `90%/75%/50%` of `HabitBioAgeYears` over `60–120m` sober. |
| **`alcohol`** *(Heavy / AUD)* | Global AUD `~7.0%` (regional/cultural scaling `1%–12%`) | Social escalation (`Age 16–30`), Stress `>= 60` / Stress Break L1–L2, divorce/layoff/bereavement | Heavy: `0.05x` wage<br>Dependent AUD: `0.11x` wage | Heavy: `-3.5/mo`<br>Dependent: `-5.0` initial *(decays to `-1.0`; `+8 Stress` withdrawal)* | Heavy: `-0.60 HP/mo`, `+0.15y/yr`<br>Dependent: `-1.25 HP/mo`, `+0.40y/yr` (cap `+12.0y`, WHO/Lancet `10y+` YLL) | `-8%` (heavy) / `-20%` (dependent) efficiency; `-1.0 Rep/mo`; `-0.5/mo` family/spouse bond erosion; `1.8x` injury; `1.9x` hypertension & liver failure risk; elevated DUI/layoff hazard. |
| **`substance`** *(Illicit / Opioid / Stimulant)* | Global DUD `~1.0%` | Entrenched `BadCompany`, severe `Truancy`, Stress Break L2–L3, untreated severe injury pain, bankruptcy | Rec: `0.08x` wage<br>Dependent: `0.22x` wage | Rec: `-5.0/mo`<br>Dependent: `-7.0` initial *(rebounds to `+2.0` baseline; `+14 Stress` withdrawal)* | Rec: `-1.20 HP/mo`, `+0.25y/yr`<br>Dependent: `-2.40 HP/mo`, `+0.65y/yr` (cap `+14.0y`) | `-15%` / `-35%` efficiency; `-2.0 Rep/mo`; `+0.04/mo` firing hazard; `2.6x` injury; `1.5%–4.0%/yr` **Overdose Crisis** (`DeathCauseSubstanceOverdose` if severe/untreated); feeds `v0.17.0` arrest exposure. |

**Escalation Dynamics**: A `casual` / `heavy` habit evaluates a monthly escalation check (`AnnualToTickHazard` + `ComputeLogOdds`) driven by `Stress >= 60`, `Willpower < 10`, `EarnedAnxious`, and `BadCompanyLevel`. Low stress + high `WIL` keeps casual habits from inevitably spiraling; sustained high stress pushes `casual -> dependent` over `12–36` months (`~20%–35%/yr` under stress).

### 3.2 Exponentially Decaying Relapse Hazard Model

While `Stage == "in_remission"`, `health.System` increments `MonthsSober` ($m = 0, 1, 2, \dots$) and computes the baseline monthly relapse hazard via exponential decay toward a clinical late-relapse asymptote:

$$h_{\text{base}}(m) = h_{\infty} + (h_0 - h_{\infty}) \cdot e^{-\kappa \cdot m}$$

The final monthly probability applies `ComputeLogOdds(h_base(m), factors, 0.002, 0.85)`:

| Track | $h_0$ (Month 1 Peak) | Decay $\kappa$ (`/mo`) | $h_{\infty}$ (Asymptote `/mo`) | Unassisted 2m Relapse | Unassisted 12m Sobriety | Therapy + Rehab 12m Sobriety | Post-Yr-1 Annual Relapse |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **`smoking`** | `0.62` | `0.45` | `0.0085` | `77.1%` | **`10.0%`** *(CDC `<10%`)* | **`54.8%`** | `9.7%` *(NIH `~10%`)* |
| **`alcohol`** | `0.56` | `0.38` | `0.0110` | `74.4%` | **`11.5%`** | **`52.2%`** | `12.4%` |
| **`substance`** | `0.70` | `0.34` | `0.0140` | `85.1%` | **`4.8%`** | **`41.6%`** | `15.6%` |

#### Relapse Log-Odds Modifiers ($\beta_i$)
- **Willpower (`WIL`)**: `-0.08 * (WIL - 10)` (range `[-0.80, +0.72]`).
- **Traits**: `EarnedDisciplined` (`-0.40`), `CongCalm` (`-0.30`), `EarnedAnxious` (`+0.45`), `CongHighStrung` (`+0.35`).
- **Current Stress**: `Stress < 30` (`-0.30`), `Stress >= 65` (`+0.65`), `Stress >= 85` (`+1.25`).
- **Clinical Support**: `TherapyActive` (`-0.60`), `RehabBoostUntilTick > tick` (`-1.05`), `med_assisted` window (`-0.55`).
- **Social Environment**: `>= 2` close non-using family/friends at `Strength >= 60` (`-0.30`); `BadCompanyLevel >= 1` (`+0.55`).
- **Prior Quit Experience**: `-0.08 * min(QuitAttempts, 4)` (reflects empirical learning across attempts without guaranteeing success).

```mermaid
xychart-beta
    title "Smoking Cessation Cumulative Sobriety Probability (Months 1-12)"
    x-axis ["M1", "M2", "M3", "M4", "M5", "M6", "M8", "M10", "M12"]
    y-axis "Continuous Sobriety (%)" 0 --> 100
    line [76, 68, 63, 61, 59, 58, 57, 56, 55]
    line [53, 39, 32, 29, 27, 26, 25, 24, 23]
    line [38, 23, 17, 14, 13, 12, 11, 10, 10]
```
*Series (top to bottom):* **Line 1** = Therapy + Med-Assisted/Rehab (`~55%` 12m); **Line 2** = Therapy Only (`~23%` 12m); **Line 3** = Unassisted Cold Turkey (`~10%` 12m).

#### Chance-Based Hybrid Relapse UX (Locked Decision `H2`)
To preserve empirical relapse fidelity while giving players transparent agency without popup fatigue under crisis, relapse resolution splits cleanly on current **`Stress`**:

1. **Interactive `Craving Temptation` Modal (`Stress < 80`):**
   - When a craving event triggers for a habit in `Stage == "in_remission"` while `Stress < 80`, `health.System` queues an interactive **`PendingInterrupt`** (`craving_temptation_<kind>`, compatible with `v0.10.0` Modal Minimize Dock) displaying the live **`ComputeLogOdds` `OddsBreakdownDTO`** (listing marginal contributions of `WIL`, `Stress`, `TherapyActive`, `RehabBoostUntilTick`, `med_assisted`, supportive contacts, `WithdrawalLeft`, and `BadCompanyLevel`).
   - **Three Choices (Chance-Based, Never Free Auto-Resist):**
     1. **`resist_craving`** *(Willpower Roll via `ComputeLogOdds`)*: Executes the transparent resistance check using the displayed odds. **On Success:** remains `in_remission`, `MonthsSober++`, incurs `+3 Stress` short-term craving strain (`+1` if `TherapyActive`), logs Chronicle victory. **On Failure:** relapses back to `"casual"` (if prior `ExposureMonths < 12`) or `"dependent"`, resets `MonthsSober = 0`, sets `LastRelapseTick = tick`, applies `+8 Stress` relapse guilt (`STRESSORS_AND_BURDEN_AUDIT.md`).
     2. **`lean_on_support`** *(Unlocked if `TherapyActive`, `>= 1` close non-using contact `Strength >= 60`, or active Sports/Creative hobby)*: Consumes `+4 BW` for the tick (or `$0` with active therapy/confidant) to add **`+0.65` log-odds** to the `ComputeLogOdds` resistance roll; success relieves `-2 Stress`, failure still relapses cleanly.
     3. **`give_in_lapse`** *(Immediate Relief, Guaranteed Relapse)*: Grants immediate tolerance-capped stress relief (`-5 / -7 / -9`), transitions immediately out of `in_remission`, resets `MonthsSober = 0`, and records `LastRelapseTick = tick`.
   - **Empirical Calibration Lock:** The craving trigger probability and conditional `resist_craving` failure rate are coupled so that across unassisted and treated Monte Carlo cohorts, $P(\text{craving}) \cdot P(\text{fail resist}) = h_{\text{final}}$ — preserving the exact 2-month and 12-month sobriety curves in the table above (`smoking` `10.0%` / `54.8%`, `alcohol` `11.5%` / `52.2%`, `substance` `4.8%` / `41.6%`).
2. **Non-Blocking Auto-Lapse to Chronicle (`Stress >= 80`):**
   - When `Stress >= 80`, acute cognitive overload strips away deliberate craving resistance: a triggered relapse roll resolves **automatically without a blocking modal**, reverting the habit out of `in_remission` (`MonthsSober = 0`, `LastRelapseTick = tick`, `+8 Stress` relapse shock offset by tolerance-capped immediate numbing) and appending a localized Chronicle notice (`modern.chronicle.habit_auto_lapse`) citing extreme stress (`Stress >= 80`).

### 3.3 Youth Truancy & Bad Company Arcs (Ages `11–17`)

Integrates with `household/system.go` schooling, `storylets.yaml` (3-way formative trade-offs per Decision #3), `aptitude.go` (`EvaluateEarnedTraits`), and leaves a zero-hack data contract for `v0.17.0` Criminal Paths.

1. **Truancy & Peer-Drift Drivers**:
   - **Formative Dilemmas (`packs/modern-2026/storylets.yaml`, Ages `11–17`)**:
     - `youth_skip_class` (Skip school with peers: `-5 Stress`, `+12 Truancy`, `+1 BadCompany` vs. Stay in class: `+2 Edu`, `+3 Stress` vs. Attend sports/hobby club: `-3 Stress`, `+3 HobbySkill`).
     - `youth_peer_smoke_drink` (Age `14–17`, weighted `2.5x` if `BadCompanyLevel >= 1`: Try cigarettes/alcohol -> initiates `casual` habit + `+3 Rep` with peers vs. Refuse calmly -> `WIL` check vs. Cut ties -> clears `BadCompanyLevel`).
     - `youth_shoplift_dare` (Age `13–17`, requires `BadCompanyLevel >= 1` or `TruancyScore >= 35`: Participate -> `$80` cash + `DelinquencyCount++` + `35%` disciplinary strike vs. Walk away -> `0` cost vs. Report/distance -> `-1 BadCompanyLevel`, `+2 Rep`).
   - **Passive Risk Drift**: When `Age 12–17` and (`Stress >= 62` OR `SchoolStatus == SchoolStatusNotEnrolled` OR zero active hobbies with `FocusRecover` and `WIL <= 8`), `TruancyScore` drifts `+1.5/mo`; conversely, active Sports/Arts/Tech hobby OR `ChildSchoolPrivate/Tutored` decays `TruancyScore` by `-2.0/mo`.
   - **Social Graph Representation**: Reaching `BadCompanyLevel >= 1` spawns 1–2 `"bad_influence"` tagged `RelFriend` edges in `ws.Graph`. Player can sever these via `CmdDistancePeer` (available Age `12+`) to drop `BadCompanyLevel` cleanly.
2. **School Dropout & Educational Consequences** *(closes `PROBABILITY_CALIBRATION.md` #3)*:
   - `TruancyScore >= 35`: reduces monthly school Education gain by `45%`.
   - `TruancyScore >= 75` (or `DisciplinaryStrikes >= 3`): triggers **Secondary School Expulsion / Dropout** (`PendingInterrupt`: Appeal & Night School vs. Drop Out -> `SchoolStatusNotEnrolled`, fixing the `0%` secondary attrition bug).
3. **Organic Trait & Future Crime Bridges**:
   - Extends `modern.EarnedTraitInput` (`aptitude.go:361`) with `TruancyScore`, `BadCompanyLevel`, `ActiveDependentHabits`, and `DelinquencyCount`:
     - Feeds directly into existing negative traits: `TruancyScore >= 50` -> `EarnedUneducated` / `EarnedLazy`; `ActiveDependentHabits >= 1` -> `EarnedUnhealthy` + `EarnedAnxious`.
     - Adds 2 canonical earned traits (with opposing positive resolutions):
       - **`EarnedReckless`** (`DelinquencyCount >= 2` or `BadCompanyLevel >= 2` + `TruancyScore >= 40`): `-4%` formal job/edu odds, `+20%` injury/habit initiation odds, cleared after `24m` clean employment or university enrollment.
       - **`EarnedAddicted`** (`ActiveDependentHabits >= 1`): visible HUD badge, `-6%` job/business odds, automatically clears upon `12m` continuous remission (`MonthsSober >= 12`).
   - **`v0.17.0` Crime Bridge**: Persists `YouthConduct.DelinquencyCount` and `"bad_influence"` friend edges so `v0.17.0` (`internal/systems/crime`) organically surfaces street-crime recruitment leads at Age `18+` for characters with unresolved youth delinquency, while characters who reform via Hobbies/Therapy/Night School enter adulthood cleanly.

---

## 4. Childhood-to-Adult Hobbies & Youth Teams -> Pro Career Pathways (`v0.11.2`)

### 4.1 Core Hobby Mechanics & Anti-Exploit Guards

- **Active Slot Cap**: Maximum **2 active hobbies** simultaneously (`CmdStartHobby` / `CmdDropHobby` / `CmdUpgradeHobbyTier` in `internal/sim/commands_hobbies.go`, `3m` cooldown).
- **Aptitude-Driven Soft Caps (`aptitude.go`)**:
  - **Sports**: speed `PhysRateMult(Innate, Cong)`, soft cap `SoftCapFor(Physique)` (`+6` soft-cap bonus if `CongSportsTalent`).
  - **Arts & Writing**: speed `0.5*EduRateMult + 0.5*SocialRateMult`, soft cap `SoftCapFor((Intellect + Charisma) / 2)`.
  - **Tech & Strategy**: speed `EduRateMult(Innate, Cong)`, soft cap `SoftCapFor(Intellect)`.
  - Uses `modern.ApplySoftCapGain` universally (zero soft-cap bypasses).
- **Bandwidth & Stress Budget**:
  - Casual (`6 BW`): `-2.0` to `-2.5 Stress/mo` (plus `-1.0` if matching personality trait affinity).
  - Competitive / Youth Team (`12 BW`): `-2.5` to `-3.0 Stress/mo` (or `+0.5` if `Stress >= 70` due to competition pressure).
  - National Squad / Academy (`18 BW`): `-1.5 Stress/mo` base, high prestige & rapid skill gain (`+1.35/mo`).
  - **Hard Cap on Combined Hobby Stress Relief**: Capped at **`-4.5 Stress/mo`** across all hobbies so hobbies complement — never trivialize — the Stress Core Loop (`BALANCE_METHODOLOGY_RESEARCH.md`).
- **Social Circles Integration (`social/system.go`)**: Extends `growOrganicFriends` with 3 new contexts (`hobby_sports`, `hobby_arts`, `hobby_tech`, `+0.10` quarterly chance) generating tagged hobby peers (teammates, bandmates, hackathon partners, coaches/mentors) ready for the `v0.12.0` Categorized Contacts (`Useful / Hobby`) and `v0.13.0` Priority Social Circles UI.

### 4.2 Pathway 1 — Sports & Youth Teams -> Pro Athlete -> Coach (Locked Decision `H3`)

**Disciplines (4):** `basketball`, `football` (soccer), `tennis`, `swimming`.

- **Locked Decision `H3` — Grounded Pro Athlete Peak (`1.4x–7.0x`, `$10M–$35M` Legends):** Peak pro-sports compensation stays strictly inside Worldline's grounded macroeconomic envelope (`1.40x` Rookie -> `2.60x` Starter -> `4.50x` All-Star -> `7.00x` Legend of local median wage). Combined with the brief physical peak window (`Ages 17–36`) and post-Age-30 decline, rare generational legends (`<0.2%` cohort) accumulate **`$10M–$35M`** peak career net worth (aligned cleanly with `BALANCE_METHODOLOGY_RESEARCH.md` Part 4 Decision #2's `$10M–$50M` founder corridor) before pivoting into coaching.

```mermaid
flowchart LR
    S1["Casual Club (Age 6+, 6 BW)"] --> S2["Youth Team (Age 10-17, Skill 25+, 12 BW)"]
    S2 --> S3["National Youth Squad (Age 14-18, Skill 55+, 18 BW)"]
    S2 --> S4["Athletic Scholarship + Varsity (Age 17-22, Skill 60+)"]
    S3 --> S4
    S3 -- "Early Pro Draft (Age 17+, Skill 78+)" --> S5["Pro Athlete Track (Rungs 1-4, Ages 17-36)"]
    S4 -- "College Draft / Pro Tour (Skill 78+)" --> S5
    S5 -- "Age 28+ Decline or Acquired Injury" --> S6["Pro Coach Track (Rungs 1-3, Ages 28-75)"]
    S4 -- "Non-Pro Graduation (98% NCAA reality)" --> Deg["Debt-Free Bachelor Degree -> Standard Career"]
```

- **Upgrading `modern.ScholarshipDiscount` (`education.go:218`)**:
  - Integrates `HobbiesComponent` so athletic scholarships require genuine youth sports development rather than raw birth luck alone:
    - **`basketball` (headcount sport)** with `Skill >= 65` (`youth_team`/`national_youth_squad`): **`100%` Full Athletic Scholarship** (`DegreeBachelors` tuition `$0`).
    - **`football`, `tennis`, `swimming` (equivalency sports)**: `Skill 58–71` -> **`50%` Partial Scholarship**; `Skill >= 72` or `national_youth_squad` -> **`100%` Full Scholarship**.
    - Reflects real NCAA selectivity: only athletes who invest years of youth bandwidth + hit Skill/Physique thresholds qualify, and most graduate with a debt-free Bachelor's degree into normal careers if they miss the narrow Pro Draft (`ComputeLogOdds` calibrated so ~`1%–3%` of all youth players reach Pro, rising to `~28%–55%` for dedicated `PHY >= 15` / `CongSportsTalent` builds).
- **Pro Athlete Career Ladder (`packs/modern-2026/careers.yaml`, `track_id: "sports"`, `sector_id: "consumer"`)**:

| Career ID | Rung | Min Skill / Entry Gate | Wage Mult | BW Cost | Peak Age Window | Special Mechanics |
| :--- | :---: | :--- | ---: | :---: | :---: | :--- |
| `pro_athlete_rookie` | L1 | Skill `>= 78`, Age `17–26`, not `MobilityImpaired`, Draft/Trial roll | `1.40x` | `52` | `17–26` | Semi-pro / domestic league / challenger tour; `+0.65` contact-sport injury log-odds. |
| `pro_athlete_starter` | L2 | Promo from L1 (`Perf >= 72`, Skill `>= 84`) | `2.60x` | `54` | `20–32` | Top domestic league / ATP-WTA Top 100; unlocks endorsement opportunities (`+$5K–$25K`). |
| `pro_athlete_allstar` | L3 | Promo from L2 (Skill `>= 90`, `PHY >= 14` or `SportsTalent`) | `4.50x` | `56` | `22–34` | International star / continental trophies; `+1.0 Rep/mo`; major sponsor windfalls. |
| `pro_athlete_legend` | L4 | Rare promo from L3 (Skill `>= 96`, `Rep >= 70`) | `7.00x` | `56` | `24–36` | Generational icon (`<0.2%` cohort); high peak earnings over brief window -> `$10M–$35M` career NW. |

- **Physical Peak Senescence & Coach Transition (`track_id: "coaching"`)**:
  - Starting at `Age 30`, `pro_athlete` roles incur annual physical performance drag (`-4 Perf/yr` Age `30–33`, `-9 Perf/yr` Age `34+`), organically forcing contract non-renewal around Age `33–37`.
  - Any former `pro_athlete` (or `national_youth_squad` + `DegreeBachelors`) unlocks the **Coach Career Ladder** (unaffected by `AcquiredMobilityImpaired`!):
    - `youth_coach` (L1, `1.05x`, `42 BW`) -> `club_head_coach` (L2, `1.75x`, `48 BW`, requires `ProAthletePeakRung >= 2` or `5y` coaching) -> `national_team_coach` (L3, `2.50x`, `52 BW`, requires `Rep >= 55` & `CHA >= 12`).

### 4.3 Pathway 2 — Arts & Writing -> Author / Musician / Creative Career

**Disciplines (3):** `music`, `writing`, `design`.

- **Stages**: `amateur` (`0–30`) -> `local_creator` (`30–55`) -> `published_artist` (`55–78`) -> **Pro Creative Track** (`Skill >= 72`, Age `18+`).
- **Active Publishing / Showcase Command (`CmdPublishWork`, `6m` cooldown, `Age 16+`, Skill `>= 35`)**:
  - Evaluates `ComputeLogOdds` reception tiers (`Niche`, `Acclaimed`, `Hit`, `Bestseller/Viral`) using Hobby Skill, `Charisma`, `Intellect`, `Reputation`, and `LuckOddsBias`.
  - `Hit` and `Bestseller` works register a **24–36 month SFC Royalty Contract** (`HouseholdPoolID -> ActorID`, decaying `5%` per quarter) plus `+4..+12 Reputation`.
- **Pro Creative Career Ladder (`track_id: "creative"`, `sector_id: "consumer"`)**:
  - `indie_creator` (L1, `0.95x`, `40 BW`, `remote_tier: global`, min Skill `72`) -> `published_author_musician` (L2, `1.65x`, `44 BW`, `global`) -> `acclaimed_creative_director` (L3, `2.45x`, `48 BW`, `global`) -> `cultural_icon` (L4, `3.40x`, `46 BW`, `global`, requires `PublishedWorks >= 4` & `Rep >= 65`).
  - Zero physical age cliff — playable into late life (`elder_legacy` memoirs synergy!).

### 4.4 Pathway 3 — Tech & Strategy -> Competitions -> Startup / Tech Edge

**Disciplines (3):** `coding`, `chess`, `robotics`.

- **Accessibility**: `chess` requires `$0` gear (giving disadvantaged/low-income births an elite cognitive mobility path); `coding` uses school labs (Age `< 18`) or `used_laptop` (Age `18+`); `robotics` costs `0.03x` wage kit upkeep (`$0` while enrolled in STEM school club).
- **Competition Command (`CmdEnterCompetition`, `6m` cooldown, `Age 10+`, Skill `>= 30`)**:
  - Tiers: **City Regional** (`Skill >= 30`), **National Olympiad / Open** (`Skill >= 55`), **International Championship / ICPC / GM Norm** (`Skill >= 78`).
  - Podium rewards: SFC cash prize (`0.2x / 1.0x / 3.5x` median wage), soft-capped `+2..+5 Education`, `+3..+10 Reputation`, and **STEM Merit Scholarship** (`50%` National / `100%` International toward `DegreeBachelors` in `education.go`).
- **Direct Tech Career & Founder Synergy (No Separate Bloated Ladder Needed)**:
  - `coding` or `robotics` at `Skill >= 65` + `CompetitionMedals >= 1`:
    - **`+0.12` log-odds hiring boost** on `tech` and `science` careers (and waives formal `vocational` prereq on `it_support_tech` / `junior_developer`).
    - **`+0.12` log-odds startup launch boost** in `commands_business.go` (`tech` sector) + **`+0.15` starting Firm `Productivity`** (`1.15` vs `1.00`) + unlocks exclusive `seed_accelerator_invite` Dream Opportunity.
  - `chess` at `Skill >= 78` (`national_medalist` / `chess_master`):
    - Unlocks `pro_chess_master` career (`track_id: "strategy"`, L1 `1.15x` -> L2 `1.85x` -> L3 `2.40x`, `global` remote coaching/tour) plus `+0.05` log-odds negotiation bonus on business/investing deals.

---

## 5. UI Surface & Integration Architecture (Locked Decision `H4`)

Per **Locked Decision `H4`**, `v0.11.0`–`v0.11.2` adds **zero new top-level tabs**. All Health, Wellness, Pets, Sabbatical, Habits, and Hobbies data and commands integrate cleanly into Worldline's three existing canonical UI surfaces (`VISUAL_GUIDELINES.md`, cell-width-safe via `lipgloss.Width` / `ansi.StringWidth` / `ansi.Truncate`, `80×24` minimal viewport safe, bilingual `en`/`ru`):

### 5.1 `[1] Life` Tab — Compact Status Sub-Panel (`internal/tui/views.go`, `views_v01b.go`)
- Auto-collapsing **Health, Wellness & Active Life** compact panel below core vitals (omits empty sections so healthy, habit-free, hobby-free actors keep zero vertical bloat):
  - **`v0.11.0` Health / Leave / Pet Strip:** Active Acute/Injury status + duration & efficiency/BW badge (e.g. `Injury: Fracture (2m · -10 BW)`), count of diagnosed chronics (`Managed` vs `Uncontrolled`; `undiagnosed` chronics remain strictly hidden until screened), active leave/care chips (`Sabbatical 4m`, `Med Leave 2m`, `Therapy`, `Insured`), and companion pet chip (`Pet: Max (Dog, 5y)`).
  - **`v0.11.1` Habits Strip:** Compact stage chips for non-`"none"` tracks (`Smoking: Dep`, `Alcohol: Sober 4m`) — hidden when all tracks are clean.
  - **`v0.11.2` Hobbies Strip:** Up to 2 single-line active hobby bars (`Basketball · Youth Team · Sk 64 · 12 BW`).

### 5.2 `[i]` Character Inspector Drawer — Full Breakdown (`internal/tui/drawer.go`)
- **Health & Longevity (`v0.11.0`):**
  - Biological Age decomposition: `Chronological Age`, `Biotech (-X.Xy)`, `Habits (+Y.Yy)`, `Chronics (+Z.Zy)` -> `Effective Bio-Age`.
  - Country `HealthcareRegime`, `IllnessRiskMult` tier, active `"insured"` status & subsidy percentage, `LastScreeningTick`, and `AdaptationDamperUntil` (if active).
  - Full active condition ledger (Acute, Injury + `AcquiredMobilityImpaired` badge, diagnosed Chronics with `Stage`, `Severity`, and monthly med cost), active `MedicalLeave` / `BurnoutSabbatical` countdown (showing preserved Employer & Rung), and **Pets** list (Name, Species, Age/Senior state, Health, Monthly Upkeep, active `-5%` buffer indicator).
- **Habits & Youth Conduct (`v0.11.1`):**
  - Per-track breakdown (`smoking`, `alcohol`, `substance`): `Stage`, `ExposureMonths`, `MonthsSober`, `QuitAttempts`, `WithdrawalLeft`, and `RehabBoostUntilTick`.
  - Youth Conduct telemetry (Ages `11–17`, or historical summary): `TruancyScore`, `BadCompanyLevel`, `DisciplinaryStrikes`.
- **Hobbies & Pathways (`v0.11.2`):**
  - Active (max 2) and archived hobbies (`Domain`, `Tier`, `Skill / SoftCap`, `BandwidthCost`, `AwardsCount`, `ScholarshipFrac`), `PublishedWorks`, `CompetitionMedals`, and `ProAthletePeakRung`.

### 5.3 `[/]` Categorized Actions Hub (`internal/sim/queries_actions.go`, `V010` Spec — `wellness` Category)
- Every mutating command registers inside the existing **`wellness` (`Wellness & Life` / `Здоровье и быт`)** `ActionProvider` with zero TUI command duplication and structured upfront `Preview()` badges (`[Ready]`, `[Age 18+]`, `[Need $X]`, `[Cooldown 6m]`, `[Need Tenure 24m]`, `[In Progress]`, `[Active]`):
  - **`v0.11.0`:** `take_vacation`, `preventive_screening`, `attend_therapy`, `medical_leave`, `start_sabbatical` / `end_sabbatical_early`, `adopt_pet`.
  - **`v0.11.1`:** `quit_habit` (`cold_turkey` / `med_assisted`), `rehab_program` (`outpatient` / `inpatient`), `distance_peer` (`Age 12+`).
  - **`v0.11.2`:** `start_hobby`, `upgrade_hobby_tier`, `drop_hobby`, `publish_work`, `enter_competition`.
- **Interactive Modals (`internal/tui/modals.go`, `v0.10.0` Modal Minimize Dock compatible):** Severe Acute/Trauma Hospitalization (`v0.11.0`), Pet Vet Emergency & Mourning Beat (`v0.11.0`), `Craving Temptation` with live `OddsBreakdownDTO` (`v0.11.1`, `Stress < 80`), Secondary Expulsion/Appeal (`v0.11.1`), and Athletic/STEM Scholarship & Pro Draft Offers (`v0.11.2`).

---

## 6. Pre-Mortem Stress Test, Locked Decisions (`H1–H4`) & Release Verification Contract

### 6.1 Failure-Mode Pre-Mortem

| Risk / Failure Mode | Root Cause If Unchecked | Mitigation Baked Into Spec |
| :--- | :--- | :--- |
| **1. Stress Core-Loop Collapse (Hobbies + Vacation + Pet Stacking)** | Stacking 2 hobbies + Therapy + Pet + Vacation + Luxury drives Stress permanently to `0`. | Enforces `v0.10.2` hard ceilings (`MaxMonthlyPassiveMainEffect = 1.00/mo`, `BufferMult >= 0.65`, diminishing returns `f_DR`, non-stacking 1-pet buffer, `12–18 BW` competitive hobby costs, `3m–6m` vacation cooldown, CPI-scaled Therapy fees). |
| **2. Raw Early-Life Mortality vs. Morbidity Death Spirals (`H1`)** | Unmitigated back-to-back acute morbidity shocks could push mortality above WHO $e_0$, while hiding early deaths behind an artificial `<50` shield breaks protagonist/NPC demographic parity and skews high-risk cohorts (`NGA` $e_0 = 55.4$). | **Locked Decision `H1`:** Enforce the exact raw WHO Gompertz-Makeham mortality curve from Age `0` identically for both protagonist and NPCs (zero artificial `<50` / `Health > 35` shield); mitigate *only* chained non-lethal morbidity shocks via the 6-month `AdaptationDamperUntil` (`0.50x` incoming acute/injury hazard post-survival) plus explicit `DeathCauseKey` attribution and heir continuity. |
| **3. Pro Athlete Wealth Singularity (`H3`)** | Allowing `7.0x` salary for 45 working years breaks the `$1M–$4M` salaried / `$10M–$50M` founder balance ceiling. | **Locked Decision `H3`:** Steep post-Age-30 physical decline enforces retirement around Age `33–37` (`~10–14y` peak window) and caps `pro_athlete_legend` (`7.00x`) incidence below `0.2%` via `PHY` + `Skill >= 96` + contact-sport injury hazard, keeping legend career NW within `$10M–$35M`. |
| **4. Biotech / Smoking `BioAgeOffsetYears` Clobbering** | Writing negative smoking penalties into `pc.BioAgeOffsetYears` would be wiped by `commands_techwaves.go` `clampFloat(..., 0, 20)`. | Strict separation: `pc.BioAgeOffsetYears` (`[0, +20]`) stays biotech-only; wear lives in `HealthComponent.HabitBioAgeYears` + `ChronicBioAgeYears`. |
| **5. Acquired Injury Genetically Inherited by Children** | Appending `"lame"` into `pc.CongenitalTraits` leaks traumatic injuries into birth-trait UI/inheritance. | Non-hereditary `HealthComponent.AcquiredMobilityImpaired` evaluated alongside `CongLame` via `modern.HasMobilityLimitation`. |
| **6. Non-Determinism / SFC Conservation Breach** | Unsorted map iteration on `CommandCooldowns` or unbacked medical/vet/royalty/prize payouts breaks replay or `VerifyConservation()`. | Serialize `CommandCooldowns` via sorted keys only; route every RNG roll through `kernel.SplitRNG(ws.Seed, domain, entityID, tick)`; settle 100% of medical, vet, pet upkeep, sabbatical travel, therapy, rehab, royalty, and prize flows against `CountryComponent.HouseholdPoolID` via `PayWithAutoFX`. |
| **7. Pet Hoarding / Sabbatical Infinite-Leave Exploit** | Adopting many pets for stacked stress relief or cycling unpaid sabbaticals to farm stress resets at zero cost. | Hard `max 2` pets with strictly non-stacking `1` pet buffer, recurring `0.04x–0.07x` upkeep + `+3 BW` + vet emergencies + `+10` mourning shock; sabbatical requires `TenureMonths >= 24`, unpaid `$0` salary, employer `ComputeLogOdds` approval, and `36m` engine cooldown. |

### 6.2 Locked Design Contract (`H1–H4`, User-Approved)

| ID | Decision Area | Release | Locked Contract |
| :-: | :--- | :---: | :--- |
| **`H1`** | **Mortality Curve Parity** | `v0.11.0` | **Raw WHO Gompertz-Makeham mortality curve from Age `0` for BOTH protagonist and NPCs** — zero artificial `<50` / `Health > 35` protagonist mortality shield. |
| **`H2`** | **Addiction Relapse UX** | `v0.11.1` | **Chance-based hybrid relapse UX:** interactive `Craving Temptation` modal with transparent `ComputeLogOdds` resistance rolls when `Stress < 80`; non-blocking auto-lapse to Chronicle when `Stress >= 80`. |
| **`H3`** | **Pro Athlete Peak Envelope** | `v0.11.2` | **Grounded Pro Athlete peak:** `1.4x–7.0x` local median wage ladder (`Ages 17–36`), rare generational legends (`<0.2%`) reaching `$10M–$35M` NW before transitioning to the Coach ladder (`1.05x–2.50x`). |
| **`H4`** | **UI Integration Surface** | `v0.11.0`–`v0.11.2` | **Compact panels in `[1] Life` + `[i]` Drawer + `[/]` Actions Hub (`wellness` category)** — zero new top-level tabs, preserving `80×24` legibility and bilingual `en`/`ru` parity. |

### 6.3 Granular SemVer Release Plan (`v0.11.0`–`v0.11.2`, Matching `ROADMAP.md`)

| Release | Codename | Locked Decisions | Primary Modules & Deliverables |
| :--- | :--- | :---: | :--- |
| **`v0.11.0`** | **WHO Health, Raw Gompertz Mortality, Wellness, Sabbaticals & Pets** | `H1`, `H4`, `QW` | `internal/systems/health`, `internal/domain/modern/components.go` (`HealthComponent`, `PetRecord`, expanded `DeathCauseKey`), `internal/storage/fullearth.go` & `simlod.go` (`IllnessRiskMult`, `HealthcareRegime`), `internal/sim/commands_health.go` (`take_vacation`, `preventive_screening`, `attend_therapy`, `medical_leave`, `start_sabbatical`, `adopt_pet`), `health_plan_plus` wiring, `[1] Life` + `[i]` Drawer + `[/]` Actions Hub panels |
| **`v0.11.1`** | **Habits, Addictions & Youth Truancy / Bad Company** | `H2` | Habit state machine (`smoking`, `alcohol`, `substance`) in `internal/systems/health`, exponential relapse decay + `H2` hybrid `Craving Temptation` (`Stress < 80`) / auto-lapse (`Stress >= 80`), `quit_habit` / `rehab_program` / `distance_peer`, `YouthConductState`, `EarnedReckless` / `EarnedAddicted`, youth storylets (`packs/modern-2026/storylets.yaml`), `v0.17.0` Crime bridge |
| **`v0.11.2`** | **Hobbies & Youth Teams to Pro Careers** *(+ Balance Checkpoint #2)* | `H3` | `internal/systems/hobbies`, `HobbiesComponent`, `internal/sim/commands_hobbies.go`, Sports -> Pro Athlete (`1.4x–7.0x`, `$10M–$35M`) -> Coach, Arts/Writing -> Royalties/Creative, Tech/Chess -> Olympiads/Startup Edge (`packs/modern-2026/careers.yaml`), athletic/STEM scholarships (`education.go`), hobby contacts (`social/system.go`), followed by **Balance Checkpoint #2 (`tools/balance -mc`)** |

### 6.4 Verification & CI Gate Contract

1. **Determinism & Ledger Conservation:** `go test ./internal/sim -run TestDeterminism -count=5` passes bit-identically across all 3 releases; `VerifyConservation() == nil` after every tick across morbidity, medical/vet billing, pet upkeep, sabbatical travel, therapy/rehab, royalties, and competition prizes.
2. **Two-Phase `Plan == Execute` Parity:** Every new command in `commands_health.go` and `commands_hobbies.go` passes `plan_parity_test.go` with zero RNG touched in `Plan()`.
3. **Empirical Monte Carlo Calibration (`tools/balance -mc`, Balance Checkpoint #2):**
   - Core-6 mean/median lifespans converge within `±2.0y` of country $e_0$ for **both** protagonist and NPC cohorts (`H1` zero-shield assertion: verify nonzero stochastic mortality below Age 50 matching WHO $q_x$!).
   - Unassisted vs. Therapy+Rehab 2m & 12m sobriety curves match Section 3.2 benchmarks (`smoking` `~10%` vs `~55%`, `alcohol` `~11.5%` vs `~52%`, `substance` `~4.8%` vs `~42%`) across both `Stress < 80` modal and `Stress >= 80` auto-lapse branches (`H2`).
   - Pro Athlete legend incidence `< 0.2%`, peak career NW within `$10M–$35M` (`H3`), and post-Age-30 physical retirement + Coach transition verified.
   - Sabbatical preserves `EmployerID`/`Rung`/`Tenure` with `$0` pay and `36m` cooldown; Pets age across `10–16y`, enforce `1` non-stacking stress buffer, bill vet events, and fire `+10` mourning shock on death.
4. **Coverage, Localization & Visual Gate (`AGENTS.md`):** `make check` (`0 issues`, `>= 85%` coverage on `internal/systems/{health,hobbies}`, `internal/sim`, `internal/domain/modern`, `packs`; `>= 75%` on `internal/tui`), bilingual `en`/`ru` `packcheck` parity, headless `internal/tui/layout_test.go` at `80×24` & `120×40`, and fresh `make shots` PNG visual review (`[1] Life`, `[i]` Drawer, `[/]` Actions Hub, `Craving Temptation` modal).

---

## Sources

- World Health Organization (WHO) Global Health Observatory (GHO) — Life Tables, Tobacco & Alcohol Prevalence, NCD/CMNN Cause-of-Death Shares: https://www.who.int/data/gho
- Centers for Disease Control and Prevention (CDC) — Seasonal Influenza Burden, NHIS Injury Rates, & Smoking Cessation Relapse Data: https://www.cdc.gov
- American College of Cardiology / American Heart Association (ACC/AHA) — Hypertension Prevalence Guidelines: https://www.heart.org
- Davidson, O. B., Eden, D., Westman, M., Cohen-Charash, Y., Hammer, L. B., Kluger, A. N., Krausz, M., Maslach, C., O'Driscoll, M., Perrewé, P. L., Quick, J. C., Rosenblatt, Z., & Spector, P. E. (2010). *"Sabbatical leave: Who gains and how much?"* *Journal of Applied Psychology*: https://doi.org/10.1037/a0020068
- Beetz, A., Uvnäs-Moberg, K., Julius, H., & Kotrschal, K. (2012). *"Psychosocial and psychophysiological effects of human-animal interactions: the possible role of oxytocin."* *Frontiers in Psychology*: https://doi.org/10.3389/fpsyg.2012.00234
- Scoresby, K. J., Strand, E. B., Ng, Z., Brown, K. C., Stilz, C. R., Strobel, K., Barroso, C. S., & Souza, M. (2021). *"Pet Ownership and Quality of Life: A Systematic Review of the Literature."* *Veterinary Sciences*: https://doi.org/10.3390/vetsci8120332
- Singh, B., Olds, T., Curtis, R., Dumuid, D., Virgara, R., Watson, A., Szeto, K., O'Connor, E., Ferguson, T., Eglitis, E., Miatke, A., Simpson, C. E., & Maher, C. (2023). *"Effectiveness of physical activity interventions for improving depression, anxiety and distress: an overview of systematic reviews."* *British Journal of Sports Medicine*: https://doi.org/10.1136/bjsports-2022-106195

