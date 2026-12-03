# Worldline Multi-Version Product Roadmap (`v0.4` – `v0.8`)

- **Status:** Active Master Plan (focused exclusively on modern-world simulation depth & TUI craft; multi-client Web/Godot, historical, and Sci-Fi packs are explicitly out of scope for now)
- **Baseline:** `v0.4` complete on `main` (deterministic 128-bit SFC kernel, 186-country/1,080-city SimLOD + `worlddata.sqlite` v2, Age 0–Succession + Cause of Death, Visual Guidelines & Nerd Font icons, run debug logs, post-redenomination scaling, BLS/OECD tapered raises & UNESCO education calibration).
- **Design Principle:** Zero kernel rewrites. Every milestone preserves 100% bit-exact determinism (`TestDeterminism -count=5`), SFC ledger conservation (`VerifyConservation()`), bilingual `en`/`ru` `packcheck` parity, and per-package coverage gates.

---

## 1. Release Split Overview

| Release | Codename | Primary Goal | Key Deliverables |
| :--- | :--- | :--- | :--- |
| **`v0.4` (Done)** | **Clarity, Craft & Empirical Data** | Visual polish, transparent mortality, real open-data calibration | Visual Guidelines, optional Nerd Font icons (`--nerd-fonts` / `[V]`), explicit Cause of Death, run debug logs, post-redenomination wage scaling fix, empirical open-data calibration ETL (`worlddata.sqlite` v2, BLS/OECD raise decay, UNESCO education speeds) |
| **`v0.5`** | **Hidden RPG Core, Birth Speeds & Soft Caps** | Individual character variability & anti-snowball curves | 5 hidden birth-seeded RPG attributes (`INT`/`PHY`/`CHA`/`WIL`/`LCK`), continuous birth stat speeds, smooth soft-cap diminishing returns & over-cap decision friction, congenital talents/flaws/fortunes (`Sports Talent`, `Charming`, `Lame`, `Lucky`/`Unlucky`, etc.), childhood discovery reveals, opposing personality axes & trait-aligned stress |
| **`v0.6`** | **Education, Career Ladders & Categorized Opportunities** | Deep, probabilistic progression | Multi-stage education (non-guaranteed per-country schooling, stochastic exams, Vocational/BS/MBA/PhD, scholarships, stochastic child education), multi-rung career ladders (`Junior -> Executive` + **Path of the Scientist**) with data-tuned salary ceilings & raise curves, distinct Opportunity pools (Career / University / Business / Life) & Likely/Stretch/Dream campaigns |
| **`v0.7`** | **Migration/Visas, Stochastic Relationships & Health Arcs** | Realistic life constraints & medical simulation | Reason-gated relocation (`Work Visa`, `Student Visa`, `Marriage`, `Investor`, `Citizenship/Bloc`, `Asylum`) with stochastic visa odds, relationship-gated stochastic marriage proposals, WHO-calibrated illnesses/injuries/chronic conditions & active Relaxation/Wellness decisions |
| **`v0.8`** | **Global Macro Shocks, Crime/Jail & Disasters** | High-stakes macro & world realism | Global economic regimes & cross-border contagion (inflation COLA / real-wage erosion, energy/commodity shocks, financial/credit crises, tariff wars, sovereign debt haircuts, housing boom/bust cycles); street & white-collar criminal paths + full Justice/Jail system; geo-calibrated natural disasters & regional social shocks |

```mermaid
flowchart LR
    V04["v0.4 Clarity & Open Data (Done)"] --> V05["v0.5 Hidden RPG Stats & Soft Caps"]
    V05 --> V06["v0.6 Education, Ladders & Opp Pools"]
    V06 --> V07["v0.7 Visas, Marriage & Health Arcs"]
    V07 --> V08["v0.8 Global Macro, Crime/Jail & Disasters"]
```

---

## 2. Requirements Traceability Matrix (Zero-Drop Guarantee)

Every requested feature is assigned to an exact milestone, package boundary, and verification gate:

