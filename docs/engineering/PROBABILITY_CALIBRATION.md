# Worldline Empirical Probability Calibration Audit (`v0.19.0–v0.19.1`)

- **Audit Baseline:** `v0.6.0` codebase (`internal/statsdb`, `internal/domain/modern`, `internal/systems/*`, `internal/sim`, `internal/storage`, `packs/modern-2026`, `tools/ingest`)
- **Planned Scope Audited:** Roadmap `v0.8.0`–`v0.15.0` systems (Higher-Ed Majors/Careers, Migration/Visas, Relationships/Fertility, Health/Habits, Macro/Credit Cycles, Crime/Justice, Natural Hazards)
- **Objective:** Catalog every live and planned probabilistic roll and transition rate in Worldline, benchmark each parameter against authoritative open-data ranges, flag uncalibrated placeholders and dead parameters, and specify the `v0.19.0–v0.19.1` calibration contract.

---

## 1. Executive Summary & Critical Audit Findings

An exhaustive sweep of Worldline's simulation engine identified **37 distinct stochastic rolls, distributions, and transition mechanics** (26 live, 11 planned). While macro-demographic birth weighting (`statsdb.AliasTable`), wage Log-Normal Gini inversion (`statsdb.SampleStartingWage`), and residential rental vacancy shocks (`business.System`) align closely with empirical data, 9 critical calibration gaps exist:

1. **Zero Baseline Involuntary Layoffs & Dead YAML Field:** `packs/modern-2026/careers.yaml` defines `layoff_risk` (`0.01`–`0.05`) on all 24 roles, but `modern.LayoffHazard` (`internal/domain/modern/education.go`) never reads it and returns `0.0` whenever `firmDistress < 2 && unemp < 0.10`. U.S. BLS JOLTS 2024–2025 monthly nonfarm layoffs average **1.0%–1.2%/mo** (`~12%–14%/yr`) even at ~4% unemployment.
2. **Unrealistic Promotion Velocity & Missing Pyramid Bottleneck:** `modern.PromotionChance` yields **22%–90%/yr** (`34%–75%/yr` typical with degree match) identically across L1 through L5 with a positive tenure slope (`+0.4%/mo`). Empirical payroll data (ADP Research Institute) places annual managerial promotion rates at **5.5%–7.3%/yr**, and BLS NLSY/CPS studies confirm negative duration/age dependence.
3. **100% Deterministic School & Degree Completion (Zero Dropout):** Primary, secondary, and all 4 tertiary degrees have **0% attrition** once enrolled (`household/system.go`). OECD bachelor's non-completion is **~30%** (U.S. NCES 6y **36%–40%**) and CGS 10-year PhD attrition is **~43%**.
4. **Flat Additive Wealth Penalty Breaks OECD Compulsory K–12 Schooling:** `PrimaryEnrollChance` (`-0.12` bottom wealth) and `SecondaryEnrollChance` (`-0.14`) drop low-income U.S./DEU/JPN/SGP enrollment to **80.8%–87.4%**, contradicting near-universal OECD compulsory schooling (`>97%`).
5. **Startup Survival Mismatch:** `start_business` applies a single `[25%, 92%]` launch roll followed by **0% involuntary closure risk** (`DistressStreak` never liquidates player firms). BLS BED and Eurostat report **78%–82% 1-year survival** and **45%–51% 5-year survival**.
6. **Tax Audit & Trial Acquittal Odds Are Order-of-Magnitude Inverted:** Liquid wealth `>= $2M` faces **30%/yr + 60%/mo** audits versus IRS Data Book coverage of **0.9%/yr** (`$1M–$5M`), **3.9%/yr** (`$5M–$10M`), and **6.6%/yr** (`$10M+`). `legal.ComputeTrialAcquittalOdds` grants **35%–90% acquittal** versus **85%–90% conviction** in U.S. federal prosecutions (BJS FJSP) and **66%–76%** in state felony courts.
7. **Homicide Rate Conflated With Crime Victimization & Country-Level Seismic Index:** `CrimeRatePer100K` (unused) stores UNODC homicide rates (`0.2–19.5 / 100k`), orders of magnitude below violent/property victimization (`BJS NCVS: 22.5–23.3/1k violent, 102–118/1k property`), and country-level `SeismicHazard` assigns NYC the same risk as San Francisco.
8. **Core Country Data Drift (`geography.yaml` vs `worlddata.sqlite` v2) & Dead Fields:** Core 6 countries diverge across `geography.yaml` and `fullearth.go` (e.g., TUR tertiary `0.56` vs `0.78`; NGA unemployment `0.13` vs `0.055`, LE `61.5` vs `55.4`). `SectorDef.Volatility` (`sectors.yaml`) is ignored in `markets/system.go` (hardcoded `SD = 0.022`); `IllnessRiskMult`, `SeismicHazard`, and `CrimeRatePer100K` are unconsumed.
9. **Linear Additive `statsdb.ComputeOdds` Distortion:** Summing raw probability deltas and clamping `[0.05, 0.95]` breaks low-base-rate hazards (`<5%`) and distorts tail probabilities.

