# Birthseed Empirical Probability Calibration Audit (`v0.19.0–v2.2.0`)

- **Status:** `CALIBRATED & LOCKED` (`v2.2.0` Balance Checkpoint #7, verified via `make balance-strict` at `N = 10,000` across `15/15` empirical moments, 8 archetypes incl. `ArchOptimizerBot`, 7 macro-regions, `BaseFX > 10,000`, and 5 Autopilot presets with `0` conservation/NaN errors)
- **Original Audit Baseline:** `v0.6.0` codebase (`internal/statsdb`, `internal/domain/modern`, `internal/systems/*`, `internal/sim`, `internal/storage`, `packs/modern-2026`, `tools/ingest`)
- **Final Calibration Scope (`v0.8.0`–`v0.19.1`):** Higher-Ed & K–12 Schooling, Career EPL Layoffs & Promotion Decay, Startup BLS BED Survival, US Census HVS Vacancy, UN WPP 2024 Gompertz Mortality & Habits, Migration/Visas, IRS Tax Audits, Crime/Justice, Multi-Hazard ETL, and Closed-Loop `N = 10,000` CI Gate (`tools/balance -calibrate-ci`).
- **Objective:** Document the original `v0.6.0` audit baseline alongside the verified `v0.19.1` empirical implementation, exact measured `N = 10,000` population moments, and explicit gameplay-calibrated deviations.

---

## 1. Executive Summary & Resolution of `v0.6.0` Audit Findings (`v0.19.1`)

The initial `v0.6.0` sweep identified 9 critical calibration gaps across **37 stochastic mechanics**. All 9 gaps have been closed across `v0.8.0`–`v0.19.1` and locked via the deterministic `N = 10,000` Empirical Population-Moment CI Gate (`tools/balance/empirical_ci.go`):

1. **Baseline Involuntary Layoffs & `CareerDef.LayoffRisk` / `LayoffEPLMult`:** `modern.LayoffHazardWithRoleAndEPL` (`internal/domain/modern/education.go`) models BLS JOLTS healthy-firm US separations (`11.33%/yr` measured, target `[8%, 16%]`), scales inversely by OECD `CountryComponent.LayoffEPLMult` strictness (`DEU=3.63% < JPN=3.98% < GBR=7.17% < USA=12.19%`), weights by `CareerDef.LayoffRisk` (`career/system.go`), and respects 12m healthy-firm / 6m distressed new-hire grace periods.
2. **Promotion Pyramid & Monotonic Decay:** `modern.PromotionChanceForRung` (`career/job_search.go`) operates in `ComputeLogOddsProb` space with monotonic L1–L4 base decay (`L1=48.82% > L2=35.71% > L3=25.27% > L4=12.93%` measured across eligible perf `>= 72` / tenure `>= 24m` cohorts).
3. **University Academic Attrition (`AnnualDegreeDropoutHazard`):** `household/system.go` evaluates NCES/CGS-calibrated annual standing at `%12 == 0` checkpoints (`bachelors_4y_completion = 68.79%`, `phd_4y_completion = 63.73%`), activating deferred student loans cleanly on withdrawal.
4. **Gap-Scaled K–12 School Enrollment:** `PrimaryEnrollChance` and `SecondaryEnrollChance` (`internal/domain/modern/education.go`) scale non-enrollment gaps (`1 - (1 - p_country) * wMult`), keeping bottom-wealth OECD public primary at `98.62%` (`>= 95%`) while preserving `NGA` stratification (`27.49%` extreme poverty vs `91.40%` affluent).
5. **Startup & Firm Survival (`MonthlyBusinessFailureHazard`):** `internal/domain/modern/business_calibration.go` and `business/system.go` enforce BLS BED Weibull-declining hazard (`startup_survival_1y = 76.15%`, `startup_survival_5y = 47.37%`) with 3m launch grace, distress shocks for cushioned firms (`runway >= 3m`), and SFC-conserved insolvency sweeps.
6. **Tax Audit Rates & Civil vs Criminal Justice Split:** `packs/modern-2026/storylets.yaml` lowers `tax_audit_notice` weight `0.6 -> 0.005`, `household/tax_visibility.go` matches IRS TY2021 rates (`$1M=1.07%`, `$5M=4.03%`, `$10M=6.21%`), and `crime/system.go` enforces BJS felony conviction rates (`ComputeCriminalTrialOdds`) separately from civil wealth-tax defense contests (`legal.ComputeTrialAcquittalOdds`).
7. **Homicide vs Victimization & City-Level Multi-Hazard ETL (`v0.19.0`):** `worlddata.sqlite` Schema v3 separates `HomicideRatePer100K` from victimization and assigns city-level Haversine seismic, cyclone, flood, and heat Poisson probabilities (`SeismicAnnualProb`, `CycloneAnnualProb`, `FloodAnnualProb`, `DroughtHeatAnnualProb`).
8. **Zero-Drift Country Baselines & YAML `SectorDef.Volatility` (`v0.19.0`–`v0.19.1`):** `packs.CheckWithWorldData` enforces exact `geography.yaml` <-> `worlddata.sqlite` v3 sync; `bootstrap.go` & `simlod.go` honor `sectors.yaml` `Volatility` directly.
9. **Log-Odds Space & Annual-to-Tick Primitives:** `ComputeLogOdds`, `ComputeLogOddsProb`, and `AnnualToTickHazard` (`statsdb/probability.go` & `modern/probability.go`) are wired across all hazard rolls.

### Intentional Gameplay-Calibrated Deviations (`AGENTS.md` §5)
- **QBN Formative Montage & Storyteller Pacing (`storylets.yaml`, `events/system.go`):** Childhood/teenage 3-way beats (`one_shot: true` + `globalNarrativeCooldownKey`) use author-paced weights modulated by `StorytellerPreset` (and `weight * 0.12` on ambient beats) so players reliably encounter meaningful formative choices within compressed `0–17` childhood spans rather than raw low-frequency annual polls.
- **Civil Tax Enforcement Contest Odds (`legal/system.go:ComputeTrialAcquittalOddsWithRetainer`):** High-wealth civil compliance hearings keep `35%–90%` contest/settlement odds when funding top legal defense/retainers so late-game wealth management has strategic legal counterplay, distinct from actual criminal felony prosecution (`crime/system.go:ComputeCriminalTrialOdds`, calibrated to BJS federal/state conviction rates).

---

## 2. Master Calibration Inventory (37 Mechanics)

| # | Domain | Mechanism / Symbol | Cadence | Current Birthseed | Empirical Benchmark | Status |
| ---: | :--- | :--- | :--- | :--- | :--- | :---: |
| 1 | Labor | Job Application Hiring (`apply_job`) | 1m action | `ComputeInterviewOdds` (`Base 0.42`, piecewise BLS cyclical slope; exp `4%` = `44.02%` / rec `10.5%` = `21.00%`, unified Preview/Panel parity) | Monthly U->E `40%–45%` growth / `10%–25%` recession (BLS CPS/Shimer) | `CALIBRATED` |
| 2 | Labor | Annual Rung Promotion (`PromotionChanceForRung`) | Annual | `ComputeLogOddsProb` rung decay `L1 48.8% -> L4 12.9%` | Managerial promo `5.5%–7.3%/yr` (ADP); declines by rung (NLSY) | `CALIBRATED` |
| 3 | Labor | Monthly Layoff Hazard (`LayoffHazardWithRoleAndEPL`) | Monthly | `11.33%/yr` US healthy baseline (`epl=0.45`) | BLS JOLTS nonfarm layoffs `0.9%–1.2%/mo` (`~12%–14%/yr`) | `CALIBRATED` |
| 4 | Labor | Role Layoff Risk (`CareerDef.LayoffRisk`) | — | Wired into `career/system.go` + `LayoffEPLMult` | Sector-stratified JOLTS layoffs (`0.3%–2.5%/mo`) | `CALIBRATED` |
| 5 | Labor | AI Firm Bankruptcy Layoff | Monthly | Liquidation at `DistressStreak >= 6` | BLS BED establishment exit `~8%–10%/yr` | `CALIBRATED` |
| 6 | Labor | Career Opportunities | Quarterly | Pacing-tuned spawn & acceptance rolls | Gameplay pacing | `GAMEPLAY` |
| 7 | Education | Primary Enrollment (`PrimaryEnrollChance`) | Age 6 | Gap-scaled `1-(1-p)*wMult`; OECD `98.62%` | OECD / Eurostat / NCES; OECD bottom quintile `>97%` | `CALIBRATED` |
| 8 | Education | Secondary Enrollment (`SecondaryEnrollChance`) | Age 12 | Gap-scaled `1-(1-p)*wMult`; `!primary *0.62` | OECD / Eurostat / NCES; OECD compulsory `>97%` | `CALIBRATED` |
| 9 | Education | School Completion / Dropout | Age 12/18 | Youth truancy drag + night-school/exam gate | OECD EAG 2024: `12%` women / `15%` men lack upper-sec | `CALIBRATED` |
| 10 | Education | Degree Admission (`DegreeAdmissionOdds`) | Action | Voc `78%`, BS `62%`, MBA `52%`, PhD `44%` | NCES 4y US avg `73%` + supply scaling | `CALIBRATED` |
| 11 | Education | Degree Completion (`AnnualDegreeDropoutHazard`) | Annual | BS 4y `68.79%`, PhD 4y `63.73%` | OECD BS `70%` (`+3y`); NCES 6y `60%–64%`; CGS PhD `57%` | `CALIBRATED` |
| 12 | Business | Startup Launch Odds (`start_business`) | Launch | `25%–92%` one-time roll | BLS BED launch filter + ongoing survival below | `CALIBRATED` |
| 13 | Business | Ongoing Business Survival (`MonthlyBusinessFailureHazard`) | Monthly | BLS BED Weibull decay (`1y 76.15%`, `5y 47.37%`) | BLS BED 5y `50%–51%`; Eurostat 5y `45%–46%` | `CALIBRATED` |
| 14 | Business | Micro-Venture & Co-Founder (`opportunities/system.go`) | Action | Uses `InformalEmpRate` (`worlddata.sqlite` v3) | ILOSTAT informal employment share | `CALIBRATED` |
| 15 | Business | Rental Vacancy Shock (`ComputeLeaseTurnoverProb`) | Monthly | `6.59%` steady-state (`0.23` intercept) | US Census HVS `6.6%–7.6%` | `CALIBRATED` |
| 16 | Credit | Mortgage & Consumer Default (`housing/system.go`) | Monthly | Credit-score, debt-service & macro shock arrears/default | Fed RRE `1.1%–1.2%`, consumer `2.6%–2.8%`, cards `3.0%–3.2%` | `CALIBRATED` |
| 17 | Health | Age-Specific Mortality Curve (`SolveGompertzParams`) | Monthly | UN WPP Gompertz-Makeham (`max |diff| = 1.01y` Core-6) | UN WPP 2024 age-specific Gompertz-Makeham `q_x` | `CALIBRATED` |
| 18 | Health | Acute Illness, Injury & Chronic Disease (`health/system.go`) | Monthly | 3-channel CMNN/NCD/Injury consuming `IllnessRiskMult` | CDC flu `~8.8%/yr`, NHIS injury `12%–13%/yr`, AHA HTN `22%–75%` | `CALIBRATED` |
| 19 | Health | Burnout Prevalence & Triggers | Monthly | Escalating stress breaks (`55/78/95`) + overload curve | Gallup `29%` frequent burnout; Eurofound `28%` exhaustion | `CALIBRATED` |
| 20 | Health | Smoking, Alcohol & Relapse (`habits_v111.go`) | Monthly | OECD / CDC `TobaccoPrev`/`AUDPrev` + exponential quit decay | OECD / CDC / Eurostat tobacco `~20%`, AUD `~7%`; Month-1 quit relapse `75%–80%` | `CALIBRATED` |
| 21 | Demo/Rel | Marriage & Spontaneous Divorce (`romance.go`, `conflicts_v121.go`) | Action/Yr | Courtship log-odds + country-gated strain divorce hazard | OECD CMR `4.3` avg (`6.0` US, `4.0–4.5` DEU); CDR `1.6–2.7/1k` | `CALIBRATED` |
| 22 | Demo/Rel | Age-Specific Fertility (`reproduction_v132.go`) | Monthly | Age-calibrated `22% -> 1%` TTC curve + 9m gestation | UN WPP ASFR peaks `25–34` / `20–29`, near-zero `45–49` | `CALIBRATED` |
| 23 | Migration | International Visa Approval (`commands_migration.go`) | Action | 4-tier passport friction + `ComputeLogOdds` | Schengen `~85%` avg, US F-1 `60%–70%`, US H-1B `>85%` post-lottery | `CALIBRATED` |
| 24 | Compliance | High-Wealth Tax Audit (`tax_visibility.go`, `storylets.yaml`) | Annual/Mo | `$1M=1.07%`, `$5M=4.03%`, `$10M=6.21%`; storylet `0.005` | IRS TY2021: `0.9%` (`$1M–$5M`), `3.9%` (`$5M–$10M`), `6.6%` (`$10M+`) | `CALIBRATED` |
| 25 | Justice | Civil Tax Contest vs Criminal Trial (`legal`, `crime`) | Indictment | Criminal `ComputeCriminalTrialOdds`; civil retainer `35%–90%` | BJS federal `85%–90%` / state `66%–76%` (civil gameplay split) | `CALIBRATED` |
| 26 | Crime | Victimization & Clearance Risk (`crime/system.go`, `worlddata.sqlite`) | Monthly | `HomicideRatePer100K` & governance `EnforcementClearanceMult` | BJS NCVS & FBI clearance parity | `CALIBRATED` |
| 27 | Hazards | Multi-Hazard City Risk (`worlddata_v3`, `fullearth_v3.go`) | Monthly | City-level Haversine Poisson seismic/cyclone/flood/heat | USGS, NOAA IBTrACS, WRI Aqueduct Floods | `CALIBRATED` |
| 28 | Birth | Birth Location Weighting (`AliasTable`) | Launch | Exact `uint64` Vose Alias (`annual_births`) | World Bank / UN WPP birth shares | `CALIBRATED` |
| 29 | Birth | Starting Wage (`SampleStartingWage`) | Launch | Log-Normal Gini inversion | Exact theoretical Gini–Log-Normal relation | `CALIBRATED` |
| 30 | Birth | Starting Wealth Mixture | Launch | 3-part mixture + Pareto tail `alpha 1.35–2.20` | Tail plausible; Age-18 quantiles need SCF/HFCS validation | `PARTIAL` |
| 31 | Birth | Hidden RPG Attributes & Congenital | Birth | `N(10, 2.8)`, `h^2 = 0.75` inheritance | RPG design distribution (explicitly non-epidemiological) | `PARTIAL` |
| 32 | Macro | GDP / CPI / Unemp / FX Shocks | Monthly | Synchronized cyclical + fat-tailed crisis regimes (`v0.16.0`) | World Bank WDI / FRED / OECD SDMX empirical crisis tail calibration | `CALIBRATED` |
| 33 | Markets | Equity Return Noise & Sector Vol (`sectors.yaml`) | Monthly | Honors YAML `SectorDef.Volatility` & `MarketComponent.Volatility` | Developed equity vol `~14%–18%/yr` (`0.022–0.045/mo`) | `CALIBRATED` |
| 34 | Politics | Election Noise & Lobbying Odds | 48m/Act | Constitutional 5-track `ComputeCivicElectionOdds` & `ComputeLogOdds` | Wikidata Constitutional Open Data (CC0) / CIA Factbook (PD) / World Bank WGI (CC BY 4.0) regime abstraction | `CALIBRATED` |
| 35 | Tech | Tech Wave Maturity Jitter | Monthly | `0.0085 + U(0, 0.0035)` (~8–10y) | Gameplay pacing | `GAMEPLAY` |
| 36 | Events | QBN Storylet Pacing (`events/system.go`) | Monthly | `AnnualToTickHazard` on system hazards + `StorytellerPreset` wave pacing on montage beats | Gameplay pacing deviation (documented §1) | `GAMEPLAY` |
| 37 | Social | Peer Trait & City Bootstrap (`bootstrap.go`) | Launch | `AliasTable` & UN WPP / CIA Factbook weights | UN WPP / CIA World Factbook / census | `CALIBRATED` |

---

## 3. Core-6 Country Baseline Drift (`geography.yaml` vs `worlddata.sqlite` v2)

| Country | Primary (`yaml` / `db`) | Secondary (`yaml` / `db`) | Tertiary (`yaml` / `db`) | Child Labour (`yaml` / `db`) | Implied Low-Income Primary | Implied Low-Income Secondary |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| USA | `99.0%` / `98.5%` | `97.0%` / `95.0%` | `78.0%` / `85.0%` | `1.0%` / `0.5%` | `86.3%–86.7%` | `80.8%–82.7%` |
| DEU | `99.0%` / `99.2%` | `98.0%` / `97.0%` | `72.0%` / `74.0%` | `1.0%` / `0.4%` | `86.7%–87.1%` | `82.9%–83.7%` |
| JPN | `99.5%` / `99.5%` | `99.0%` / `98.5%` | `65.0%` / `65.0%` | `1.0%` / `0.3%` | `87.2%–87.4%` | `84.4%–84.7%` |
| SGP | `99.5%` / `99.5%` | `99.0%` / `99.0%` | `88.0%` / `90.0%` | `1.0%` / `0.2%` | `87.2%–87.4%` | `84.9%–84.7%` |
| TUR | `95.0%` / `95.5%` | `88.0%` / `86.0%` | `56.0%` / `78.0%` | `5.0%` / `4.5%` | `81.3%–81.9%` | `70.4%–72.3%` |
| NGA | `68.0%` / `68.0%` | `54.0%` / `46.0%` | `14.0%` / `12.0%` | `31.0%` / `31.0%` | `45.2%` | `21.2%–29.2%` |

---

## 4. `v0.19.0–v0.19.1` Empirical Calibration Architecture

1. **Mathematical Primitives (`internal/statsdb/`):**
   - `ComputeLogOdds`: `p = clamp(sigmoid(logit(p0) + sum(beta_i * x_i)), p_min, p_max)` with marginal factor breakdown for Action Preview.
   - `AnnualToTickHazard`: `p_tick = 1 - (1 - p_yr)^(1 / T_yr)` enforced across layoffs, business survival, illness, mortality, tax audits, divorce, storylets, and disasters.
   - Gap-scaled school enrollment (`p = 1 - (1 - p_country) * m_wealth`) preserving `>97%` OECD K–12 low-income access and realistic developing-country wealth spreads.
2. **`worlddata.sqlite` Schema v3 (`tools/ingest/`):**
   - Countries: add `informal_emp_rate`, `layoff_epl_mult`, `crude_marriage_rate`, `crude_divorce_rate`, `asfr_curve_json`, `tobacco_prev`, `aud_prev`, `violent_victimization_rate`, `property_victimization_rate`, `life_table_qx_json`; rename `crime_rate_per_100k` -> `homicide_rate_per_100k`.
   - Cities: add `seismic_annual_prob`, `tsunami_annual_prob`, `flood_annual_prob` (true annualized Poisson probabilities).
   - Sync guard in `packcheck` eliminating `geography.yaml` vs `worlddata.sqlite` drift.
3. **Closed-Loop `N = 10,000` Empirical CI Gate (`tools/balance -calibrate-ci -n 10000 -strict` / `make calibrate-ci`):**
   - `startup_survival_1y`: `76.15%` (target `[72.0%, 85.0%]`, BLS BED) — `PASS`
   - `startup_survival_5y`: `47.37%` (target `[42.0%, 56.0%]`, BLS BED) — `PASS`
   - `us_healthy_annual_layoffs`: `11.33%` (target `[8.0%, 16.0%]`, BLS JOLTS) — `PASS`
   - `oecd_epl_layoff_ordering`: `DEU=3.63% < JPN=3.98% < GBR=7.17% < USA=12.19%` (OECD EPL) — `PASS`
   - `bachelors_4y_completion`: `68.79%` (target `[58.0%, 75.0%]`, NCES/OECD) — `PASS`
   - `phd_4y_completion`: `63.73%` (target `[50.0%, 65.0%]`, CGS) — `PASS`
   - `promotion_monotonic_decay`: `L1=48.82% > L2=35.71% > L3=25.27% > L4=12.93%` (BLS/LinkedIn) — `PASS`
   - `oecd_low_wealth_primary`: `98.62%` (target `>= 95.0%`, OECD / Eurostat / NCES) — `PASS`
   - `nga_primary_wealth_gradient`: `NGA ext_pov=27.49% (<45%) vs affluent=91.40% (>85%)` (World Bank WDI / DHS) — `PASS`
   - `core6_wpp_lifespan`: max diff `1.01y` (`<= 2.0y` across `USA 78.1/79.1y`, `DEU 81.8/81.4y`, `JPN 84.1/84.8y`, `SGP 83.8/84.1y`, `TUR 77.4/78.2y`, `NGA 55.7/55.4y`, UN WPP 2024) — `PASS`
   - `us_rental_vacancy_rate`: `6.59%` (target `[5.5%, 8.5%]`, US Census HVS) — `PASS`
   - `irs_tiered_audit_rates`: `$1M=1.07%`, `$5M=4.03%`, `$10M=6.21%` (IRS TY2021) — `PASS`

---

## Sources

- U.S. Bureau of Labor Statistics (CPS, JOLTS, OEWS, BED): https://www.bls.gov | https://www.bls.gov/jlt | https://www.bls.gov/oes/ | https://www.bls.gov/bdm/bdmage.htm
- ILOSTAT: https://ilostat.ilo.org/data/bulk/
- OECD Education at a Glance & Family Database: https://www.oecd.org/education/education-at-a-glance/ | https://www.oecd.org/social/family/database.htm
- Eurostat Open Data (Education, Health, Crime): https://ec.europa.eu/eurostat
- U.S. National Center for Education Statistics (NCES): https://nces.ed.gov/
- Federal Reserve Economic Data (FRED): https://fred.stlouisfed.org/ | https://fred.stlouisfed.org/series/DRALACBN
- World Bank Open Data API v2: https://api.worldbank.org/v2/
- U.S. CDC / NCHS Health Statistics: https://www.cdc.gov/nchs/
- UN Population Division (WPP): https://population.un.org/dataportal
- BJS National Crime Victimization Survey (NCVS): https://bjs.ojp.gov/programs/ncvs
- USGS Earthquake Hazards Program: https://earthquake.usgs.gov/
- NOAA NCEI & IBTrACS Hazard Database: https://www.ngdc.noaa.gov/hazard/
- WRI Aqueduct & GDACS: https://www.wri.org/aqueduct | https://www.gdacs.org/
- Our World in Data: https://ourworldindata.org/

---

## 7. Global & Emerging-Market Calibration Addendum: Africa, Asia & Latin America

> **Historical Calibration Note (Updated through `v2.1.1`):** This §7 addendum records the pre-`v0.19.0` baseline audit of the earlier 180-country / 1,080-city table in the now-retired `internal/storage/fullearth.go` (migrated to `packs/modern-2026/world_earth.yaml` in `v1.7.0`). The §7.7 Schema v3 and regional-prior overhaul, expanded **186-country / 1,116-city** SimLOD matrix, informal-employment/account-ownership columns, and 4-channel city hazard rates shipped in **`v0.19.0`** (`worlddata.sqlite` Schema v3) and **`v0.19.1`**, with 525 synthetic city names replaced by authentic GeoNames hubs in **`v0.19.5`**. Full open-data GeoNames/WPP/OWID/WDI/IMF re-ingestion and wiring of remaining Schema v3 columns is scheduled for **`v2.2.0`** per [`V211_TO_V250_ROADMAP_ADR.md`](../design/V211_TO_V250_ROADMAP_ADR.md).

This addendum extends the `v0.16.0` Empirical Probability Calibration Audit beyond the `USA`/`DEU`/`JPN`/`SGP` high-income core to Worldline's earlier **180-country / 1,080-city SimLOD database** (`internal/storage/fullearth.go`), benchmarking 12 major economies across **Africa** (`NGA`, `KEN`, `ZAF`, `EGY`, `ETH`), **East, Southeast & South Asia** (`CHN`, `KOR`, `IND`, `IDN`, `VNM`), and **Latin America** (`BRA`, `MEX`).

---

### 7.1 Systemic Calibration Defects Discovered in `internal/storage/fullearth.go`

Inspection of `applyEmpiricalCountryBaselines` (`internal/storage/fullearth.go:356-404`) revealed **four structural defects** affecting all 174 non-anchored SimLOD countries:

1. **Broken `switch c.Region` String Matching on `SeismicHazard` (`fullearth.go:369-378`):**
   - `curatedAnchorCountries()` assigns region strings `"south_southeast_asia"` (`IND`, `IDN`, `VNM`, `THA`, `MYS`, `PHL`, `SGP`) and `"latin_america_oceania"` (`BRA`, `AUS`, `ARG`, `CHL`, `COL`, `PER`, `NZL`), while `applyEmpiricalCountryBaselines` switches on `"se_asia"`, `"south_asia"`, `"oceania"`, and `"latam"`.
   - Every country using `"south_southeast_asia"` or `"latin_america_oceania"` silently falls through to `default: c.SeismicHazard = 0.12` unless explicitly overridden at line 401 (`IDN`, `PHL`, `CHL`, `PER`, `NZL`, `MEX`, `NPL`). Consequently, **India** (Himalayan/Gujarat seismic belt) and **Colombia** (Andean subduction) receive `0.12`, whereas low-seismicity **South Korea** (`"east_asia"`) receives `0.45`.
2. **GDP-Only Crime Regression Overstates Asian Homicide by 10x–30x and Understates Africa/LatAm by 2x–3x (`fullearth.go:379`):**
   - `CrimeRatePer100K = clamp(16.0 - 5.5*(logGDP - 2.6) + IncomeGini*12.0, 0.4, 48.0)` ignores regional crime regimes entirely, producing `CHN = 12.2` (actual `~0.5`), `KOR = 9.0` (actual `0.6`), `IDN = 14.4` (actual `~0.4`), `VNM = 14.4` (actual `~1.5`), `IND = 15.6` (actual `2.8`), and `EGY = 14.6` (actual `1.3`), while understating `ZAF = 16.9` (actual `33–39`), `BRA = 14.4` (actual `19.3–20.1`), and `MEX = 12.7` (actual `24.9–25.9`).
3. **Log-GDP Education Regression Severely Understates Basic Schooling in Middle-Income Asia/MENA/LatAm & Overstates Tertiary in Sub-Saharan Africa (`fullearth.go:362-364`):**
   - Understates primary enrollment by `10–25 pp` in `IND` (`68.9%`), `EGY` (`71.1%`), `IDN` (`75.3%`), `VNM` (`74.5%`), `BRA` (`83.3%`), `CHN` (`85.7%`), and `MEX` (`86.3%`), where actual primary enrollment/completion is `95%–99%+`.
   - Overstates tertiary enrollment by ~2x in `ZAF` (`44.8%` vs actual `23.5%`) and `KEN` (`28.5%` vs actual `10%–15%`), while understating `KOR` (`71.8%` vs actual `95%–100%+`).
4. **Log-GDP Child Labour Regression Overstates Asia/Pacific by 5x–10x (`fullearth.go:365`):**
   - Predicts `IND = 22.3%`, `VNM = 18.7%`, `IDN = 18.2%`, `CHN = 11.6%`, `KOR = 4.7%`, whereas ILO/UNICEF 2024 Global Estimates report **3%** prevalence across all of Asia & the Pacific.

---

### 7.2 Domain 1: Labor Markets — Informality, Youth Unemployment & Layoff Rigidity

Worldline's current labor market (`career.System`, `commands_modern.go:apply_job`) models a single formal-sector wage channel driven by headline unemployment (`InitUnemployment`). Across Africa, South/Southeast Asia, and Latin America, **informal employment dominates** and headline unemployment diverges sharply from actual labor slack (e.g., Nigeria has ~5% headline unemployment solely because 92%–93% work informally, whereas South Africa combines unusually low informality with 33% total / 60% youth unemployment).

| Country | Region | Worldline `InitUnemp` (`fullearth.go`) | Empirical Total Unemp (ILO 2024) | Empirical Youth Unemp 15–24 (ILO 2024) | Informal Employment Share ([ILOSTAT](https://ilostat.ilo.org/data/bulk/)) | Formal Layoff / EPL Rigidity (OECD / ILO) |
| :--- | :--- | :---: | :---: | :---: | :---: | :--- |
| **Nigeria (`NGA`)** | Sub-Saharan Africa | `5.5%` *(yaml: `13.0%`)* | `4.3%–5.3%` *(NLFS)* | `5.09%` | **92%–93%** | Low de facto (vast informality); formal contract severance |
| **Kenya (`KEN`)** | Sub-Saharan Africa | `5.8%` | `5.5%–6.0%` | `15.5%` | **86%** | Low de facto (informal); statutory notice/severance in formal |
| **Ethiopia (`ETH`)** | Sub-Saharan Africa | `4.2%` | *Insufficient verified data* | *Insufficient verified data* | **~85%** | Low de facto (agrarian/informal dominance) |
| **South Africa (`ZAF`)** | Sub-Saharan Africa | `31.5%` | **~33%** | **60.25%** | **21%–35%** | High formal protection + severe structural youth exclusion |
| **Egypt (`EGY`)** | North Africa | `7.2%` | `7.0%–7.3%` | `18.29%` | **60%–74%** | Dual public/formal vs large informal private sector |
| **China (`CHN`)** | East Asia | `5.2%` | `~5.1%` | `15.04%` | **50%–55%** | **High** (Labor Contract Law: open-ended lock-in, $N$/$N+1$ severance) |
| **South Korea (`KOR`)** | East Asia | `2.9%` | `2.7%–3.0%` | `6.43%` | *Insufficient verified data* | **Moderately High** ("urgent managerial necessity" bar + dual temp market) |
| **India (`IND`)** | South Asia | `7.1%` | `4.5%–5.0%` | `16.03%` | **80%–85%** | **Historically Extreme / Reforming** (IDA 100–300 worker prior-approval -> Labour Codes) |
| **Indonesia (`IDN`)** | Southeast Asia | `4.8%` | *Insufficient verified data* | *Insufficient verified data* | **80%–84%** | **Moderately High** (historically extreme severance; eased via Omnibus Law) |
| **Vietnam (`VNM`)** | Southeast Asia | `2.3%` | *Insufficient verified data* | *Insufficient verified data* | **65%–68%** | Moderate formal protection alongside large informal base |
| **Brazil (`BRA`)** | Latin America | `7.4%` | `7.0%–8.0%` | `15.67%` | **35%–38%** | **Moderately High** (CLT FGTS termination penalty + high labor litigation) |
| **Mexico (`MEX`)** | Latin America | `3.1%` | `2.7%–2.9%` | `5.76%` | **50%–52%** | **Moderate** (LFT labor-court reform; 3m + 20d/yr statutory severance) |

*Note:* Standardized cross-country monthly involuntary layoff hazard rates and interview conversion matrices for non-OECD emerging economies: **Insufficient verified data available.**

**Calibration Directives (`v0.16.0`):**
- Reconcile `NGA` unemployment (`geography.yaml: 13.0%` vs `fullearth.go: 5.5%`) and introduce an explicit **`informal_emp_rate`** column in `worlddata.sqlite` v3 (replacing `ChildLabourRate` as a proxy in `opportunities/system.go:247`).
- Split labor market outcomes into **Formal Career Hiring** (gated by `1 - informal_emp_rate` supply tightness and youth unemployment penalty for ages `18–24`, especially acute in `ZAF`, `EGY`, `IND`, `CHN`, `BRA`) versus **Informal / Micro-Enterprise Work** (low barrier to entry, zero severance, higher earnings volatility).
- Apply a country-specific **Formal Layoff Rigidity Multiplier** to `LayoffHazard` (`USA 1.0x`, `CHN 0.45x`, `KOR 0.55x` regular / `1.4x` temp, `IND 0.50x` large formal / `1.5x` informal, `BRA 0.85x`, `MEX 0.80x`, `ZAF 0.65x` formal).

---

### 7.3 Domain 2: Education Attainment & Child Labour

| Country | Birthseed Primary / Sec / Tert (`fullearth.go`) | Empirical Education Profile (OECD EAG / Eurostat / NCES / World Bank) | Birthseed `ChildLabour` (`fullearth.go`) | Empirical Child Labour Regional/National Benchmark (ILO/UNICEF 2024) |
| :--- | :---: | :--- | :---: | :--- |
| **Nigeria (`NGA`)** | `68.0%` / `46.0%` / `12.0%` | Low primary/secondary retention; low tertiary | `31.0%` | **~30%+** (Sub-Saharan Africa avg **~22%**, `87M` children) |
| **Kenya (`KEN`)** | `66.3%` / `51.0%` / `28.5%` | High primary access; secondary drop-off; tertiary **10%–15%** | `24.0%` | Sub-Saharan Africa regional **~22%** *(exact country: Insufficient verified data)* |
| **Ethiopia (`ETH`)** | `60.3%` / `42.9%` / `19.9%` | Expanded primary access; weak rural completion; tertiary **8%–15%** | `27.8%` | Sub-Saharan Africa regional **~22%** *(exact country: Insufficient verified data)* |
| **South Africa (`ZAF`)** | `77.7%` / `66.4%` / `44.8%` | High primary; upper-sec dropout/repetition; tertiary GER **23.5%** (`SE.TER.ENRR`, 2023) | `16.7%` | Well below SSA average *(exact country: Insufficient verified data)* |
| **Egypt (`EGY`)** | `71.1%` / `57.5%` / `35.4%` | High primary access; dual academic/vocational sec; tertiary **35%–40%** | `20.9%` | North Africa & Western Asia regional **~8%** |
| **China (`CHN`)** | `85.7%` / `77.3%` / `56.4%` | Primary completion **95%–99%+**; rapid upper-sec; tertiary GER **>60%** | `11.6%` | Asia & Pacific regional **3%** (`28M`, halved from 6%) |
| **South Korea (`KOR`)** | `96.4%` / `91.9%` / `71.8%` | Primary/sec NER **98%–100%**; tertiary GER **95%–100%+** | `4.7%` | High-income minimal (`<1%`) |
| **India (`IND`)** | `68.9%` / `54.5%` / `32.2%` | Universalized elementary access; upper-sec retention gap; tertiary GER **~30%** | `22.3%` | Central & Southern Asia `~17M` total; Asia-Pacific **3%** |
| **Indonesia (`IDN`)** | `75.3%` / `63.2%` / `41.4%` | Near-universal primary; growing secondary; tertiary GER **35%–40%** | `18.2%` | Asia & Pacific regional **3%** |
| **Vietnam (`VNM`)** | `74.5%` / `62.2%` / `40.3%` | High primary & secondary completion outperforming GDP peers | `18.7%` | Asia & Pacific regional **3%** |
| **Brazil (`BRA`)** | `83.3%` / `74.1%` / `53.0%` | Primary **>95%**; upper-sec socioeconomic dropout; tertiary GER **50%–65%** | `13.1%` | Latin America & Caribbean `7.0M–7.6M` children |
| **Mexico (`MEX`)** | `86.3%` / `78.2%` / `57.3%` | Primary **>95%**; upper-sec dropout gap; tertiary GER **50%–65%** | `11.2%` | Latin America & Caribbean `7.0M–7.6M` children |

*Note:* Exact 2024–2025 country-by-country primary/secondary net enrollment (`SE.PRM.NENR`, `SE.SEC.NENR`) and primary/secondary completion tables across all 12 nations are anchored to World Bank WDI / OECD EAG / Eurostat / U.S. NCES open series.

**Calibration Directives (`v0.16.0`):**
- Replace the flat log-GDP regression in `fullearth.go:362-365` with **ingested OECD / Eurostat / NCES / World Bank WDI / ILOSTAT values** (and regional intercepts for fallback: e.g., Asia-Pacific child labour floor `~3%`, North Africa `~8%`, SSA `~22%`, never deriving East/Southeast Asian child labour linearly from GDP).
- Separate **Primary/Secondary Enrollment** from **Upper-Secondary Completion** so `ZAF`, `BRA`, `MEX`, `IND`, and `KEN` reflect high Grade-1 access paired with realistic adolescent dropout risk rather than artificially low Age-6 primary entry.

---

### 7.4 Domain 3: Health, Mortality Regimes & Habit Prevalence

Worldline currently represents national health risk via a single unused linear multiplier (`IllnessRiskMult = 1.0 + (76.0 - LE)*0.045`) and lacks any epidemiological distinction between **Communicable/Maternal/Neonatal/Nutritional (CMNN)** versus **Non-Communicable Disease (NCD)** morbidity, or country-level cultural gradients in smoking and alcohol.

| Country | Birthseed `LE` / `IllnessMult` (`fullearth.go`) | Regional Epidemiological Regime (UN WPP / OECD / CDC) | Tobacco Prevalence (Adults 15+, OECD / CDC / WDI) | Alcohol Per Capita (Litres pure alcohol, 15+, OECD / Eurostat) |
| :--- | :---: | :--- | :---: | :---: |
| **Nigeria (`NGA`)** | `55.4` / `1.85x` | **CMNN-Heavy Dual Burden** (SSA: ~70% of global maternal deaths; malaria/HIV/TB/LRI) | **~3.1%** | **~3.8 L** |
| **Kenya (`KEN`)** | `63.5` / `1.56x` | **CMNN-Heavy Dual Burden** (SSA avg LE 60–65y; high infectious/maternal + rising NCD) | **~9.6%** | **2.5–3.4 L** |
| **Ethiopia (`ETH`)** | `66.2` / `1.44x` | **CMNN-Heavy Dual Burden** | **~5.2%** | **~3.1 L** |
| **South Africa (`ZAF`)** | `65.8` / `1.46x` | **Dual Burden** (HIV/TB + elevated trauma/injury + NCDs) | **20.3%–25.8%** | **7.1–8.6 L** |
| **Egypt (`EGY`)** | `71.8` / `1.19x` | **NCD-Transitioning** (CVD/diabetes dominant) | **22%–24%** | **<0.5 L** *(~0.1 L)* |
| **China (`CHN`)** | `78.8` / `0.87x` | **NCD-Dominated** (East Asia: >75%–80% DALYs/deaths from stroke, IHD, COPD, cancer) | **~22.8%** | **4.6–5.5 L** |
| **South Korea (`KOR`)** | `83.8` / `0.65x` | **NCD-Dominated** (low infectious/maternal; aging longevity profile) | **~15.6%** | **~7.8 L** |
| **India (`IND`)** | `71.8` / `1.19x` | **Transition Zone** (South Asia: NCD majority + ~17% global maternal deaths + LRI/neonatal) | **~9.2%** *(smoking; total incl. smokeless higher)* | **~4.1 L** |
| **Indonesia (`IDN`)** | `71.5` / `1.20x` | **Transitioning toward NCD** (very high male smoking burden) | **~31.0%** | **~0.1 L** |
| **Vietnam (`VNM`)** | `74.8` / `1.05x` | **NCD-Dominated** (high alcohol & male tobacco risk) | **~21.1%** | **8.0–10.7 L** |
| **Brazil (`BRA`)** | `76.2` / `0.99x` | **NCD-Dominated + Trauma** | **11.5%–13.5%** | **7.7–10.4 L** |
| **Mexico (`MEX`)** | `75.6` / `1.02x` | **NCD-Dominated** (diabetes/CVD + trauma) | **13%–15%** | **4.8–5.2 L** |

*Note:* Exact country-level age-stratified annual morbidity incidence rates (malaria, dengue, TB, maternal complications, ischemic heart disease, diabetes) and per-country smoking/alcohol cessation relapse rates use UN DESA WPP 2024, OECD Health, Eurostat, and U.S. CDC/NHIS baselines.

**Calibration Directives (`v0.7c` / `v0.16.0`):**
- Replace scalar `IllnessRiskMult` with a **2-channel morbidity vector** (`cmnn_hazard_mult` vs `ncd_hazard_mult`) so young characters in Sub-Saharan Africa face elevated acute infectious and maternal childbirth risk (`~70%` of global maternal deaths occur in SSA, lifetime risk up to `1 in 40` in high-burden pockets), while characters in East Asia (`CHN`, `KOR`, `JPN`) face very low infectious/maternal risk and aging-driven NCD/stroke/COPD risk.
- Seed regional smoking and alcohol initiation weights from **OECD / Eurostat / U.S. CDC / World Bank WDI baselines** rather than a single global average (`20%` smoking / `7%` AUD): a uniform global baseline would produce ~7x too many smokers in Nigeria (`3.1%`) and ~50x too much alcohol use disorder in Indonesia (`0.1 L`) and Egypt (`<0.5 L`), while understating smoking in Indonesia (`31.0%`) and alcohol risk in Vietnam (`8–10.7 L`) and South Africa (`7.1–8.6 L`).

---

### 7.5 Domain 4: Demographics, Fertility & Bilateral Visa Disparity

Global migration and family dynamics exhibit extreme asymmetry across passport tiers and demographic stages that Worldline's current deterministic `relocate`, `marry`, and `have_child` commands omit completely.

| Country | UN WPP 2024 TFR (Births/Woman) | Marriage / Divorce Norms (per 1,000 pop/yr) | Schengen Visa Refusal Rate (2024, EC) | U.S. B1/B2 Refusal Rate (FY2024, State Dept) | U.S. F-1 Student Visa Refusal Context (FY2024) |
| :--- | :---: | :--- | :---: | :---: | :--- |
| **Nigeria (`NGA`)** | **~4.4** | High marriage; informal/customary prevalence *(exact CMR/CDR: Insufficient verified data)* | **45.9%** | **46.51%** | High (**>50%–60%** at West/East Africa posts) |
| **Ethiopia (`ETH`)** | **~3.9** | *Insufficient verified data* | *Insufficient verified data* | **51.17%** | High (African 214(b) scrutiny) |
| **Kenya (`KEN`)** | **~3.2** | *Insufficient verified data* | **~30%–40%** | **~65%–68%** | High (East Africa 214(b) scrutiny) |
| **Egypt (`EGY`)** | **2.7–2.8** | *Insufficient verified data* | **~25%–30%** | **39.77%** | Elevated (MENA/Africa scrutiny) |
| **South Africa (`ZAF`)** | **~2.3** | *Insufficient verified data* | **~5.7%** | **11.70%** | Moderate (lower than SSA average) |
| **Indonesia (`IDN`)** | **~2.1** | *Insufficient verified data* | **~4.3%** | **20.09%** | Moderate |
| **India (`IND`)** | **~2.0** | Near-universal marriage; formal crude rates unrecorded nationally; very low legal divorce | **~13%–15%** | **16.32%** | High volume; elevated funding/intent scrutiny |
| **Vietnam (`VNM`)** | **1.9–1.93** | *Insufficient verified data* | **~9.4%** | **22.10%** | Moderate |
| **Mexico (`MEX`)** | **~1.9** | *Insufficient verified data* | Visa-exempt (short-stay) | **13.87%** *(FY25: `21.36%`)* | Moderate |
| **Brazil (`BRA`)** | **~1.7** | *Insufficient verified data* | Visa-exempt (short-stay) | **15.48%** | Moderate (tracks near B-visa baseline) |
| **China (`CHN`)** | **~1.01** | CMR `~6.0–7.0` (declining); CDR `~2.0–2.3` | **4.6%** | **25.37%** | Moderate overall; elevated STEM security checks |
| **South Korea (`KOR`)** | **0.72–0.75** | CMR **3.8–4.0**; CDR **~1.8** | Visa-exempt (short-stay) | **14.97%** *(VWP/ESTA-ineligible selection pool)* | Low-to-moderate |

*Methodological Caveats:*
- **Passport Selection Bias on U.S. B-Visas:** Citizens of U.S. Visa Waiver Program countries (`KOR`, `JPN`, `DEU`, `SGP`) travel on ESTA without applying for B1/B2 visas; consequently, South Korea's `14.97%` B-visa refusal rate reflects a negatively selected residual pool, not typical Korean travel friction. Similarly, `BRA` and `MEX` are Schengen short-stay visa-exempt.
- **Bilateral Long-Term Work & Student Visa Matrices:** Exact destination × origin long-term work/student permit approval tables (e.g., German Blue Card, Japanese Engineer/Humanities visa, Singapore Employment Pass by nationality) require agency-level offline ingestion (**Insufficient verified data available**).

**Calibration Directives (`v0.7a–b` / `v0.16.0`):**
- Calibrate `v0.7b` Birth Family Tree sibling counts and NPC fertility directly to **UN WPP 2024 TFR tiers** (`KOR 0.75` and `CHN 1.01` -> predominantly 0–1 siblings; `IND/IDN/VNM/MEX/BRA 1.7–2.1` -> 1–2 siblings; `KEN/ETH/NGA 3.2–4.4` -> 2–5 siblings).
- Calibrate `v0.7a` Visa Approval Log-Odds using a **4-tier Origin Passport Friction Score** anchored to EC Schengen and U.S. State Department refusal gradients:
  - *Tier 1 (High-Mobility / VWP / Reciprocal):* `USA`, `DEU`, `JPN`, `SGP`, `KOR` (base refusal `<5%–10%` on valid sponsorship/admission).
  - *Tier 2 (Upper-Middle / Low-to-Moderate Friction):* `BRA`, `MEX`, `ZAF`, `IDN`, `CHN` (Schengen `4%–6%`, U.S. `12%–25%`; STEM/security friction where bilateral tension exists).
  - *Tier 3 (High-Volume Scrutinized):* `IND`, `VNM`, `TUR` (Schengen `9%–15%`, U.S. `16%–22%`; quota bottlenecks on H-1B/sponsored work).
  - *Tier 4 (High-Friction Origin):* `EGY`, `KEN`, `NGA`, `ETH` (Schengen `25%–46%`, U.S. B/F-1 `40%–68%` refusal unless offset by strong financial solvency, top-tier job sponsorship, or family/asylum pathway).

---

### 7.6 Domain 5: Financial Inclusion, Crime Regimes & Multi-Hazard Exposure

| Country | Financial Account Ownership (Global Findex, 15+) | Birthseed `CrimeRatePer100K` (`fullearth.go`) | Empirical Homicide Rate (per 100k, Eurostat / BJS / OECD) | Birthseed `SeismicHazard` (`fullearth.go`) | Dominant Regional Natural Hazard Profile ([USGS](https://earthquake.usgs.gov/) / [NOAA IBTrACS](https://www.ncei.noaa.gov/products/international-best-track-archive) / [GDACS](https://www.gdacs.org/)) |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Nigeria (`NGA`)** | `~63.3%` | `19.5` | Official police undercounts vs survey/regional priors | `0.05` | **Riverine & flash monsoon floods** (very high frequency); low seismic |
| **Kenya (`KEN`)** | `~90.1%` *(mobile money)* | `16.8` | **3.6–4.9** (2022) | `0.12` | **Cyclical severe drought** + seasonal flash floods; East African Rift moderate seismic |
| **Ethiopia (`ETH`)** | `~48.8%` | `17.4` | **8.5** *(2012; data gap)* | `0.12` | **Severe recurring drought** + flash floods; Rift Valley moderate seismic |
| **South Africa (`ZAF`)** | `~81.1%` | **`16.9`** *(2x too low)* | **33.0–39.0** (2022–2023+) | `0.12` | Regional floods/droughts (Cape/KZN); low seismic |
| **Egypt (`EGY`)** | `~43.1%` | **`14.6`** *(11x too high)* | **1.3** *(2017; data gap)* | `0.35` | Heatwaves / Nile water stress; moderate Red Sea/Mediterranean seismic |
| **China (`CHN`)** | `~89.4%` | **`12.2`** *(24x too high)* | **~0.5** | `0.45` | **Catastrophic riverine/monsoon floods** (Yangtze) + coastal **typhoons** + SW **high seismic** (Sichuan/Yunnan) |
| **South Korea (`KOR`)** | `~96.9%` | **`9.0`** *(15x too high)* | **0.6** (2023) | **`0.45`** *(too high)* | Seasonal **typhoons** & urban monsoon floods; low-to-moderate seismic |
| **India (`IND`)** | `~77.5%` | **`15.6`** *(5.5x too high)* | **2.8** (2022) | **`0.12`** *(region bug)* | **Monsoon floods** (Ganges-Brahmaputra), cyclones, heatwaves/droughts + **high Himalayan/Gujarat seismic** |
| **Indonesia (`IDN`)** | `~51.8%` | **`14.4`** *(36x too high)* | **~0.4** (2022) | `0.80` | **Extreme Ring-of-Fire seismic/tsunami/volcanic** + tropical floods & landslides |
| **Vietnam (`VNM`)** | `~70.6%` | **`14.4`** *(10x too high)* | **~1.5** *(modeled; data gap)* | `0.12` | **High-frequency NW Pacific typhoons** + Mekong/Red River delta floods; low seismic |
| **Brazil (`BRA`)** | `~86.4%` | **`14.4`** *(understated)* | **19.3–20.1** (2023) | `0.12` | Extreme riverine/urban floods & droughts; intraplate very low seismic |
| **Mexico (`MEX`)** | `~53.0%` | **`12.7`** *(2x too low)* | **24.9–25.9** (2023) | `0.80` | **High Pacific subduction seismic** + dual-basin **hurricanes** (Pacific & Atlantic/Caribbean) |

*Data Gaps Flagged:*
- **Emerging-Market 1-Year / 5-Year Formal & Informal SME Survival Rates (Africa/Asia/LatAm):** **Insufficient verified data available.** Unlike BLS BED (U.S.) and Eurostat (`bd_size`), no harmonized open administrative registry reports standardized 1y/5y enterprise survival across Africa and developing Asia. World Bank Global Findex confirms that formal/mobile-money account ownership (`43%` Egypt / `49%` Ethiopia / `52%` Indonesia vs `89%` China / `90%` Kenya / `97%` Korea) strongly mediates liquidity shock survival and post-disaster business recovery.
- **Non-U.S. Violent & Property Crime Victimization Rates (Africa/Asia/LatAm):** **Insufficient verified data available** for a harmonized 12-country victimization survey panel; models use Eurostat (`crim_*`), U.S. BJS NCVS, OECD, and regional crime priors separately from homicide.
- **City-Level Annual Exceedance Probabilities for Typhoons, Monsoon Floods & Droughts:** Derived from NOAA IBTrACS, WRI Aqueduct, USGS, and GDACS (`tools/ingest/`).

---

### 7.7 Recommended SimLOD Schema & Regression Overhaul (`v0.16.0`, Shipped `v0.19.0`)

1. **Fix `fullearth.go:369-378` Immediately:** Match the actual region tokens (`"south_southeast_asia"`, `"latin_america_oceania"`, `"sub_saharan_africa"`, `"east_asia"`, `"europe"`, `"mena"`, `"north_america"`) and migrate hazard storage from country-level scalar `SeismicHazard` to a **4-channel city-level annualized hazard vector** (`seismic_annual_prob`, `cyclone_typhoon_annual_prob`, `flood_annual_prob`, `drought_heatwave_annual_prob`) so Tokyo, Manila, Ho Chi Minh City, Mumbai, Jakarta, Lagos, Nairobi, and Mexico City reflect their true dominant risk rather than forcing seismic events onto flood/typhoon hubs.
2. **Replace Single-Line Global Regressions With Regional Priors + Offline ETL:**
   - Replace `CrimeRatePer100K` GDP-Gini regression (`fullearth.go:379`) with Eurostat / U.S. BJS / OECD homicide calibration plus **region-specific fallback priors** (`east_asia: 0.6`, `se_asia: 1.5`, `south_asia: 3.0`, `mena: 1.8`, `europe: 1.0`, `sub_saharan_africa: 12.0`, `latin_america: 20.0`) before applying within-region inequality adjustments.
   - Replace `ChildLabourRate` GDP regression (`fullearth.go:365`) with direct ILOSTAT ingestion + **ILO 2024 regional priors** (`sub_saharan_africa: 0.22`, `mena: 0.08`, `latin_america: 0.05`, `south_southeast_asia: 0.03`, `east_asia: 0.01`, `europe/north_america: 0.005`).
3. **Model Dual Formal/Informal Credit & Financial Inclusion:**
   - Add `account_ownership_rate` (World Bank Global Findex) and `informal_emp_rate` (ILOSTAT) to `worlddata.sqlite` v3 to gate formal mortgage/business-credit access, digital G2P disaster relief speed, and informal micro-venture availability across all 186 nations.

---

### Addendum Sources:

- World Bank Global Findex Database: [https://www.worldbank.org/en/publication/globalfindex](https://www.worldbank.org/en/publication/globalfindex) | [https://databank.worldbank.org/source/global-findex-database](https://databank.worldbank.org/source/global-findex-database)
- U.S. Department of State Visa Statistics: [https://travel.state.gov/content/travel/en/legal/visa-law0/visa-statistics.html](https://travel.state.gov/content/travel/en/legal/visa-law0/visa-statistics.html)
- European Commission — Short-Stay Visas Issued by Schengen Countries: [https://home-affairs.ec.europa.eu/policies/schengen-borders-and-visa/visa-policy/short-stay-visas-issued-schengen-countries_en](https://home-affairs.ec.europa.eu/policies/schengen-borders-and-visa/visa-policy/short-stay-visas-issued-schengen-countries_en)
- International Labour Organization (ILOSTAT Bulk & Child Labour Estimates): [https://ilostat.ilo.org/data/bulk/](https://ilostat.ilo.org/data/bulk/)
- Eurostat / OECD Education & Health Open Data: [https://ec.europa.eu/eurostat](https://ec.europa.eu/eurostat) | [https://data-explorer.oecd.org/](https://data-explorer.oecd.org/)
- World Bank Open Data API v2 (WDI `SE.TER.ENRR`, modeled unemployment): [https://api.worldbank.org/v2/](https://api.worldbank.org/v2/)
- U.S. CDC / NCHS Health & Mortality Statistics: [https://www.cdc.gov/nchs/](https://www.cdc.gov/nchs/)
- UN Population Division Data Portal (World Population Prospects 2024): [https://population.un.org/dataportal](https://population.un.org/dataportal)
- U.S. Bureau of Justice Statistics & FBI UCR: [https://bjs.ojp.gov/](https://bjs.ojp.gov/)
- OECD Data Explorer & Family Database: [https://data-explorer.oecd.org/](https://data-explorer.oecd.org/) | [https://www.oecd.org/social/family/database.htm](https://www.oecd.org/social/family/database.htm)
- USGS Earthquake Hazards Program & NOAA IBTrACS / GDACS: [https://earthquake.usgs.gov/](https://earthquake.usgs.gov/) | [https://www.gdacs.org/](https://www.gdacs.org/)

---

## 8. `v0.20.4` Global Real Estate, Foreign Taxation & Commercial/Income Yield Calibration

Implemented in [`internal/domain/modern/housing_credit.go`](../../internal/domain/modern/housing_credit.go) and [`internal/systems/housing/system.go`](../../internal/systems/housing/system.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Foreign Buyer Stamp Duty (`SGP` vs FTA & Global)** | `SGP` non-FTA `60%` ABSD (`USA`/`CHE`/`NOR`/`ISL`/`LIE` FTA `0%`); `ARE` `4%`; `HKG`/`AUS`/`CAN`/`NZL`/`GBR` `12%–15%` | **IRAS ABSD (2023–2025)** `60%` residential rate for foreigners with FTA national exemptions; **Dubai DLD `4%`** transfer fee; OECD non-resident surcharges | Applied proportionally at closing via `LookupForeignRealEstatePolicy` and capitalized into CGT cost basis upon sale |
| **Non-Resident LTV Caps** | Domestic `80%–90%`; EU/EEA/FTA bloc `80%`; non-resident foreign `60%–70%` | **MAS Property Cooling / Bank of England / ECB** cross-border mortgage underwriting spreads (`+75 bps` non-resident spread, `30%–40%` equity down) | Enforced in `EstimatePropertyQuoteForCity` & `takeMortgageHandler` without altering domestic first-home 10%-down path |
| **Multifamily & Land Cap Rates** | `4-Plex` `6.4%`, `12-Unit` `5.9%`, `40-Unit` `5.4%`; `Cropland` `3.0%`, `Timberland` `2.2% + 20 bps/mo` bio growth | **CBRE U.S. Multifamily Cap Rate Survey** (`5.0%–6.5%` Class B/C spread) & **NCREIF Farmland/Timberland Index** (`~2%–3.5%` income return + biological stumpage accretion) | Models multi-unit vacancy smoothing (`OccupiedUnits`/`TotalUnits`) and unimproved-land biological appreciation vs illiquidity |
| **STR Seasonality & Regulation** | Winter `0.75x`, Shoulder `1.00x`, Peak summer `1.45x` (`ManagedByAgency: true` vacation homes) | **AirDNA Global STR RevPAN seasonality** & municipal STR cap/licensing enforcement (`re_vacation_str_regulation`) | Contrasts higher peak yield + municipal licensing friction against private retreat stress relief (`-2.0`/`-3.5` capped at `-5.0`) |
| **Distressed Fixers & Renovation Locks** | `-25%` acquisition discount, Condition `38%`, `3m` per level (`6m` `0->2`) | Observed distressed/foreclosure REO discount (`20%–30%`) and residential permitting/contractor cycle (`3–6m`) | Locks rental occupancy until construction finishes (`UseMode = "renovating"`), with permit-overrun storylets (`re_renovation_permit_overrun`) |

### `v0.20.4` Sources:
- Inland Revenue Authority of Singapore (IRAS) — Additional Buyer's Stamp Duty (ABSD) & FTA Remission: [https://www.iras.gov.sg/taxes/stamp-duty/for-property/buying-or-acquiring-property/additional-buyer's-stamp-duty-(absd)](https://www.iras.gov.sg/taxes/stamp-duty/for-property/buying-or-acquiring-property/additional-buyer's-stamp-duty-(absd))
- CBRE North America Cap Rate Survey: [https://www.cbre.com/insights/reports/us-cap-rate-survey](https://www.cbre.com/insights/reports/us-cap-rate-survey)
- NCREIF Farmland & Timberland Property Indices: [https://www.ncreif.org/](https://www.ncreif.org/)

---

## 9. `v0.20.5` Philanthropy, Trusts, Angel/VC LP & SBLOC Calibration

Implemented in [`internal/domain/modern/wealth_v0205.go`](../../internal/domain/modern/wealth_v0205.go), [`internal/domain/modern/estate_v133.go`](../../internal/domain/modern/estate_v133.go), [`internal/domain/modern/housing_credit.go`](../../internal/domain/modern/housing_credit.go), [`internal/systems/accounting/wealth_v0205.go`](../../internal/systems/accounting/wealth_v0205.go), and [`internal/sim/commands_wealth_v0205.go`](../../internal/sim/commands_wealth_v0205.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Charitable Tax Rebate Cap (`CmdDonateCharity`)** | `CharityMaxDeductibleIncomeBps = 5000` (`50%` annual taxable income cap); `$0` rebate on `$0` income or `0%` PIT countries (`ARE`, `SAU`, `QAT`, `BHR`) | **IRS Publication 526 / IRC §170** charitable deduction ceilings (`50%` historical public-charity AGI limit) & territorial/zero-PIT statutory codes | Prevents tax-arbitrage treasury creation by capping deductible amount at YTD annual income headroom × local effective tax rate |
| **Private Foundations (`CmdCreateFoundation`)** | Min corpus `$100,000` USD; `4.0%–5.5%` conservative yield; **`5.0%/yr`** annual thematic grant payout (`FoundationAnnualGrantBps = 500`) | **IRS IRC §4942** mandatory minimum `5%` annual qualifying distribution rule for non-operating private foundations | Creates an irrevocable `KindPool` philanthropy legacy that transfers continuously across `CmdPassToHeir` succession without inflating personal net worth |
| **Child Trusts & 36m Clawback (`CmdCreateChildTrust`)** | `>= 1x` scaled wage min, max `2`/child, `12m` cooldown, unlock `18/21/25`, Age-30 `50/50` forfeit failsafe, **`36m` deathbed lookback** (`ChildTrustClawbackTicks = 36`) | **IRS IRC §2035** 3-year deathbed gift/transfer lookback inclusion rule | Prevents zero-tax deathbed estate evasion right before death; trusts funded `>36m` pre-death remain outside taxable estate |
| **Angel Power-Law Exits & VC/PE LP Funds** | Angel gate `$250K+` (`55%` `0x` / `25%` `1x–2x` / `14%` `3x–5x` / `5%` `8x–15x` / `1%` `25x–50x`); LP gate `$1M+` (`25%` initial + `3` annual calls, `15%` shortfall dilution, `6y–8y` lockup) | **SEC Rule 501** Accredited Investor wealth/income gates, **PitchBook / Carta** angel failure dispersion (`~55%–60%` loss rate, `1%–2%` outlier tail) & institutional VC J-curve drawdowns | Integrates `TechWaves` sector booms and `RelInvestor` warm-network edge bonuses into private capital allocation |
| **SBLOC Margin Lending (`LoanKindSBLOC`)** | **`50%` max initial LTV** (`SBLOCMaxDrawLTV`), **`70%` maintenance margin call** (`SBLOCMarginCallLTV`) forcing partial liquidation back to `<= 50%` LTV, `policy_rate + 1.5% + macroCreditSpread`, founder IPO lockup exclusion | **Federal Reserve Reg T (`50%` initial)**, **FINRA Rule 4210** & institutional private-bank SBLOC haircuts (`50%–65%` initial release / `70%–75%` maintenance liquidation trigger) | Unlocks tax-efficient portfolio liquidity while penalizing over-concentration during equity bear markets |

### `v0.20.5` Sources:
- IRS Publication 526 — Charitable Contributions: [https://www.irs.gov/publications/p526](https://www.irs.gov/publications/p526)
- Internal Revenue Service (IRC §4942 Private Foundation Minimum Payout & IRC §2035): [https://www.irs.gov/](https://www.irs.gov/)
- U.S. Securities and Exchange Commission — Accredited Investor Definition (Rule 501) & Investor.gov: [https://www.sec.gov/](https://www.sec.gov/)
- FINRA Rule 4210 — Margin Requirements: [https://www.finra.org/rules-guidance/rulebooks/finra-rules/4210](https://www.finra.org/rules-guidance/rulebooks/finra-rules/4210)
- PitchBook Venture Capital & Private Equity Benchmarks / Carta Angel & VC Dispersion: [https://pitchbook.com/](https://pitchbook.com/) | [https://carta.com/](https://carta.com/)

---

## 10. `v0.21.0` Schema v3 Natural Disasters, Catastrophe Insurance & Climate TPS Calibration

Implemented in [`internal/domain/modern/hazards_v0210.go`](../../internal/domain/modern/hazards_v0210.go), [`internal/domain/modern/mobility_v140.go`](../../internal/domain/modern/mobility_v140.go), [`internal/systems/events/disasters.go`](../../internal/systems/events/disasters.go), and [`internal/systems/migration/system.go`](../../internal/systems/migration/system.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Schema v3 Multi-Hazard Seasonality** | Monthly probability `AnnualToTickHazard(pAnnual, 12) * SeasonalDisasterMultiplier(ch, month, lat)` clamped `[0, 0.99]`; NH weights (`cyclone` peak Jul–Nov `2.4x`, `flood` monsoon/snowmelt `1.5x`, `drought_heat` Jun–Sep `2.2x`) invert `+6m` for Southern Hemisphere (`lat < -2.0`) and stay flat (`1.0`) in the equatorial band (`|lat| < 2.0`), with annual mean strictly `1.0`; cooldown `24m` (`seismic`, `drought_heat`) / `12m` (`cyclone`, `flood`) | **NOAA IBTrACS** (cyclones), **USGS** (seismic hazard), **WRI Aqueduct** (floods), **GDACS / NOAA** (drought/heat seasonality) | Preserves exact annual city exceedance rates across all 1,116 global cities while clustering storm/flood/heat timing into authentic hemispheric seasons |
| **Severity Distribution & Resilience Attenuation** | Uniform severity draw `65%` Moderate (`u < 0.65`), `28%` Major (`u < 0.93`), `7%` Catastrophic (`u >= 0.93`); `BuildingCodeResilience` clamped `[0, 0.95]` attenuates health loss by `(1 - 0.65*R)` and structural condition/repair ratio by `(1 - 0.50*R)`; `preHealth > 30` retains a `>= 8.0` survival floor (`fatal` iff Catastrophic && `preHealth <= 25`); tsunami boost `1.35x` asset / `1.20x` non-fatal health | **NOAA / USGS / GDACS** severity tail ratios & **IBC / Eurocode 8 / Building Standards Law (Japan)** structural fatality/damage mitigation curves | High-code cities (e.g., Tokyo `0.88`) buffer shaking and cyclone trauma, while `preHealth > 30` prevents unfair one-hit RNG deaths on healthy adults |
| **Catastrophe Insurance (`HouseholdPoolID` SFC)** | Exact `128-bit MulDiv` indemnification: `80%` above `5%` deductible (owner with `renter_home_insurance` + `!lapsed`), `55%` basic structural (`!lapsed` owner only), `0%` (`lapsed` owner), `75%` contents/relocation (insured renter) | **OECD Insurance Statistics** & **World Bank Global Findex** protection gap (`~55%–80%` insured share vs uninsured gap in emerging markets) | Reuses `renter_home_insurance` (`v0.10.5`) and property carry without inventory bloat, maintaining strict double-entry Stock-Flow Consistency |
| **12m Climate TPS & UNHCR Article 1F Bar** | `ClimateTPSWindowTicks = 12` after Major/Catastrophic residence disaster; additive `ComputeAsylumRecognitionOddsWithTPS` factor (`modern.odds.climate_tps`, `+1.05` log-odds, decoupled from SOGIESC union gate); absolute block on unexpunged `OffenseClassFelViolent` or `OffenseClassFelOrganized` | **US/EU Temporary Protected Status (12–18m)** humanitarian disaster designations & **1951 Refugee Convention Article 1F** serious non-political / organized crime exclusion | Creates responsive climate migration pathways following major city disasters while enforcing strict Article 1F criminal exclusions |

### `v0.21.0` Sources:
- NOAA National Centers for Environmental Information — International Best Track Archive for Climate Stewardship (IBTrACS): [https://www.ncei.noaa.gov/products/international-best-track-archive](https://www.ncei.noaa.gov/products/international-best-track-archive)
- USGS Earthquake Hazards Program & Global Seismic Hazard Feeds: [https://earthquake.usgs.gov/](https://earthquake.usgs.gov/)
- WRI Aqueduct Floods & GDACS: [https://www.wri.org/aqueduct](https://www.wri.org/aqueduct) | [https://www.gdacs.org/](https://www.gdacs.org/)
- OECD Insurance Statistics & World Bank Global Findex: [https://sdmx.oecd.org/](https://sdmx.oecd.org/) | [https://www.worldbank.org/en/publication/globalfindex](https://www.worldbank.org/en/publication/globalfindex)
- UNHCR — 1951 Convention Relating to the Status of Refugees (Article 1F Guidelines): [https://www.unhcr.org/about-unhcr/overview/1951-refugee-convention](https://www.unhcr.org/about-unhcr/overview/1951-refugee-convention)

---

## 11. `v0.21.1` Life Milestones, 6 Hobbies, 5-Species Pets & Destination Travel Calibration

Implemented in [`internal/domain/modern/milestones_v0211.go`](../../internal/domain/modern/milestones_v0211.go), [`internal/domain/modern/health.go`](../../internal/domain/modern/health.go), [`internal/domain/modern/hobbies.go`](../../internal/domain/modern/hobbies.go), [`internal/systems/household/system.go`](../../internal/systems/household/system.go), and [`internal/sim/commands_v0211.go`](../../internal/sim/commands_v0211.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Wedding Ceremonies & Honeymoon** | `WeddingCeremonyUSD`: `courthouse = $0`, `modest = $8,000` (`+5` bond, `+3` rep, `1.25x` shock), `lavish = $35,000` (`+10` bond, `+8` rep, `1.50x` shock); `HoneymoonBaseUSD = $4,500` (`+0.20x` shock), scaled locally via CPI & city factor | **The Knot Real Weddings Study** US median/courthouse/destination ceremony and honeymoon dispersion; OECD household wedding expenditure multiples | Gives meaningful ceremony lifestyle trade-offs (`$0` courthouse path preserves zero-softlock access while modest/lavish tiers scale prestige and marriage afterglow) |
| **Aging-Parent "Sandwich" Caregiving** | `ParentCareMonthlyCostLocal` % of scaled median city wage: `family_hands_on = 0%` (`8` BW, `+1.5`/mo stress), `assisted_facility = 38%` (`2` BW, `-1.5`/mo stress), `sibling_split = 18%` (`4` BW, `-0.5`/mo stress); triggers for `24+` actors with elderly `RelParent` | **Genworth Cost of Care Survey** & **OECD Long-Term Care** informal-care bandwidth vs institutional care share of median wage (`~35%–45%`) | Models realistic bandwidth-vs-cash caregiving squeeze across high- and low-wage countries without flat USD distortion |
| **Contested Probate Litigation** | `EstateLitigationFeeBaseUSD = $3,500`; `ComputeEstateLitigationWinOdds`: `0.42` base `+0.25` formal will `+0.10 * legalDefTier` clamped `[0.20, 0.90]` | Intestate vs testate probate contest survival benchmarks (ABA / state probate courts) | Rewards advance estate planning in `EstateModal` (`WillPreset`) while retaining uncertain litigation risk when contested by siblings |
| **5-Species Pet Lifecycle & Training** | Shelter vs breeder fees, upkeep, lifespan & stress attenuation (`dog`: `$250`/`$900`, `$95`/mo, `120–168m`, `0.05`; `cat`: `$150`/`$650`, `$60`/mo, `144–192m`, `0.05`; `bird`: `$80`/`$350`, `$30`/mo, `120–240m`, `0.03`; `small_pet`: `$50`/`$180`, `$25`/mo, `36–72m`, `0.03`; `horse`: `$2,500`/`$8,500`, `$450`/mo, `240–360m`, `0.07`); certified therapy boost `0.09` capped `0.15` | **APPA National Pet Owners Survey** ownership/upkeep spend ratios & veterinary actuarial species longevity ranges (`3–30y`) | Differentiates low-BW apartment companions (`bird`, `small_pet`) from prestige/health-boosting equine care (`horse`, `+0.25/mo` HP) and `CmdTrainPet` milestones |
| **Destination Tourism & Gap Year** | Base solo standard (`$650` domestic / `$2,200` international); style mult (`budget 0.65x`, `standard 1.00x`, `luxury 2.20x`), companion mult (`solo 1.00x`, `partner 1.65x`, `family 2.15x`), vacation-home `-75%` discount preserved; Gap Year `WHV = $1,200`, `Nomad = $2,200` | **UNWTO Tourism Highlights** & **BLS Consumer Expenditure** domestic vs outbound trip spend + passport visa-reciprocity checks | Turns vacations into passport-stamped cross-border choices that bond partner/children without breaking domestic budget access |

### `v0.21.1` Sources:
- The Knot — Real Weddings Study (ceremony & honeymoon spend benchmarks): [https://www.theknot.com/content/average-wedding-cost](https://www.theknot.com/content/average-wedding-cost)
- Genworth / CareScout Cost of Care & OECD Long-Term Care Statistics: [https://www.genworth.com/aging-and-you/finances/cost-of-care](https://www.genworth.com/aging-and-you/finances/cost-of-care) | [https://www.oecd.org/health/long-term-care.htm](https://www.oecd.org/health/long-term-care.htm)
- American Pet Products Association (APPA) National Pet Owners Survey & AAHA/AVMA Veterinary Longevity Standards: [https://www.americanpetproducts.org/](https://www.americanpetproducts.org/) | [https://www.avma.org/](https://www.avma.org/)
- UN Tourism (UNWTO) International Tourism Barometer & Henley Passport Index Reciprocity Baselines: [https://www.unwto.org/tourism-data/unwto-tourism-dashboard](https://www.unwto.org/tourism-data/unwto-tourism-dashboard)

---

## 12. `v0.21.2` Autonomous NPC Lifecycles, Kinship Bounds & Heirloom Provenance Calibration

Implemented in [`internal/domain/modern/dynasty_v0212.go`](../../internal/domain/modern/dynasty_v0212.go), [`internal/domain/modern/pricing.go`](../../internal/domain/modern/pricing.go), [`internal/systems/social/npc_autonomy_v0212.go`](../../internal/systems/social/npc_autonomy_v0212.go), and [`internal/sim/commands_social.go`](../../internal/sim/commands_social.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Autonomous NPC Marriage** | Quarterly hazard `0.06` (`~21.9%/yr`) for unmarried NPCs aged `22–52`; SFC spouse seed `3x` scaled median wage from `HouseholdPoolID`; wires `WireInLawEdges` | **OECD Family Database** (first-marriage age clustering `25–34` across advanced economies) | Keeps siblings and aunts/uncles forming new households at realistic adult rhythms while strictly enforcing sovereign SFC balance |
| **Autonomous NPC Fertility** | Quarterly hazard `0.055` (`1st` child) / `0.035` (`2nd` child) for married couples aged `23–42` (`MaxAutonomousNPCChildren = 2`); wires `WireExtendedKinEdges` (`RelGrandchild`, `RelNieceNephew`, `RelCousin`) | **UN World Population Prospects** & **OECD** completed cohort fertility norms (`~1.5–2.0` children) | Populates multi-generation `FamilyTreeModal` branches organically without exponential sibling-tree explosion |
| **NPC Career Ladder & Relocation** | Quarterly promo `0.12` base / `0.18` (`ambitious` or `edu >= 70`, rungs `< 5`, `+8%` wage capped `3.5x` median), Age `65+` retirement (deferred for active actor's `RelParent` so `household.ProcessParentalRetirement` awards pensions); relocation `0.015` quarterly (`0.72` domestic / `0.28` abroad, ages `24–50`, excluding active actor's partners/parents/minors) | **BLS Job Tenure / Mobility** & **OECD Internal Migration** young-adult residential mobility rates | Gives non-active kin evolving careers, retirement states, and global city diversity without abandoning the protagonist or breaking parental pensions/housing support |
| **Population, Child Upkeep & Grief Guardrails** | `MaxAutonomousLivingPersons = 44` across the active world; `MaxAutonomousNPCBonds = 2` per tick; household child upkeep/bandwidth scoped to `ws.ActiveActorID` (`|| ActiveActorID == 0`); extended-kin bereavement (`RelGrandchild` `12/7`, `RelNieceNephew` `8/4`, `RelCousin`/`RelInLaw` `6/3`) | **Gameplay calibration** (scale/soak boundedness & birth-parent solvency preservation) | Prevents 200% reciprocal child-upkeep drain on non-active birth parents and moderates peripheral cousin/in-law grief shocks while keeping active parenting and 1,200-tick soaks calibrated |
| **Heirloom Appreciation & Prestige** | `HeirloomResaleBonusBps = +800 bps` (`+8%`) per inherited generation (`gen - 1`), capped at `+4,000 bps` (`+40%`); `HeirloomPrestigeBonus = +1.5` reputation per inherited heirloom on succession, capped at `+6.0` | **Gameplay calibration** (provenance collector scarcity & dynastic status continuity) | Rewards preserving physical luxury/hobby assets across `3+` generations while stripping personal credentials/subscriptions at succession |

### `v0.21.2` Sources:
- UN DESA World Population Prospects (fertility & demographic schedule baselines): [https://population.un.org/wpp/](https://population.un.org/wpp/)
- OECD Family Database (SF3.1 Marriage and Divorce Rates; SF2.1 Fertility Rates): [https://www.oecd.org/els/family/database.htm](https://www.oecd.org/els/family/database.htm)
- U.S. Bureau of Labor Statistics (Employee Tenure & Geographic Mobility Releases): [https://www.bls.gov/](https://www.bls.gov/)

---

## 13. `v0.21.3` Bucket List, Non-Criminal Civil Litigation & Granular Mental Health Calibration

Implemented in [`internal/domain/modern/bucket_list_v0213.go`](../../internal/domain/modern/bucket_list_v0213.go), [`internal/domain/modern/civil_lawsuits_v0213.go`](../../internal/domain/modern/civil_lawsuits_v0213.go), [`internal/domain/modern/mental_health_v0213.go`](../../internal/domain/modern/mental_health_v0213.go), [`internal/systems/legal/civil_lawsuits_v0213.go`](../../internal/systems/legal/civil_lawsuits_v0213.go), [`internal/systems/health/mental_health_v0213.go`](../../internal/systems/health/mental_health_v0213.go), and [`internal/systems/household/system.go`](../../internal/systems/household/system.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Bucket-List Selection & Relief Rewards** | `16` goals (`4` categories); `BucketListMinSelection = 3` .. `BucketListMaxSelection = 5`; `-8.0` stress & `+2.5` reputation per completed aspiration (`-6.0` additional list-completion bonus) | **Gameplay calibration** (long-horizon player goal agency & multi-generation progression pacing) | Gives non-linear purpose across travel, mastery, family/legacy, and career pillars without creating softlocks or trivializing acute stress shocks |
| **Civil Litigation Claim Valuation & Settlement** | Real-2026 USD base claims (`$12k` landlord/tenant, `$18k` wrongful term, `$22k` defamation/NDA, `$35k` IP/patent, `$42k` malpractice), GDP-scaled `0.20x..1.40x` (floor `$2,500`); pretrial settlement `45%` of claim (`min $1,000`); counsel fee `10%` (`$1,200..$15,000`, `$0` with retainer); pro se filing `25%` of `12%` court costs (`min $150`) | **U.S. DOJ Bureau of Justice Statistics (CJSSC)** & civil litigation disposition structure (high pre-trial settlement/dismissal share, <3% tried to verdict) | Scales awards and legal costs proportionally to local purchasing power while preventing bankruptcies or punitive traps via `CivilChoiceProSe` (`$0` first choice) & 24-month wage-capped payment plans |
| **Civil Verdict Odds & EPL Sensitivity** | Base trial win probability `0.44–0.50` clamped `[0.20, 0.88]`; plaintiff wrongful termination adjusted `+0.14 * clamp(eplMult - 0.5, 0, 1.5)`; counsel `+0.14`, legal defense tier `+0.06/+0.12`, active retainer `+0.06`, rep `[-0.06, +0.08]` | **U.S. DOJ BJS Civil Justice Survey** (`~56%` overall civil / `~52%` tort plaintiff trial win baselines) & **OECD Employment Protection Legislation (EPL)** strictness index | Reflects institutional labor-protection variance across high-EPL vs at-will jurisdictions while keeping defendant exposure quarterly (`0.012–0.022`) and cooldowned (`18` ticks global) |
| **Granular Mental Health Onset & Impact** | `chronic_burnout`, `depression`, `anxiety`, `ptsd_grief`; ambient stress `+7.5` uncontrolled / `+3.0` managed (`<= +9.0` cap); cognitive bandwidth penalty (`-3`/`-1` anxiety, `-1` uncontrolled depression, `<= 4` cap); quarterly burnout (`0.12` at age `>= 21` & stress `>= 60`), isolation depression (`0.08` at `>= 6m` zero close ties `Strength >= 55`), severe kin grief `ptsd_grief` (`0.12` on `shock >= 14` & `stress >= 60`) | **OECD Health Statistics & U.S. CDC NHIS** (global ~3.8% depression / ~4% anxiety prevalence & chronicity under untreated stress/isolation) | Separates somatic HP loss from psychological stress/bandwidth impairment and couples social isolation and burnout directly to differentiated clinical trajectories |
| **Psychotherapy vs Psychiatric Medication Remission** | Untreated monthly remission `0.02`/`0.03`; Therapy (`streak >= 3`: `+0.14` PTSD/burnout, `+0.11` anxiety/depression); Psych Rx (`PsychMedMonthlyUSD = $75/mo` OOP-scaled, stabilizes to `"managed"` at `streak >= 2`: `+0.12` depression/anxiety, `+0.09` PTSD, `+0.05` burnout); social ties `>= 2` (`+0.03`), `FocusRecover` (`+0.04`), clamped `[0.01, 0.32]` | **U.S. NIMH / CDC clinical SSRI & CBT continuation benchmarks** (30–45% acute single-modality response vs 50–70% sustained 6–12m remission, enhanced combined efficacy) | Makes therapy essential for exhaustion/trauma (`burnout`/`ptsd_grief`) and medication rapidly effective at stabilizing acute `depression`/`anxiety` without zero-cost instant cures |

### `v0.21.3` Sources:
- U.S. Department of Justice, Bureau of Justice Statistics (Civil Justice Survey of State Courts / civil trial win-rate & disposition benchmarks): [https://bjs.ojp.gov/](https://bjs.ojp.gov/)
- OECD Data Explorer (Employment Protection Legislation strictness indicators): [https://data-explorer.oecd.org/](https://data-explorer.oecd.org/)
- U.S. CDC / NCHS & OECD Health Statistics (mental health prevalence & care standards): [https://www.cdc.gov/nchs/](https://www.cdc.gov/nchs/) | [https://sdmx.oecd.org/](https://sdmx.oecd.org/)

---

## 14. `v0.21.4` Pre-`v1.0.0` Balance Lock #6 & IPO Earnings Calibration

Implemented in [`internal/domain/modern/career_experience.go`](../../internal/domain/modern/career_experience.go), [`internal/sim/commands_career_v08.go`](../../internal/sim/commands_career_v08.go), [`internal/sim/commands_modern.go`](../../internal/sim/commands_modern.go), [`internal/systems/markets/system.go`](../../internal/systems/markets/system.go), and [`tools/balance/`](../../tools/balance/empirical_ci.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Cyclical Job-Finding Odds (`apply_job`)** | `ComputeInterviewOdds`: `baseRate = 0.42`, piecewise unemployment slope (`-2.0*(Unemp-0.05)` below `5%`, `-3.8*(Unemp-0.05)` above `5%`), unified `CriminalLogDelta`, `LanguageLogDelta`, and `UnionBonus` (`+0.18` log-odds) shared across `applyJobHandler.Plan` and `resolveJobInterviewPanel`; verified `us_job_finding_cyclicality` (`exp(4%) = 44.02%`, `rec(10.5%) = 21.00%`, gap `23.02pp`) | **[U.S. Bureau of Labor Statistics (CPS)](https://www.bls.gov)** & Shimer monthly unemployed-to-employed (`U->E`) finding cyclicality (`40%–45%` expansion, `10%–25%` recession) | Eliminates Preview-vs-Interview-Panel drift for criminal record, language friction, and union membership while matching empirical macro hiring cyclicality at `N = 10,000` |
| **Stratified Global & High-FX Solvency** | `AllMacroRegionsMC` (7 macro-regions, `0.0%` bankruptcies across all regions), `high_fx(>10k)` cohort (`7` sovereigns `BaseFX > 10,000`, `life = 44.2 / 74.5 / 88.0`, `peakNW = $14.0K / $39.6K / $336.1K`, `0.0%` bankruptcies), and `AutopilotPresetUnderworld` (`life = 28.5 / 62.2 / 86.0`, `burnout = 82.5%`, `bankrupt = 0.0%`) | **Pre-`v1.0.0` Balance Checkpoint #6** (`tools/balance -calibrate-ci -n 10000 -mc -seeds 40 -autopilot-mc -strict`) | Proves 186-country macroeconomic stability, atomic 1,000:1 redenomination invariance, and viable syndicate/underworld paths with `0` conservation/NaN errors |
| **IPO Quarterly Earnings Centering** | `markets/system.go`: `rawBps = ((gdp - 0.025)*0.5 + zEarn*0.055) * 10_000` replacing `(gdp*4.0 + zEarn*0.055)` | **Gameplay calibration** (prevents `4x` GDP quarterly double-compounding atop monthly macro beta drift) | Preserves modest fundamental outperformance in high-growth regimes and negative tilt during recessions while bounding long-horizon IPO valuations (`TestV0214CompanyIPOQuarterlyEarningsDriftBounded`) |

### `v0.21.4` Sources:
- U.S. Bureau of Labor Statistics — Current Population Survey (Labor Force Flows / monthly `U->E` hiring cyclicality): [https://www.bls.gov](https://www.bls.gov)

---

## 15. `v1.2.0` Latent Predispositions & Socioeconomic Education Prompt Calibration

Implemented in [`internal/domain/modern/latent_aptitudes.go`](../../internal/domain/modern/latent_aptitudes.go) and [`internal/systems/household/uni_crossroads.go`](../../internal/systems/household/uni_crossroads.go):

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Socioeconomic Youth University Prompt Gradient (`17–22`)** | Annual window probabilities: `UltraWealthy = 0.92`, `Affluent = 0.88`, `MiddleClass = 0.68`, `WorkingClass = 0.42`, `ExtremePoverty = 0.20`, modulated by national `TertiaryEnrollRate` (`0.75 + 0.45*rate`) | **OECD *Education at a Glance*** (parental socioeconomic & attainment gradients in tertiary entry) & **UNESCO UIS** global tertiary enrollment ratios | Produces strictly monotonic class stratification (`Affluent > Middle > Working > ExtremePoverty`) while preserving agency via manual `[U]` enrollment and scholarship bridges (`35%–60%`) |
| **Second-Chance Adult Higher-Education Prompt (`23–35`)** | `0.30x` youth base (`0.06..0.30` annual window) for uncredentialed working adults | **OECD Adult Learning & NCES Nontraditional Undergraduates** (lower annual return-to-study incidence among ages `25–34`) | Surfaces evening/upskilling and scholarship-bridge prompts for working adults without spamming degree holders |
| **7-Axis Heritability & Organic Gravity** | `65%` parental midpoint + `35%` fresh draw (`1..20`); `+0..+8` soft-cap expansion; Flow (`-0.5..-2.3` stress) vs. Misaligned Drag (`+2.0..+3.5` stress, zero hard locks) | **Gameplay calibration** (continuous non-labeled temperament traits avoiding hard career locks) | Creates recognizable multi-generational family tendencies and authentic vocation fit without stamping career titles on newborns or blocking player choices |

### `v1.2.0` Sources:
- OECD *Education at a Glance* (Socioeconomic gradients in tertiary entry & adult learning): [https://www.oecd.org/en/publications/education-at-a-glance.html](https://www.oecd.org/en/publications/education-at-a-glance.html)
- UNESCO Institute for Statistics (Global tertiary gross enrollment ratios): [https://uis.unesco.org/](https://uis.unesco.org/)

---

## 16. `v2.2.0` Macroeconomic Exploit Closure, Progressive PIT & Real-Life Empirical Data Overhaul

Implemented across `internal/domain/modern` (`defs.go`, `tax_projection.go`, `business_equity.go`, `wealth_v0205.go`, `career_experience.go`, `housing_credit.go`, `health_country.go`, `bonds.go`), `internal/systems/*` (`markets`, `accounting`, `housing`, `politics`, `business`, `career`, `household`, `legal`, `health`, `crime`), `internal/sim`, `tools/ingest/empirical_v220.go`, and `tools/balance/empirical_ci.go`:

| Mechanic | Parameter(s) | Empirical Anchor / Baseline | Gameplay Calibration & Rationale |
| :--- | :--- | :--- | :--- |
| **Equity Risk Premium & Global Benchmark Aggregation (`B1`)** | `AssetClassAnnualERP`: `IndexETF +5.0%/yr`, `SectorEquity/CompanyIPO +4.8%/yr`, `Gold +1.2%/yr`, `Commodity +1.5%/yr`, `Crypto +9.5%/yr`; GDP-weighted global/EU macro for `CountryID == 0`; `RateSensitivity` & `InflationPassthrough` populated on global benchmarks; Moment #14 `equity_over_bond_erp` target `[+2.5, +6.5]pp` | **Dimson-Marsh-Staunton / Damodaran / FRED** historical equity risk premium (`~4%–5.5%` geometric over sovereign bonds) | Fixes 0% drift / negative-ERP global benchmarks so diversified index ETFs outperform sovereign bonds over 30-year horizons |
| **Passive Income Taxation (`B2`)** | `WithholdCapitalDividendTax` & `WithholdIncomeTaxWithReason` applied to stock dividends, sovereign/corporate bond coupons, CD interest, offshore private-bank yield, rental/co-owner rent, and civic salaries | **OECD Taxing Wages / Corporate & Capital Income Tax** statutory withholding parity | Eliminates zero-tax passive yield loopholes across domestic and offshore accounts while preserving strict SFC ledger conservation |
| **Business Portfolio Cap, SaaS Scaling & Primary IPO Dilution (`B3`)** | Active firm cap (`5` personal / `10` with Family Office), SaaS `maxClamp 3.60` / `Pow(1.20)`, concave payroll scale above 50 staff, `ComputeRDMoatEffects` capped (`revMultAdd <= 0.45`, `shareCapAdd <= 0.30`), 35% primary IPO dilution (`TotalSharesMillis` + `EquityRolePublicFloat`) | **BLS BED / SEC IPO dilution & SaaS Rule-of-40** corporate scaling constraints | Closes exponential multi-firm / zero-dilution IPO exploits (`ArchOptimizerBot` P90 strictly `<= $500M`) |
| **Remote Geo-Localization & Cross-Border Work Auth (`B4`)** | `RemoteGeoLocalizationMult = clamp(0.45 + 0.55*ratio, 0.45, 0.90)`; `CrossBorderNoWorkAuth` `-0.10` interview penalty | **OECD / ILO cross-border remote wage localization** (`~50%–85%` of hub pay) | Prevents uncalibrated 10x–30x global remote wage arbitrage from low-wage jurisdictions |
| **Progressive 4-Bracket PIT & Urban Entry Solvency (`B5`)** | `ComputeProgressivePIT` (`0.20/0.70/1.20/1.55x` baseRate at `0.5x/1.5x/4.0x` local median wage; flat/zero_pit/expat preserved); aligned Frugal housing factor (`0.58`); Moment #15 `urban_entry_frugal_solvency` target `>= $0` across NYC, Frankfurt, Singapore, Berlin | **OECD Taxing Wages** progressive marginal wedge schedules | Makes entry-level urban workers solvent on Frugal budgets while taxing high-earner windfalls progressively |
| **LP NAV Non-Double-Count & Angel EV (`B6`)** | `ComputeLPAnnualNAVAndDPI` deducts `distributedLocal` from unrealized NAV with VC `20%` / PE `12%` downside tail; `RollAngelExitMultiple` calibrated to `~2.0x` EV | **Cambridge Associates / PitchBook / Carta** private-market DPI & angel exit dispersion | Eliminates LP double-counting compounding and unrealistic `3.8x` angel expected value |
| **Prison Study & Workshop Bounds (`B7`)** | Prison GED study soft-capped at Education `45`; prison workshop pay capped at `min(6% local median, $120/mo)` | **U.S. BJS / Federal BOP UNICOR** correctional education & wage schedules | Prevents incarceration from acting as a free education/income grind |
| **Esports/Indie Calibration & PPP Storylet Scaling (`B8`/`B9`)** | Esports senescence `-6/-18/yr` (`2.80/3.60x`, higher layoff risk); `indie_tech_fellow` (`94/3/60`, `2.45x`); MD/Law/PhD wage boost; `scaleStoryletUSDByPPP` (`clamp(cityMedUSD/5000, 0.12, 1.50)`, skipping travel/migration/`RawUSD`) | **BLS OEWS / World Bank ICP PPP** occupation & price-level ratios | Aligns early-career ROI and storylet costs with local purchasing power across all 186 countries |
| **Health CMNN De-Duplication & Schema v3 Consumer Parity (`B10`/`D2`)** | Removed CMNN `IllnessRiskMult` double-count; wired all 17 runtime Schema v3 columns (`CMNNHazardMult`, `NCDHazardMult`, `UpperSecCompletionRate`, `AccountOwnershipRate`, `ViolentVictimizationRate`, `PropertyVictimizationRate`, etc.) locked by AST test `TestSchemaV3WorldCountryColumnsConsumedOrClassified` | **UN WPP 2024 / World Bank Global Findex / OECD / BJS** | Zero dead empirical columns; distinct CMNN vs NCD morbidity profiles across developing and OECD nations |
| **Real-Life World Earth Empirical Integrity (`D1`/`D3`/`D4`)** | 95+ curated global hubs, canonical capitals, non-linear city coordinates, Brass-logit UN WPP 2024 `life_table_qx_json`, Hadwiger `asfr_curve_json`, Maddison/OWID region-specific historical series, 85+ WDI/OECD sovereign Debt/GDP priors, audited `inheritance_tax_rate` (`>= 135` zero-estate sovereigns), enforced by `packs.checkWorldEarthEmpiricalIntegrity` | **GeoNames (CC BY 4.0)**, **UN WPP 2024 (CC BY 3.0 IGO)**, **World Bank WDI & OECD (CC BY 4.0)**, **OWID / Maddison (CC BY 4.0)**, **USGS / NOAA (Public Domain)** | Replaces synthetic grid coordinates, uniform CoL, identical q_x/ASFR arrays, and universal 10% estate taxes with audited empirical tables |

### `v2.2.0` Sources:
- World Bank Open Data API v2 / WDI & Global Findex (`CC BY 4.0`): [https://api.worldbank.org/v2/](https://api.worldbank.org/v2/)
- OECD Data Explorer, Taxing Wages & Education at a Glance (`CC BY 4.0`): [https://sdmx.oecd.org/](https://sdmx.oecd.org/)
- UN DESA World Population Prospects 2024 (`CC BY 3.0 IGO`): [https://population.un.org/wpp/](https://population.un.org/wpp/)
- GeoNames `cities15000` (`CC BY 4.0`): [https://www.geonames.org/](https://www.geonames.org/)
- Our World in Data / Maddison Project Database (`CC BY 4.0`): [https://ourworldindata.org/](https://ourworldindata.org/)
- U.S. BLS OEWS / CPS & Federal Reserve Economic Data (FRED, `Public Domain`): [https://www.bls.gov/oes/](https://www.bls.gov/oes/) | [https://fred.stlouisfed.org/](https://fred.stlouisfed.org/)