| # | User Requirement | Target Milestone | Primary Modules | Verification Gate |
| ---: | :--- | :---: | :--- | :--- |
| 1 | Explicit death reasons shown to player | **`v0.4a`** | `internal/domain/modern`, `internal/systems/household`, `internal/sim/queries.go`, `internal/tui/endscreen.go` | Unit test per death cause + `en`/`ru` `packcheck` + End-Screen screenshot |
| 2 | Visual guidelines + optional Nerd Font icons (`--nerd-fonts` / in-game toggle) | **`v0.4b`** | `docs/design/VISUAL_GUIDELINES.md`, `internal/tui/{styles,icons,model,hud,desk}.go`, `cmd/worldline` | `layout_test.go` across ASCII/Unicode/Nerd + `tuishot` visual inspection |
| 3 | Tune salaries, raises, education speeds & initial talents from open data | **`v0.4c`** | `tools/ingest`, `tools/balance`, `packs/modern-2026/*.yaml`, `docs/engineering/DATA_SOURCES.md` | Offline ETL parser tests + `make balance` curves + license attribution check |
| 4 | Birth-seeded stat/chance speeds (`Sports Talent`, `Lame`, `Unlucky`, `Charming`, etc.) | **`v0.5a`** | `internal/domain/modern`, `internal/statsdb`, `internal/systems/{household,career,events}` | Distribution chi-square/bounds tests + childhood discovery playthrough |
| 5 | Hidden RPG core stats + per-character soft caps & diminishing returns | **`v0.5b`** | `internal/domain/modern`, `internal/statsdb/softcap.go`, `internal/systems/{career,household}` | Soft-cap monotonicity test (`INT=5` vs `INT=16`) + `make balance` envelope chart |
| 6 | Opposing personality axes & trait-aligned stress | **`v0.5c`** | `internal/systems/events`, `packs/modern-2026/storylets.yaml` | Trait conflict/affinity stress tests + 100y soak |
| 7 | Structured education, per-country stochastic school attendance & child education odds | **`v0.6a`** | `internal/systems/education`, `internal/sim/commands_education.go`, `packs/modern-2026/geography.yaml` | Country enrollment, exam & admission odds parity tests + Scenario 6 update |
| 8 | Multi-rung career ladders with data-tuned promotion/raise chances & Scientist path | **`v0.6b`** | `packs/modern-2026/careers.yaml`, `internal/systems/career`, `internal/sim/commands_modern.go` | Ladder promotion/demotion/raise tests + `make balance` ceiling audit |
| 9 | Distinct Career, University, Business & Life Opportunity pools + Likely/Stretch/Dream campaigns | **`v0.6c`** | `internal/systems/opportunities`, `internal/sim/commands_modern.go` | Pool diversity & pacing tests + playthrough telemetry |
| 10 | Universal stochasticity ("almost everything has a chance") | **`v0.6`–`v0.7`** | `internal/statsdb/odds.go`, all `Plan/Execute` handlers | `Plan.Odds` transparency audit + zero-exploit clamp tests |
| 11 | Reason-gated relocation & visa system (work, study, marriage, investor, citizenship, asylum) | **`v0.7a`** | `internal/systems/migration`, `internal/sim/commands_modern.go` | Eligibility rejection & visa approval odds tests |
| 12 | Relationship-gated stochastic marriage (trust threshold + proposal acceptance chance) | **`v0.7b`** | `internal/systems/social`, `internal/sim/commands_social.go` | Low-trust rejection & odds breakdown tests |
| 13 | Health events: illnesses, injuries, chronic conditions & relaxation/wellness actions | **`v0.7c`** | `internal/systems/health`, `packs/modern-2026/storylets.yaml` | WHO morbidity incidence test + treatment/relaxation recovery curves |
| 14 | Global macro shocks, inflation COLA / real-wage erosion, financial crises, trade wars & housing cycles | **`v0.8a`** | `internal/systems/{macro,policy,markets,career}`, `internal/sim/queries.go` | Contagion/energy-shock/COLA conservation & 100y soak tests |
| 15 | Criminal paths & expanded Justice/Jail system (offenses, arrest, prison events, record) | **`v0.8b`** | `internal/systems/legal`, `internal/systems/crime`, `internal/sim/commands_crime.go` | Crime risk/sentencing/record-bar tests + 100y soak |
| 16 | Geo-calibrated natural disasters (earthquakes, tsunamis, floods) & regional social events (child labor, strikes) | **`v0.8c`** | `internal/systems/hazards`, `packs/modern-2026/{geography,storylets}.yaml` | Hazard-zone weighting test + regional social event trigger tests |