---

## 2. Master Calibration Inventory (37 Mechanics)

| # | Domain | Mechanism / Symbol | Cadence | Current Worldline | Empirical Benchmark | Status |
| ---: | :--- | :--- | :--- | :--- | :--- | :---: |
| 1 | Labor | Job Application Hiring (`apply_job`) | 1m action | `Base 0.55`, weak linear recession delta | Monthly U->E `40%–45%` growth / `10%–25%` recession (BLS CPS/Shimer) | `UNCALIBRATED` |
| 2 | Labor | Annual Rung Promotion (`PromotionChance`) | Annual | `22%–90%/yr` flat across L1–L5, `+0.4%/mo` tenure | Managerial promo `5.5%–7.3%/yr` (ADP); declines by rung/tenure (NLSY) | `UNCALIBRATED` |
| 3 | Labor | Monthly Layoff Hazard (`LayoffHazard`) | Monthly | `0%` when healthy (`distress<2 && unemp<0.10`) | BLS JOLTS nonfarm layoffs `0.9%–1.2%/mo` (`~12%–14%/yr`) | `UNCALIBRATED` |
| 4 | Labor | Role Layoff Risk (`CareerDef.LayoffRisk`) | — | `0.01–0.05` in `careers.yaml` | Sector-stratified JOLTS layoffs (`0.3%–2.5%/mo`) | `DEAD` |
| 5 | Labor | AI Firm Bankruptcy Layoff | Monthly | Liquidation at `DistressStreak >= 4` | BLS BED establishment exit `~8%–10%/yr` | `PARTIAL` |
| 6 | Labor | Career Opportunities | Quarterly | Pacing-tuned spawn & acceptance rolls | Gameplay pacing | `UNCALIBRATED` |
| 7 | Education | Primary Enrollment (`PrimaryEnrollChance`) | Age 6 | Flat `-0.12` bottom wealth -> OECD `86%–87%` | UNESCO UIS; OECD bottom quintile `>97%` | `PARTIAL` |
| 8 | Education | Secondary Enrollment (`SecondaryEnrollChance`) | Age 12 | Flat `-0.14` bottom wealth -> OECD `81%–85%` | UNESCO UIS; OECD compulsory `>97%` | `PARTIAL` |
| 9 | Education | School Completion / Dropout | Age 12/18 | `100%` completion (`0%` dropout) | OECD EAG 2024: `12%` women / `15%` men lack upper-sec | `UNCALIBRATED` |
| 10 | Education | Degree Admission (`DegreeAdmissionOdds`) | Action | Voc `78%`, BS `62%`, MBA `52%`, PhD `44%` | NCES 4y US avg `73%`; weak country supply scaling | `PARTIAL` |
| 11 | Education | Degree Completion / Dropout | Annual | `100%` graduation (`0%` dropout) | OECD BS `70%` (`+3y`); NCES 6y `60%–64%`; CGS 10y PhD `57%` | `UNCALIBRATED` |
| 12 | Business | Startup Launch Odds (`start_business`) | Launch | `25%–92%` one-time roll | BLS BED 1y `78%–80%`; Eurostat 1y `80%–82%` | `PARTIAL` |
| 13 | Business | Ongoing Business Survival | Monthly | `0%` involuntary failure | BLS BED 5y `50%–51%` (`10y 34%–35%`); Eurostat 5y `45%–46%` | `UNCALIBRATED` |
| 14 | Business | Micro-Venture & Co-Founder | Action | Uses `childLabour` proxy for spawn weight | Replace with ILOSTAT informal employment share | `UNCALIBRATED` |
| 15 | Business | Rental Vacancy Shock | Monthly | `8.15%` steady-state at `u = 4.1%` | US Census HVS `6.6%–7.6%` (adjust intercept `0.03 -> 0.022`) | `CALIBRATED` |
| 16 | Credit | Mortgage & Consumer Default | Monthly | Deterministic cash shortfall; no cards/loans | Fed RRE `1.1%–1.2%`, consumer `2.6%–2.8%`, cards `3.0%–3.2%` | `PLANNED` |
| 17 | Health | Age-Specific Mortality Curve | Monthly | `0%` stochastic death; linear post-`LE-15` wear | WHO GHO age-specific Gompertz-Makeham `q_x` | `UNCALIBRATED` |
| 18 | Health | Acute Illness, Injury & Chronic Disease | Monthly | `IllnessRiskMult` unused; no morbidity | CDC flu `~8.8%/yr`, NHIS injury `12%–13%/yr`, AHA HTN `22%–75%` | `PLANNED` / `DEAD` |
| 19 | Health | Burnout Prevalence & Triggers | Monthly | `3m` overload + high monthly storylet weights | Gallup `29%` frequent burnout; Eurofound `28%` exhaustion | `PARTIAL` |
| 20 | Health | Smoking, Alcohol & Relapse | Monthly | Not implemented | WHO tobacco `~20%`, AUD `~7%`; Month-1 quit relapse `75%–80%` | `PLANNED` |
| 21 | Demo/Rel | Marriage & Spontaneous Divorce | Action/Yr | `100%` deterministic; `0%` spontaneous divorce | OECD CMR `4.3` avg (`6.0` US, `4.0–4.5` DEU); CDR `1.6–2.7/1k` | `PLANNED` |
| 22 | Demo/Rel | Age-Specific Fertility (`have_child`) | Action | `100%` deterministic ages `18–58` | UN WPP ASFR peaks `25–34` / `20–29`, near-zero `45–49` | `PLANNED` |
| 23 | Migration | International Visa Approval | Action | `100%` deterministic border crossing | Schengen `~85%` avg, US F-1 `60%–70%`, US H-1B `>85%` post-lottery | `PLANNED` |
| 24 | Compliance | High-Wealth Tax Audit (`>=$2M`) | Annual/Mo | `30%/yr` fee + `60%/mo` critical storylet | IRS TY2021: `0.9%` (`$1M–$5M`), `3.9%` (`$5M–$10M`), `6.6%` (`$10M+`) | `UNCALIBRATED` |
| 25 | Justice | Criminal Trial Acquittal | Indictment | `35% / 57% / 79%` acquittal (cap `90%`) | BJS federal conviction `85%–90%`; state felony `66%–76%` | `UNCALIBRATED` |
| 26 | Crime | Victimization & Clearance Risk | Monthly | Unused; conflates homicide with victimization | BJS NCVS violent `22.5–23.3/1k`, prop `102–118/1k`; FBI clearance `43.8%/15.9%` | `PLANNED` / `DEAD` |
| 27 | Hazards | Seismic & Flood Hazard | Monthly | Country-level index; flood absent | Tokyo M7 `3.94%/yr`, Istanbul M>7.3 `1.43%–2.10%/yr`, SF `3.9%+/yr`; floods #1 EM-DAT | `PLANNED` / `DEAD` |
| 28 | Birth | Birth Location Weighting (`AliasTable`) | Launch | Exact `uint64` Vose Alias (`annual_births`) | World Bank / UN WPP birth shares | `CALIBRATED` |
| 29 | Birth | Starting Wage (`SampleStartingWage`) | Launch | Log-Normal Gini inversion | Exact theoretical Gini–Log-Normal relation | `CALIBRATED` |
| 30 | Birth | Starting Wealth Mixture | Launch | 3-part mixture + Pareto tail `alpha 1.35–2.20` | Tail plausible; Age-18 quantiles need SCF/HFCS validation | `PARTIAL` |
| 31 | Birth | Hidden RPG Attributes & Congenital | Birth | `N(10, 2.8)`, `h^2 = 0.75` inheritance | RPG design distribution (explicitly non-epidemiological) | `PARTIAL` |
| 32 | Macro | GDP / CPI / Unemp / FX Shocks | Monthly | Dampened Gaussian AR(1) | Needs fat-tailed crisis regime (`v0.13.0`) | `PARTIAL` |
| 33 | Markets | Equity Return Noise & Sector Vol | Monthly | Hardcoded `SD = 0.022` (`7.6%/yr`); YAML vol dead | Developed equity vol `~14%–18%/yr` (`~0.040–0.052/mo`) | `UNCALIBRATED` / `DEAD` |
| 34 | Politics | Election Noise & Lobbying Odds | 48m/Act | `N(0, 0.12)` & linear lobby odds | Gameplay abstraction | `UNCALIBRATED` |
| 35 | Tech | Tech Wave Maturity Jitter | Monthly | `0.0085 + U(0, 0.0035)` (~8–10y) | Gameplay pacing | `PARTIAL` |
| 36 | Events | QBN Storylet Monthly Polling | Monthly | `weight` rolled monthly (`0.25/mo -> 96.8%/yr`) | Author in `annual_rate` -> `AnnualToTickHazard` | `UNCALIBRATED` |
| 37 | Social | Peer Trait & City Bootstrap | Launch | Uniform traits & cities | Gameplay bootstrap | `UNCALIBRATED` |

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
3. **Closed-Loop `N = 10,000` Empirical CI Gate (`tools/balance/`):**
   - Startup survival `[72%, 85%]` (1y) / `[42%, 56%]` (5y); healthy US annual layoffs `[8%, 16%]`; BS completion `[58%, 75%]`; PhD `[50%, 65%]`; monotonic promotion decay L1 -> L5; OECD low-wealth primary `>= 95%`; median lifespan within `±2.0y` of country `LifeExpectancy`.