---

## 3. Detailed Milestone Specifications

### `v0.4` — Clarity, Craft & Empirical Open-Data Calibration
- **`v0.4a` Cause of Death & Mortality Clarity**:
  - Add `DeathCauseKey string` and `DeathCauseDetail string` to `PersonComponent` (`internal/domain/modern/components.go`).
  - Attribute concrete causes in `household.System` (and future `health`/`hazards` systems): `natural_old_age`, `chronic_burnout`, `health_failure` (extended in `v0.7`/`v0.8` with `cardiovascular`, `acute_illness`, `accident`, `earthquake`, `tsunami`).
  - Surface localized Cause of Death prominently in `LifeStory` chronicle, `QueryLifeSummary`, `RenderEndScreen`, and Markdown `LifeReview`.
- **`v0.4b` Visual Guidelines & Optional Nerd Font Icon Mode**:
  - Codify layout, typography, frame, color-token, and icon rules in [`docs/design/VISUAL_GUIDELINES.md`](../design/VISUAL_GUIDELINES.md).
  - Add `--nerd-fonts` CLI flag (`cmd/worldline`) and live in-game icon mode toggle (`Unicode` default, `Nerd Fonts` opt-in, `ASCII` fallback), respecting 2-cell Nerd Font trailing space invariant and `ansi.StringWidth` cell-width accuracy.
- **`v0.4c` Empirical Open-Data Calibration**:
  - Extend `tools/ingest` with offline parsers for verified open datasets documented in [`docs/engineering/DATA_SOURCES.md`](../engineering/DATA_SOURCES.md):
    - **Wages & Raises**: ILOSTAT (`COND` / `SDG_0851` ISCO-08 wages, CC BY 4.0) + BLS OEWS (U.S. Public Domain) + Eurostat SES -> recalibrate `packs/modern-2026/careers.yaml` wage bands, ladder ceilings, and age/tenure raise decay (front-loaded early career `+5–8%/yr`, tapering to `+1–3%/yr` near ceiling).
    - **Education Speeds & Talent Dispersion**: UNESCO UIS API (CC BY 4.0) + OECD PISA score dispersion (`mean=500, SD=100` mapped onto latent cognitive distributions) -> calibrate schooling velocity, tertiary completion rates, and birth attribute standard deviations.
    - **Health, Disasters & Social Baselines**: WHO GHO OData API (CC BY 4.0), USGS Earthquake / NOAA Tsunami (Public Domain), UNODC Justice Statistics, ILO Child Labour (CC BY 4.0) -> store country/city hazard and demographic parameters in `worlddata.sqlite`.

### `v0.5` — Hidden RPG Core Stats, Birth Speeds, Soft Caps & Personality
Full specification in [`V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md`](./V04_CHARACTER_GENETICS_EDUCATION_EVENTS_PLAN.md) (Sections 1 & 2):
- **5 Hidden Birth-Seeded RPG Attributes (`1–20`, mean `10`, SD `3`, birth clamp `[3, 18]`, congenital range `[1, 20]`)**:
  - `INT` (Intellect): Education & research soft cap + learning rate.
  - `PHY` (Physique): Athletic/fitness soft cap + health wear resilience + sports track eligibility.
  - `CHA` (Charisma): Reputation & social bond soft cap + interview/marriage/negotiation odds.
  - `WIL` (Willpower): Personal `BandwidthCap` (`85–115`) + stress gain/recovery speed.
  - `LCK` (Fortune): `LuckBias` (`[-0.12, +0.12]`) + windfall vs setback storylet weight ratio.
- **Per-Character Soft-Cap Diminishing Returns**:
  - `SoftCap_edu = clamp(30 + 3.2 * INT, 35, 94)` (e.g., `INT=5 -> 46`, `INT=10 -> 62`, `INT=16 -> 81`).
  - For `S > SoftCap`, positive stat gains scale by `GainMult = max(0.08, 1 / (1 + ((S - SoftCap) / 10)^1.6))`: `50%` speed at `+10` over cap, `25%` at `+20`, `15%` at `+30`, `8%` floor at `+45+`.
  - **Over-Cap Decision Friction**: Attempting roles, degrees, or breakthroughs above your soft cap adds `+1–2m` Decision Queue preparation time, `+3–6` extra Stress, and a `-0.005 * (Req - SoftCap)` odds penalty (clamped `-0.18`).