---

## Sources

- U.S. Bureau of Labor Statistics (CPS, JOLTS, OEWS, BED): https://www.bls.gov | https://www.bls.gov/jlt | https://www.bls.gov/oes/ | https://www.bls.gov/bdm/bdmage.htm
- ILOSTAT: https://ilostat.ilo.org/data/bulk/
- UNESCO UIS: https://uis.unesco.org/ | https://databrowser.uis.unesco.org/
- OECD Education at a Glance & Family Database: https://www.oecd.org/education/education-at-a-glance/ | https://www.oecd.org/social/family/database.htm
- Federal Reserve Economic Data (FRED): https://fred.stlouisfed.org/ | https://fred.stlouisfed.org/series/DRALACBN
- BIS Open Data: https://data.bis.org/ | https://stats.bis.org/api/v2/data/
- World Bank Open Data API v2: https://api.worldbank.org/v2/
- WHO GHO OData API: https://ghoapi.azureedge.net/api
- UN Population Division (WPP): https://population.un.org/dataportal
- UNODC Open Data: https://dataunodc.un.org/
- BJS National Crime Victimization Survey (NCVS): https://bjs.ojp.gov/programs/ncvs
- USGS Earthquake Hazards Program: https://earthquake.usgs.gov/
- NOAA NCEI Hazard Database: https://www.ngdc.noaa.gov/hazard/
- EM-DAT (CRED): https://www.emdat.be/
- Our World in Data: https://ourworldindata.org/