- **Visibility**: Hidden in Normal mode (inferred via childhood discovery events & `"Progress slowing"` inspect hints); fully exposed & editable in Sandbox mode and `tools/balance`.
- **Congenital Archetypes & Inheritance**: `Sports Talent`, `Charming`, `Prodigy`, `Quick`, `Robust`, `Calm`, `Lucky` vs `Frail`, `Lame`, `Slow Learner`, `Socially Awkward`, `High-Strung`, `Unlucky`, with mean-reverting parental inheritance (`0.75 * avg(parents) + 0.25 * 10 + Normal(0, 2.2)`).

### `v0.6` — Structured Education, Career Ladders & Categorized Opportunities
- **Structured Education, Per-Country School Attendance & Child Schooling Odds**:
  - **Non-Guaranteed School Enrollment**: Attending Primary (`Age 6`) and Secondary (`Age 12`) school is probabilistic per country using UNESCO UIS net enrollment baselines (e.g., ~99% DEU/JPN/USA/SGP, ~92% TUR, ~65–72% NGA), shifted by household wealth decile (`wealthy` `+18%`, `working_class` `0%`, `struggling` `-15%`) and regional child-labor pressure — with night-school, community-grant, and adult catch-up options so non-enrolled youth are never soft-locked.
  - Secondary focus (`STEM`, `Economics`, `Humanities`, `Trades`, `Athletics`), stochastic graduation exams, Vocational/BS/MBA/PhD admissions & merit/athletic scholarships.
  - **Child Education Outcomes**: Parents choose funding/tutoring/public vs private school; child enrollment, academic progression, and university admission run genuine stochastic rolls weighted by child's hidden `INT`, family support, and regional school access.
- **Multi-Rung Career Ladders**:
  - Replace flat roles with 5-rung ladders per sector (`Entry -> Junior -> Mid -> Senior -> Lead/VP/Executive`) plus the **Scientist Track** (`Research Assistant -> Postdoc -> Principal Investigator -> Lab Director`), each rung defining empirical `wage_mult` range, soft-cap requirement, promotion chance (weighted by performance, tenure, `CHA`/`INT`, firm health, `LuckBias`), and layoff/restructuring hazard.
- **Categorized Opportunity Pools & Narrative Campaigns**:
  - Separate generators with independent pacing budgets: **Career** (headhunters, internal promotions, fellowships), **University** (scholarships, exchange programs, lab seats), **Business** (co-founder pitches, distressed buyouts, franchises), and **Life/Migration** (expat postings, cultural grants, community leadership).
  - Job Hunt & New Venture campaigns present **Likely / Stretch / Dream** options tailored to personality traits and hidden talents.

### `v0.7` — Reason-Gated Relocation, Stochastic Relationships & Health Arcs
- **Visa & Relocation Eligibility (`internal/systems/migration`)**:
  - Cross-border `CmdRelocate` requires at least one verified legal pathway:
    1. **Citizenship / Free-Movement Bloc** (e.g., domestic city or EU/Schengen intra-bloc — automatic, no visa roll).
    2. **Work Sponsorship** (accepted job offer in target country with sponsorship odds).
    3. **Student Visa** (active admission to target-country university).
    4. **Family / Marriage Visa** (married to citizen/resident of target country).
    5. **Investor / Golden Visa** (liquid capital or property threshold in target country).
    6. **Humanitarian / Asylum** (triggered by war, acute political instability, or severe natural disaster in home country).
  - Visa applications queue in Decision Queue (`2–4 months`) with transparent approval odds (`statsdb.ComputeOdds`) penalized by criminal records or bilateral tension.
- **Relationship-Gated Stochastic Marriage (`internal/systems/social`)**:
  - Remove automatic stranger-spawning marriage. Requires an existing living adult contact with `Trust >= 65` (and courtship/dating stage).
  - Proposal runs through `statsdb.ComputeOdds` (Trust, `CHA`, shared city, trait compatibility, financial stability, `LuckBias`, clamped `[0.15, 0.92]`); rejection causes temporary trust/stress hit rather than hard lock.