---

## 7. Global & Emerging-Market Calibration Addendum: Africa, Asia & Latin America

This addendum extends the `v0.16.0` Empirical Probability Calibration Audit beyond the `USA`/`DEU`/`JPN`/`SGP` high-income core to Worldline's **180-country / 1,080-city SimLOD database** (`internal/storage/fullearth.go`), benchmarking 12 major economies across **Africa** (`NGA`, `KEN`, `ZAF`, `EGY`, `ETH`), **East, Southeast & South Asia** (`CHN`, `KOR`, `IND`, `IDN`, `VNM`), and **Latin America** (`BRA`, `MEX`).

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

| Country | Worldline Primary / Sec / Tert (`fullearth.go`) | Empirical Education Profile ([UNESCO UIS](https://databrowser.uis.unesco.org/) / World Bank) | Worldline `ChildLabour` (`fullearth.go`) | Empirical Child Labour Regional/National Benchmark (ILO/UNICEF 2024) |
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

*Note:* Exact 2024–2025 country-by-country primary/secondary net enrollment (`SE.PRM.NENR`, `SE.SEC.NENR`) and primary/secondary completion tables across all 12 nations require direct offline ingestion from the [UNESCO UIS Data Browser](https://databrowser.uis.unesco.org/) (**Insufficient verified data available** for exact harmonized 12-country point matrix without API pull).

**Calibration Directives (`v0.16.0`):**
- Replace the flat log-GDP regression in `fullearth.go:362-365` with **ingested UNESCO UIS / ILOSTAT values** (and regional intercepts for fallback: e.g., Asia-Pacific child labour floor `~3%`, North Africa `~8%`, SSA `~22%`, never deriving East/Southeast Asian child labour linearly from GDP).
- Separate **Primary/Secondary Enrollment** from **Upper-Secondary Completion** so `ZAF`, `BRA`, `MEX`, `IND`, and `KEN` reflect high Grade-1 access paired with realistic adolescent dropout risk rather than artificially low Age-6 primary entry.

---

### 7.4 Domain 3: Health, Mortality Regimes & Habit Prevalence

Worldline currently represents national health risk via a single unused linear multiplier (`IllnessRiskMult = 1.0 + (76.0 - LE)*0.045`) and lacks any epidemiological distinction between **Communicable/Maternal/Neonatal/Nutritional (CMNN)** versus **Non-Communicable Disease (NCD)** morbidity, or country-level cultural gradients in smoking and alcohol.

| Country | Worldline `LE` / `IllnessMult` (`fullearth.go`) | Regional Epidemiological Regime ([WHO GHO](https://ghoapi.azureedge.net/api)) | Tobacco Prevalence (Adults 15+, WHO / WB) | Alcohol Per Capita (Litres pure alcohol, 15+, WHO) |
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

*Note:* Exact country-level age-stratified annual morbidity incidence rates (malaria, dengue, TB, maternal complications, ischemic heart disease, diabetes) and per-country smoking/alcohol cessation relapse rates require offline WHO GHO OData / IHME GBD ingestion (**Insufficient verified data available**).

**Calibration Directives (`v0.7c` / `v0.16.0`):**
- Replace scalar `IllnessRiskMult` with a **2-channel morbidity vector** (`cmnn_hazard_mult` vs `ncd_hazard_mult`) so young characters in Sub-Saharan Africa face elevated acute infectious and maternal childbirth risk (`~70%` of global maternal deaths occur in SSA, lifetime risk up to `1 in 40` in high-burden pockets), while characters in East Asia (`CHN`, `KOR`, `JPN`) face very low infectious/maternal risk and aging-driven NCD/stroke/COPD risk.
- Seed regional smoking and alcohol initiation weights from **WHO country baselines** rather than a single global average (`20%` smoking / `7%` AUD): a uniform global baseline would produce ~7x too many smokers in Nigeria (`3.1%`) and ~50x too much alcohol use disorder in Indonesia (`0.1 L`) and Egypt (`<0.5 L`), while understating smoking in Indonesia (`31.0%`) and alcohol risk in Vietnam (`8–10.7 L`) and South Africa (`7.1–8.6 L`).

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

| Country | Financial Account Ownership (Global Findex, 15+) | Worldline `CrimeRatePer100K` (`fullearth.go`) | Empirical UNODC Homicide Rate (per 100k) | Worldline `SeismicHazard` (`fullearth.go`) | Dominant Regional Natural Hazard Profile ([EM-DAT](https://www.emdat.be/) / [USGS](https://earthquake.usgs.gov/)) |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Nigeria (`NGA`)** | `~63.3%` | `19.5` | Official police undercounts vs WHO/survey models | `0.05` | **Riverine & flash monsoon floods** (very high frequency); low seismic |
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
- **Non-U.S. Violent & Property Crime Victimization Rates (Africa/Asia/LatAm):** **Insufficient verified data available** for a harmonized 12-country victimization survey panel; must ingest UNODC ICCS national victimization surveys where published and model regional property/violent victimization separately from homicide.
- **City-Level Annual Exceedance Probabilities for Typhoons, Monsoon Floods & Droughts:** **Insufficient verified data available** without geocoded EM-DAT event-to-city spatial joins (`tools/ingest/`).

---

### 7.7 Recommended SimLOD Schema & Regression Overhaul (`v0.16.0`)

1. **Fix `fullearth.go:369-378` Immediately:** Match the actual region tokens (`"south_southeast_asia"`, `"latin_america_oceania"`, `"sub_saharan_africa"`, `"east_asia"`, `"europe"`, `"mena"`, `"north_america"`) and migrate hazard storage from country-level scalar `SeismicHazard` to a **4-channel city-level annualized hazard vector** (`seismic_annual_prob`, `cyclone_typhoon_annual_prob`, `flood_annual_prob`, `drought_heatwave_annual_prob`) so Tokyo, Manila, Ho Chi Minh City, Mumbai, Jakarta, Lagos, Nairobi, and Mexico City reflect their true dominant risk rather than forcing seismic events onto flood/typhoon hubs.
2. **Replace Single-Line Global Regressions With Regional Priors + Offline ETL:**
   - Replace `CrimeRatePer100K` GDP-Gini regression (`fullearth.go:379`) with direct UNODC homicide ingestion plus **region-specific fallback priors** (`east_asia: 0.6`, `se_asia: 1.5`, `south_asia: 3.0`, `mena: 1.8`, `europe: 1.0`, `sub_saharan_africa: 12.0`, `latin_america: 20.0`) before applying within-region inequality adjustments.
   - Replace `ChildLabourRate` GDP regression (`fullearth.go:365`) with direct ILOSTAT ingestion + **ILO 2024 regional priors** (`sub_saharan_africa: 0.22`, `mena: 0.08`, `latin_america: 0.05`, `south_southeast_asia: 0.03`, `east_asia: 0.01`, `europe/north_america: 0.005`).
3. **Model Dual Formal/Informal Credit & Financial Inclusion:**
   - Add `account_ownership_rate` (World Bank Global Findex) and `informal_emp_rate` (ILOSTAT) to `worlddata.sqlite` v3 to gate formal mortgage/business-credit access, digital G2P disaster relief speed, and informal micro-venture availability across all 186 nations.

---

### Addendum Sources:

- World Bank Global Findex Database: [https://www.worldbank.org/en/publication/globalfindex](https://www.worldbank.org/en/publication/globalfindex) | [https://databank.worldbank.org/source/global-findex-database](https://databank.worldbank.org/source/global-findex-database)
- U.S. Department of State Visa Statistics: [https://travel.state.gov/content/travel/en/legal/visa-law0/visa-statistics.html](https://travel.state.gov/content/travel/en/legal/visa-law0/visa-statistics.html)
- European Commission — Short-Stay Visas Issued by Schengen Countries: [https://home-affairs.ec.europa.eu/policies/schengen-borders-and-visa/visa-policy/short-stay-visas-issued-schengen-countries_en](https://home-affairs.ec.europa.eu/policies/schengen-borders-and-visa/visa-policy/short-stay-visas-issued-schengen-countries_en)
- International Labour Organization (ILOSTAT Bulk & Child Labour Estimates): [https://ilostat.ilo.org/data/bulk/](https://ilostat.ilo.org/data/bulk/)
- UNESCO Institute for Statistics (UIS) Data Browser: [https://databrowser.uis.unesco.org/](https://databrowser.uis.unesco.org/)
- World Bank Open Data API v2 (WDI `SE.TER.ENRR`, ILO modeled unemployment): [https://api.worldbank.org/v2/](https://api.worldbank.org/v2/)
- World Health Organization Global Health Observatory (WHO GHO OData API): [https://ghoapi.azureedge.net/api](https://ghoapi.azureedge.net/api)
- UN Population Division Data Portal (World Population Prospects 2024): [https://population.un.org/dataportal](https://population.un.org/dataportal)
- UN Office on Drugs and Crime (UNODC) Open Data: [https://dataunodc.un.org/](https://dataunodc.un.org/)
- OECD Data Explorer & Family Database: [https://data-explorer.oecd.org/](https://data-explorer.oecd.org/) | [https://www.oecd.org/social/family/database.htm](https://www.oecd.org/social/family/database.htm)
- USGS Earthquake Hazards Program: [https://earthquake.usgs.gov/](https://earthquake.usgs.gov/)
- EM-DAT (The International Disaster Database, CRED): [https://www.emdat.be/](https://www.emdat.be/)