- **Health, Illness, Injury & Relaxation (`internal/systems/health`)**:
  - WHO GHO-calibrated monthly incidence of acute illnesses (flu, pneumonia, infectious disease by regional sanitation/income), chronic conditions (hypertension, burnout-induced cardiovascular risk), and accidents/injuries (can induce temporary disability or permanent `Lame` condition).
  - Active **Relaxation & Wellness** decisions (`Take Vacation`, `Join Sports Club`, `Therapy / Counseling`, `Preventive Health Screening`, `Medical Leave`) providing structured stress relief, illness risk reduction, and recovery speed boosts.

### `v0.8` — Global Macro Shocks, Criminal Paths/Jail & Nature/Regional Social Events
- **`v0.8a` Global Economic Cycles, Inflation Realism & Cross-Border Contagion (`internal/systems/{macro,policy,markets,career}`)**:
  - *(Builds directly on live `v0.1`–`v0.4` CPI compounding, inertial Taylor-rule central banks, PPP/UIP FX, atomic 1,000:1 redenomination, and sovereign bonds.)*
  - **Inflation & Real-Wage Mechanics**: Partial employer annual inflation COLA pass-through (`55%–80%` of annual CPI depending on firm health/sector), player `Negotiate COLA Raise` action, and real vs nominal purchasing-power readout in Budget & Portfolio views so players actively feel cash erosion and inflation hedges.
  - **Synchronized Global Macro Regimes & Shocks**:
    1. **Global Energy / Commodity Shocks**: Spikes oil/gas prices — energy exporters (`NGA`) experience export booms while net importers (`DEU`, `JPN`, `TUR`) absorb stagflation shocks.
    2. **Global Financial & Credit Crises**: Cross-border equity drawdown, widened bank lending spreads, tighter DTI/DSCR credit standards, and synchronized layoff waves across trade-linked countries.
    3. **Trade Wars, Dynamic Tariffs & Supply-Chain Disruptions**: Escalating bilateral tariffs and sanctions hitting corporate margins, consumer goods CPI, and export-heavy sectors.
    4. **Sovereign Debt Crises & Currency Runs**: Extreme instability/inflation triggers IMF austerity packages, sovereign bond haircut risk, rapid FX devaluation, and capital controls.
    5. **Real-Estate Boom/Bust & Rent Cycles**: Interest-rate sensitivity on `PropertyIndex` and `RentIndex` (housing crunches push urban rents above headline CPI; rate hikes cool property valuations and variable-rate refinancing).
    6. **Global Supply / Pandemic Shocks**: Integrates with `v0.7c` Health — sudden GDP contraction, remote-work expansion, temporary border/visa freezes, and post-stimulus inflation waves.
- **`v0.8b` Criminal Paths & Full Justice System (`internal/systems/crime` + `internal/systems/legal`)**:
  - Optional illicit paths across risk tiers: street/opportunistic crime (low capital, high arrest odds), organized smuggling/fencing, and white-collar fraud/insider trading/embezzlement (high payout, compliance audit + indictment risk).
  - Every illicit action displays transparent **Success Odds** and **Detection/Arrest Risk**. Arrest triggers booking -> bail/counsel -> plea bargain vs trial -> scaled sentence (`6 months` to `15 years`).
  - **Prison Gameplay Loop**: Incarcerated characters experience dedicated prison events (study/GED, workshop labor, yard conflict, health wear, parole hearings) and exit with a **Criminal Record** flag affecting visa eligibility and formal career background checks (expungeable after clean years or legal counsel).
- **`v0.8c` Geo-Calibrated Natural Disasters (`internal/systems/hazards`) & Regional Social Reality Events**:
  - City hazard profiles calibrated from USGS/NOAA/EM-DAT: seismic zones (`Tokyo`, `Istanbul`), coastal tsunami risk, river/monsoon floods, severe heatwaves/droughts.
  - Events affect property values, business uptime, infrastructure, personal injury/mortality odds, insurance payouts, and asylum/relocation triggers.
- **Regional Social Reality Events (`packs/modern-2026/storylets.yaml`)**:
  - Calibrated from ILO Child Labour & World Bank poverty indicators: distressed low-income households in high-informality regions face tough trade-offs (e.g., child work vs keeping youth in school with severe cash crunch), alongside general strikes, transit shutdowns, housing squeezes, and community mutual-aid events.
